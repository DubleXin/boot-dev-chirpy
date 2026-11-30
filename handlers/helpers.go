package handlers

import (
	"encoding/json/v2"
	"net/http"
)

type responseError struct {
	Error string `json:"error"`
}

func RespondeWithJSON(w http.ResponseWriter, code int, payload interface{}) error {
	w.WriteHeader(code)
	w.Header().Set("Content-Type", "application/json")
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	w.Write(data)
	return nil
}

func RespondeWithJSONErr(w http.ResponseWriter, code int, msg string) error {
	return RespondeWithJSON(w, code, responseError{
		Error: msg,
	})
}
