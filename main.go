// AutoWorld — catalogue de voitures (Go + HTML + CSS + JSON).
// Fichier commun : point d'entrée, routes et affichage des templates.
package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
)

// Base contient les données communes à toutes les pages.
// Chaque page l'embarque dans sa propre structure de données.
type Base struct {
	Titre      string
	NbFavoris  int
	Chargement bool // vrai tant que les données de l'API ne sont pas toutes chargées
	Secours    bool // vrai quand l'API vPIC est indisponible et que le site utilise ses données de secours
}

func nouvelleBase(titre string) Base {
	return Base{Titre: titre, NbFavoris: nombreFavoris(), Chargement: !chargementTermine.Load(), Secours: modeSecours.Load()}
}

var pages = map[string]*template.Template{}

// chargerTemplates parse chaque page avec le gabarit commun layout.html.
func chargerTemplates() {
	funcs := template.FuncMap{"estFavori": estFavori}
	for _, nom := range []string{"accueil", "catalogue", "voiture", "recherche", "favoris", "apropos", "erreur"} {
		pages[nom] = template.Must(
			template.New(nom+".html").Funcs(funcs).ParseFiles(
				"templates/layout.html",
				"templates/"+nom+".html",
			),
		)
	}
}

// rendre exécute le template dans un buffer avant d'écrire la réponse,
// pour ne jamais envoyer une page à moitié affichée en cas d'erreur.
func rendre(w http.ResponseWriter, nom string, data interface{}, statut int) {
	var buf bytes.Buffer
	if err := pages[nom].ExecuteTemplate(&buf, nom+".html", data); err != nil {
		log.Println("template", nom, ":", err)
		pageErreur(w, http.StatusInternalServerError, "La page n'a pas pu être affichée.")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statut)
	buf.WriteTo(w)
}

type donneesErreur struct {
	Base
	Code    int
	Message string
}

// pageErreur affiche une vraie page du site (header, menu, footer) pour une erreur HTTP.
func pageErreur(w http.ResponseWriter, code int, message string) {
	var buf bytes.Buffer
	data := donneesErreur{Base: nouvelleBase("Erreur " + strconv.Itoa(code)), Code: code, Message: message}
	if err := pages["erreur"].ExecuteTemplate(&buf, "erreur.html", data); err != nil {
		log.Println("template erreur :", err)
		http.Error(w, message, code) // dernier recours : texte brut
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	buf.WriteTo(w)
}

// avecRecuperation évite qu'une erreur imprévue (panic) ne coupe la connexion : on affiche une page d'erreur.
func avecRecuperation(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				log.Println("erreur imprévue :", p)
				pageErreur(w, http.StatusInternalServerError, "Une erreur inattendue est survenue.")
			}
		}()
		h.ServeHTTP(w, r)
	})
}

func handlerAccueil(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		pageErreur(w, http.StatusNotFound, "Page introuvable : cette adresse n'existe pas.")
		return
	}
	c := courant()
	data := struct {
		Base
		NbVoitures int
		Marques    []string
	}{
		Base:       nouvelleBase("Accueil"),
		NbVoitures: len(c.Voitures),
		Marques:    c.Marques,
	}
	rendre(w, "accueil", data, http.StatusOK)
}

func handlerAPropos(w http.ResponseWriter, r *http.Request) {
	rendre(w, "apropos", struct{ Base }{nouvelleBase("À propos")}, http.StatusOK)
}

func main() {
	chargerTemplates()
	chargerFavoris()

	// Le site démarre tout de suite ; les voitures arrivent dès que le catalogue est prêt.
	go func() {
		demarrerCatalogue()
		c := courant()
		log.Printf("%d voitures chargées, %d marques", len(c.Voitures), len(c.Marques))
	}()

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("/", handlerAccueil)
	mux.HandleFunc("/catalogue", handlerCatalogue)
	mux.HandleFunc("/voiture/", handlerVoiture)
	mux.HandleFunc("/recherche", handlerRecherche)
	mux.HandleFunc("/favoris", handlerFavoris)
	mux.HandleFunc("/favoris/toggle", handlerToggleFavori)
	mux.HandleFunc("/apropos", handlerAPropos)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("Site disponible sur http://localhost:" + port)
	log.Fatal(http.ListenAndServe(":"+port, avecRecuperation(mux)))
}
