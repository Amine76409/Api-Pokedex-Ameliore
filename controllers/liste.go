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

// OptionTri : un choix de la liste "Trier par"
type OptionTri struct {
	Valeur string
	Nom    string
}

var optionsTri = []OptionTri{
	{"", "Numéro / pertinence"},
	{"nom", "Nom (A-Z)"},
	{"total", "Total des stats"},
	{"pv", "PV"},
	{"attaque", "Attaque"},
	{"defense", "Défense"},
	{"attaque-speciale", "Attaque spéciale"},
	{"defense-speciale", "Défense spéciale"},
	{"vitesse", "Vitesse"},
	{"taille", "Taille"},
	{"poids", "Poids"},
}

// LienPage : un bouton de la pagination
type LienPage struct {
	Numero   int
	URL      string
	Actuelle bool
}

// PageListe : les données de la page list.html
type PageListe struct {
	Filtre    models.Filtre
	Resultat  models.Resultat
	Options   services.Options
	Tris      []OptionTri
	Classes   []string
	Stades    []string
	Liens     []LienPage
	Precedent string
	Suivant   string
	Avance    bool // vrai si un filtre avancé est utilisé (on ouvre le panneau)
}

// lireEntier lit un nombre dans l'URL (0 si absent ou faux)
func lireEntier(valeurs url.Values, nom string) int {
	n, err := strconv.Atoi(valeurs.Get(nom))
	if err != nil || n < 0 {
		return 0
	}
	return n
}

// lireFiltre transforme les paramètres de l'URL en Filtre
func lireFiltre(r *http.Request) models.Filtre {
	v := r.URL.Query()
	f := models.Filtre{
		Q:          strings.TrimSpace(v.Get("q")),
		Type:       v.Get("type"),
		Type2:      v.Get("type2"),
		Generation: lireEntier(v, "gen"),
		Classe:     v.Get("classe"),
		Stade:      v.Get("stade"),
		Talent:     v.Get("talent"),
		Oeuf:       v.Get("oeuf"),
		PVMin:      lireEntier(v, "pv"),
		AtkMin:     lireEntier(v, "atk"),
		DefMin:     lireEntier(v, "def"),
		SpeAtkMin:  lireEntier(v, "spatk"),
		SpeDefMin:  lireEntier(v, "spdef"),
		VitMin:     lireEntier(v, "vit"),
		TotalMin:   lireEntier(v, "total"),
		Tri:        v.Get("tri"),
		Ordre:      v.Get("ordre"),
		Page:       lireEntier(v, "page"),
	}
	return f
}

// List affiche la liste avec la recherche et les filtres
func List(w http.ResponseWriter, r *http.Request) {
	filtre := lireFiltre(r)

	resultat, err := services.Rechercher(filtre)
	if err != nil {
		Erreur(w, err)
		return
	}
	options, err := services.GetOptions()
	if err != nil {
		Erreur(w, err)
		return
	}

	page := PageListe{
		Filtre:   filtre,
		Resultat: resultat,
		Options:  options,
		Tris:     optionsTri,
		Classes:  models.Classes,
		Stades:   models.Stades,
		Avance: filtre.Type2 != "" || filtre.Classe != "" || filtre.Stade != "" ||
			filtre.Talent != "" || filtre.Oeuf != "" || filtre.PVMin > 0 || filtre.AtkMin > 0 ||
			filtre.DefMin > 0 || filtre.SpeAtkMin > 0 || filtre.SpeDefMin > 0 ||
			filtre.VitMin > 0 || filtre.TotalMin > 0,
	}
	construireLiens(&page, r.URL.Query())
	helpers.Render(w, "list.html", page)
}

// lienVersPage garde tous les filtres et change juste le numéro de page
func lienVersPage(valeurs url.Values, numero int) string {
	copie := url.Values{}
	for cle, liste := range valeurs {
		copie[cle] = liste
	}
	copie.Set("page", strconv.Itoa(numero))
	return "/pokemon?" + copie.Encode()
}

// construireLiens prépare les boutons de la pagination (5 pages autour de la page actuelle)
func construireLiens(page *PageListe, valeurs url.Values) {
	res := page.Resultat
	if res.Pages <= 1 {
		return
	}
	debut := res.Page - 2
	if debut < 1 {
		debut = 1
	}
	fin := debut + 4
	if fin > res.Pages {
		fin = res.Pages
		debut = fin - 4
		if debut < 1 {
			debut = 1
		}
	}
	for n := debut; n <= fin; n++ {
		page.Liens = append(page.Liens, LienPage{Numero: n, URL: lienVersPage(valeurs, n), Actuelle: n == res.Page})
	}
	if res.Page > 1 {
		page.Precedent = lienVersPage(valeurs, res.Page-1)
	}
	if res.Page < res.Pages {
		page.Suivant = lienVersPage(valeurs, res.Page+1)
	}
}
