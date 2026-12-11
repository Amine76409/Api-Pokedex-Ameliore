package controllers

import (
	"net/http"
	"strconv"

	"pokedex/helpers"
	"pokedex/models"
	"pokedex/services"
)

// PageFiche : les données de la page pokemon.html
type PageFiche struct {
	services.Fiche
	DansEquipe   bool
	EquipePleine bool
}

// Detail affiche la fiche d'un Pokémon
func Detail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		Erreur(w, models.ErrBadRequest)
		return
	}

	fiche, err := services.GetFiche(id)
	if err != nil {
		Erreur(w, err)
		return
	}

	equipe := lireEquipe(r)
	page := PageFiche{Fiche: fiche, EquipePleine: len(equipe) >= services.MaxEquipe}
	for _, numero := range equipe {
		if numero == id {
			page.DansEquipe = true
		}
	}
	helpers.Render(w, "pokemon.html", page)
}
