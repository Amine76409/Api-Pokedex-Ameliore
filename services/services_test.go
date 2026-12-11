package services

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"pokedex/api"
	"pokedex/models"
)

// jeu de données minuscule pour les tests
func donnees() []models.Pokemon {
	return []models.Pokemon{
		{ID: 0, Name: models.Name{Fr: "MissingNo."}},
		{ID: 25, Generation: 1, Name: models.Name{Fr: "Pikachu", En: "Pikachu"}, Category: "Pokémon Souris",
			Types:     []models.Type{{Name: "Électrik"}},
			Talents:   []models.Talent{{Name: "Statik"}},
			Stats:     models.Stats{HP: 35, Atk: 55, Def: 40, SpeAtk: 50, SpeDef: 50, Vit: 90},
			Evolution: &models.Evolution{Next: []models.EvoLien{{ID: 26, Name: "Raichu"}}}},
		{ID: 26, Generation: 1, Name: models.Name{Fr: "Raichu", En: "Raichu"}, Category: "Pokémon Souris",
			Types: []models.Type{{Name: "Électrik"}},
			Stats: models.Stats{HP: 60, Atk: 90, Def: 55, SpeAtk: 90, SpeDef: 80, Vit: 110}},
		{ID: 150, Generation: 1, Name: models.Name{Fr: "Mewtwo", En: "Mewtwo"},
			Types: []models.Type{{Name: "Psy"}},
			Stats: models.Stats{HP: 106, Atk: 110, Def: 90, SpeAtk: 154, SpeDef: 90, Vit: 130}},
		{ID: 197, Generation: 2, Name: models.Name{Fr: "Noctali", En: "Umbreon"},
			Types: []models.Type{{Name: "Ténèbres"}},
			Stats: models.Stats{HP: 95, Atk: 65, Def: 110, SpeAtk: 60, SpeDef: 130, Vit: 65}},
	}
}

// lancerFauxServeur démarre une fausse API et prépare un cache vide
func lancerFauxServeur(t *testing.T) *httptest.Server {
	serveur := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/pokemon" {
			json.NewEncoder(w).Encode(donnees())
			return
		}
		http.NotFound(w, r)
	}))
	api.BaseURL = serveur.URL
	FichierCache = filepath.Join(t.TempDir(), "pokemon.json")
	ViderCache()
	t.Cleanup(serveur.Close)
	return serveur
}

func TestGetAllEnleveLeNumeroZero(t *testing.T) {
	lancerFauxServeur(t)
	liste, err := GetAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(liste) != 4 || liste[0].ID != 25 {
		t.Errorf("liste fausse : %d éléments", len(liste))
	}
}

func TestRechercheParNomSansAccent(t *testing.T) {
	lancerFauxServeur(t)
	res, _ := Rechercher(models.Filtre{Q: "tenebres"})
	if res.Total != 0 {
		t.Error("le texte cherche dans les noms, pas dans les types")
	}
	res, _ = Rechercher(models.Filtre{Q: "PIKA"})
	if res.Total != 1 || res.Cartes[0].Pokemon.ID != 25 {
		t.Errorf("pika doit trouver Pikachu, trouvé %d", res.Total)
	}
	res, _ = Rechercher(models.Filtre{Q: "umbreon"})
	if res.Total != 1 || res.Cartes[0].Pokemon.Name.Fr != "Noctali" {
		t.Error("le nom anglais doit marcher aussi")
	}
}

func TestRechercheParNumeroEtCategorie(t *testing.T) {
	lancerFauxServeur(t)
	res, _ := Rechercher(models.Filtre{Q: "#150"})
	if res.Total != 1 || res.Cartes[0].Pokemon.ID != 150 {
		t.Error("le numéro doit marcher")
	}
	res, _ = Rechercher(models.Filtre{Q: "souris"})
	if res.Total != 2 {
		t.Errorf("la catégorie doit marcher, trouvé %d", res.Total)
	}
}

func TestFiltres(t *testing.T) {
	lancerFauxServeur(t)

	res, _ := Rechercher(models.Filtre{Type: "electrik"})
	if res.Total != 2 {
		t.Errorf("type électrik : %d", res.Total)
	}
	res, _ = Rechercher(models.Filtre{Generation: 2})
	if res.Total != 1 {
		t.Errorf("génération 2 : %d", res.Total)
	}
	res, _ = Rechercher(models.Filtre{Classe: models.ClasseLegendaire})
	if res.Total != 1 || res.Cartes[0].Pokemon.ID != 150 {
		t.Error("légendaire = Mewtwo")
	}
	res, _ = Rechercher(models.Filtre{PVMin: 95})
	if res.Total != 2 {
		t.Errorf("PV >= 95 : %d", res.Total)
	}
	res, _ = Rechercher(models.Filtre{Stade: models.StadeBasique})
	if res.Total != 1 || res.Cartes[0].Pokemon.ID != 25 {
		t.Error("basique = Pikachu")
	}
	res, _ = Rechercher(models.Filtre{Talent: "statik"})
	if res.Total != 1 {
		t.Error("talent Statik")
	}
}

