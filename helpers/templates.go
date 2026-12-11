package helpers

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"strings"
)

var templates *template.Template

// Les petites fonctions qu'on peut utiliser dans les templates
var fonctions = template.FuncMap{
	"slug": Slug,
	"join": strings.Join,
	"add":  func(a, b int) int { return a + b },
	"sub":  func(a, b int) int { return a - b },
	// ramène une valeur sur l'échelle 0-255 (pour les barres du total)
	"ramener": func(valeur, max int) int { return valeur * 255 / max },
	// largeur d'une barre de stat en % (255 = stat maximum)
	"barre": func(valeur int) int {
		pourcent := valeur * 100 / 255
		if pourcent > 100 {
			pourcent = 100
		}
		return pourcent
	},
	// couleur d'une barre selon la valeur de la stat
	"niveau": func(valeur int) string {
		switch {
		case valeur < 50:
			return "faible"
		case valeur < 80:
			return "moyen"
		case valeur < 110:
			return "bon"
		}
		return "excellent"
	},
}

// LoadTemplates charge tous les fichiers HTML du dossier templates
func LoadTemplates() {
	templates = template.Must(template.New("").Funcs(fonctions).ParseGlob("templates/*.html"))
}

// Render affiche une page avec le code 200
func Render(w http.ResponseWriter, nom string, data any) {
	RenderStatus(w, http.StatusOK, nom, data)
}

// RenderStatus affiche une page avec un code précis (404, 503...)
func RenderStatus(w http.ResponseWriter, code int, nom string, data any) {
	// on prépare la page dans un tampon : si ça rate, on n'envoie pas une page à moitié
	var tampon bytes.Buffer
	err := templates.ExecuteTemplate(&tampon, nom, data)
	if err != nil {
		log.Println("erreur de template :", err)
		http.Error(w, "Erreur interne du serveur", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	tampon.WriteTo(w)
}
