package api

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
	"github.com/zakaria-jaddad/master.dev.go/internal/store"
)

func TestHandleRegisterUser(t *testing.T) {
	valid := `{"username":"alice","email":"alice@example.com","password":"password123","bio":"hello"}`
	for _, tt := range []struct {
		name, body string
		err        error
		status     int
		response   string
	}{
		{"valid", valid, nil, 201, "alice"},
		{"bad JSON", "{", nil, 400, "invalid request body"},
		{"missing fields", `{}`, nil, 400, "validation failed"},
		{"invalid email", `{"username":"alice","email":"invalid","password":"password123"}`, nil, 400, "validation failed"},
		{"short password", `{"username":"alice","email":"alice@example.com","password":"123"}`, nil, 400, "validation failed"},
		{"long username", `{"username":"` + strings.Repeat("a", 31) + `","email":"alice@example.com","password":"password123"}`, nil, 400, "validation failed"},
		{"long bio", `{"username":"alice","email":"alice@example.com","password":"password123","bio":"` + strings.Repeat("a", 501) + `"}`, nil, 400, "validation failed"},
		{"password hash failure", `{"username":"alice","email":"alice@example.com","password":"` + strings.Repeat("a", 73) + `"}`, nil, 500, "failed to create user"},
		{"store failure", valid, errors.New("duplicate"), 500, "failed to create user"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			h := NewUserHandler(userStub{create: func(u *store.User) (*store.User, error) {
				called = true
				require.Equal(t, "alice", u.Username)
				require.Equal(t, "alice@example.com", u.Email)
				require.Equal(t, "hello", u.Bio)
				ok, err := u.Password.ComparePassword("password123")
				require.NoError(t, err)
				require.True(t, ok)
				u.ID = 1
				return u, tt.err
			}}, testLogger(), validator.New())
			checkResponse(t, h.HandleRegisterUser, request(http.MethodPost, tt.body, "", "", nil), tt.status, tt.response)
			require.Equal(t, tt.status == 201 || tt.err != nil, called)
		})
	}
}

func TestHandleGetUsers(t *testing.T) {
	for _, tt := range []struct {
		name     string
		users    []store.User
		err      error
		status   int
		response string
	}{
		{"success", []store.User{{ID: 1, Username: "alice"}}, nil, 200, "alice"},
		{"empty", nil, nil, 200, "users"},
		{"store failure", nil, errors.New("db"), 500, "failed to fetch users"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := NewUserHandler(userStub{list: func() ([]store.User, error) { return tt.users, tt.err }}, testLogger(), validator.New())
			checkResponse(t, h.HandleGetUsers, request(http.MethodGet, "", "", "", nil), tt.status, tt.response)
		})
	}
}

func TestHandleGetUserByUsername(t *testing.T) {
	for _, tt := range []struct {
		name, username string
		user           *store.User
		err            error
		status         int
		response       string
	}{
		{"success", "alice", &store.User{ID: 1, Username: "alice"}, nil, 200, "alice"},
		{"missing parameter", "", nil, nil, 400, "username parameter is missing"},
		{"missing user", "alice", nil, nil, 404, "user not found"},
		{"store failure", "alice", nil, errors.New("db"), 404, "failed to fetch the user"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := NewUserHandler(userStub{get: func(username string) (*store.User, error) {
				require.Equal(t, "alice", username)
				return tt.user, tt.err
			}}, testLogger(), validator.New())
			checkResponse(t, h.HandleGetUserByUsername, request(http.MethodGet, "", "username", tt.username, nil), tt.status, tt.response)
		})
	}
}
