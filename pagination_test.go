package main

import (
	"net/url"
	"strings"
	"testing"
)

func TestLireParPage(t *testing.T) {
	cas := map[string]int{"": 20, "10": 10, "30": 30, "50": 50, "7": 20, "abc": 20, "-5": 20}
	for in, want := range cas {
		if got := lireParPage(url.Values{"par_page": {in}}); got != want {
			t.Errorf("par_page=%q : %d, attendu %d", in, got, want)
		}
	}
}

func TestPaginer(t *testing.T) {
	liste := listeNumerotee(45)

	vis, p := paginer(liste, 1, 20, url.Values{})
	if len(vis) != 20 || p.Total != 3 || p.NbResultats != 45 || p.APrecedente || !p.ASuivante {
		t.Errorf("page 1 : %d éléments, %+v", len(vis), p)
	}

	vis, p = paginer(liste, 3, 20, url.Values{})
	if len(vis) != 5 || p.ASuivante || !p.APrecedente {
		t.Errorf("dernière page : %d éléments, %+v", len(vis), p)
	}

	if _, p = paginer(liste, 99, 20, url.Values{}); p.Courante != 3 {
		t.Errorf("page trop grande : courante = %d", p.Courante)
	}
	if _, p = paginer(liste, 0, 20, url.Values{}); p.Courante != 1 {
		t.Errorf("page 0 : courante = %d", p.Courante)
	}
	if vis, _ = paginer(liste, 1, 10, url.Values{}); len(vis) != 10 {
		t.Errorf("10 par page : %d éléments", len(vis))
	}
}

func TestPaginerListeVide(t *testing.T) {
	vis, p := paginer(nil, 1, 20, url.Values{})
	if len(vis) != 0 || p.Total != 1 || p.Courante != 1 {
		t.Errorf("liste vide : %d éléments, %+v", len(vis), p)
	}
}

func TestPaginerConserveLesParametres(t *testing.T) {
	_, p := paginer(listeNumerotee(45), 1, 20, url.Values{"marque": {"BMW"}, "par_page": {"20"}})
	s := string(p.Suivante)
	for _, attendu := range []string{"marque=BMW", "par_page=20", "page=2"} {
		if !strings.Contains(s, attendu) {
			t.Errorf("le lien %q devrait contenir %q", s, attendu)
		}
	}
}
