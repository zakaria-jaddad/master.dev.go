package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/zakaria-jaddad/master.dev.go/internal/store"
)

type tokenUserStore struct {
	store.UserStore
	get func(string, string) (*store.User, error)
}

func (s tokenUserStore) GetUserToken(scope, token string) (*store.User, error) {
	return s.get(scope, token)
}

func TestUserContext(t *testing.T) {
	user := &store.User{ID: 1}
	for _, tt := range []struct {
		name string
		set  func(*http.Request) *http.Request
		want *store.User
	}{
		{"authenticated", func(r *http.Request) *http.Request { return SetUser(r, user) }, user},
		{"anonymous", func(r *http.Request) *http.Request { return SetUser(r, store.AnonymousUser) }, store.AnonymousUser},
		{"nil user", func(r *http.Request) *http.Request { return SetUser(r, nil) }, nil},
		{"absent", func(r *http.Request) *http.Request { return r }, nil},
		{"wrong type", func(r *http.Request) *http.Request {
			return r.WithContext(context.WithValue(r.Context(), UserContextKey, "user"))
		}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, GetUser(tt.set(httptest.NewRequest(http.MethodGet, "/", nil))))
		})
	}
}

func TestAuthenticate(t *testing.T) {
	user := &store.User{ID: 1}
	for _, tt := range []struct {
		name, header string
		lookup       bool
		user         *store.User
		err          error
		status       int
		nextUser     *store.User
	}{
		{"no header", "", false, nil, nil, 200, store.AnonymousUser},
		{"valid token", "Bearer valid", true, user, nil, 200, user},
		{"bad scheme", "Basic valid", false, nil, nil, 401, nil},
		{"missing token", "Bearer", false, nil, nil, 401, nil},
		{"extra fields", "Bearer valid extra", false, nil, nil, 401, nil},
		{"unknown token", "Bearer valid", true, nil, nil, 401, nil},
		{"store error", "Bearer valid", true, nil, errors.New("db"), 401, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			lookedUp := false
			called := false
			m := UserMiddleware{UserStore: tokenUserStore{get: func(scope, token string) (*store.User, error) {
				lookedUp = true
				require.Equal(t, store.ScopeAuth, scope)
				require.Equal(t, "valid", token)
				return tt.user, tt.err
			}}}
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Header.Set("Authorization", tt.header)
			w := httptest.NewRecorder()
			m.Authenticate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				require.Same(t, tt.nextUser, GetUser(r))
				w.WriteHeader(200)
			})).ServeHTTP(w, r)
			require.Equal(t, tt.status, w.Code)
			require.Equal(t, tt.lookup, lookedUp)
			require.Equal(t, tt.status == 200, called)
			require.Contains(t, w.Header().Values("Vary"), "Authorization")
			if tt.status == 401 {
				require.Contains(t, w.Body.String(), "error")
			}
		})
	}
}

func TestRequireAuthenticatedUser(t *testing.T) {
	for _, tt := range []struct {
		name   string
		user   *store.User
		status int
	}{
		{"authenticated", &store.User{ID: 1}, 200}, {"missing", nil, 401}, {"anonymous", store.AnonymousUser, 401},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := UserMiddleware{}
			called := false
			r := SetUser(httptest.NewRequest(http.MethodGet, "/", nil), tt.user)
			w := httptest.NewRecorder()
			m.RequireAuthenticatedUser(func(w http.ResponseWriter, r *http.Request) { called = true; w.WriteHeader(200) }).ServeHTTP(w, r)
			require.Equal(t, tt.status, w.Code)
			require.Equal(t, tt.status == 200, called)
		})
	}
}
