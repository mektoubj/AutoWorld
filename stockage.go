// stockage.go
// Sauvegarde du catalogue dans voitures.json : l'API n'est interrogée qu'au premier
// démarrage (ou quand on supprime le fichier), les démarrages suivants sont instantanés.
package main

import (
	_ "embed"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

// modeSecours est vrai quand le site affiche ses données de secours (API vPIC indisponible).
var modeSecours atomic.Bool

var fichierVoitures = "voitures.json" // variable pour pouvoir la changer dans les tests

// lireVoitures lit voitures.json. Le booléen vaut false si le fichier est absent, invalide ou vide.
func lireVoitures() ([]Voiture, bool) {
	data, err := os.ReadFile(fichierVoitures)
	if err != nil {
		return nil, false
	}
	var liste []Voiture
	if err := json.Unmarshal(data, &liste); err != nil {
		log.Println(fichierVoitures, "invalide :", err)
		return nil, false
	}
	return liste, len(liste) > 0
}

// sauvegarderVoitures écrit voitures.json (fichier temporaire puis renommage, comme favoris.json).
func sauvegarderVoitures(liste []Voiture) error {
	data, err := json.MarshalIndent(liste, "", "  ")
	if err != nil {
		return err
	}
	tmp := fichierVoitures + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, fichierVoitures)
}

// ---------- Démarrage du catalogue ----------

// voitures_secours.json : liste de modèles courants (2010-2025), intégrée au programme.
// Elle sert quand l'API vPIC est en panne ou en maintenance : le site fonctionne quand même.
//
//go:embed voitures_secours.json
var donneesSecours []byte

func chargerSecours() []Voiture {
	var liste []Voiture
	if err := json.Unmarshal(donneesSecours, &liste); err != nil {
		log.Println("voitures_secours.json invalide :", err)
	}
	return liste
}

// demarrerCatalogue remplit le catalogue, dans cet ordre :
//  1. voitures.json (données déjà chargées depuis l'API lors d'un démarrage précédent) ;
//  2. l'API vPIC (puis sauvegarde dans voitures.json si tout a réussi) ;
//  3. les données de secours, si l'API est en panne.
func demarrerCatalogue() {
	modeSecours.Store(false)
	if liste, ok := lireVoitures(); ok {
		log.Printf("%d voitures lues dans %s (supprime ce fichier pour recharger depuis l'API)", len(liste), fichierVoitures)
		initialiserVoitures(liste)
		return
	}

	log.Println("Chargement des voitures depuis l'API vPIC...")
	connues, err := marquesVPIC(&http.Client{Timeout: 8 * time.Second}) // endpoint 1 : l'API répond-elle ?
	if err != nil {
		log.Println("API vPIC indisponible (", err, ") : le site utilise ses données de secours. Relance le site plus tard pour charger l'API.")
		modeSecours.Store(true)
		initialiserVoitures(chargerSecours())
		return
	}

	var marques []string
	for _, m := range marquesCatalogue {
		if connues[strings.ToUpper(m)] {
			marques = append(marques, m)
		}
	}
	if len(marques) == 0 {
		marques = marquesCatalogue
	}

	liste, complet := chargerDepuisAPI(marques)
	if len(liste) == 0 {
		log.Println("L'API n'a renvoyé aucune voiture : le site utilise ses données de secours.")
		modeSecours.Store(true)
		initialiserVoitures(chargerSecours())
		return
	}
	initialiserVoitures(liste)
	// On ne mémorise que les chargements complets, pour ne pas figer un catalogue partiel.
	if complet {
		if err := sauvegarderVoitures(courant().Voitures); err != nil {
			log.Println("impossible d'écrire", fichierVoitures, ":", err)
		}
	}
}
