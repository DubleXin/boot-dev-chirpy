package user

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	hlp "github.com/DubleXin/chirpy/handlers/helpers"
	"github.com/DubleXin/chirpy/internal/auth"
	"github.com/DubleXin/chirpy/internal/database"
)

type refreshTokenHandlerResponse struct {
	Token string `json:"token"`
}

func RefreshTokenHandler(dbQueries *database.Queries, tokenSecret string, accessTTL int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			hlp.RespondeWithJSONErr(w, http.StatusUnauthorized, fmt.Sprintf("Failed to read 'Authorization' header. Err: %s", err.Error()))
			return
		}

		refreshTokenData, err := dbQueries.GetUserByRefreshToken(r.Context(), authToken)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				hlp.RespondeWithJSONErr(w, http.StatusUnauthorized, "Unauthorized")
				return
			}
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		if time.Now().After(refreshTokenData.ExpiresAt) || refreshTokenData.RevokedAt.Valid {
			hlp.RespondeWithJSONErr(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		token, err := auth.MakeJWT(refreshTokenData.ID, tokenSecret, time.Second*time.Duration(accessTTL))

		hlp.RespondeWithJSON(w, http.StatusOK, refreshTokenHandlerResponse{
			Token: token,
		})
	}
}
