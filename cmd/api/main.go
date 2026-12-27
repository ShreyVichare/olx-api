package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/ShreyVichare/olx-api/internal/config"
	"github.com/ShreyVichare/olx-api/internal/db"
	"github.com/ShreyVichare/olx-api/internal/handlers"
)

func main() {

	cfg := config.MustLoad()
	_, err := db.Connect(cfg.DatabaseUrl)

	if err != nil {
		log.Fatalf("main.db.connect: %v", err)
	}

	fmt.Println("databse connected")

	fmt.Println("starting olx server")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handlers.Health)

	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}

	log.Printf("Server is listening on %s", srv.Addr)

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server Failed: %v", err)
	}

}
