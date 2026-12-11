package models

// Filtre regroupe tout ce que l'utilisateur peut demander dans la recherche
type Filtre struct {
	Q          string // texte : nom, numéro, catégorie, talent
	Type       string
	Type2      string // un deuxième type (pour les doubles types)
	Generation int
	Classe     string
	Stade      string
	Talent     string
	Oeuf       string

	// stats minimum (0 = pas de filtre)
	PVMin     int
	AtkMin    int
	DefMin    int
	SpeAtkMin int
	SpeDefMin int
	VitMin    int
	TotalMin  int

	Tri   string // numero, nom, pv, attaque...
	Ordre string // "asc" ou "desc"
	Page  int
}

// Carte : un Pokémon dans la liste, avec une petite info en plus
type Carte struct {
	Pokemon Pokemon
	Info    string
}

// Resultat : une page de résultats de recherche
type Resultat struct {
	Cartes []Carte
	Total  int // nombre de Pokémon trouvés (toutes pages)
	Page   int
	Pages  int
}
