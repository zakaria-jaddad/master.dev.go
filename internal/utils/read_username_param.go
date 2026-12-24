package utils

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func ReadUsernameParam(r *http.Request) (string, error) {

	usernameParam := chi.URLParam(r, "username")
	if usernameParam == "" {
		return "", errors.New("username parameter is missing")
	}

	return usernameParam, nil
}
