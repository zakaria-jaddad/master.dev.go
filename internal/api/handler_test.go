package api

import (
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"github.com/zakaria-jaddad/master.dev.go/internal/middleware"
	"github.com/zakaria-jaddad/master.dev.go/internal/store"
)

type workoutStub struct {
	store.WorkoutStore
	create func(*store.Workout) (*store.Workout, error)
	get    func(int) (*store.Workout, error)
	list   func() ([]store.Workout, error)
	update func(*store.Workout) error
	owner  func(int) (int, error)
	remove func(int) error
}

func (s workoutStub) CreateWorkout(w *store.Workout) (*store.Workout, error) { return s.create(w) }
func (s workoutStub) GetWorkoutByID(id int) (*store.Workout, error)          { return s.get(id) }
func (s workoutStub) GetWorkouts() ([]store.Workout, error)                  { return s.list() }
func (s workoutStub) UpdateWorkout(w *store.Workout) error                   { return s.update(w) }
func (s workoutStub) GetWorkoutOwner(id int) (int, error)                    { return s.owner(id) }
func (s workoutStub) DeleteWorkout(id int) error                             { return s.remove(id) }

type userStub struct {
	store.UserStore
	create func(*store.User) (*store.User, error)
	get    func(string) (*store.User, error)
	list   func() ([]store.User, error)
}

func (s userStub) CreateUser(u *store.User) (*store.User, error)          { return s.create(u) }
func (s userStub) GetUserByUsername(username string) (*store.User, error) { return s.get(username) }
func (s userStub) GetUsers() ([]store.User, error)                        { return s.list() }

type tokenStub struct {
	store.TokenStore
	create func(int, time.Duration, string) (*store.Token, error)
}

func (s tokenStub) CreateNewToken(id int, ttl time.Duration, scope string) (*store.Token, error) {
	return s.create(id, ttl, scope)
}

func testLogger() *log.Logger { return log.New(io.Discard, "", 0) }

func request(method, body, param, value string, user *store.User) *http.Request {
	r := httptest.NewRequest(method, "/", strings.NewReader(body))
	if param != "" {
		ctx := chi.NewRouteContext()
		ctx.URLParams.Add(param, value)
		r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, ctx))
	}
	if user != nil {
		r = middleware.SetUser(r, user)
	}
	return r
}

func checkResponse(t *testing.T, handler http.HandlerFunc, r *http.Request, status int, bodyPart string) {
	t.Helper()
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	require.Equal(t, status, w.Code, w.Body.String())
	if status == http.StatusNoContent {
		require.Empty(t, w.Body.String())
		return
	}
	require.Equal(t, "application/json", w.Header().Get("Content-Type"))
	require.Contains(t, w.Body.String(), bodyPart)
}
