package routes

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
	"github.com/zakaria-jaddad/master.dev.go/internal/api"
	"github.com/zakaria-jaddad/master.dev.go/internal/app"
	"github.com/zakaria-jaddad/master.dev.go/internal/middleware"
	"github.com/zakaria-jaddad/master.dev.go/internal/store"
)

type routeWorkoutStore struct{ store.WorkoutStore }

func (routeWorkoutStore) GetWorkouts() ([]store.Workout, error) {
	return []store.Workout{{ID: 1, Title: "Run"}}, nil
}

type routeUserStore struct{ store.UserStore }

func (routeUserStore) GetUserToken(scope, token string) (*store.User, error) {
	if scope == store.ScopeAuth && token == "valid" {
		return &store.User{ID: 1}, nil
	}
	return nil, nil
}

func TestSetupRoutes(t *testing.T) {
	logger := log.New(io.Discard, "", 0)
	validation := validator.New()
	users := routeUserStore{}
	a := &app.App{
		Logger:         logger,
		WorkoutHandler: api.NewWorkoutHandler(routeWorkoutStore{}, logger),
		UserHandler:    api.NewUserHandler(users, logger, validation),
		TokenHandler:   api.NewTokenHandler(nil, users, logger, validation),
		Middleware:     middleware.UserMiddleware{UserStore: users},
	}
	router := SetupRoutes(a)
	for _, tt := range []struct {
		name, method, path, body, auth string
		status                         int
		response                       string
	}{
		{"health", http.MethodGet, "/health", "", "", 200, "Status is available"},
		{"public list", http.MethodGet, "/workouts", "", "", 200, "Run"},
		{"invalid workout id", http.MethodGet, "/workouts/abc", "", "", 400, "invalid workout ID"},
		{"invalid bearer token", http.MethodGet, "/workouts", "", "Bearer invalid", 401, "invalid token"},
		{"anonymous create", http.MethodPost, "/workouts", `{}`, "", 401, "authenticated"},
		{"anonymous update", http.MethodPut, "/workouts/1", `{}`, "", 401, "authenticated"},
		{"anonymous delete", http.MethodDelete, "/workouts/1", "", "", 401, "authenticated"},
		{"authenticated create", http.MethodPost, "/workouts", "{", "Bearer valid", 400, "invalid request body"},
		{"authenticated update", http.MethodPut, "/workouts/abc", `{}`, "Bearer valid", 400, "invalid workout ID"},
		{"authenticated delete", http.MethodDelete, "/workouts/abc", "", "Bearer valid", 400, "invalid workout ID"},
		{"register", http.MethodPost, "/users", `{}`, "", 400, "validation failed"},
		{"token issuance", http.MethodPost, "/tokens/authentication", `{}`, "", 400, "validation failed"},
		{"unknown route", http.MethodGet, "/missing", "", "", 404, "404"},
		{"unsupported method", http.MethodPatch, "/workouts", "", "", 405, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			r.Header.Set("Authorization", tt.auth)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, r)
			require.Equal(t, tt.status, w.Code, w.Body.String())
			require.Contains(t, w.Body.String(), tt.response)
		})
	}
}
