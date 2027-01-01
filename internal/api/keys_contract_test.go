package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPIKeyManagement_NeedsASignedInSession(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		requests++
		_, _ = writer.Write([]byte(`[]`))
	}))
	t.Cleanup(server.Close)
	client := NewClient(server.URL, "ara_live_x")

	_, listError := client.ListAPIKeys()
	_, createError := client.CreateAPIKey("ci")
	revokeError := client.RevokeAPIKey("k1")

	for _, err := range []error{listError, createError, revokeError} {
		if err == nil || !strings.Contains(err.Error(), "arara login") {
			t.Errorf("err = %v", err)
		}
	}
	if requests != 0 {
		t.Errorf("no request expected, got %d", requests)
	}
	if _, err := NewClient(server.URL, "eyJ.session").ListAPIKeys(); err != nil {
		t.Errorf("a browser session must work: %v", err)
	}
}
