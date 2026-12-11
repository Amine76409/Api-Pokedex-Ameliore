package controllers

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"pokedex/helpers"
	"pokedex/models"
	"pokedex/services"
)

// L'équipe est gardée dans un cookie : "25-6-150" (les numéros des Pokémon)
const nomCookie = "equipe"

// PageEquipe : les données de la page team.html
type PageEquipe struct {
	Bilan   services.BilanEquipe
	Vides   []int // pour afficher les places libres
	Noms    []string
	Message string
}

// lireEquipe lit les numéros dans le cookie
func lireEquipe(r *http.Request) []int {
	cookie, err := r.Cookie(nomCookie)
	if err != nil || cookie.Value == "" {
		return nil
	}
	var numeros []int
	for _, morceau := range strings.Split(cookie.Value, "-") {
		n, err := strconv.Atoi(morceau)
		if err == nil && n > 0 && len(numeros) < services.MaxEquipe {
			numeros = append(numeros, n)
		}
	}
	return numeros
}

// ecrireEquipe sauve les numéros dans le cookie (30 jours)
func ecrireEquipe(w http.ResponseWriter, numeros []int) {
	var morceaux []string
	for _, n := range numeros {
		morceaux = append(morceaux, strconv.Itoa(n))
	}
	http.SetCookie(w, &http.Cookie{
		Name:     nomCookie,
		Value:    strings.Join(morceaux, "-"),
		Path:     "/",
		MaxAge:   30 * 24 * 3600,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

// Equipe affiche l'équipe et son analyse
func Equipe(w http.ResponseWriter, r *http.Request) {
	var membres []models.Pokemon
	for _, n := range lireEquipe(r) {
		p, err := services.GetPokemon(n)
		if err != nil {
			Erreur(w, err)
			return
		}
		membres = append(membres, p)
	}

	options, err := services.GetOptions()
	if err != nil {
		Erreur(w, err)
		return
	}

	page := PageEquipe{
		Bilan:   services.AnalyserEquipe(membres),
		Noms:    options.Noms,
		Message: r.URL.Query().Get("message"),
	}
	for i := len(membres); i < services.MaxEquipe; i++ {
		page.Vides = append(page.Vides, i)
	}
	helpers.Render(w, "team.html", page)
}

// EquipeAjouter ajoute un Pokémon (numéro ou nom) à l'équipe
func EquipeAjouter(w http.ResponseWriter, r *http.Request) {
	p, err := services.TrouverPokemon(r.FormValue("pokemon"))
	if err != nil {
		Erreur(w, err)
		return
	}

	equipe := lireEquipe(r)
	if len(equipe) >= services.MaxEquipe {
		http.Redirect(w, r, "/equipe?message="+url.QueryEscape("L'équipe est déjà pleine (6 maximum)."), http.StatusSeeOther)
		return
	}
	for _, n := range equipe {
		if n == p.ID {
			http.Redirect(w, r, "/equipe?message="+url.QueryEscape(p.Name.Fr+" est déjà dans l'équipe."), http.StatusSeeOther)
			return
		}
	}

	ecrireEquipe(w, append(equipe, p.ID))
	http.Redirect(w, r, "/equipe", http.StatusSeeOther)
}

// EquipeRetirer enlève un Pokémon de l'équipe
func EquipeRetirer(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		Erreur(w, models.ErrBadRequest)
		return
	}

	var reste []int
	for _, n := range lireEquipe(r) {
		if n != id {
			reste = append(reste, n)
		}
	}
	ecrireEquipe(w, reste)
	http.Redirect(w, r, "/equipe", http.StatusSeeOther)
}

// EquipeVider enlève tout le monde
func EquipeVider(w http.ResponseWriter, r *http.Request) {
	ecrireEquipe(w, nil)
	http.Redirect(w, r, "/equipe", http.StatusSeeOther)
}
