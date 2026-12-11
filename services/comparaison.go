package services

import "pokedex/models"

// LigneComp : une stat comparée entre deux Pokémon
type LigneComp struct {
	Nom    string
	A      int
	B      int
	GagneA bool
	GagneB bool
}

// Comparaison : le résultat complet pour la page "Comparer"
type Comparaison struct {
	A, B    models.Pokemon
	Lignes  []LigneComp
	VictA   int // nombre de stats gagnées par A
	VictB   int
	Verdict string
}

// Comparer compare les stats de deux Pokémon
func Comparer(a, b models.Pokemon) Comparaison {
	statsA := a.Stats.Liste()
	statsB := b.Stats.Liste()

	c := Comparaison{A: a, B: b}
	for i := range statsA {
		ligne := LigneComp{Nom: statsA[i].Nom, A: statsA[i].Valeur, B: statsB[i].Valeur}
		if ligne.A > ligne.B {
			ligne.GagneA = true
			c.VictA++
		}
		if ligne.B > ligne.A {
			ligne.GagneB = true
			c.VictB++
		}
		c.Lignes = append(c.Lignes, ligne)
	}

	// la ligne "Total" à la fin
	total := LigneComp{Nom: "Total", A: a.Total(), B: b.Total()}
	total.GagneA = total.A > total.B
	total.GagneB = total.B > total.A
	c.Lignes = append(c.Lignes, total)

	switch {
	case total.GagneA:
		c.Verdict = a.Name.Fr + " a les meilleures stats au total"
	case total.GagneB:
		c.Verdict = b.Name.Fr + " a les meilleures stats au total"
	default:
		c.Verdict = "Égalité au total des stats"
	}
	return c
}
