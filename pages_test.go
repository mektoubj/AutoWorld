package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func get(h http.HandlerFunc, cible string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodGet, cible, nil))
	return rec
}

func TestPages(t *testing.T) {
	preparerFavoris(t)

	rec := get(handlerCatalogue, "/catalogue?marque=BMW")
	corps := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(corps, "M4") || strings.Contains(corps, "Civic") {
		t.Errorf("catalogue filtré : code %d, M4=%v, Civic=%v", rec.Code, strings.Contains(corps, "M4"), strings.Contains(corps, "Civic"))
	}

	rec = get(handlerRecherche, "/recherche?q=civic")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Civic") {
		t.Errorf("recherche : code %d", rec.Code)
	}

	if rec = get(handlerVoiture, "/voiture/bmw-m4"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "M4") {
		t.Errorf("détail : code %d", rec.Code)
	}
	if rec = get(handlerVoiture, "/voiture/inconnue"); rec.Code != 404 {
		t.Errorf("détail inconnu : code %d, attendu 404", rec.Code)
	}
	if rec = get(handlerAccueil, "/"); rec.Code != 200 {
		t.Errorf("accueil : code %d", rec.Code)
	}
	if rec = get(handlerAccueil, "/n-importe-quoi"); rec.Code != 404 {
		t.Errorf("chemin inconnu : code %d, attendu 404", rec.Code)
	}
	if rec = get(handlerFavoris, "/favoris"); rec.Code != 200 {
		t.Errorf("favoris : code %d", rec.Code)
	}
	if rec = get(handlerAPropos, "/apropos"); rec.Code != 200 {
		t.Errorf("à propos : code %d", rec.Code)
	}
}

func TestPagesErreurHTML(t *testing.T) {
	preparerFavoris(t)

	rec := get(handlerAccueil, "/n-importe-quoi")
	corps := rec.Body.String()
	if rec.Code != 404 || !strings.Contains(corps, "Erreur 404") || !strings.Contains(corps, `class="entete"`) || !strings.Contains(corps, `class="pied"`) {
		t.Errorf("404 : la page d'erreur doit contenir le titre, le header et le footer (code %d)", rec.Code)
	}
	if rec = get(handlerVoiture, "/voiture/inconnue"); !strings.Contains(rec.Body.String(), "Erreur 404") {
		t.Error("voiture inconnue : page d'erreur HTML attendue")
	}
}

func TestRecuperationDesPaniques(t *testing.T) {
	h := avecRecuperation(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic("boum") }))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != 500 || !strings.Contains(rec.Body.String(), "Erreur 500") {
		t.Errorf("panic : code %d", rec.Code)
	}
}

func TestBandeauDonneesDeSecours(t *testing.T) {
	preparerFavoris(t)
	modeSecours.Store(true)
	defer modeSecours.Store(false)
	if corps := get(handlerCatalogue, "/catalogue").Body.String(); !strings.Contains(corps, "API vPIC est indisponible") {
		t.Error("le bandeau « API indisponible » devrait s'afficher")
	}
	modeSecours.Store(false)
	if corps := get(handlerCatalogue, "/catalogue").Body.String(); strings.Contains(corps, "API vPIC est indisponible") {
		t.Error("le bandeau ne devrait pas s'afficher quand l'API fonctionne")
	}
}

func TestApropos_FAQ(t *testing.T) {
	corps := get(handlerAPropos, "/apropos").Body.String()
	for _, q := range []string{"principale difficulté", "le plus fier", "Qu'avez-vous appris", "différemment"} {
		if !strings.Contains(corps, q) {
			t.Errorf("la FAQ doit contenir la question « %s »", q)
		}
	}
}
