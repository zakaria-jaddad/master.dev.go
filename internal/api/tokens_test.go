package api

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
	"github.com/zakaria-jaddad/master.dev.go/internal/store"
)

func TestHandleCreateToken(t *testing.T) {
	user := &store.User{ID: 7, Username: "alice"}
	require.NoError(t, user.Password.SetPassword("password123"))
	valid := `{"username":"alice","password":"password123"}`
	for _, tt := range []struct {
		name, body          string
		user                *store.User
		lookupErr, tokenErr error
		status              int
		response            string
	}{
		{"success", valid, user, nil, nil, 201, "test-token"},
		{"bad JSON", "{", nil, nil, nil, 400, "invalid request body"},
		{"validation failure", `{"username":"a","password":"x"}`, nil, nil, nil, 400, "validation failed"},
		{"missing user", valid, nil, nil, nil, 401, "invalid username or password"},
		{"lookup failure", valid, nil, errors.New("db"), nil, 401, "invalid username or password"},
		{"wrong password", `{"username":"alice","password":"wrong-password"}`, user, nil, nil, 401, "invalid username or password"},
		{"invalid password hash", valid, &store.User{ID: 7}, nil, nil, 401, "invalid username or password"},
		{"token store failure", valid, user, nil, errors.New("db"), 500, "failed to create token"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			issued := false
			h := NewTokenHandler(tokenStub{create: func(id int, ttl time.Duration, scope string) (*store.Token, error) {
				issued = true
				require.Equal(t, 7, id)
				require.Equal(t, 24*time.Hour, ttl)
				require.Equal(t, store.ScopeAuth, scope)
				return &store.Token{PlainText: "test-token"}, tt.tokenErr
			}}, userStub{get: func(username string) (*store.User, error) {
				require.Equal(t, "alice", username)
				return tt.user, tt.lookupErr
			}}, testLogger(), validator.New())
			checkResponse(t, h.HandleCreateToken, request(http.MethodPost, tt.body, "", "", nil), tt.status, tt.response)
			require.Equal(t, tt.status == 201 || tt.tokenErr != nil, issued)
		})
	}
}
