package main

import (
	"fmt"
	"log"
	"sync/atomic"

	"net/http"
	"time"

	"github.com/DubleXin/chirpy/handlers"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func (a *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (a *apiConfig) getMetrix() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")

		w.WriteHeader(http.StatusOK)
		w.Write(fmt.Appendf(nil, "Hits: %d", a.fileserverHits.Load()))
	})

}

func (a *apiConfig) postResetMetrics() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		a.fileserverHits.Swap(0)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

}

func main() {

	appCfg := apiConfig{}

	mux := http.NewServeMux()
	fileHadler := http.StripPrefix("/app/", http.FileServer(http.Dir("./static")))
	mux.Handle("/app/", appCfg.middlewareMetricsInc(fileHadler))
	mux.Handle("GET /healthz/", handlers.HealthzHandler{})
	mux.Handle("GET /metrics/", appCfg.getMetrix())
	mux.Handle("POST /reset/", appCfg.postResetMetrics())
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
