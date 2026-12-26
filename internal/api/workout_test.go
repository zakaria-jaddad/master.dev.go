package api

import (
	"database/sql"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/zakaria-jaddad/master.dev.go/internal/store"
)

func TestHandleGetWorkouts(t *testing.T) {
	for _, tt := range []struct {
		name     string
		workouts []store.Workout
		err      error
		status   int
		body     string
	}{
		{"success", []store.Workout{{ID: 1, Title: "Run"}}, nil, 200, "Run"},
		{"empty", nil, nil, 200, "workouts"},
		{"store failure", nil, errors.New("database"), 500, "failed to fetch workouts"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := NewWorkoutHandler(workoutStub{list: func() ([]store.Workout, error) { return tt.workouts, tt.err }}, testLogger())
			checkResponse(t, h.HandleGetWokouts, request(http.MethodGet, "", "", "", nil), tt.status, tt.body)
		})
	}
}

func TestHandleGetWorkoutByID(t *testing.T) {
	for _, tt := range []struct {
		name, id string
		workout  *store.Workout
		err      error
		status   int
		body     string
	}{
		{"success", "1", &store.Workout{ID: 1, Title: "Run"}, nil, 200, "Run"},
		{"invalid", "abc", nil, nil, 400, "invalid workout ID"},
		{"missing id", "", nil, nil, 400, "invalid workout ID"},
		{"missing workout", "1", nil, nil, 404, "workout not found"},
		{"store failure", "1", nil, errors.New("database"), 404, "failed to fetch the workout"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := NewWorkoutHandler(workoutStub{get: func(id int) (*store.Workout, error) { require.Equal(t, 1, id); return tt.workout, tt.err }}, testLogger())
			checkResponse(t, h.HandleGetWorkoutByID, request(http.MethodGet, "", "id", tt.id, nil), tt.status, tt.body)
		})
	}
}

func TestHandleCreateWorkout(t *testing.T) {
	owner := &store.User{ID: 7}
	for _, tt := range []struct {
		name, body string
		user       *store.User
		err        error
		status     int
		response   string
	}{
		{"success ignores supplied owner", `{"title":"Run","user_id":99}`, owner, nil, 201, "Run"},
		{"malformed JSON", "{", owner, nil, 400, "invalid request body"},
		{"missing user", `{}`, nil, nil, 401, "unauthorized"},
		{"anonymous", `{}`, store.AnonymousUser, nil, 401, "unauthorized"},
		{"store failure", `{}`, owner, errors.New("database"), 500, "failed to create workout"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			h := NewWorkoutHandler(workoutStub{create: func(w *store.Workout) (*store.Workout, error) {
				called = true
				require.Equal(t, owner.ID, w.UserID)
				w.ID = 1
				return w, tt.err
			}}, testLogger())
			checkResponse(t, h.HandleCreateWorkout, request(http.MethodPost, tt.body, "", "", tt.user), tt.status, tt.response)
			require.Equal(t, tt.status == 201 || tt.status == 500, called)
		})
	}
}

