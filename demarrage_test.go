package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// fauxVPIC simule les 3 endpoints de vPIC utilisés par le site.
func fauxVPIC(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/GetAllMakes"):
			w.Write([]byte(`{"Results":[{"Make_Name":"TOYOTA"},{"Make_Name":"BMW"},{"Make_Name":"AUTRE"}]}`))
		case strings.Contains(r.URL.Path, "/GetVehicleTypesForMake/"):
			w.Write([]byte(`{"Results":[{"VehicleTypeName":"Passenger Car"},{"VehicleTypeName":"Motorcycle"}]}`))
		case strings.Contains(r.URL.Path, "/GetModelsForMakeYear/"):
			w.Write([]byte(`{"Results":[{"Model_Name":"Camry"},{"Model_Name":" "}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestEndpointsVPIC(t *testing.T) {
	srv := fauxVPIC(t)
	t.Setenv("VPIC_URL", srv.URL)
	client := &http.Client{Timeout: 5 * time.Second}

	marques, err := marquesVPIC(client)
	if err != nil || !marques["TOYOTA"] || len(marques) != 3 {
		t.Errorf("GetAllMakes : %v, %v", marques, err)
	}

	types, err := typesPourMarque(client, "Toyota")
	if err != nil || len(types) != 1 || types[0].Libelle != "Voiture" {
		t.Errorf("GetVehicleTypesForMake : %v, %v", types, err)
	}
}

func preparerDemarrage(t *testing.T) {
	t.Helper()
	fichierTemporaire(t, &fichierVoitures)
	chargementTermine.Store(false)
	donnees.Store(nil)
}

func TestDemarrageAvecAPI(t *testing.T) {
	preparerDemarrage(t)
	srv := fauxVPIC(t)
	t.Setenv("VPIC_URL", srv.URL)

	// On réduit le travail pour que le test soit rapide.
	oldMarques, oldDebut, oldFin, oldPause := marquesCatalogue, anneeDebut, anneeFin, pauseRequetes
	marquesCatalogue, anneeDebut, anneeFin, pauseRequetes = []string{"Toyota", "BMW"}, 2024, 2025, 0
	defer func() { marquesCatalogue, anneeDebut, anneeFin, pauseRequetes = oldMarques, oldDebut, oldFin, oldPause }()

	demarrerCatalogue()

	c := courant()
	if len(c.Voitures) != 2 || c.Index["toyota-camry"].ID == "" || c.Index["bmw-camry"].ID == "" {
		t.Errorf("catalogue : %+v", c.Voitures)
	}
	if _, ok := lireVoitures(); !ok {
		t.Error("un chargement complet doit être sauvegardé dans voitures.json")
	}
}

func TestDemarrageAvecAPIEnPanne(t *testing.T) {
	preparerDemarrage(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable) // « en maintenance »
	}))
	defer srv.Close()
	t.Setenv("VPIC_URL", srv.URL)

	demarrerCatalogue()

	c := courant()
	if len(c.Voitures) < 100 || len(c.Marques) != 12 || !chargementTermine.Load() {
		t.Errorf("données de secours : %d voitures, %d marques", len(c.Voitures), len(c.Marques))
	}
	if _, err := os.Stat(fichierVoitures); err == nil {
		t.Error("les données de secours ne doivent pas être écrites dans voitures.json")
	}
}

func TestDemarrageAvecFichier(t *testing.T) {
	preparerDemarrage(t)
	t.Setenv("VPIC_URL", "http://127.0.0.1:1") // injoignable : ne doit même pas être appelée
	sauvegarderVoitures(jeuTest())

	demarrerCatalogue()

	if n := len(courant().Voitures); n != 4 {
		t.Errorf("attendu 4 voitures du fichier, obtenu %d", n)
	}
}

func TestDonneesSecoursValides(t *testing.T) {
	liste := chargerSecours()
	if len(liste) < 100 {
		t.Fatalf("seulement %d modèles de secours", len(liste))
	}
	for _, v := range liste {
		if v.ID == "" || v.Marque == "" || v.Modele == "" || v.Annee < 2010 || v.AnneeFin < v.Annee || len(v.Types) == 0 {
			t.Errorf("entrée invalide : %+v", v)
		}
	}
}
