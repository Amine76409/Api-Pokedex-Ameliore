package api

import (
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"

	"pokedex/models"
)

// BaseURL est l'adresse de l'API (on peut la changer pour les tests)
var BaseURL = "https://tyradex.app/api/v1"

// La liste complète est lourde, donc on lui laisse plus de temps
var clientListe = http.Client{Timeout: 25 * time.Second}
var clientFiche = http.Client{Timeout: 8 * time.Second}

// appeler envoie la requête GET et remplit "resultat" avec le JSON reçu
func appeler(client *http.Client, adresse string, resultat any) error {
	req, err := http.NewRequest("GET", adresse, nil)
	if err != nil {
		return models.ErrUnavailable
	}
	req.Header.Set("User-Agent", "pokedex-tp-ynov")

	rep, err := client.Do(req)
	if err != nil {
		// on regarde si c'est un problème de temps
		var erreurReseau net.Error
		if errors.As(err, &erreurReseau) && erreurReseau.Timeout() {
			return models.ErrTimeout
		}
		return models.ErrUnavailable
	}
	defer rep.Body.Close()

	log.Println("API", adresse, "->", rep.StatusCode)
	if rep.StatusCode == 404 {
		return models.ErrNotFound
	}
	if rep.StatusCode != 200 {
		return models.ErrUnavailable
	}

	err = json.NewDecoder(rep.Body).Decode(resultat)
	if err != nil {
		log.Println("JSON illisible :", err)
		return models.ErrUnavailable
	}
	return nil
}

// GetAllPokemon récupère la liste de tous les Pokémon
func GetAllPokemon() ([]models.Pokemon, error) {
	var liste []models.Pokemon
	err := appeler(&clientListe, BaseURL+"/pokemon", &liste)
	if err != nil {
		return nil, err
	}
	return liste, nil
}

// GetPokemon récupère un seul Pokémon avec son numéro
func GetPokemon(id int) (models.Pokemon, error) {
	var pokemon models.Pokemon
	err := appeler(&clientFiche, BaseURL+"/pokemon/"+strconv.Itoa(id), &pokemon)
	if err != nil {
		return models.Pokemon{}, err
	}
	return pokemon, nil
}