func TestTri(t *testing.T) {
	lancerFauxServeur(t)
	res, _ := Rechercher(models.Filtre{Tri: "vitesse", Ordre: "desc"})
	if res.Cartes[0].Pokemon.ID != 150 {
		t.Error("Mewtwo est le plus rapide")
	}
	res, _ = Rechercher(models.Filtre{Tri: "nom"})
	if res.Cartes[0].Pokemon.Name.Fr != "Mewtwo" {
		t.Errorf("premier par ordre alphabétique : %s", res.Cartes[0].Pokemon.Name.Fr)
	}
}

func TestPagination(t *testing.T) {
	lancerFauxServeur(t)
	res, _ := Rechercher(models.Filtre{Page: 99})
	if res.Page != 1 || res.Pages != 1 {
		t.Errorf("la page doit rester dans les limites : %d/%d", res.Page, res.Pages)
	}
}

func TestCacheFichierQuandApiHS(t *testing.T) {
	serveur := lancerFauxServeur(t)
	if _, err := GetAll(); err != nil { // remplit aussi le fichier
		t.Fatal(err)
	}

	// l'API tombe en panne, le cache mémoire est vidé : le fichier doit sauver le site
	serveur.Close()
	verrou.Lock()
	toutes = nil
	verrou.Unlock()

	liste, err := GetAll()
	if err != nil || len(liste) != 4 {
		t.Errorf("le fichier cache devrait servir : err=%v, %d éléments", err, len(liste))
	}
}

func TestApiHSSansCache(t *testing.T) {
	serveur := lancerFauxServeur(t)
	serveur.Close()
	_, err := GetAll()
	if err == nil {
		t.Error("sans API ni cache il faut une erreur")
	}
}

func TestTrouverPokemon(t *testing.T) {
	lancerFauxServeur(t)
	p, err := TrouverPokemon("raichu")
	if err != nil || p.ID != 26 {
		t.Errorf("raichu : %v %v", p.ID, err)
	}
	if _, err := TrouverPokemon("zzz"); err != models.ErrNotFound {
		t.Error("zzz doit être introuvable")
	}
	if _, err := TrouverPokemon(""); err != models.ErrBadRequest {
		t.Error("texte vide = demande invalide")
	}
}

func TestComparer(t *testing.T) {
	d := donnees()
	c := Comparer(d[1], d[2]) // Pikachu vs Raichu
	if c.VictA != 0 || c.VictB != 6 {
		t.Errorf("score %d-%d", c.VictA, c.VictB)
	}
	if len(c.Lignes) != 7 {
		t.Errorf("%d lignes, 6 stats + total attendu", len(c.Lignes))
	}
}

func TestAnalyserEquipe(t *testing.T) {
	faible := func(nom string) models.Pokemon {
		return models.Pokemon{
			Stats:       models.Stats{HP: 60},
			Resistances: []models.Resistance{{Name: "Feu", Multiplier: 2}, {Name: "Eau", Multiplier: 0.5}},
		}
	}
	bilan := AnalyserEquipe([]models.Pokemon{faible("a"), faible("b")})
	if len(bilan.Lignes) != 2 || bilan.Lignes[0].Faibles != 2 || !bilan.Lignes[0].Alerte {
		t.Errorf("le Feu doit être une alerte : %+v", bilan.Lignes)
	}
	if bilan.Lignes[1].Alerte || bilan.Alertes != 1 {
		t.Error("l'Eau n'est pas une alerte")
	}
	if bilan.Moyenne[0].Valeur != 60 {
		t.Errorf("moyenne PV = %d", bilan.Moyenne[0].Valeur)
	}
	if vide := AnalyserEquipe(nil); len(vide.Lignes) != 0 {
		t.Error("équipe vide = aucune ligne")
	}
}

func TestClassementsNeChangentPasLeCache(t *testing.T) {
	lancerFauxServeur(t)
	if _, err := GetClassements(); err != nil {
		t.Fatal(err)
	}
	liste, _ := GetAll()
	if liste[0].ID != 25 {
		t.Error("le cache doit rester trié par numéro")
	}
}
