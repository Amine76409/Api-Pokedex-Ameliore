package helpers

import "strings"

// Ce remplaceur enlève les accents
var sansAccents = strings.NewReplacer(
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"à", "a", "â", "a", "ä", "a",
	"î", "i", "ï", "i",
	"ô", "o", "ö", "o",
	"ù", "u", "û", "u", "ü", "u",
	"ç", "c", "œ", "oe", "æ", "ae",
	"’", "'",
)

// Normaliser met en minuscules et enlève les accents
// (comme ça "Électrik" et "electrik" sont pareils)
func Normaliser(texte string) string {
	texte = strings.ToLower(strings.TrimSpace(texte))
	return sansAccents.Replace(texte)
}

// Slug donne un petit mot simple pour les classes CSS : "Ténèbres" -> "tenebres"
func Slug(texte string) string {
	texte = Normaliser(texte)
	texte = strings.ReplaceAll(texte, " ", "-")
	return texte
}
