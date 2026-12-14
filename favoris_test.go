package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func preparerFavoris(t *testing.T) {
	t.Helper()
	fichierTemporaire(t, &fichierFavoris)
	initialiserVoitures(jeuTest())
	muFavoris.Lock()
	idsFavoris = []string{}
	muFavoris.Unlock()
}

func TestBasculerFavoriEtPersistance(t *testing.T) {
	preparerFavoris(t)

	if err := basculerFavori("bmw-m4"); err != nil {
		t.Fatal(err)
	}
	if !estFavori("bmw-m4") || nombreFavoris() != 1 {
		t.Fatal("bmw-m4 devrait être favori")
	}

	// On « redémarre » : l'état en mémoire est perdu, le fichier JSON doit suffire.
	muFavoris.Lock()
	idsFavoris = []string{}
	muFavoris.Unlock()
	chargerFavoris()
	if !estFavori("bmw-m4") {
		t.Fatal("le favori aurait dû être relu depuis le fichier")
	}

	if err := basculerFavori("bmw-m4"); err != nil {
		t.Fatal(err)
	}
	if estFavori("bmw-m4") || nombreFavoris() != 0 {
		t.Fatal("bmw-m4 aurait dû être retiré")
	}
}

func postToggle(id, referer string) *httptest.ResponseRecorder {
	form := url.Values{"id": {id}}
	req := httptest.NewRequest(http.MethodPost, "/favoris/toggle", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if referer != "" {
		req.Header.Set("Referer", referer)
	}
	rec := httptest.NewRecorder()
	handlerToggleFavori(rec, req)
	return rec
}

func TestHandlerToggleFavori(t *testing.T) {
	preparerFavoris(t)

	rec := postToggle("honda-civic", "http://example.com/catalogue?marque=Honda")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/catalogue?marque=Honda" {
		t.Errorf("POST valide : %d, Location=%q", rec.Code, rec.Header().Get("Location"))
	}
	if !estFavori("honda-civic") {
		t.Error("honda-civic devrait être favori")
	}

	// Referer d'un autre site : on ne redirige jamais hors du site.
	rec = postToggle("honda-civic", "http://pirate.example/piege")
	if rec.Header().Get("Location") != "/favoris" {
		t.Errorf("referer externe : Location=%q", rec.Header().Get("Location"))
	}

	if rec = postToggle("voiture-inconnue", ""); rec.Code != http.StatusNotFound {
		t.Errorf("id inconnu : %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	handlerToggleFavori(rec, httptest.NewRequest(http.MethodGet, "/favoris/toggle", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET : %d, attendu 405", rec.Code)
	}
}
