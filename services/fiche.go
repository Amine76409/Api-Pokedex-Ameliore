package services

import (
	"math/rand"
	"time"

	"pokedex/models"
)

// CarteEvo : un Pokémon de la chaîne d'évolution, prêt à afficher
type CarteEvo struct {
	ID        int
	Nom       string
	Image     string
	Condition string
}

// Fiche : tout ce qu'il faut pour la page d'un Pokémon
type Fiche struct {
	Pokemon     models.Pokemon
	Avant       []CarteEvo
	Apres       []CarteEvo
	Precedent   *models.Pokemon
	Suivant     *models.Pokemon
	ChaineVide  bool // vrai si le Pokémon n'a aucune évolution
	MegaSprites []models.Mega
}

// GetFiche prépare la page d'un Pokémon
func GetFiche(id int) (Fiche, error) {
	p, err := GetPokemon(id)
	if err != nil {
		return Fiche{}, err
	}

	fiche := Fiche{Pokemon: p, ChaineVide: true}

	// la liste complète sert pour les images des évolutions et les voisins.
	// si elle n'est pas disponible, la fiche s'affiche quand même.
	_, errListe := GetAll()

	if p.Evolution != nil {
		fiche.Avant = construireCartes(p.Evolution.Pre)
		fiche.Apres = construireCartes(p.Evolution.Next)
		fiche.MegaSprites = p.Evolution.Mega
		fiche.ChaineVide = len(fiche.Avant) == 0 && len(fiche.Apres) == 0
	}

	if errListe == nil {
		if voisin, ok := existe(id - 1); ok {
			fiche.Precedent = &voisin
		}
		if voisin, ok := existe(id + 1); ok {
			fiche.Suivant = &voisin
		}
	}
	return fiche, nil
}

// construireCartes ajoute l'image à chaque Pokémon de la chaîne
func construireCartes(liens []models.EvoLien) []CarteEvo {
	var cartes []CarteEvo
	for _, l := range liens {
		carte := CarteEvo{ID: l.ID, Nom: l.Name, Condition: l.Condition}
		if p, ok := existe(l.ID); ok {
			carte.Image = p.Sprites.Regular
		}
		cartes = append(cartes, carte)
	}
	return cartes
}

// PokemonAleatoire choisit un Pokémon au hasard
func PokemonAleatoire() (models.Pokemon, error) {
	liste, err := GetAll()
	if err != nil {
		return models.Pokemon{}, err
	}
	return liste[rand.Intn(len(liste))], nil
}

// PokemonDuJour : le même Pokémon toute la journée, un autre demain
func PokemonDuJour() (models.Pokemon, error) {
	liste, err := GetAll()
	if err != nil {
		return models.Pokemon{}, err
	}
	maintenant := time.Now()
	numero := maintenant.Year()*366 + maintenant.YearDay()
	return liste[numero%len(liste)], nil
}
