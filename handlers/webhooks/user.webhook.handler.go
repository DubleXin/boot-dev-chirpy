package webhooks

import (
	"database/sql"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/google/uuid"

	hlp "github.com/DubleXin/chirpy/handlers/helpers"
	"github.com/DubleXin/chirpy/internal/auth"
	"github.com/DubleXin/chirpy/internal/database"
)

type updateUserChirpyRedWebhookRequest struct {
	Event string `json:"event"`
	Data  struct {
		UserId string `json:"user_id"`
	} `json:"data"`
}

func UpdateUserChirpyRedWebhook(dbQueries *database.Queries, apiKey string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		headerApiKey, err := auth.GetAPIKey(r.Header)
		if err != nil {
			hlp.RespondeWithJSONErr(w, http.StatusUnauthorized, fmt.Sprintf("Failed to read 'Authorization' header. Err: %s", err.Error()))
			return
		}

		if apiKey != headerApiKey {
			hlp.RespondeWithJSONErr(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		var reqObj updateUserChirpyRedWebhookRequest

		if err := json.UnmarshalDecode(jsontext.NewDecoder(r.Body), &reqObj); err != nil {
			log.Printf(`Failed to decode request into valid "updateUserChirpyRedWebhookRequest" struct. Err: %s`, err.Error())
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		if reqObj.Event != "user.upgraded" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if reqObj.Data.UserId == "" {
			hlp.RespondeWithJSONErr(w, http.StatusBadRequest, "Expected data.user_id not to be empty")
		}

		userId, err := uuid.Parse(reqObj.Data.UserId)
		if err != nil {
			hlp.RespondeWithJSONErr(w, http.StatusBadRequest, fmt.Sprintf("Invalid data.user_id, expected valid uuid, but got: %s", reqObj.Data.UserId))
			return
		}

		params := database.UpdateUserIsChirpyRedParams{
			IsChirpyRed: true,
			ID:          userId,
		}

		user, err := dbQueries.UpdateUserIsChirpyRed(r.Context(), params)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				hlp.RespondeWithJSONErr(w, http.StatusNotFound, fmt.Sprintf("Invalid data.user_id, expected existing uuid of user, but got: %s", userId.String()))
				return
			}
			log.Printf(`Failed to convert string uuid to uuid.UUID struct. Err: %s`, err.Error())
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		if !user.IsChirpyRed {
			log.Printf(`Failed to set string is_chirpy_red to true for user: %s`, user.ID.String())
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