func TestHandleUpdateWorkout(t *testing.T) {
	owner := &store.User{ID: 7}
	for _, tt := range []struct {
		name, id, body              string
		user                        *store.User
		missing                     bool
		getErr, ownerErr, updateErr error
		ownerID                     int
		status                      int
		response                    string
	}{
		{name: "update all fields", id: "1", body: `{"title":"New","description":"Changed","duration_minutes":45,"calories_burned":0,"entries":[]}`, user: owner, ownerID: 7, status: 200, response: "New"},
		{name: "partial update", id: "1", body: `{"title":"New"}`, user: owner, ownerID: 7, status: 200, response: "New"},
		{name: "invalid id", id: "x", user: owner, status: 400, response: "invalid workout ID"},
		{name: "missing workout", id: "1", body: `{}`, user: owner, missing: true, status: 404, response: "workout not found"},
		{name: "lookup error", id: "1", body: `{}`, user: owner, getErr: errors.New("db"), status: 404, response: "failed to fetch the workout"},
		{name: "bad JSON", id: "1", body: "{", user: owner, status: 400, response: "invalid request body"},
		{name: "anonymous", id: "1", body: `{}`, user: store.AnonymousUser, status: 401, response: "unauthorized"},
		{name: "missing user", id: "1", body: `{}`, status: 401, response: "unauthorized"},
		{name: "non-owner", id: "1", body: `{}`, user: &store.User{ID: 8}, ownerID: 7, status: 401, response: "unauthorized"},
		{name: "owner missing", id: "1", body: `{}`, user: owner, ownerErr: sql.ErrNoRows, status: 404, response: "workout not found"},
		{name: "owner failure", id: "1", body: `{}`, user: owner, ownerErr: errors.New("db"), status: 500, response: "failed to fetch workout owner"},
		{name: "owner mismatch", id: "1", body: `{}`, user: owner, ownerID: 8, status: 401, response: "unauthorized"},
		{name: "update failure", id: "1", body: `{}`, user: owner, ownerID: 7, updateErr: errors.New("db"), status: 500, response: "failed to update workout"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			updated := false
			h := NewWorkoutHandler(workoutStub{
				get: func(id int) (*store.Workout, error) {
					require.Equal(t, 1, id)
					if tt.missing {
						return nil, nil
					}
					return &store.Workout{ID: 1, UserID: 7, Title: "Old", Description: "Original", DurationMinutes: 30, CaloriesBurned: 100, Entries: []store.WorkoutEntry{{ExerciseName: "Run"}}}, tt.getErr
				},
				owner: func(id int) (int, error) { require.Equal(t, 1, id); return tt.ownerID, tt.ownerErr },
				update: func(w *store.Workout) error {
					updated = true
					require.Equal(t, 7, w.UserID)
					if tt.name == "update all fields" {
						require.Equal(t, "New", w.Title)
						require.Equal(t, "Changed", w.Description)
						require.Equal(t, 45, w.DurationMinutes)
						require.Zero(t, w.CaloriesBurned)
						require.Empty(t, w.Entries)
					}
					if tt.name == "partial update" {
						require.Equal(t, "New", w.Title)
						require.Equal(t, "Original", w.Description)
						require.Len(t, w.Entries, 1)
					}
					return tt.updateErr
				},
			}, testLogger())
			checkResponse(t, h.HandleUpdateWorkout, request(http.MethodPut, tt.body, "id", tt.id, tt.user), tt.status, tt.response)
			require.Equal(t, tt.status == 200 || tt.updateErr != nil, updated)
		})
	}
}

func TestHandleDeleteWorkout(t *testing.T) {
	owner := &store.User{ID: 7}
	for _, tt := range []struct {
		name, id            string
		user                *store.User
		ownerID             int
		ownerErr, deleteErr error
		status              int
		body                string
	}{
		{"success", "1", owner, 7, nil, nil, 204, ""},
		{"bad id", "x", owner, 0, nil, nil, 400, "invalid workout ID"},
		{"anonymous", "1", store.AnonymousUser, 0, nil, nil, 401, "unauthorized"},
		{"missing user", "1", nil, 0, nil, nil, 401, "unauthorized"},
		{"non-owner", "1", owner, 8, nil, nil, 401, "unauthorized"},
		{"missing workout", "1", owner, 0, sql.ErrNoRows, nil, 404, "workout not found"},
		{"owner failure", "1", owner, 0, errors.New("db"), nil, 500, "failed to fetch workout owner"},
		{"delete failure", "1", owner, 7, nil, errors.New("db"), 500, "failed to delete workout"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			deleted := false
			h := NewWorkoutHandler(workoutStub{
				owner:  func(id int) (int, error) { require.Equal(t, 1, id); return tt.ownerID, tt.ownerErr },
				remove: func(id int) error { deleted = true; require.Equal(t, 1, id); return tt.deleteErr },
			}, testLogger())
			checkResponse(t, h.HandleDeleteWorkout, request(http.MethodDelete, "", "id", tt.id, tt.user), tt.status, tt.body)
			require.Equal(t, tt.status == 204 || tt.deleteErr != nil, deleted)
		})
	}
}
