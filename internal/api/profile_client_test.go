package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zalando/go-keyring"

	"github.com/ararahq/cli/internal/config"
)

func TestNewClientFromConfig_URLAndKeyFromTheSameProfile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	keyring.MockInit()
	err := config.Save(&config.Config{
		CurrentProfile: "current",
		Profiles: map[string]config.Profile{
			"current": {APIURL: "https://current.invalid", APIKey: "ara_live_current"},
			"other":   {APIURL: "https://other.invalid", APIKey: "ara_live_other"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	for explicit, want := range map[string]string{"": "current", "other": "other"} {
		client, clientError := NewClientFromConfig(explicit)
		if clientError != nil {
			t.Fatalf("%q: %v", explicit, clientError)
		}
		if client.baseURL != "https://"+want+".invalid" || client.apiKey != "ara_live_"+want {
			t.Errorf("%q: url=%s key=%s", explicit, client.baseURL, client.apiKey)
		}
	}
	if _, clientError := NewClientFromConfig("typo"); clientError == nil {
		t.Error("unknown profile must be an error")
	}
}

func TestCreateAPIKey_SendsNoModeAndReadsItFromTheKey(t *testing.T) {
	var query string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		query = request.URL.RawQuery
		_, _ = writer.Write([]byte(`{"plainTextKey":"ara_live_abc"}`))
	}))
	t.Cleanup(server.Close)

	key, err := NewClient(server.URL, "session-token").CreateAPIKey("ci")
	if err != nil {
		t.Fatal(err)
	}
	if query != "" {
		t.Errorf("query = %q, want none", query)
	}
	for plainText, want := range map[string]string{key.PlainTextKey: "LIVE", "ara_test_a": "TEST", "weird": "UNKNOWN"} {
		if got := (&GeneratedAPIKey{PlainTextKey: plainText}).Mode(); got != want {
			t.Errorf("Mode(%q) = %q, want %q", plainText, got, want)
		}
	}
}
