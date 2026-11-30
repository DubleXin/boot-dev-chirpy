package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"net/http"
	"time"

	"github.com/DubleXin/chirpy/handlers"
	"github.com/DubleXin/chirpy/internal/database"
	_ "github.com/lib/pq"
)

const API_PREFIX = "/api"
const ADMIN_PREFIX = "/admin"

func main() {
	db, err := sql.Open("postgres", os.Getenv("DB_URL"))
	if err != nil {
		log.Fatal("Failed to connect to the database with url.")
	}
	appCfg := apiConfig{
		dbQueries: database.New(db),
	}

	mux := http.NewServeMux()
	fileHadler := http.StripPrefix("/app/", http.FileServer(http.Dir("./static")))
	mux.Handle("/app/", appCfg.middlewareMetricsInc(fileHadler))

	mux.Handle(fmt.Sprintf("GET %s/healthz/", API_PREFIX), handlers.HealthzHandler{})
	mux.HandleFunc(fmt.Sprintf("POST %s/validate_chirp/", API_PREFIX), handlers.VallidChirpHandler)

	mux.Handle(fmt.Sprintf("GET %s/metrics/", ADMIN_PREFIX), appCfg.getMetrics())
	mux.Handle(fmt.Sprintf("POST %s/reset/", ADMIN_PREFIX), appCfg.postResetMetrics())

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
