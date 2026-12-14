package main

import (
	"fmt"
	"os"
	"testing"
)

// jeuTest : petit catalogue de départ pour les tests.
func jeuTest() []Voiture {
	return []Voiture{
		construireVoiture("Honda", "Civic", "Voiture", 2016),
		construireVoiture("BMW", "M4", "Voiture", 2022),
		construireVoiture("BMW", "X5", "SUV / monospace", 2018),
		construireVoiture("Ford", "F-150", "Pick-up / utilitaire", 2012),
	}
}

func TestMain(m *testing.M) {
	chargerTemplates()
	os.Exit(m.Run())
}

func TestConstruireVoitureID(t *testing.T) {
	v := construireVoiture("Mercedes-Benz", " C 300 4MATIC ", "Voiture", 2020)
	if v.ID != "mercedes-benz-c-300-4matic" {
		t.Errorf("ID inattendu : %q", v.ID)
	}
	if v.Modele != "C 300 4MATIC" {
		t.Errorf("modèle non nettoyé : %q", v.Modele)
	}
}

func TestInitialiserVoituresFusionne(t *testing.T) {
	initialiserVoitures([]Voiture{
		construireVoiture("BMW", "X5", "SUV / monospace", 2015),
		construireVoiture("BMW", "X5", "SUV / monospace", 2020),
		construireVoiture("BMW", "X5", "Voiture", 2012),
		construireVoiture("Audi", "A3", "Voiture", 2018),
	})
	c := courant()
	if len(c.Voitures) != 2 {
		t.Fatalf("attendu 2 modèles après fusion, obtenu %d", len(c.Voitures))
	}
	x5 := c.Index["bmw-x5"]
	if x5.Annee != 2012 || x5.AnneeFin != 2020 {
		t.Errorf("années fusionnées incorrectes : %d–%d", x5.Annee, x5.AnneeFin)
	}
	if len(x5.Types) != 2 {
		t.Errorf("types fusionnés incorrects : %v", x5.Types)
	}
	if c.Voitures[0].Marque != "Audi" {
		t.Errorf("le catalogue doit être trié par marque, premier = %s", c.Voitures[0].Marque)
	}
	if len(c.Marques) != 2 || c.Marques[0] != "Audi" {
		t.Errorf("marques : %v", c.Marques)
	}
	if !chargementTermine.Load() {
		t.Error("chargementTermine devrait être vrai")
	}
}

func listeNumerotee(n int) []Voiture {
	var l []Voiture
	for i := 0; i < n; i++ {
		l = append(l, construireVoiture("Marque", fmt.Sprintf("M%d", i), "Voiture", 2020))
	}
	return l
}
