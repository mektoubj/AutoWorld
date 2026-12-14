package main

import (
	"net/url"
	"testing"
)

func TestLireFiltres(t *testing.T) {
	f := lireFiltres(url.Values{"marque": {"BMW"}, "type": {"Voiture"}, "annee_min": {"2020"}, "annee_max": {"2010"}})
	if f.Marque != "BMW" || f.Type != "Voiture" {
		t.Errorf("filtres texte : %+v", f)
	}
	if f.AnneeMin != 2010 || f.AnneeMax != 2020 {
		t.Errorf("min/max auraient dû être inversés : %+v", f)
	}
	if f := lireFiltres(url.Values{"annee_min": {"abc"}}); f.AnneeMin != 0 {
		t.Errorf("valeur invalide : %+v", f)
	}
}

func TestAppliquerFiltres(t *testing.T) {
	liste := jeuTest()
	cas := []struct {
		nom  string
		f    Filtres
		want int
	}{
		{"aucun filtre", Filtres{}, 4},
		{"marque", Filtres{Marque: "BMW"}, 2},
		{"type", Filtres{Type: "SUV / monospace"}, 1},
		{"année min", Filtres{AnneeMin: 2016}, 3},
		{"année max", Filtres{AnneeMax: 2016}, 2},
		{"cumul marque + année min", Filtres{Marque: "BMW", AnneeMin: 2020}, 1},
		{"cumul marque + type", Filtres{Marque: "BMW", Type: "Voiture"}, 1},
		{"cumul sans résultat", Filtres{Marque: "Honda", AnneeMin: 2020}, 0},
	}
	for _, c := range cas {
		if got := len(appliquerFiltres(liste, c.f)); got != c.want {
			t.Errorf("%s : %d résultat(s), attendu %d", c.nom, got, c.want)
		}
	}
}
