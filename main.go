package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"net/http"
	"time"

	"github.com/DubleXin/chirpy/handlers"
	"github.com/DubleXin/chirpy/internal/config"
	"github.com/DubleXin/chirpy/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

const API_PREFIX = "/api"
const ADMIN_PREFIX = "/admin"

func main() {
	godotenv.Load()
	if os.Getenv("DB_URL") == "" {
		log.Fatal("Failed to load env var \"DB_URL\"")
		return
	}
	db, err := sql.Open("postgres", os.Getenv("DB_URL"))

	if err != nil {
		log.Fatal("Failed to connect to the database with url.")
	}

	platform := os.Getenv("PLATFORM")
	if platform == "" {
		platform = "prod"
	}

	cfg := config.ApiConfig{
		DBQueries: database.New(db),
		Platform:  platform,
	}

	mux := http.NewServeMux()
	fileHadler := http.StripPrefix("/app/", http.FileServer(http.Dir("./static")))
	mux.Handle("/app/", cfg.MiddlewareMetricsInc(fileHadler))

	mux.Handle(fmt.Sprintf("GET %s/healthz/", API_PREFIX), handlers.HealthzHandler{})
	mux.HandleFunc(fmt.Sprintf("GET %s/chirps/", API_PREFIX), handlers.GetAllChirpsHandler(cfg.DBQueries))
	mux.HandleFunc(fmt.Sprintf("GET %s/chirps/{%s}", API_PREFIX, handlers.ChirpIdKey), handlers.GetChirpByUUIDHandler(cfg.DBQueries))

	mux.HandleFunc(fmt.Sprintf("POST %s/users/", API_PREFIX), handlers.CreateUserHandler(cfg.DBQueries))
	mux.HandleFunc(fmt.Sprintf("POST %s/chirps/", API_PREFIX), handlers.CreateChrirpHandler(cfg.DBQueries))

	mux.Handle(fmt.Sprintf("GET %s/metrics/", ADMIN_PREFIX), cfg.GetMetrics())
	mux.Handle(fmt.Sprintf("POST %s/reset/", ADMIN_PREFIX), handlers.ResetHandler(&cfg.FileserverHits, cfg.DBQueries, cfg.Platform))

	server := &http.Server{
		Addr:           ":8080",
		Handler:        mux,
		ReadTimeout:    time.Minute,
		WriteTimeout:   time.Minute,
		MaxHeaderBytes: 1 << 20,
	}

	fmt.Printf("Starting file server at %s\n", server.Addr)
	log.Fatal(server.ListenAndServe())
}
