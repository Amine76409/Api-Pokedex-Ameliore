package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"pokedex/api"
	"pokedex/helpers"
	"pokedex/routes"
	"pokedex/services"
)

func main() {
	// on peut changer l'adresse de l'API (utile pour les tests)
	if adresse := os.Getenv("API_URL"); adresse != "" {
		api.BaseURL = adresse
	}
	// on peut aussi changer le port : PORT=9000 go run .
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	helpers.LoadTemplates()

	// on charge la liste en arrière-plan pendant que le serveur démarre
	go services.Prechauffer()

	serveur := &http.Server{
		Addr:         ":" + port,
		Handler:      routes.New(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	log.Println("Serveur lancé sur http://localhost:" + port)
	err := serveur.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
