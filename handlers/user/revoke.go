package user

import (
	"fmt"
	"net/http"

	hlp "github.com/DubleXin/chirpy/handlers/helpers"
	"github.com/DubleXin/chirpy/internal/auth"
	"github.com/DubleXin/chirpy/internal/database"
)

func RevokeTokenHandler(dbQueries *database.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			hlp.RespondeWithJSONErr(w, http.StatusUnauthorized, fmt.Sprintf("Failed to read 'Authorization' header. Err: %s", err.Error()))
			return
		}

		err = dbQueries.UpdateRefreshTokenRevokedAtByToken(r.Context(), authToken)
		if err != nil {
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		w.WriteHeader(204)
	}
}
