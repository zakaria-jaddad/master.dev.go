package utils

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func ReadIDParam(r *http.Request) (int, error) {

	paramsWorkoutID := chi.URLParam(r, "id")
	if paramsWorkoutID == "" {
		return 0, errors.New("id parameter is missing")
	}

	workoutID, err := strconv.ParseInt(paramsWorkoutID, 10, 64)
	if err != nil {
		return 0, errors.New("invalid id parameter")
	}
	return int(workoutID), nil
}
