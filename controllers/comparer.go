package controllers

import (
	"net/http"
	"strings"

	"pokedex/helpers"
	"pokedex/services"
)

// PageComparer : les données de la page compare.html
type PageComparer struct {
	A, B        string // ce que l'utilisateur a écrit
	Noms        []string
	Comparaison *services.Comparaison
	Message     string
}

// Comparer affiche deux Pokémon côte à côte
func Comparer(w http.ResponseWriter, r *http.Request) {
	page := PageComparer{
		A: strings.TrimSpace(r.URL.Query().Get("a")),
		B: strings.TrimSpace(r.URL.Query().Get("b")),
	}

	options, err := services.GetOptions()
	if err != nil {
		Erreur(w, err)
		return
	}
	page.Noms = options.Noms

	// on compare seulement si les deux champs sont remplis
	if page.A != "" && page.B != "" {
		a, errA := services.TrouverPokemon(page.A)
		b, errB := services.TrouverPokemon(page.B)
		if errA != nil || errB != nil {
			page.Message = "Je n'ai pas trouvé un des deux Pokémon. Essaie avec un nom ou un numéro."
		} else {
			c := services.Comparer(a, b)
			page.Comparaison = &c
		}
	}
	helpers.Render(w, "compare.html", page)
}
