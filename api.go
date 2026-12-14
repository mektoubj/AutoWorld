// api.go — Personne 1
// Appels à l'API publique vPIC (NHTSA), avec 3 endpoints :
//
//  1. GetAllMakes                 toutes les marques connues (sert aussi à savoir si l'API répond)
//  2. GetVehicleTypesForMake      les types de véhicules d'une marque (voiture, SUV, pick-up...)
//  3. GetModelsForMakeYear        les modèles d'une marque pour une année et un type
//
// L'API ne sert qu'à récupérer les données brutes : recherche, filtres et
// pagination sont codés à la main (recherche.go, filtres.go, pagination.go).
// Si l'API est en panne, le site utilise ses données de secours (voir stockage.go).
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const apiParDefaut = "https://vpic.nhtsa.dot.gov/api/vehicles"

const nbWorkers = 4 // requêtes en parallèle (peu, pour ne pas être bloqué par l'API)

var (
	anneeDebut    = 2010                   // première année-modèle chargée
	anneeFin      = 2025                   // dernière année-modèle chargée
	pauseRequetes = 150 * time.Millisecond // petite pause entre deux requêtes
)

// Marques proposées dans le catalogue (l'API vPIC couvre surtout le marché américain).
var marquesCatalogue = []string{
	"Audi", "BMW", "Chevrolet", "Ford", "Honda", "Hyundai", "Kia",
	"Mercedes-Benz", "Nissan", "Tesla", "Toyota", "Volkswagen",
}

// Types de véhicules interrogés : Parametre est envoyé à l'API, Libelle est affiché sur le site.
type typeVehicule struct {
	Parametre string
	Libelle   string
}

var typesVehicules = []typeVehicule{
	{Parametre: "Passenger Car", Libelle: "Voiture"},
	{Parametre: "Multipurpose", Libelle: "SUV / monospace"},
	{Parametre: "Truck", Libelle: "Pick-up / utilitaire"},
}

// errRefus : l'API a refusé la requête (HTTP 403 ou 429). Inutile de réessayer.
var errRefus = errors.New("accès refusé par l'API")

// agentUtilisateur : l'API de la NHTSA refuse souvent le User-Agent par défaut de Go.
const agentUtilisateur = "Mozilla/5.0 (compatible; AutoWorld/1.0; projet scolaire DataDex)"

// baseAPI permet de changer l'adresse de l'API avec la variable VPIC_URL (utile pour les tests).
func baseAPI() string {
	if v := os.Getenv("VPIC_URL"); v != "" {
		return v
	}
	return apiParDefaut
}

