package auth

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

func GetBearerToken(headers http.Header) (string, error) {
	h := headers.Get("Authorization")
	if h == "" {
		return h, errors.New("Failed to get 'Authorization' header")
	}
	token := strings.Split(h, " ")
	if len(token) < 2 {
		return "", fmt.Errorf(`Invalid length of the parsed token, expected len(token) < 2, actual: %d`, len(token))
	}
	if token[0] != "Bearer" {
		return "", fmt.Errorf(`Invalid parsed token, expected token[0] == "Bearer", actual: %s`, token[0])
	}

	return token[1], nil
}
