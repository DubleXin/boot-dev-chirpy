package user

import (
	"database/sql"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"log"
	"net/http"

	hlp "github.com/DubleXin/chirpy/handlers/helpers"
	"github.com/DubleXin/chirpy/internal/auth"
	"github.com/DubleXin/chirpy/internal/database"
)

func RegisterUserHandler(dbQueries *database.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var reqObj userRequest

		if err := json.UnmarshalDecode(jsontext.NewDecoder(r.Body), &reqObj); err != nil {
			log.Printf(`Failed to decode request into valid "userRequest" struct. Err: %s`, err.Error())
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		if len(reqObj.Email) == 0 {
			hlp.RespondeWithJSONErr(w, http.StatusBadRequest, "Try again")
			return
		}
		if len(reqObj.Password) == 0 {
			hlp.RespondeWithJSONErr(w, http.StatusBadRequest, "Try again")
			return
		}

		_, err := dbQueries.GetUserByEmail(r.Context(), reqObj.Email)

		if !errors.Is(err, sql.ErrNoRows) && err != nil {
			log.Printf(`Failed to check if user exists. Err: %s`, err.Error())
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		} else if err == nil {
			log.Printf(`User exists email: %s`, reqObj.Email)
			hlp.RespondeWithJSONErr(w, http.StatusBadRequest, "Try again")
			return
		}
		hashedPassword, err := auth.HashPassword(reqObj.Password)
		if err != nil {
			log.Printf(`Failed to hash password. Err: %s`, err.Error())
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		params := database.CreateUserParams{
			Email:          reqObj.Email,
			HashedPassword: hashedPassword,
		}

		user, err := dbQueries.CreateUser(r.Context(), params)
		if err != nil {
			log.Printf(`Failed to create user with given email: "%s". Err: %s`, params.Email, err.Error())
			hlp.RespondeWithJSONErr(w, http.StatusBadRequest, "Try again")
			return
		}

		hlp.RespondeWithJSON(w, http.StatusCreated, userResponse{
			Id:          user.ID,
			CreatedAt:   user.CreatedAt,
			UpdateddAt:  user.UpdatedAt,
			Email:       user.Email,
			IsChirpyRed: user.IsChirpyRed,
		})
	}

}