// appelerAPI interroge un endpoint (chemin = ce qui suit l'adresse de base) et lit le JSON dans dest.
func appelerAPI(client *http.Client, chemin string, dest interface{}) error {
	req, err := http.NewRequest(http.MethodGet, baseAPI()+chemin, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", agentUtilisateur)
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
		return fmt.Errorf("%w (HTTP %d)", errRefus, resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("statut HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(dest)
}

// ---------- Endpoint 1 : GetAllMakes ----------

// marquesVPIC renvoie l'ensemble des marques connues de l'API (en MAJUSCULES).
func marquesVPIC(client *http.Client) (map[string]bool, error) {
	var rep struct {
		Results []struct {
			Nom string `json:"Make_Name"`
		} `json:"Results"`
	}
	if err := appelerAPI(client, "/GetAllMakes?format=json", &rep); err != nil {
		return nil, err
	}
	if len(rep.Results) == 0 {
		return nil, errors.New("réponse vide")
	}
	marques := make(map[string]bool, len(rep.Results))
	for _, r := range rep.Results {
		marques[strings.ToUpper(strings.TrimSpace(r.Nom))] = true
	}
	return marques, nil
}

// ---------- Endpoint 2 : GetVehicleTypesForMake ----------

// typesPourMarque renvoie, parmi nos types, ceux que l'API connaît pour cette marque.
func typesPourMarque(client *http.Client, marque string) ([]typeVehicule, error) {
	var rep struct {
		Results []struct {
			Nom string `json:"VehicleTypeName"`
		} `json:"Results"`
	}
	chemin := "/GetVehicleTypesForMake/" + url.PathEscape(marque) + "?format=json"
	if err := appelerAPI(client, chemin, &rep); err != nil {
		return nil, err
	}
	var types []typeVehicule
	for _, t := range typesVehicules {
		for _, r := range rep.Results {
			if strings.Contains(strings.ToLower(r.Nom), strings.ToLower(t.Parametre)) {
				types = append(types, t)
				break
			}
		}
	}
	return types, nil
}

// ---------- Endpoint 3 : GetModelsForMakeYear ----------

func modelesPourMarqueAnnee(client *http.Client, marque string, annee int, t typeVehicule) ([]string, error) {
	chemin := fmt.Sprintf("/GetModelsForMakeYear/make/%s/modelyear/%d/vehicletype/%s?format=json",
		url.PathEscape(marque), annee, url.PathEscape(t.Parametre))

	var rep struct {
		Results []struct {
			ModelName string `json:"Model_Name"`
		} `json:"Results"`
	}
	if err := appelerAPI(client, chemin, &rep); err != nil {
		return nil, err
	}
	noms := make([]string, 0, len(rep.Results))
	for _, r := range rep.Results {
		noms = append(noms, r.ModelName)
	}
	return noms, nil
}

type resultat struct {
	voitures []Voiture
	err      error
}

// chargerDepuisAPI interroge l'API pour chaque marque, année et type, en parallèle.
// Le booléen renvoyé vaut true si TOUTES les requêtes ont réussi (sinon le résultat est partiel).
func chargerDepuisAPI(marques []string) ([]Voiture, bool) {
	type tache struct {
		marque string
		annee  int
		typ    typeVehicule
	}

	client := &http.Client{Timeout: 20 * time.Second}
	taches := make(chan tache)
	resultats := make(chan resultat)

	var fait atomic.Int64
	var bloque atomic.Bool // vrai dès que l'API nous refuse l'accès : on arrête de l'interroger
	var avertir sync.Once

	var wg sync.WaitGroup
	for i := 0; i < nbWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range taches {
				if bloque.Load() {
					continue
				}

				var noms []string
				var err error
				for essai := 0; essai < 3; essai++ {
					noms, err = modelesPourMarqueAnnee(client, t.marque, t.annee, t.typ)
					if err == nil || errors.Is(err, errRefus) {
						break
					}
					time.Sleep(time.Duration(essai+1) * 500 * time.Millisecond)
				}
				time.Sleep(pauseRequetes)

				if errors.Is(err, errRefus) {
					bloque.Store(true)
					avertir.Do(func() {
						log.Println("API : accès refusé (", err, "). Arrêt des requêtes : réessaie dans quelques minutes.")
					})
					continue
				}
				if n := fait.Add(1); n%50 == 0 {
					log.Printf("API : %d requêtes effectuées", n)
				}
				if err != nil {
					resultats <- resultat{err: fmt.Errorf("%s %d %s : %w", t.marque, t.annee, t.typ.Parametre, err)}
					continue
				}
				liste := make([]Voiture, 0, len(noms))
				for _, nom := range noms {
					if strings.TrimSpace(nom) == "" {
						continue
					}
					liste = append(liste, construireVoiture(t.marque, nom, t.typ.Libelle, t.annee))
				}
				resultats <- resultat{voitures: liste}
			}
		}()
	}

	go func() {
		for _, m := range marques {
			types, err := typesPourMarque(client, m)
			if err != nil || len(types) == 0 {
				types = typesVehicules // on ne sait pas : on essaie tous les types
			}
			for a := anneeDebut; a <= anneeFin; a++ {
				for _, typ := range types {
					taches <- tache{marque: m, annee: a, typ: typ}
				}
			}
		}
		close(taches)
		wg.Wait()
		close(resultats)
	}()

	var toutes []Voiture
	echecs := 0
	for r := range resultats {
		if r.err != nil {
			echecs++
			log.Println("API :", r.err)
			continue
		}
		toutes = append(toutes, r.voitures...)
	}
	if echecs > 0 {
		log.Printf("%d requête(s) en échec sur l'API", echecs)
	}
	return toutes, echecs == 0 && !bloque.Load()
}
