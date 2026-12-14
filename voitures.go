// voitures.go — Personne 1
// Modèle de données (Voiture), stockage en mémoire et pages catalogue / détail.
package main

import (
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
)

// Voiture représente UN modèle du catalogue (ex : BMW M4), quelle que soit l'année.
// Annee est la première année-modèle trouvée dans l'API, AnneeFin la dernière.
// L'ID est un « slug » stable (ex : bmw-m4), utilisé dans les URLs et dans favoris.json.
type Voiture struct {
	ID       string   `json:"id"`
	Marque   string   `json:"marque"`
	Modele   string   `json:"modele"`
	Annee    int      `json:"annee"`     // première année-modèle trouvée
	AnneeFin int      `json:"annee_fin"` // dernière année-modèle trouvée
	Types    []string `json:"types"`     // un modèle peut exister sous plusieurs types
}

// TypeTexte affiche les types séparés par « / » (utilisable dans les templates).
func (v Voiture) TypeTexte() string {
	return strings.Join(v.Types, " / ")
}

// Catalogue regroupe toutes les données chargées. Il est remplacé d'un seul bloc
// quand le chargement se termine, donc les pages n'ont jamais de données à moitié chargées.
type Catalogue struct {
	Voitures []Voiture
	Index    map[string]Voiture
	Marques  []string
	Annees   []int // premières années, de la plus récente à la plus ancienne
	Types    []string
}

var (
	donnees           atomic.Pointer[Catalogue]
	chargementTermine atomic.Bool
	catalogueVide     = &Catalogue{Index: map[string]Voiture{}}
)

// courant renvoie les données actuelles (un catalogue vide tant que l'API n'a pas répondu).
func courant() *Catalogue {
	if c := donnees.Load(); c != nil {
		return c
	}
	return catalogueVide
}

var motifNonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

// construireVoiture crée une entrée brute (une marque, un modèle, une année, un type).
// Les entrées du même modèle sont fusionnées ensuite par initialiserVoitures.
func construireVoiture(marque, modele, typ string, annee int) Voiture {
	modele = strings.TrimSpace(modele)
	brut := strings.ToLower(marque + " " + modele)
	id := strings.Trim(motifNonAlnum.ReplaceAllString(brut, "-"), "-")
	return Voiture{ID: id, Marque: marque, Modele: modele, Annee: annee, AnneeFin: annee, Types: []string{typ}}
}

func contient(liste []string, s string) bool {
	for _, e := range liste {
		if e == s {
			return true
		}
	}
	return false
}

// initialiserVoitures fusionne les entrées d'un même modèle (première année, dernière
// année, types), trie la liste et publie le catalogue.
func initialiserVoitures(liste []Voiture) {
	index := make(map[string]Voiture, len(liste))
	for _, v := range liste {
		existant, ok := index[v.ID]
		if !ok {
			index[v.ID] = v
			continue
		}
		if v.Annee < existant.Annee {
			existant.Annee = v.Annee
		}
		if v.AnneeFin > existant.AnneeFin {
			existant.AnneeFin = v.AnneeFin
		}
		for _, t := range v.Types {
			if !contient(existant.Types, t) {
				existant.Types = append(existant.Types, t)
			}
		}
		index[v.ID] = existant
	}

	unique := make([]Voiture, 0, len(index))
	for _, v := range index {
		sort.Strings(v.Types)
		unique = append(unique, v)
	}
	sort.Slice(unique, func(i, j int) bool {
		a, b := unique[i], unique[j]
		if a.Marque != b.Marque {
			return a.Marque < b.Marque
		}
		return a.Modele < b.Modele
	})

	setMarques := map[string]bool{}
	setAnnees := map[int]bool{}
	setTypes := map[string]bool{}
	for _, v := range unique {
		setMarques[v.Marque] = true
		setAnnees[v.Annee] = true
		for _, t := range v.Types {
			setTypes[t] = true
		}
	}

	listeMarques := make([]string, 0, len(setMarques))
	for m := range setMarques {
		listeMarques = append(listeMarques, m)
	}
	sort.Strings(listeMarques)

	listeAnnees := make([]int, 0, len(setAnnees))
	for a := range setAnnees {
		listeAnnees = append(listeAnnees, a)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(listeAnnees)))

	listeTypes := make([]string, 0, len(setTypes))
	for t := range setTypes {
		listeTypes = append(listeTypes, t)
	}
	sort.Strings(listeTypes)

	// Le catalogue est publié en une seule fois : les pages ne voient jamais de données à moitié chargées.
	index2 := make(map[string]Voiture, len(unique))
	for _, v := range unique {
		index2[v.ID] = v
	}
	donnees.Store(&Catalogue{
		Voitures: unique,
		Index:    index2,
		Marques:  listeMarques,
		Annees:   listeAnnees,
		Types:    listeTypes,
	})
	chargementTermine.Store(true)
}

// ---------- Page catalogue (collection) : filtres + pagination ----------

type donneesCatalogue struct {
	Base
	Voitures   []Voiture
	Filtres    Filtres
	Marques    []string
	Annees     []int
	Types      []string
	Pagination Pagination
}

func handlerCatalogue(w http.ResponseWriter, r *http.Request) {
	c := courant()
	params := r.URL.Query()

	f := lireFiltres(params)
	resultats := appliquerFiltres(c.Voitures, f)

	page, _ := strconv.Atoi(params.Get("page"))
	params.Del("page") // les liens de pagination rajoutent leur propre numéro de page
	visibles, pagination := paginer(resultats, page, lireParPage(params), params)

	data := donneesCatalogue{
		Base:       nouvelleBase("Catalogue"),
		Voitures:   visibles,
		Filtres:    f,
		Marques:    c.Marques,
		Annees:     c.Annees,
		Types:      c.Types,
		Pagination: pagination,
	}
	rendre(w, "catalogue", data, http.StatusOK)
}

// ---------- Page ressource (détail) ----------

func handlerVoiture(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/voiture/")
	v, ok := courant().Index[id]
	if !ok {
		pageErreur(w, http.StatusNotFound, "Cette voiture n'existe pas dans le catalogue.")
		return
	}
	data := struct {
		Base
		V Voiture
	}{
		Base: nouvelleBase(v.Marque + " " + v.Modele),
		V:    v,
	}
	rendre(w, "voiture", data, http.StatusOK)
}
