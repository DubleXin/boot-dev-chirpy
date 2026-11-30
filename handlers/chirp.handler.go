package handlers

import (
	"database/sql"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/DubleXin/chirpy/internal/database"
	"github.com/google/uuid"
)

const ChirpIdKey = "chirp_id"

type createChirpRequest struct {
	Body   string    `json:"body"`
	UserId uuid.UUID `json:"user_id"`
}

type createChirpResponse struct {
	Chirp
}

type Chirp struct {
	Id         uuid.UUID `json:"id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdateddAt time.Time `json:"updated_at"`
	Body       string    `json:"body"`
	UserID     uuid.UUID `json:"user_id"`
}

func getBannedWords() []string {
	return []string{"kerfuffle", "sharbert", "fornax"}
}

func getValidateChirpdBody(old string) string {
	var b strings.Builder
	for item := range strings.SplitSeq(old, " ") {
		toAppend := item
		if slices.Contains(getBannedWords(), strings.ToLower(item)) {
			toAppend = "****"
		}
		b.WriteString(toAppend)
		b.WriteString(" ")
	}
	new := b.String()
	if len(new) == 0 {
		return old
	}

	return new[:len(new)-1]
}
func CreateChrirpHandler(dbQueries *database.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var reqObj createChirpRequest

		if err := json.UnmarshalDecode(jsontext.NewDecoder(r.Body), &reqObj); err != nil {
			log.Printf(`Failed to decode request into valid "createChirpRequest" struct. Err: %s`, err.Error())
			RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		if len(reqObj.Body) > 140 {
			RespondeWithJSONErr(w, http.StatusBadRequest, "Chirp is too long")
			return
		}

		if (reqObj.UserId == uuid.UUID{}) {
			RespondeWithJSONErr(w, http.StatusBadRequest, "Invalid user UUID")
		}

		_, err := dbQueries.GetUserByUUID(r.Context(), reqObj.UserId)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				RespondeWithJSONErr(w, http.StatusBadRequest, "Invalid user UUID")
				return
			}
			RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		params := database.CreateChirpParams{
			Body:   reqObj.Body,
			UserID: reqObj.UserId,
		}

		chirp, err := dbQueries.CreateChirp(r.Context(), params)
		if err != nil {
			log.Printf(`Failed to create new chirp for userId: %s. Err: %s`, reqObj.UserId.String(), err.Error())
			RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		RespondeWithJSON(w, http.StatusCreated, createChirpResponse{
			Id:         chirp.ID,
			CreatedAt:  chirp.CreatedAt,
			UpdateddAt: chirp.UpdatedAt,
			Body:       getValidateChirpdBody(chirp.Body),
			UserID:     chirp.UserID,
		})
	}
}

func GetAllChirpsHandler(dbQueries *database.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chirps, err := dbQueries.GetAllChirps(r.Context())
		if err != nil {
			log.Printf(`Failed to get all chirps. Err: %s`, err.Error())
			RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}
		jsonChirps := make([]Chirp, len(chirps))
		for i, chirp := range chirps {
			jsonChirps[i] = Chirp{
				Id:         chirp.ID,
				CreatedAt:  chirp.CreatedAt,
				UpdateddAt: chirp.UpdatedAt,
				Body:       chirp.Body,
				UserID:     chirp.UserID,
			}
		}
		RespondeWithJSON(w, http.StatusOK, jsonChirps)
	}
}

type GetChirpResponse struct {
	Chirp
}

func GetChirpByUUIDHandler(dbQueries *database.Queries) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		chripId := r.PathValue(ChirpIdKey)
		if chripId == "" {
			RespondeWithJSONErr(w, http.StatusBadRequest, "Invalid chirp_id path param, expected not empty value")
			return
		}
		chripUUID, err := uuid.Parse(chripId)
		if err != nil {
			RespondeWithJSONErr(w, http.StatusBadRequest, fmt.Sprintf("Invalid chirp_id path param, expected valid uuid, but got: %s", chripId))
			return
		}

		chirp, err := dbQueries.GetChirpByUUID(r.Context(), chripUUID)
		if errors.Is(err, sql.ErrNoRows) {
			RespondeWithJSONErr(w, http.StatusNotFound, fmt.Sprintf("Invalid chirp_id path param, expected existing chirp uuid, but got: %s", chripId))
			return
		}

		RespondeWithJSON(w, http.StatusOK, GetChirpResponse{
			Id:         chirp.ID,
			CreatedAt:  chirp.CreatedAt,
			UpdateddAt: chirp.UpdatedAt,
			Body:       chirp.Body,
			UserID:     chirp.UserID,
		})
	}
}
