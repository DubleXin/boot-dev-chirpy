package config

import (
	"fmt"
	"net/http"
	"sync/atomic"

	"github.com/DubleXin/chirpy/internal/database"
)

type ApiConfig struct {
	FileserverHits      atomic.Int32
	DBQueries           *database.Queries
	Platform            string
	JWTSecret           string
	PolkaApiKey         string
	AccessTTLInSeconds  int
	RefreshTTLInSeconds int
}

func (a *ApiConfig) MiddlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.FileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (a *ApiConfig) GetMetrics() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		w.WriteHeader(http.StatusOK)
		w.Write(fmt.Appendf(nil, `<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`,
			a.FileserverHits.Load()))
	})

}
