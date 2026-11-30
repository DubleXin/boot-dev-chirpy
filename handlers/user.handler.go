package handlers

import (
	"database/sql"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/DubleXin/chirpy/internal/database"
	"github.com/google/uuid"
)

type createUserRequest struct {
	Email string `json:"email"`
}
type createUserResponse struct {
	Id         uuid.UUID `json:"id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdateddAt time.Time `json:"updated_at"`
	Email      string    `json:"email"`
}

func CreateUserHandler(dbQueries *database.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var reqObj createUserRequest

		if err := json.UnmarshalDecode(jsontext.NewDecoder(r.Body), &reqObj); err != nil {
			log.Printf(`Failed to decode request into valid "createUserRequest" struct. Err: %s`, err.Error())
			RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		if len(reqObj.Email) == 0 {
			RespondeWithJSONErr(w, http.StatusBadRequest, "Try again")
			return
		}
		user, err := dbQueries.GetUserByEmail(r.Context(), reqObj.Email)

		if !errors.Is(err, sql.ErrNoRows) && err != nil {
			log.Printf(`Failed to check if user exists. Err: %s`, err.Error())
			RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		} else if err == nil {
			log.Printf(`User exists email: %s`, reqObj.Email)
			RespondeWithJSONErr(w, http.StatusBadRequest, "Try again")
			return
		}

		user, err = dbQueries.CreateUser(r.Context(), reqObj.Email)
		if err != nil {
			log.Printf(`Failed to create user with given email: "%s". Err: %s`, reqObj.Email, err.Error())
			RespondeWithJSONErr(w, http.StatusBadRequest, "Try again")
			return
		}

		RespondeWithJSON(w, http.StatusCreated, createUserResponse{
			Id:         user.ID,
			CreatedAt:  user.CreatedAt,
			UpdateddAt: user.UpdatedAt,
			Email:      user.Email,
		})
	}

}
