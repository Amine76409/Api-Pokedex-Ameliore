package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"pokedex/models"
	"pokedex/services"
)

// repondreJSON écrit n'importe quelle donnée en JSON
func repondreJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(data)
}

// ReponseListe : la réponse de /api/pokemon
type ReponseListe struct {
	Total     int              `json:"total"`
	Page      int              `json:"page"`
	Pages     int              `json:"pages"`
	Resultats []models.Pokemon `json:"resultats"`
}

// ApiListe : GET /api/pokemon (mêmes filtres que la page de recherche)
func ApiListe(w http.ResponseWriter, r *http.Request) {
	resultat, err := services.Rechercher(lireFiltre(r))
	if err != nil {
		erreurJSON(w, err)
		return
	}

	reponse := ReponseListe{Total: resultat.Total, Page: resultat.Page, Pages: resultat.Pages}
	reponse.Resultats = []models.Pokemon{}
	for _, c := range resultat.Cartes {
		reponse.Resultats = append(reponse.Resultats, c.Pokemon)
	}
	repondreJSON(w, reponse)
}

// ApiPokemon : GET /api/pokemon/{id}
func ApiPokemon(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		erreurJSON(w, models.ErrBadRequest)
		return
	}
	p, err := services.GetPokemon(id)
	if err != nil {
		erreurJSON(w, err)
		return
	}
	repondreJSON(w, p)
}

// Suggestion : un résultat de l'autocomplétion
type Suggestion struct {
	ID    int      `json:"id"`
	Nom   string   `json:"nom"`
	Image string   `json:"image"`
	Types []string `json:"types"`
}

// ApiSuggestions : GET /api/suggestions?q=pika
func ApiSuggestions(w http.ResponseWriter, r *http.Request) {
	texte := r.URL.Query().Get("q")
	suggestions := []Suggestion{}
	if len(texte) < 1 {
		repondreJSON(w, suggestions)
		return
	}

	liste, err := services.Suggestions(texte, 8)
	if err != nil {
		erreurJSON(w, err)
		return
	}
	for _, p := range liste {
		s := Suggestion{ID: p.ID, Nom: p.Name.Fr, Image: p.Sprites.Regular, Types: []string{}}
		for _, t := range p.Types {
			s.Types = append(s.Types, t.Name)
		}
		suggestions = append(suggestions, s)
	}
	repondreJSON(w, suggestions)
}
