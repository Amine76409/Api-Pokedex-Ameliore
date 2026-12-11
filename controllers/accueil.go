package controllers

import (
	"net/http"
	"strconv"

	"pokedex/helpers"
	"pokedex/models"
	"pokedex/services"
)

// PageAccueil : les données de la page d'accueil
type PageAccueil struct {
	Jour    *models.Pokemon
	Types   []string
	Erreur  string
	NbTotal int
}

// Home affiche l'accueil (si l'API est en panne, la page s'affiche quand même)
func Home(w http.ResponseWriter, r *http.Request) {
	page := PageAccueil{}

	jour, err := services.PokemonDuJour()
	if err != nil {
		_, _, message := codeEtMessage(err)
		page.Erreur = message
	} else {
		page.Jour = &jour
		options, errOptions := services.GetOptions()
		if errOptions == nil {
			page.Types = options.Types
		}
	}
	helpers.Render(w, "home.html", page)
}

// Aleatoire envoie vers un Pokémon pris au hasard
func Aleatoire(w http.ResponseWriter, r *http.Request) {
	p, err := services.PokemonAleatoire()
	if err != nil {
		Erreur(w, err)
		return
	}
	http.Redirect(w, r, "/pokemon/"+strconv.Itoa(p.ID), http.StatusFound)
}
