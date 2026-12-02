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

	hlp "github.com/DubleXin/chirpy/handlers/helpers"
	"github.com/DubleXin/chirpy/internal/auth"
	"github.com/DubleXin/chirpy/internal/database"
	"github.com/google/uuid"
)

const ChirpIdKey = "chirp_id"

type createChirpRequest struct {
	Body string `json:"body"`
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
func CreateChrirpHandler(dbQueries *database.Queries, jwtSecret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var reqObj createChirpRequest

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
		if err := json.UnmarshalDecode(jsontext.NewDecoder(r.Body), &reqObj); err != nil {
			log.Printf(`Failed to decode request into valid "createChirpRequest" struct. Err: %s`, err.Error())
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		if len(reqObj.Body) > 140 {
			hlp.RespondeWithJSONErr(w, http.StatusBadRequest, "Chirp is too long")
			return
		}

		if userId == uuid.Nil {
			hlp.RespondeWithJSONErr(w, http.StatusBadRequest, "Invalid user UUID")
		}

		_, err = dbQueries.GetUserByUUID(r.Context(), userId)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				hlp.RespondeWithJSONErr(w, http.StatusBadRequest, "Invalid user UUID")
				return
			}
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		params := database.CreateChirpParams{
			Body:   reqObj.Body,
			UserID: userId,
		}

		chirp, err := dbQueries.CreateChirp(r.Context(), params)
		if err != nil {
			log.Printf(`Failed to create new chirp for userId: %s. Err: %s`, userId.String(), err.Error())
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		hlp.RespondeWithJSON(w, http.StatusCreated, createChirpResponse{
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

		authorQuery := r.URL.Query().Get("author_id")
		var chirps []database.Chirp
		var err error
		if authorQuery == "" {
			chirps, err = dbQueries.GetAllChirps(r.Context())
			if err != nil {
				log.Printf(`Failed to get all chirps. Err: %s`, err.Error())
				hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
				return
			}
		} else {
			authorId, err := uuid.Parse(authorQuery)
			if err != nil {
				hlp.RespondeWithJSONErr(w, http.StatusBadRequest, fmt.Sprintf("Invalid author_id path param, expected valid uuid, but got: %s", authorQuery))
				return
			}
			chirps, err = dbQueries.GetAllChirpsByUserUUID(r.Context(), authorId)
		}

		if r.URL.Query().Get("sort") == "desc" {
			for left, right := 0, len(chirps)-1; left < right; left, right = left+1, right-1 {
				chirps[left], chirps[right] = chirps[right], chirps[left]
			}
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
		hlp.RespondeWithJSON(w, http.StatusOK, jsonChirps)
	}
}

type GetChirpResponse struct {
	Chirp
}

func GetChirpByUUIDHandler(dbQueries *database.Queries) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		chripId := r.PathValue(ChirpIdKey)
		if chripId == "" {
			hlp.RespondeWithJSONErr(w, http.StatusBadRequest, "Invalid chirp_id path param, expected not empty value")
			return
		}
		chripUUID, err := uuid.Parse(chripId)
		if err != nil {
			hlp.RespondeWithJSONErr(w, http.StatusBadRequest, fmt.Sprintf("Invalid chirp_id path param, expected valid uuid, but got: %s", chripId))
			return
		}

		chirp, err := dbQueries.GetChirpByUUID(r.Context(), chripUUID)
		if errors.Is(err, sql.ErrNoRows) {
			hlp.RespondeWithJSONErr(w, http.StatusNotFound, fmt.Sprintf("Invalid chirp_id path param, expected existing chirp uuid, but got: %s", chripId))
			return
		}

		hlp.RespondeWithJSON(w, http.StatusOK, GetChirpResponse{
			Id:         chirp.ID,
			CreatedAt:  chirp.CreatedAt,
			UpdateddAt: chirp.UpdatedAt,
			Body:       chirp.Body,
			UserID:     chirp.UserID,
		})
	}
}

func DeleteChirpByUUID(dbQueries *database.Queries, jwtSecret string) http.HandlerFunc {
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

		chripId := r.PathValue(ChirpIdKey)
		if chripId == "" {
			hlp.RespondeWithJSONErr(w, http.StatusBadRequest, "Invalid chirp_id path param, expected not empty value")
			return
		}
		chripUUID, err := uuid.Parse(chripId)
		if err != nil {
			hlp.RespondeWithJSONErr(w, http.StatusBadRequest, fmt.Sprintf("Invalid chirp_id path param, expected valid uuid, but got: %s", chripId))
			return
		}

		chirp, err := dbQueries.GetChirpByUUID(r.Context(), chripUUID)
		if errors.Is(err, sql.ErrNoRows) {
			hlp.RespondeWithJSONErr(w, http.StatusNotFound, fmt.Sprintf("Invalid chirp_id path param, expected existing chirp uuid, but got: %s", chripId))
			return
		}

		if chirp.UserID != userId {
			hlp.RespondeWithJSONErr(w, http.StatusForbidden, "Unauthorized")
			return
		}

		err = dbQueries.DeleteChirpByUUID(r.Context(), chripUUID)
		if err != nil {
			log.Printf(`Failed to delete chirp by uuid, uuid: "%s". Err: %s`, chripId, err.Error())
			hlp.RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
