package store

import (
	"database/sql"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPassword(t *testing.T) {
	for _, tt := range []struct {
		name, password string
		fail           bool
	}{
		{"valid", "secure-password", false},
		{"bcrypt maximum", strings.Repeat("a", 72), false},
		{"too long", strings.Repeat("a", 73), true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var p password
			err := p.SetPassword(tt.password)
			if tt.fail {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.NotEqual(t, []byte(tt.password), p.hash)
			for _, candidate := range []struct {
				value string
				match bool
			}{{tt.password, true}, {"wrong password", false}} {
				match, err := p.ComparePassword(candidate.value)
				require.NoError(t, err)
				require.Equal(t, candidate.match, match)
			}
		})
	}
	t.Run("invalid hash", func(t *testing.T) {
		p := password{hash: []byte("invalid")}
		match, err := p.ComparePassword("password")
		require.Error(t, err)
		require.False(t, match)
	})
}

func TestAnonymousUser(t *testing.T) {
	for _, tt := range []struct {
		name string
		user *User
		want bool
	}{
		{"sentinel", AnonymousUser, true}, {"regular", &User{ID: 1}, false}, {"empty user", &User{}, false},
	} {
		t.Run(tt.name, func(t *testing.T) { require.Equal(t, tt.want, tt.user.IsAnanymous()) })
	}
}

func TestUserStore(t *testing.T) {
	for _, tt := range []struct {
		name string
		run  func(*testing.T, *sql.DB, *PostgresUserStore)
	}{
		{"empty list", func(t *testing.T, db *sql.DB, users *PostgresUserStore) {
			got, err := users.GetUsers()
			require.NoError(t, err)
			require.Empty(t, got)
		}},
		{"create and retrieve hashed password", func(t *testing.T, db *sql.DB, users *PostgresUserStore) {
			input := &User{Username: "alice", Email: "alice@example.com", Bio: "hello"}
			require.NoError(t, input.Password.SetPassword("password123"))
			created, err := users.CreateUser(input)
			require.NoError(t, err)
			require.Positive(t, created.ID)
			require.Equal(t, input.Username, created.Username)
			require.NotEmpty(t, created.CreatedAt)
			require.NotEmpty(t, created.UpdatedAt)
			got, err := users.GetUserByUsername("alice")
			require.NoError(t, err)
			require.Equal(t, created.ID, got.ID)
			require.Equal(t, input.Email, got.Email)
			require.Equal(t, input.Bio, got.Bio)
			match, err := got.Password.ComparePassword("password123")
			require.NoError(t, err)
			require.True(t, match)
			encoded, err := json.Marshal(got)
			require.NoError(t, err)
			require.NotContains(t, string(encoded), "password")
		}},
		{"duplicate username and email", func(t *testing.T, db *sql.DB, users *PostgresUserStore) {
			seedUser(t, db, "alice")
			for _, user := range []*User{{Username: "alice", Email: "other@example.com"}, {Username: "other", Email: "alice@example.com"}} {
				user.Password.hash = []byte("fixture")
				_, err := users.CreateUser(user)
				require.Error(t, err)
			}
		}},
		{"missing username", func(t *testing.T, db *sql.DB, users *PostgresUserStore) {
			got, err := users.GetUserByUsername("missing")
			require.NoError(t, err)
			require.Nil(t, got)
		}},
		{"list users", func(t *testing.T, db *sql.DB, users *PostgresUserStore) {
			seedUser(t, db, "alice")
			seedUser(t, db, "bob")
			got, err := users.GetUsers()
			require.NoError(t, err)
			require.Len(t, got, 2)
			require.ElementsMatch(t, []string{"alice", "bob"}, []string{got[0].Username, got[1].Username})
		}},
		{"update user", func(t *testing.T, db *sql.DB, users *PostgresUserStore) {
			seedUser(t, db, "alice")
			user, err := users.GetUserByUsername("alice")
			require.NoError(t, err)
			user.Username = "alice-new"
			user.Email = "alice-new@example.com"
			user.Bio = "updated"
			require.NoError(t, users.UpdateUser(user))
			got, err := users.GetUserByUsername(user.Username)
			require.NoError(t, err)
			require.Equal(t, user.ID, got.ID)
			require.Equal(t, user.Email, got.Email)
			require.Equal(t, user.Bio, got.Bio)
			old, err := users.GetUserByUsername("alice")
			require.NoError(t, err)
			require.Nil(t, old)
		}},
		{"update missing user", func(t *testing.T, db *sql.DB, users *PostgresUserStore) {
			require.ErrorIs(t, users.UpdateUser(&User{ID: -1, Username: "missing", Email: "missing@example.com"}), sql.ErrNoRows)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			db := SetupTestDB(t)
			tt.run(t, db, NewPostgresUserStore(db))
		})
	}
}
