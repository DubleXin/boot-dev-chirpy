package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"net/http"
	"time"

	"github.com/DubleXin/chirpy/handlers"
	"github.com/DubleXin/chirpy/handlers/user"
	"github.com/DubleXin/chirpy/handlers/webhooks"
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

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("Failed to load env var \"JWT_SECRET\"")
		return
	}

	polkaApiKey := os.Getenv("POLKA_KEY")
	if polkaApiKey == "" {
		log.Fatal("Failed to load env var \"POLKA_KEY\"")
		return
	}

	cfg := config.ApiConfig{
		DBQueries:           database.New(db),
		Platform:            platform,
		JWTSecret:           jwtSecret,
		PolkaApiKey:         polkaApiKey,
		AccessTTLInSeconds:  3600,    // 1 hour
		RefreshTTLInSeconds: 5184000, // 60 days
	}

	mux := http.NewServeMux()
	fileHadler := http.StripPrefix("/app/", http.FileServer(http.Dir("./static")))
	mux.Handle("/app/", cfg.MiddlewareMetricsInc(fileHadler))

	mux.Handle(fmt.Sprintf("GET %s/healthz/", API_PREFIX), handlers.HealthzHandler{})
	mux.HandleFunc(fmt.Sprintf("GET %s/chirps/", API_PREFIX), handlers.GetAllChirpsHandler(cfg.DBQueries))
	mux.HandleFunc(fmt.Sprintf("GET %s/chirps/{%s}", API_PREFIX, handlers.ChirpIdKey), handlers.GetChirpByUUIDHandler(cfg.DBQueries))

	mux.HandleFunc(fmt.Sprintf("POST %s/users/", API_PREFIX), user.RegisterUserHandler(cfg.DBQueries))
	mux.HandleFunc(fmt.Sprintf("POST %s/login/", API_PREFIX), user.LoginUserHandler(cfg.DBQueries, cfg.JWTSecret, cfg.AccessTTLInSeconds, cfg.RefreshTTLInSeconds))
	mux.HandleFunc(fmt.Sprintf("POST %s/chirps/", API_PREFIX), handlers.CreateChrirpHandler(cfg.DBQueries, cfg.JWTSecret))
	mux.HandleFunc(fmt.Sprintf("POST %s/refresh/", API_PREFIX), user.RefreshTokenHandler(cfg.DBQueries, cfg.JWTSecret, cfg.AccessTTLInSeconds))
	mux.HandleFunc(fmt.Sprintf("POST %s/revoke/", API_PREFIX), user.RevokeTokenHandler(cfg.DBQueries))

	mux.HandleFunc(fmt.Sprintf("PUT %s/users/", API_PREFIX), user.UpdateUserDataHandler(cfg.DBQueries, cfg.JWTSecret))

	mux.HandleFunc(fmt.Sprintf("DELETE %s/chirps/{%s}", API_PREFIX, handlers.ChirpIdKey), handlers.DeleteChirpByUUID(cfg.DBQueries, cfg.JWTSecret))

	mux.HandleFunc(fmt.Sprintf("POST %s/polka/webhooks/", API_PREFIX), webhooks.UpdateUserChirpyRedWebhook(cfg.DBQueries, cfg.PolkaApiKey))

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
