package auth

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
)

func TestHandleCallback(t *testing.T) {
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
	}))
	t.Cleanup(provider.Close)
	manager := &Manager{
		oauthConfig: &oauth2.Config{Endpoint: oauth2.Endpoint{TokenURL: provider.URL}},
		logger:      slog.New(slog.DiscardHandler),
		loginStates: newLoginStateStore(),
	}

	require.ErrorContains(t, manager.HandleCallback(t.Context(), "code", "unknown"), "invalid or expired state")

	manager.loginStates.add("state")
	require.ErrorContains(t, manager.HandleCallback(t.Context(), "abc", "state"), "invalid_grant", "a code of any length reaches the provider")
	require.ErrorContains(t, manager.HandleCallback(t.Context(), "abc", "state"), "invalid or expired state", "a state is valid once")
}
