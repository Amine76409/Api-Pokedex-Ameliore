package models

// Les valeurs possibles pour le filtre "classe"
const (
	ClasseNormal       = "Normal"
	ClasseLegendaire   = "Légendaire"
	ClasseFabuleux     = "Fabuleux"
	ClasseUltraChimere = "Ultra-Chimère"
	ClasseParadoxe     = "Paradoxe"
)

// Les valeurs possibles pour le filtre "stade d'évolution"
const (
	StadeSans    = "Sans évolution"
	StadeBasique = "Basique"
	StadeUn      = "Stade 1"
	StadeDeux    = "Stade 2"
)

// Classes et Stades servent à remplir les listes déroulantes
var Classes = []string{ClasseNormal, ClasseLegendaire, ClasseFabuleux, ClasseUltraChimere, ClasseParadoxe}
var Stades = []string{StadeSans, StadeBasique, StadeUn, StadeDeux}

// L'API Tyradex ne donne pas la classe (légendaire...), alors je garde
// ici les numéros de Pokédex de chaque classe (jusqu'à la génération 9).
var legendaires = listeVersEnsemble([]int{
	144, 145, 146, 150, // gen 1
	243, 244, 245, 249, 250, // gen 2
	377, 378, 379, 380, 381, 382, 383, 384, // gen 3
	480, 481, 482, 483, 484, 485, 486, 487, 488, // gen 4
	638, 639, 640, 641, 642, 643, 644, 645, 646, // gen 5
	716, 717, 718, // gen 6
	772, 773, 785, 786, 787, 788, 789, 790, 791, 792, 800, // gen 7
	888, 889, 890, 891, 892, 894, 895, 896, 897, 898, 905, // gen 8
	1001, 1002, 1003, 1004, 1007, 1008, 1014, 1015, 1016, 1017, 1024, // gen 9
})

var fabuleux = listeVersEnsemble([]int{
	151, 251, 385, 386, 489, 490, 491, 492, 493, 494,
	647, 648, 649, 719, 720, 721,
	801, 802, 807, 808, 809, 893, 1025,
})

var ultraChimeres = listeVersEnsemble([]int{
	793, 794, 795, 796, 797, 798, 799, 803, 804, 805, 806,
})

var paradoxes = listeVersEnsemble([]int{
	984, 985, 986, 987, 988, 989, 990, 991, 992, 993, 994, 995,
	1005, 1006, 1009, 1010, 1020, 1021, 1022, 1023,
})

// listeVersEnsemble transforme une liste de numéros en map (pour chercher vite)
func listeVersEnsemble(liste []int) map[int]bool {
	ensemble := map[int]bool{}
	for _, n := range liste {
		ensemble[n] = true
	}
	return ensemble
}

// Classe dit si le Pokémon est légendaire, fabuleux, etc.
func (p Pokemon) Classe() string {
	switch {
	case legendaires[p.ID]:
		return ClasseLegendaire
	case fabuleux[p.ID]:
		return ClasseFabuleux
	case ultraChimeres[p.ID]:
		return ClasseUltraChimere
	case paradoxes[p.ID]:
		return ClasseParadoxe
	}
	return ClasseNormal
}
