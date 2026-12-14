package main

import (
	"os"
	"path/filepath"
	"testing"
)

func fichierTemporaire(t *testing.T, cible *string) {
	t.Helper()
	ancien := *cible
	*cible = filepath.Join(t.TempDir(), filepath.Base(ancien))
	t.Cleanup(func() { *cible = ancien })
}

func TestVoituresAllerRetour(t *testing.T) {
	fichierTemporaire(t, &fichierVoitures)

	if _, ok := lireVoitures(); ok {
		t.Fatal("fichier absent : lireVoitures devrait renvoyer false")
	}
	if err := sauvegarderVoitures(jeuTest()); err != nil {
		t.Fatal(err)
	}
	lues, ok := lireVoitures()
	if !ok || len(lues) != 4 {
		t.Fatalf("relecture : ok=%v, %d voitures", ok, len(lues))
	}
	if lues[1].ID != "bmw-m4" || lues[1].Annee != 2022 || lues[2].Types[0] != "SUV / monospace" {
		t.Errorf("données relues incorrectes : %+v", lues)
	}
}

func TestLireVoituresInvalideOuVide(t *testing.T) {
	fichierTemporaire(t, &fichierVoitures)
	for _, contenu := range []string{"pas du json", "[]"} {
		os.WriteFile(fichierVoitures, []byte(contenu), 0o644)
		if _, ok := lireVoitures(); ok {
			t.Errorf("contenu %q : lireVoitures devrait renvoyer false", contenu)
		}
	}
}
