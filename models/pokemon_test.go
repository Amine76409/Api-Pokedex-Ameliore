package models

import "testing"

func TestTotal(t *testing.T) {
	p := Pokemon{Stats: Stats{HP: 35, Atk: 55, Def: 40, SpeAtk: 50, SpeDef: 50, Vit: 90}}
	if p.Total() != 320 {
		t.Errorf("total = %d, je voulais 320", p.Total())
	}
}

func TestClasse(t *testing.T) {
	cas := map[int]string{
		25:   ClasseNormal,
		150:  ClasseLegendaire,
		151:  ClasseFabuleux,
		797:  ClasseUltraChimere,
		987:  ClasseParadoxe,
		1025: ClasseFabuleux,
	}
	for id, attendu := range cas {
		if c := (Pokemon{ID: id}).Classe(); c != attendu {
			t.Errorf("classe du #%d = %q, je voulais %q", id, c, attendu)
		}
	}
}

func TestStade(t *testing.T) {
	sans := Pokemon{}
	basique := Pokemon{Evolution: &Evolution{Next: []EvoLien{{ID: 2}}}}
	stade1 := Pokemon{Evolution: &Evolution{Pre: []EvoLien{{ID: 1}}, Next: []EvoLien{{ID: 3}}}}
	stade2 := Pokemon{Evolution: &Evolution{Pre: []EvoLien{{ID: 1}, {ID: 2}}}}

	if sans.Stade() != StadeSans {
		t.Error("sans évolution attendu")
	}
	if basique.Stade() != StadeBasique {
		t.Error("basique attendu")
	}
	if stade1.Stade() != StadeUn {
		t.Error("stade 1 attendu")
	}
	if stade2.Stade() != StadeDeux {
		t.Error("stade 2 attendu")
	}
}

func TestTailleEtPoids(t *testing.T) {
	p := Pokemon{Height: "1,7 m", Weight: "90,5 kg"}
	if p.TailleM() != 1.7 || p.PoidsKg() != 90.5 {
		t.Errorf("taille %v, poids %v", p.TailleM(), p.PoidsKg())
	}
	vide := Pokemon{}
	if vide.TailleM() != 0 || vide.PoidsKg() != 0 {
		t.Error("sans texte, on doit avoir 0")
	}
}

func TestGroupesResistances(t *testing.T) {
	p := Pokemon{Resistances: []Resistance{
		{"Feu", 2}, {"Eau", 1}, {"Sol", 0}, {"Plante", 0.25}, {"Glace", 4},
	}}
	groupes := p.GroupesResistances()
	// on attend 4 groupes : x4, x2, x1/4, x0 (le x1 est ignoré)
	if len(groupes) != 4 {
		t.Fatalf("%d groupes, je voulais 4", len(groupes))
	}
	if groupes[0].Classe != "x4" || groupes[0].Types[0] != "Glace" {
		t.Errorf("premier groupe faux : %+v", groupes[0])
	}
	if p.Multiplicateur("Feu") != 2 || p.Multiplicateur("Inconnu") != 1 {
		t.Error("multiplicateur faux")
	}
}
