package services

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"pokedex/helpers"
	"pokedex/models"
)

// ParPage : nombre de Pokémon par page
const ParPage = 24

// trouve garde un Pokémon et son score de pertinence
type trouve struct {
	pokemon models.Pokemon
	score   int
}

// Rechercher applique tous les filtres, trie, puis découpe en pages
func Rechercher(f models.Filtre) (models.Resultat, error) {
	liste, err := GetAll()
	if err != nil {
		return models.Resultat{}, err
	}

	texte := helpers.Normaliser(strings.TrimPrefix(strings.TrimSpace(f.Q), "#"))

	var resultats []trouve
	for _, p := range liste {
		if !passeLesFiltres(p, f) {
			continue
		}
		score := 1
		if texte != "" {
			score = scoreTexte(p, texte)
			if score == 0 {
				continue
			}
		}
		resultats = append(resultats, trouve{p, score})
	}

	trier(resultats, f, texte != "")

	// découpage en pages
	total := len(resultats)
	pages := (total + ParPage - 1) / ParPage
	if pages < 1 {
		pages = 1
	}
	page := f.Page
	if page < 1 {
		page = 1
	}
	if page > pages {
		page = pages
	}
	debut := (page - 1) * ParPage
	fin := debut + ParPage
	if fin > total {
		fin = total
	}

	var cartes []models.Carte
	for _, r := range resultats[debut:fin] {
		cartes = append(cartes, models.Carte{Pokemon: r.pokemon, Info: info(r.pokemon, f.Tri)})
	}
	return models.Resultat{Cartes: cartes, Total: total, Page: page, Pages: pages}, nil
}

// passeLesFiltres vérifie tous les filtres sauf le texte
func passeLesFiltres(p models.Pokemon, f models.Filtre) bool {
	if f.Type != "" && !aLeType(p, f.Type) {
		return false
	}
	if f.Type2 != "" && !aLeType(p, f.Type2) {
		return false
	}
	if f.Generation > 0 && p.Generation != f.Generation {
		return false
	}
	if f.Classe != "" && p.Classe() != f.Classe {
		return false
	}
	if f.Stade != "" && p.Stade() != f.Stade {
		return false
	}
	if f.Talent != "" && !aLeTalent(p, f.Talent) {
		return false
	}
	if f.Oeuf != "" && !aLOeuf(p, f.Oeuf) {
		return false
	}

	s := p.Stats
	if s.HP < f.PVMin || s.Atk < f.AtkMin || s.Def < f.DefMin {
		return false
	}
	if s.SpeAtk < f.SpeAtkMin || s.SpeDef < f.SpeDefMin || s.Vit < f.VitMin {
		return false
	}
	if p.Total() < f.TotalMin {
		return false
	}
	return true
}

func aLeType(p models.Pokemon, nom string) bool {
	for _, t := range p.Types {
		if helpers.Normaliser(t.Name) == helpers.Normaliser(nom) {
			return true
		}
	}
	return false
}

func aLeTalent(p models.Pokemon, nom string) bool {
	for _, t := range p.Talents {
		if helpers.Normaliser(t.Name) == helpers.Normaliser(nom) {
			return true
		}
	}
	return false
}

func aLOeuf(p models.Pokemon, nom string) bool {
	for _, o := range p.EggGroups {
		if helpers.Normaliser(o) == helpers.Normaliser(nom) {
			return true
		}
	}
	return false
}

// scoreTexte donne un score : plus il est grand, mieux ça correspond (0 = rien trouvé)
func scoreTexte(p models.Pokemon, texte string) int {
	// le numéro exact
	if texte == strconv.Itoa(p.ID) {
		return 1000
	}

	meilleur := 0
	noms := []string{p.Name.Fr, p.Name.En, p.Name.Jp}
	for _, nom := range noms {
		nom = helpers.Normaliser(nom)
		if nom == texte {
			return 100
		}
		if strings.HasPrefix(nom, texte) && meilleur < 80 {
			meilleur = 80
		}
		if strings.Contains(nom, texte) && meilleur < 60 {
			meilleur = 60
		}
	}
	if meilleur > 0 {
		return meilleur
	}

	// sinon on regarde la catégorie ("Pokémon Souris") et les talents
	if strings.Contains(helpers.Normaliser(p.Category), texte) {
		return 20
	}
	for _, t := range p.Talents {
		if strings.Contains(helpers.Normaliser(t.Name), texte) {
			return 10
		}
	}
	return 0
}

// valeur donne le nombre utilisé pour trier
func valeur(p models.Pokemon, tri string) float64 {
	switch tri {
	case "pv":
		return float64(p.Stats.HP)
	case "attaque":
		return float64(p.Stats.Atk)
	case "defense":
		return float64(p.Stats.Def)
	case "attaque-speciale":
		return float64(p.Stats.SpeAtk)
	case "defense-speciale":
		return float64(p.Stats.SpeDef)
	case "vitesse":
		return float64(p.Stats.Vit)
	case "total":
		return float64(p.Total())
	case "taille":
		return p.TailleM()
	case "poids":
		return p.PoidsKg()
	}
	return float64(p.ID)
}

