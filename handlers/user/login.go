package user

import (
	"database/sql"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"log"
	"net/http"
	"time"

	hlp "github.com/DubleXin/chirpy/handlers/helpers"
	"github.com/DubleXin/chirpy/internal/auth"
	"github.com/DubleXin/chirpy/internal/database"
)

type loginUserResponse struct {
	userResponse
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

func LoginUserHandler(dbQueries *database.Queries, tokenSecret string, accessTTL, refreshTTL int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var reqObj userRequest

		if err := json.UnmarshalDecode(jsontext.NewDecoder(r.Body), &reqObj); err != nil {
			log.Printf(`Failed to decode request into valid "userRequest" struct. Err: %s`, err.Error())
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}
		if len(reqObj.Email) == 0 {
			hlp.RespondeWithJSONErr(w, http.StatusBadRequest, "Email field is empty")
			return
		}
		if len(reqObj.Password) == 0 {
			hlp.RespondeWithJSONErr(w, http.StatusBadRequest, "Password field is empty")
			return
		}

		user, err := dbQueries.GetUserWithHashByEmail(r.Context(), reqObj.Email)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				hlp.RespondeWithJSONErr(w, http.StatusUnauthorized, "Unauthorized")
				return
			}
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}
		isAuthorized, err := auth.CheckPasswordHash(reqObj.Password, user.HashedPassword)
		if err != nil {
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}
		if !isAuthorized {
			hlp.RespondeWithJSONErr(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		refreshToken := auth.MakeRefreshToken()
		expAt := time.Now().Add(time.Duration(refreshTTL) * time.Second)
		refreshTokenParams := database.CreateRefreshTokenParams{
			Token:     refreshToken,
			ExpiresAt: expAt,
			UserID:    user.ID,
		}

		if _, err := dbQueries.CreateRefreshToken(r.Context(), refreshTokenParams); err != nil {
			log.Printf(`Failed to create refresh token. Err: %s`, err.Error())
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		token, err := auth.MakeJWT(user.ID, tokenSecret, time.Second*time.Duration(accessTTL))
		if err != nil {
			log.Printf(`Failed to make jwt token; used user.ID: "%s" ExpiresInSeconds: "%d". Err: %s`, user.ID.String(), accessTTL, err.Error())
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		hlp.RespondeWithJSON(w, http.StatusOK, loginUserResponse{
			Id:           user.ID,
			CreatedAt:    user.CreatedAt,
			UpdateddAt:   user.UpdatedAt,
			Email:        user.Email,
			Token:        token,
			IsChirpyRed:  user.IsChirpyRed,
			RefreshToken: refreshToken,
		})
	}
}
