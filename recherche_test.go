package main

import "testing"

func TestRechercher(t *testing.T) {
	liste := jeuTest()
	cas := []struct {
		terme string
		want  int
	}{
		{"", 4},            // pas de terme : tout
		{"   ", 4},         // espaces seulement
		{"honda civic", 1}, // marque + modèle
		{"HONDA", 1},       // insensible à la casse
		{"bmw", 2},         // plusieurs résultats
		{"bmw 2022", 1},    // marque + année
		{"suv", 1},         // type
		{"2012", 1},        // année seule
		{"tesla", 0},       // rien
		{"bmw civic", 0},   // tous les mots doivent correspondre
	}
	for _, c := range cas {
		if got := len(rechercher(liste, c.terme)); got != c.want {
			t.Errorf("rechercher(%q) : %d résultat(s), attendu %d", c.terme, got, c.want)
		}
	}
}
