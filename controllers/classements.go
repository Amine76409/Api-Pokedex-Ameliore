package controllers

import (
	"net/http"

	"pokedex/helpers"
	"pokedex/services"
)

// Classements affiche les top 10
func Classements(w http.ResponseWriter, r *http.Request) {
	classements, err := services.GetClassements()
	if err != nil {
		Erreur(w, err)
		return
	}
	helpers.Render(w, "ranking.html", classements)
}

// Statistiques affiche les chiffres globaux
func Statistiques(w http.ResponseWriter, r *http.Request) {
	stats, err := services.GetStatistiques()
	if err != nil {
		Erreur(w, err)
		return
	}
	helpers.Render(w, "stats.html", stats)
}
