package handlers

import (
	"net/http"
	"sync/atomic"

	hlp "github.com/DubleXin/chirpy/handlers/helpers"
	"github.com/DubleXin/chirpy/internal/database"
)

func ResetHandler(fileserverHits *atomic.Int32, dbQueries *database.Queries, platform string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if platform != "dev" {
			hlp.RespondeWithJSONErr(w, http.StatusForbidden, "Forbidden")
			return
		}

		if err := dbQueries.DeleteAllUsers(r.Context()); err != nil {
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, `Failed to reset users table, via "DeleteAllUsers" query`)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fileserverHits.Swap(0)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}
}
