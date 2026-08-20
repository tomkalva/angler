package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/tomkalva/angler/internal/database"
	fishingspots "github.com/tomkalva/angler/internal/fishing_spots"
)

func main() {
	ctx := context.Background()

	db, err := database.Connect(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close(ctx)

	if err := db.Ping(ctx); err != nil {
		log.Fatal(err)
	}

	fmt.Println("connected to database")

	fishingSpotRepository := fishingspots.NewRepository(db)
	fishingSpotHandler := fishingspots.NewHandler(fishingSpotRepository)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK")
	})

	mux.HandleFunc("POST /fishing-spots", fishingSpotHandler.Create)
	mux.HandleFunc("GET /fishing-spots", fishingSpotHandler.GetAll)

	log.Println("server listening on :8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