// trier trie les résultats (le numéro sert à départager les égalités)
func trier(liste []trouve, f models.Filtre, aUnTexte bool) {
	tri := f.Tri
	if tri == "" && aUnTexte {
		tri = "pertinence"
	}
	descendant := f.Ordre == "desc"

	sort.SliceStable(liste, func(i, j int) bool {
		a, b := liste[i], liste[j]

		if tri == "pertinence" {
			if a.score != b.score {
				return a.score > b.score
			}
			return a.pokemon.ID < b.pokemon.ID
		}

		if tri == "nom" {
			na := helpers.Normaliser(a.pokemon.Name.Fr)
			nb := helpers.Normaliser(b.pokemon.Name.Fr)
			if na != nb {
				if descendant {
					return na > nb
				}
				return na < nb
			}
			return a.pokemon.ID < b.pokemon.ID
		}

		va := valeur(a.pokemon, tri)
		vb := valeur(b.pokemon, tri)
		if va != vb {
			if descendant {
				return va > vb
			}
			return va < vb
		}
		return a.pokemon.ID < b.pokemon.ID
	})
}

// info donne le petit texte sous chaque carte
func info(p models.Pokemon, tri string) string {
	switch tri {
	case "pv":
		return fmt.Sprintf("PV : %d", p.Stats.HP)
	case "attaque":
		return fmt.Sprintf("Attaque : %d", p.Stats.Atk)
	case "defense":
		return fmt.Sprintf("Défense : %d", p.Stats.Def)
	case "attaque-speciale":
		return fmt.Sprintf("Att. Spé. : %d", p.Stats.SpeAtk)
	case "defense-speciale":
		return fmt.Sprintf("Déf. Spé. : %d", p.Stats.SpeDef)
	case "vitesse":
		return fmt.Sprintf("Vitesse : %d", p.Stats.Vit)
	case "taille":
		return p.Height
	case "poids":
		return p.Weight
	}
	return fmt.Sprintf("Total : %d", p.Total())
}

// Suggestions donne les premiers Pokémon qui correspondent (pour l'autocomplétion)
func Suggestions(texte string, nombre int) ([]models.Pokemon, error) {
	resultat, err := Rechercher(models.Filtre{Q: texte, Tri: "pertinence"})
	if err != nil {
		return nil, err
	}
	var liste []models.Pokemon
	for _, c := range resultat.Cartes {
		if len(liste) == nombre {
			break
		}
		liste = append(liste, c.Pokemon)
	}
	return liste, nil
}

// Options contient les choix des listes déroulantes du formulaire
type Options struct {
	Types       []string
	Generations []int
	Talents     []string
	Oeufs       []string
	Noms        []string // pour les listes d'autocomplétion
}

// GetOptions regarde dans les données quels choix existent
func GetOptions() (Options, error) {
	liste, err := GetAll()
	if err != nil {
		return Options{}, err
	}

	types := map[string]bool{}
	gens := map[int]bool{}
	talents := map[string]bool{}
	oeufs := map[string]bool{}
	var o Options

	for _, p := range liste {
		for _, t := range p.Types {
			types[t.Name] = true
		}
		for _, t := range p.Talents {
			talents[t.Name] = true
		}
		for _, e := range p.EggGroups {
			oeufs[e] = true
		}
		if p.Generation > 0 {
			gens[p.Generation] = true
		}
		o.Noms = append(o.Noms, p.Name.Fr)
	}

	o.Types = cles(types)
	o.Talents = cles(talents)
	o.Oeufs = cles(oeufs)
	for g := range gens {
		o.Generations = append(o.Generations, g)
	}
	sort.Ints(o.Generations)
	return o, nil
}

// cles donne les clés d'une map, triées sans tenir compte des accents
func cles(m map[string]bool) []string {
	var liste []string
	for k := range m {
		liste = append(liste, k)
	}
	sort.Slice(liste, func(i, j int) bool {
		return helpers.Normaliser(liste[i]) < helpers.Normaliser(liste[j])
	})
	return liste
}

// TrouverPokemon trouve un Pokémon avec un numéro ("25") ou un nom ("pikachu")
func TrouverPokemon(texte string) (models.Pokemon, error) {
	texte = strings.TrimPrefix(strings.TrimSpace(texte), "#")
	if texte == "" {
		return models.Pokemon{}, models.ErrBadRequest
	}

	// un numéro ?
	numero, err := strconv.Atoi(texte)
	if err == nil {
		return GetPokemon(numero)
	}

	liste, err := GetAll()
	if err != nil {
		return models.Pokemon{}, err
	}
	recherche := helpers.Normaliser(texte)

	// d'abord le nom exact, ensuite le début du nom
	for _, p := range liste {
		if helpers.Normaliser(p.Name.Fr) == recherche || helpers.Normaliser(p.Name.En) == recherche {
			return p, nil
		}
	}
	for _, p := range liste {
		if strings.HasPrefix(helpers.Normaliser(p.Name.Fr), recherche) {
			return p, nil
		}
	}
	return models.Pokemon{}, models.ErrNotFound
}
