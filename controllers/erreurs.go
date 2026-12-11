package controllers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"pokedex/helpers"
	"pokedex/models"
)

// PageErreur : ce qu'on envoie à la page error.html
type PageErreur struct {
	Code    int
	Titre   string
	Message string
}

// codeEtMessage transforme une erreur en code HTTP + message
func codeEtMessage(err error) (int, string, string) {
	switch {
	case errors.Is(err, models.ErrNotFound):
		return http.StatusNotFound, "Introuvable", "Ce Pokémon n'existe pas (ou cette page non plus)."
	case errors.Is(err, models.ErrBadRequest):
		return http.StatusBadRequest, "Demande invalide", "Le numéro ou le nom donné n'est pas valide."
	case errors.Is(err, models.ErrTimeout):
		return http.StatusGatewayTimeout, "Trop long", "L'API met trop de temps à répondre. Réessaie dans un instant."
	case errors.Is(err, models.ErrUnavailable):
		return http.StatusServiceUnavailable, "Service indisponible", "L'API Tyradex ne répond pas pour le moment."
	}
	return http.StatusInternalServerError, "Erreur", "Une erreur inattendue est arrivée."
}

// Erreur affiche la page d'erreur qui correspond à l'erreur reçue
func Erreur(w http.ResponseWriter, err error) {
	code, titre, message := codeEtMessage(err)
	log.Println("erreur", code, ":", err)
	helpers.RenderStatus(w, code, "error.html", PageErreur{Code: code, Titre: titre, Message: message})
}

// NotFound sert pour les adresses qui n'existent pas
func NotFound(w http.ResponseWriter, r *http.Request) {
	Erreur(w, models.ErrNotFound)
}

// erreurJSON répond en JSON (pour les routes /api/...)
func erreurJSON(w http.ResponseWriter, err error) {
	code, _, message := codeEtMessage(err)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"erreur": message})
}
