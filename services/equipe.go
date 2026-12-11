package services

import "pokedex/models"

// MaxEquipe : une équipe a 6 Pokémon au maximum
const MaxEquipe = 6

// LigneType : pour un type d'attaque, combien de membres sont faibles ou résistants
type LigneType struct {
	Type       string
	Faibles    int
	Resistants int
	Immunises  int
	Alerte     bool // trop de faiblesses pour ce type
}

// BilanEquipe : l'analyse d'une équipe
type BilanEquipe struct {
	Membres []models.Pokemon
	Lignes  []LigneType
	Moyenne []models.LigneStat // moyenne de chaque stat
	Alertes int                // nombre de types dangereux
}

// AnalyserEquipe calcule les faiblesses communes et les stats moyennes
func AnalyserEquipe(membres []models.Pokemon) BilanEquipe {
	bilan := BilanEquipe{Membres: membres}
	if len(membres) == 0 {
		return bilan
	}

	// la liste des types vient du premier membre qui a des résistances
	var types []string
	for _, m := range membres {
		if len(m.Resistances) > 0 {
			for _, r := range m.Resistances {
				types = append(types, r.Name)
			}
			break
		}
	}

	for _, t := range types {
		ligne := LigneType{Type: t}
		for _, m := range membres {
			mult := m.Multiplicateur(t)
			if mult == 0 {
				ligne.Immunises++
			} else if mult > 1 {
				ligne.Faibles++
			} else if mult < 1 {
				ligne.Resistants++
			}
		}
		// alerte : au moins 2 faibles, et plus de faibles que de résistants
		if ligne.Faibles >= 2 && ligne.Faibles > ligne.Resistants+ligne.Immunises {
			ligne.Alerte = true
			bilan.Alertes++
		}
		bilan.Lignes = append(bilan.Lignes, ligne)
	}

	// moyenne des stats
	sommes := make([]int, 6)
	noms := membres[0].Stats.Liste()
	for _, m := range membres {
		for i, s := range m.Stats.Liste() {
			sommes[i] += s.Valeur
		}
	}
	for i, n := range noms {
		bilan.Moyenne = append(bilan.Moyenne, models.LigneStat{Nom: n.Nom, Valeur: sommes[i] / len(membres)})
	}
	return bilan
}
