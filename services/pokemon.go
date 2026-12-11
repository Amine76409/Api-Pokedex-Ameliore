package services

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"pokedex/api"
	"pokedex/models"
)

// FichierCache : la liste est aussi gardée dans un fichier,
// comme ça le site marche encore si l'API est en panne
var FichierCache = "data/pokemon.json"

const dureeCache = 1 * time.Hour

// Le verrou évite que deux requêtes touchent au cache en même temps
var (
	verrou   sync.Mutex
	toutes   []models.Pokemon
	parID    = map[int]models.Pokemon{}
	chargeLe time.Time
	fiches   = map[int]models.Pokemon{}
)

// Prechauffer charge la liste au démarrage pour que le 1er visiteur n'attende pas
func Prechauffer() {
	_, err := GetAll()
	if err != nil {
		log.Println("préchargement impossible :", err)
		return
	}
	log.Println("liste des Pokémon prête")
}

// ViderCache efface tout (utile pour les tests)
func ViderCache() {
	verrou.Lock()
	defer verrou.Unlock()
	toutes = nil
	parID = map[int]models.Pokemon{}
	fiches = map[int]models.Pokemon{}
	chargeLe = time.Time{}
}

// GetAll donne la liste de tous les Pokémon (triés par numéro)
func GetAll() ([]models.Pokemon, error) {
	verrou.Lock()
	defer verrou.Unlock()

	// 1. le cache est encore frais : on le garde
	if len(toutes) > 0 && time.Since(chargeLe) < dureeCache {
		return toutes, nil
	}

	// 2. on demande à l'API
	liste, err := api.GetAllPokemon()
	if err == nil && len(liste) > 0 {
		garderListe(nettoyer(liste))
		sauverFichier()
		return toutes, nil
	}
	log.Println("API indisponible :", err)

	// 3. l'API ne répond pas : on garde l'ancienne liste
	if len(toutes) > 0 {
		return toutes, nil
	}

	// 4. sinon on essaie le fichier
	if lireFichier() {
		return toutes, nil
	}

	if err == nil {
		err = models.ErrUnavailable
	}
	return nil, err
}

// nettoyer enlève les faux Pokémon (numéro 0) et trie par numéro
func nettoyer(liste []models.Pokemon) []models.Pokemon {
	var resultat []models.Pokemon
	for _, p := range liste {
		if p.ID != 0 {
			resultat = append(resultat, p)
		}
	}
	sort.Slice(resultat, func(i, j int) bool {
		return resultat[i].ID < resultat[j].ID
	})
	return resultat
}

// garderListe range la liste en mémoire (le verrou est déjà pris)
func garderListe(liste []models.Pokemon) {
	toutes = liste
	parID = map[int]models.Pokemon{}
	for _, p := range liste {
		parID[p.ID] = p
	}
	chargeLe = time.Now()
}

func sauverFichier() {
	octets, err := json.Marshal(toutes)
	if err != nil {
		return
	}
	os.MkdirAll(filepath.Dir(FichierCache), 0o755)
	err = os.WriteFile(FichierCache, octets, 0o644)
	if err != nil {
		log.Println("cache fichier non sauvé :", err)
	}
}

func lireFichier() bool {
	octets, err := os.ReadFile(FichierCache)
	if err != nil {
		return false
	}
	var liste []models.Pokemon
	err = json.Unmarshal(octets, &liste)
	if err != nil || len(liste) == 0 {
		return false
	}
	garderListe(nettoyer(liste))
	log.Println("liste lue depuis", FichierCache)
	return true
}

// GetPokemon donne un Pokémon avec son numéro
func GetPokemon(id int) (models.Pokemon, error) {
	if id < 1 {
		return models.Pokemon{}, models.ErrBadRequest
	}

	// déjà demandé avant ?
	verrou.Lock()
	p, trouve := fiches[id]
	verrou.Unlock()
	if trouve {
		return p, nil
	}

	p, err := api.GetPokemon(id)
	if err == nil {
		verrou.Lock()
		fiches[id] = p
		verrou.Unlock()
		return p, nil
	}
	if errors.Is(err, models.ErrNotFound) {
		return models.Pokemon{}, err
	}

	// l'API ne répond pas : on cherche dans la grande liste
	liste, erreurListe := GetAll()
	if erreurListe == nil {
		for _, p := range liste {
			if p.ID == id {
				return p, nil
			}
		}
		return models.Pokemon{}, models.ErrNotFound
	}
	return models.Pokemon{}, err
}

// existe dit si ce numéro est dans la liste (liste déjà chargée)
func existe(id int) (models.Pokemon, bool) {
	verrou.Lock()
	defer verrou.Unlock()
	p, ok := parID[id]
	return p, ok
}
