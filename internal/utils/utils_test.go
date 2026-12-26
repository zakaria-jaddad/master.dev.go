package utils

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

func paramRequest(key, value string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	ctx := chi.NewRouteContext()
	ctx.URLParams.Add(key, value)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, ctx))
}

func TestReadIDParam(t *testing.T) {
	for _, tt := range []struct {
		name, value string
		want        int
		fail        bool
	}{
		{"valid", "42", 42, false}, {"missing", "", 0, true}, {"non-numeric", "abc", 0, true}, {"decimal", "1.5", 0, true}, {"overflow", "9223372036854775808", 0, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ReadIDParam(paramRequest("id", tt.value))
			if tt.fail {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tt.want, got)
		})
	}
}
func TestReadUsernameParam(t *testing.T) {
	for _, tt := range []struct {
		name, value string
		fail        bool
	}{
		{"valid", "alice", false}, {"missing", "", true}, {"with punctuation", "alice_123", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ReadUsernameParam(paramRequest("username", tt.value))
			if tt.fail {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tt.value, got)
		})
	}
}

type failingWriter struct{ *httptest.ResponseRecorder }

func (w failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestWriteJSON(t *testing.T) {
	for _, tt := range []struct {
		name              string
		status            int
		data              Envelope
		writerFails, fail bool
		expected          string
	}{
		{"success", 200, Envelope{"message": "ok"}, false, false, `{"message":"ok"}`},
		{"error response", 400, Envelope{"error": "invalid"}, false, false, `{"error":"invalid"}`},
		{"marshal failure", 200, Envelope{"invalid": make(chan int)}, false, true, ""},
		{"write failure", 200, Envelope{"message": "ok"}, true, true, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			var w http.ResponseWriter = rec
			if tt.writerFails {
				w = failingWriter{rec}
			}
			err := WriteJSON(w, tt.status, tt.data)
			if tt.fail {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.status, rec.Code)
			require.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			require.JSONEq(t, tt.expected, rec.Body.String())
		})
	}
}
