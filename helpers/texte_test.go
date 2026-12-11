package helpers

import "testing"

func TestNormaliser(t *testing.T) {
	cas := map[string]string{
		"Électrik":   "electrik",
		"  Ténèbres": "tenebres",
		"FÉE":        "fee",
		"Pikachu":    "pikachu",
	}
	for entree, attendu := range cas {
		if resultat := Normaliser(entree); resultat != attendu {
			t.Errorf("Normaliser(%q) = %q, je voulais %q", entree, resultat, attendu)
		}
	}
}

func TestSlug(t *testing.T) {
	if Slug("Mime Jr") != "mime-jr" {
		t.Error("le slug doit remplacer les espaces par des tirets")
	}
}
