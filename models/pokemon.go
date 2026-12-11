package models

import (
	"strconv"
	"strings"
)

// Pokemon contient toutes les infos d'un Pokémon (données de Tyradex)
type Pokemon struct {
	ID          int          `json:"pokedex_id"`
	Generation  int          `json:"generation"`
	Category    string       `json:"category"`
	Name        Name         `json:"name"`
	Sprites     Sprites      `json:"sprites"`
	Types       []Type       `json:"types"`
	Talents     []Talent     `json:"talents"`
	Stats       Stats        `json:"stats"`
	Resistances []Resistance `json:"resistances"`
	Evolution   *Evolution   `json:"evolution"`
	Height      string       `json:"height"`
	Weight      string       `json:"weight"`
	EggGroups   []string     `json:"egg_groups"`
	Sexe        *Sexe        `json:"sexe"`
	CatchRate   int          `json:"catch_rate"`
	Level100    int          `json:"level_100"`
}

// Name : le nom dans 3 langues
type Name struct {
	Fr string `json:"fr"`
	En string `json:"en"`
	Jp string `json:"jp"`
}

// Sprites : les images (normale et chromatique)
type Sprites struct {
	Regular string `json:"regular"`
	Shiny   string `json:"shiny"`
}

// Type : un type (Feu, Eau...) avec son icône
type Type struct {
	Name  string `json:"name"`
	Image string `json:"image"`
}

// Talent : une capacité spéciale (tc = true si elle est cachée)
type Talent struct {
	Name string `json:"name"`
	TC   bool   `json:"tc"`
}

// Stats : les 6 statistiques de base
type Stats struct {
	HP     int `json:"hp"`
	Atk    int `json:"atk"`
	Def    int `json:"def"`
	SpeAtk int `json:"spe_atk"`
	SpeDef int `json:"spe_def"`
	Vit    int `json:"vit"`
}

// Resistance : combien de dégâts il reçoit d'un type (x2, x0.5...)
type Resistance struct {
	Name       string  `json:"name"`
	Multiplier float64 `json:"multiplier"`
}

// Evolution : ce qu'il y avait avant, ce qui vient après, les méga-évolutions
type Evolution struct {
	Pre  []EvoLien `json:"pre"`
	Next []EvoLien `json:"next"`
	Mega []Mega    `json:"mega"`
}

// EvoLien : un Pokémon de la chaîne d'évolution
type EvoLien struct {
	ID        int    `json:"pokedex_id"`
	Name      string `json:"name"`
	Condition string `json:"condition"`
}

// Mega : une méga-évolution
type Mega struct {
	Orbe    string  `json:"orbe"`
	Sprites Sprites `json:"sprites"`
}

// Sexe : pourcentage de mâles et de femelles
type Sexe struct {
	Male   float64 `json:"male"`
	Female float64 `json:"female"`
}

// LigneStat sert à afficher une stat dans une boucle
type LigneStat struct {
	Nom    string
	Valeur int
}

// Liste donne les 6 stats avec leur nom
func (s Stats) Liste() []LigneStat {
	return []LigneStat{
		{"PV", s.HP},
		{"Attaque", s.Atk},
		{"Défense", s.Def},
		{"Att. Spé.", s.SpeAtk},
		{"Déf. Spé.", s.SpeDef},
		{"Vitesse", s.Vit},
	}
}

// Total additionne les 6 stats
func (p Pokemon) Total() int {
	s := p.Stats
	return s.HP + s.Atk + s.Def + s.SpeAtk + s.SpeDef + s.Vit
}

// Stade dit où il en est dans sa famille d'évolution
func (p Pokemon) Stade() string {
	if p.Evolution == nil {
		return StadeSans
	}
	avant := len(p.Evolution.Pre)
	apres := len(p.Evolution.Next)

	if avant == 0 && apres == 0 {
		return StadeSans
	}
	if avant == 0 {
		return StadeBasique
	}
	if avant == 1 {
		return StadeUn
	}
	return StadeDeux
}

// lireNombre lit le premier nombre d'un texte comme "6,9 kg"
func lireNombre(texte string) float64 {
	mots := strings.Fields(texte)
	if len(mots) == 0 {
		return 0
	}
	nombre := strings.ReplaceAll(mots[0], ",", ".")
	valeur, err := strconv.ParseFloat(nombre, 64)
	if err != nil {
		return 0
	}
	return valeur
}

// TailleM donne la taille en mètres
func (p Pokemon) TailleM() float64 {
	return lireNombre(p.Height)
}

// PoidsKg donne le poids en kilos
func (p Pokemon) PoidsKg() float64 {
	return lireNombre(p.Weight)
}

// GroupeRes regroupe les types qui font les mêmes dégâts (ex : tous les x2)
type GroupeRes struct {
	Titre  string
	Classe string
	Types  []string
}

// GroupesResistances range les faiblesses et résistances par groupe
func (p Pokemon) GroupesResistances() []GroupeRes {
	groupes := []GroupeRes{
		{Titre: "Très faible (×4)", Classe: "x4"},
		{Titre: "Faible (×2)", Classe: "x2"},
		{Titre: "Résiste (×½)", Classe: "x05"},
		{Titre: "Très résistant (×¼)", Classe: "x025"},
		{Titre: "Immunisé (×0)", Classe: "x0"},
	}
	valeurs := []float64{4, 2, 0.5, 0.25, 0}

	for _, r := range p.Resistances {
		for i, v := range valeurs {
			if r.Multiplier == v {
				groupes[i].Types = append(groupes[i].Types, r.Name)
			}
		}
	}

	// on garde seulement les groupes qui ont des types
	var resultat []GroupeRes
	for _, g := range groupes {
		if len(g.Types) > 0 {
			resultat = append(resultat, g)
		}
	}
	return resultat
}

// Multiplicateur donne les dégâts reçus d'un type (1 si on ne sait pas)
func (p Pokemon) Multiplicateur(typeAttaque string) float64 {
	for _, r := range p.Resistances {
		if r.Name == typeAttaque {
			return r.Multiplier
		}
	}
	return 1
}
