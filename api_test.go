package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestModelesPourMarqueAnnee(t *testing.T) {
	var chemin string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chemin = r.URL.Path
		w.Write([]byte(`{"Results":[{"Model_Name":"M4"},{"Model_Name":"X5"}]}`))
	}))
	defer srv.Close()
	t.Setenv("VPIC_URL", srv.URL)

	noms, err := modelesPourMarqueAnnee(&http.Client{Timeout: 5 * time.Second}, "BMW", 2022, typesVehicules[0])
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(noms, []string{"M4", "X5"}) {
		t.Errorf("modèles : %v", noms)
	}
	if !strings.Contains(chemin, "/make/BMW/modelyear/2022/vehicletype/Passenger Car") {
		t.Errorf("chemin appelé : %s", chemin)
	}
}

func TestModelesPourMarqueAnneeErreurs(t *testing.T) {
	cas := []struct {
		statut int
		refus  bool
	}{
		{http.StatusTooManyRequests, true},
		{http.StatusForbidden, true},
		{http.StatusInternalServerError, false},
	}
	for _, c := range cas {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(c.statut) }))
		t.Setenv("VPIC_URL", srv.URL)
		_, err := modelesPourMarqueAnnee(&http.Client{Timeout: 5 * time.Second}, "BMW", 2022, typesVehicules[0])
		srv.Close()
		if err == nil {
			t.Errorf("HTTP %d : une erreur était attendue", c.statut)
		} else if errors.Is(err, errRefus) != c.refus {
			t.Errorf("HTTP %d : errRefus=%v, attendu %v", c.statut, errors.Is(err, errRefus), c.refus)
		}
	}
}
