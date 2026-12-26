package store

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGenerateToken(t *testing.T) {
	for _, tt := range []struct {
		name  string
		ttl   time.Duration
		scope string
	}{
		{"authentication", time.Hour, ScopeAuth}, {"expired", -time.Hour, ScopeAuth}, {"other scope", time.Minute, "reset"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			token, err := generateToken(42, tt.ttl, tt.scope)
			require.NoError(t, err)
			require.Equal(t, 42, token.UserID)
			require.Equal(t, tt.scope, token.Scope)
			require.WithinDuration(t, start.Add(tt.ttl), token.Expiry, time.Second)
			raw, err := base64.RawStdEncoding.DecodeString(token.PlainText)
			require.NoError(t, err)
			require.Len(t, raw, 32)
			hash := sha256.Sum256([]byte(token.PlainText))
			require.Equal(t, hash[:], token.Hash)
			second, err := generateToken(42, tt.ttl, tt.scope)
			require.NoError(t, err)
			require.NotEqual(t, token.PlainText, second.PlainText)
			encoded, err := json.Marshal(token)
			require.NoError(t, err)
			var response map[string]any
			require.NoError(t, json.Unmarshal(encoded, &response))
			require.Len(t, response, 2)
			require.Equal(t, token.PlainText, response["token"])
		})
	}
}

func TestTokenStore(t *testing.T) {
	db := SetupTestDB(t)
	user := seedUser(t, db, "token-owner")
	other := seedUser(t, db, "other-owner")
	tokens := NewPostgresTokenStore(db)
	users := NewPostgresUserStore(db)
	valid, err := tokens.CreateNewToken(user.ID, time.Hour, ScopeAuth)
	require.NoError(t, err)
	expired, err := tokens.CreateNewToken(user.ID, -time.Hour, ScopeAuth)
	require.NoError(t, err)
	otherScope, err := tokens.CreateNewToken(user.ID, time.Hour, "reset")
	require.NoError(t, err)
	for _, tt := range []struct {
		name, plaintext, scope string
		wantID                 int
	}{
		{"valid", valid.PlainText, ScopeAuth, user.ID},
		{"expired", expired.PlainText, ScopeAuth, 0},
		{"wrong scope", otherScope.PlainText, ScopeAuth, 0},
		{"missing", "missing", ScopeAuth, 0},
		{"other scope", otherScope.PlainText, "reset", user.ID},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := users.GetUserToken(tt.scope, tt.plaintext)
			require.NoError(t, err)
			if tt.wantID == 0 {
				require.Nil(t, got)
				return
			}
			require.Equal(t, tt.wantID, got.ID)
		})
	}
	for _, tt := range []struct {
		name      string
		userID    int
		duplicate bool
		fail      bool
	}{
		{"insert new token", user.ID, false, false},
		{"duplicate hash", user.ID, true, true},
		{"unknown owner", -1, false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			token, err := generateToken(tt.userID, time.Hour, ScopeAuth)
			require.NoError(t, err)
			if tt.duplicate {
				token = valid
			}
			err = tokens.Insert(token)
			if tt.fail {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
	t.Run("invalid owner create", func(t *testing.T) {
		_, err := tokens.CreateNewToken(-1, time.Hour, ScopeAuth)
		require.Error(t, err)
	})
	for _, tt := range []struct {
		name  string
		id    int
		scope string
	}{
		{"delete authentication tokens", user.ID, ScopeAuth},
		{"delete other user tokens", other.ID, ScopeAuth},
		{"delete reset tokens", user.ID, "reset"},
		{"no matching tokens", -1, ScopeAuth},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// Insert fresh tokens for every deletion case.
			var fixtures []*Token
			for _, id := range []int{user.ID, other.ID} {
				for _, scope := range []string{ScopeAuth, "reset"} {
					token, err := tokens.CreateNewToken(id, time.Hour, scope)
					require.NoError(t, err)
					fixtures = append(fixtures, token)
				}
			}
			require.NoError(t, tokens.DeleteAllUserTokens(tt.id, tt.scope))
			for _, token := range fixtures {
				got, err := users.GetUserToken(token.Scope, token.PlainText)
				require.NoError(t, err)
				if token.UserID == tt.id && token.Scope == tt.scope {
					require.Nil(t, got)
				} else {
					require.NotNil(t, got)
					require.Equal(t, token.UserID, got.ID)
				}
			}
		})
	}
}
