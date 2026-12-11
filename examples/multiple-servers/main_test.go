package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExampleServers(t *testing.T) {
	t.Run("plain text", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		NewServer1().Handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

		require.Equal(t, http.StatusOK, recorder.Code)
		require.Equal(t, "text/plain; charset=UTF-8", recorder.Header().Get("Content-Type"))
		require.Equal(t, "Hello, World!", recorder.Body.String())
	})

	t.Run("JSON", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		NewServer2().Handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

		require.Equal(t, http.StatusOK, recorder.Code)
		require.Equal(t, "application/json", recorder.Header().Get("Content-Type"))
		require.JSONEq(t, `{"message":"Hello, World!"}`, recorder.Body.String())
	})
}
