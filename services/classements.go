package services

import (
	"sort"
	"strconv"

	"pokedex/models"
)

// LigneClassement : un Pokémon dans un top 10
type LigneClassement struct {
	Rang    int
	Pokemon models.Pokemon
	Valeur  string
}

// Classement : un top 10 (le plus fort en PV, le plus lourd...)
type Classement struct {
	Titre  string
	Cle    string // la valeur du paramètre "tri" pour voir la liste complète
	Lignes []LigneClassement
}

// Repartition : combien de Pokémon dans une catégorie
type Repartition struct {
	Nom      string
	Nombre   int
	Pourcent int
}

// Statistiques : les chiffres globaux de la page "Stats"
type Statistiques struct {
	Total   int
	Types   []Repartition
	Gens    []Repartition
	Classes []Repartition
	Stades  []Repartition
}

// Les classements proposés
var modelesClassement = []Classement{
	{Titre: "Les plus gros PV", Cle: "pv"},
	{Titre: "Les plus grosses attaques", Cle: "attaque"},
	{Titre: "Les meilleures défenses", Cle: "defense"},
	{Titre: "Les meilleures attaques spéciales", Cle: "attaque-speciale"},
	{Titre: "Les meilleures défenses spéciales", Cle: "defense-speciale"},
	{Titre: "Les plus rapides", Cle: "vitesse"},
	{Titre: "Les plus forts au total", Cle: "total"},
	{Titre: "Les plus grands", Cle: "taille"},
	{Titre: "Les plus lourds", Cle: "poids"},
}

// GetClassements calcule tous les top 10
func GetClassements() ([]Classement, error) {
	liste, err := GetAll()
	if err != nil {
		return nil, err
	}

	var classements []Classement
	for _, modele := range modelesClassement {
		// on copie la liste pour ne pas changer l'ordre du cache
		copie := make([]models.Pokemon, len(liste))
		copy(copie, liste)

		cle := modele.Cle
		sort.SliceStable(copie, func(i, j int) bool {
			return valeur(copie[i], cle) > valeur(copie[j], cle)
		})

		c := Classement{Titre: modele.Titre, Cle: cle}
		for i := 0; i < 10 && i < len(copie); i++ {
			c.Lignes = append(c.Lignes, LigneClassement{
				Rang:    i + 1,
				Pokemon: copie[i],
				Valeur:  info(copie[i], cle),
			})
		}
		classements = append(classements, c)
	}
	return classements, nil
}

// GetStatistiques compte les Pokémon par type, génération, classe et stade
func GetStatistiques() (Statistiques, error) {
	liste, err := GetAll()
	if err != nil {
		return Statistiques{}, err
	}

	types := map[string]int{}
	gens := map[int]int{}
	classes := map[string]int{}
	stades := map[string]int{}

	for _, p := range liste {
		for _, t := range p.Types {
			types[t.Name]++
		}
		gens[p.Generation]++
		classes[p.Classe()]++
		stades[p.Stade()]++
	}

	s := Statistiques{Total: len(liste)}

	// les types : du plus fréquent au moins fréquent
	for nom, n := range types {
		s.Types = append(s.Types, Repartition{Nom: nom, Nombre: n})
	}
	sort.Slice(s.Types, func(i, j int) bool {
		if s.Types[i].Nombre != s.Types[j].Nombre {
			return s.Types[i].Nombre > s.Types[j].Nombre
		}
		return s.Types[i].Nom < s.Types[j].Nom
	})

	// les générations : dans l'ordre
	var numeros []int
	for g := range gens {
		numeros = append(numeros, g)
	}
	sort.Ints(numeros)
	for _, g := range numeros {
		s.Gens = append(s.Gens, Repartition{Nom: "Génération " + strconv.Itoa(g), Nombre: gens[g]})
	}

	for _, nom := range models.Classes {
		s.Classes = append(s.Classes, Repartition{Nom: nom, Nombre: classes[nom]})
	}
	for _, nom := range models.Stades {
		s.Stades = append(s.Stades, Repartition{Nom: nom, Nombre: stades[nom]})
	}

	// pourcentage par rapport au plus grand (pour la largeur des barres)
	calculerPourcents(s.Types)
	calculerPourcents(s.Gens)
	calculerPourcents(s.Classes)
	calculerPourcents(s.Stades)
	return s, nil
}

func calculerPourcents(lignes []Repartition) {
	max := 0
	for _, l := range lignes {
		if l.Nombre > max {
			max = l.Nombre
		}
	}
	for i := range lignes {
		if max > 0 {
			lignes[i].Pourcent = lignes[i].Nombre * 100 / max
		}
	}
}
