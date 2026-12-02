package user

import (
	"database/sql"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log"
	"net/http"

	hlp "github.com/DubleXin/chirpy/handlers/helpers"
	"github.com/DubleXin/chirpy/internal/auth"
	"github.com/DubleXin/chirpy/internal/database"
)

type updateUserDataRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func UpdateUserDataHandler(dbQueries *database.Queries, jwtSecret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			hlp.RespondeWithJSONErr(w, http.StatusUnauthorized, fmt.Sprintf("Failed to read 'Authorization' header. Err: %s", err.Error()))
			return
		}

		userId, err := auth.ValidateJWT(authToken, jwtSecret)
		if err != nil {
			hlp.RespondeWithJSONErr(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		var reqObj updateUserDataRequest

		if err := json.UnmarshalDecode(jsontext.NewDecoder(r.Body), &reqObj); err != nil {
			log.Printf(`Failed to decode request into valid "updateUserDataRequest" struct. Err: %s`, err.Error())
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		if reqObj.Email == "" && reqObj.Password == "" {
			hlp.RespondeWithJSONErr(w, http.StatusBadRequest, "No email or password field where provided")
			return
		}

		user, err := dbQueries.GetUserWithHashByUUID(r.Context(), userId)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				hlp.RespondeWithJSONErr(w, http.StatusUnauthorized, "Unauthorized")
				return
			}
			log.Printf(`Failed to decode request into valid "putUserRequest" struct. Err: %s`, err.Error())
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}
		var newEmail string
		if reqObj.Email == "" {
			newEmail = user.Email
		} else {
			newEmail = reqObj.Email
		}

		var newHashedPassword string
		if reqObj.Password == "" {
			newHashedPassword = user.HashedPassword
		} else {
			newHashedPassword, err = auth.HashPassword(reqObj.Password)
			if err != nil {
				log.Printf(`Failed to hash password. Err: %s`, err.Error())
				hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
				return
			}
		}

		updateUserParams := database.UpdateUserHashedPasswordEmailByIdParams{
			HashedPassword: newHashedPassword,
			Email:          newEmail,
			ID:             user.ID,
		}
		newUser, err := dbQueries.UpdateUserHashedPasswordEmailById(r.Context(), updateUserParams)

		hlp.RespondeWithJSON(w, http.StatusOK, userResponse{
			Id:          newUser.ID,
			CreatedAt:   newUser.CreatedAt,
			UpdateddAt:  newUser.UpdatedAt,
			Email:       newUser.Email,
			IsChirpyRed: newUser.IsChirpyRed,
		})
	}
}
