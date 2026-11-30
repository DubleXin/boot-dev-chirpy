package handlers

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"log"
	"net/http"
	"slices"
	"strings"
)

type validChirpRequest struct {
	Body string `json:"body"`
}
type validChirpResponse struct {
	CleanedBody string `json:"cleaned_body"`
}

func getBannedWords() []string {
	return []string{"kerfuffle", "sharbert", "fornax"}
}

func VallidChirpHandler(w http.ResponseWriter, r *http.Request) {
	var reqObj validChirpRequest

	if err := json.UnmarshalDecode(jsontext.NewDecoder(r.Body), &reqObj); err != nil {
		log.Printf(`Failed to decode request into valid "validChirpRequest" struct. Err: %s`, err.Error())
		RespondeWithJSONErr(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	if len(reqObj.Body) > 140 {
		RespondeWithJSONErr(w, http.StatusBadRequest, "Chirp is too long")
		return
	}

	RespondeWithJSON(w, http.StatusOK, validChirpResponse{
		CleanedBody: getValidatedBody(reqObj.Body),
	})
}

func getValidatedBody(old string) string {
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
