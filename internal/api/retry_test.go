package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func attemptsFor(t *testing.T, method, path string, status int, retryAfter, body string) int {
	t.Helper()
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		attempts++
		if retryAfter != "" {
			writer.Header().Set("Retry-After", retryAfter)
		}
		writer.WriteHeader(status)
		_, _ = writer.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	client := NewClient(server.URL, "ara_live_x")
	client.sleep = func(time.Duration) {}
	_ = client.Do(method, path, nil, nil)
	return attempts
}

func TestRetry_OnlyWhatCannotDuplicate(t *testing.T) {
	cases := []struct {
		name, method, path string
		status             int
		retryAfter, body   string
		want               int
	}{
		{"get 500", http.MethodGet, "/v1/templates", 500, "", "", 3},
		{"send 500", http.MethodPost, "/v1/messages", 500, "", "", 3},
		{"campaign 502", http.MethodPost, "/v1/campaigns", 502, "", "", 3},
		{"conversation reply 500", http.MethodPost, "/v1/conversations/reply", 500, "", "", 1},
		{"contact import 502", http.MethodPost, "/v1/contacts/batch", 502, "", "", 1},
		{"contact patch 500", http.MethodPatch, "/v1/contacts/+551100000000", 500, "", "", 1},
		{"not processed 503", http.MethodPost, "/v1/contacts/batch", 503, "1", "", 3},
		{"timeout 503", http.MethodPost, "/v1/contacts/batch", 503, "", `{"error":{"code":"TIMEOUT","message":"x"}}`, 1},
		{"rate limit", http.MethodPost, "/v1/contacts/batch", 429, "1", "", 3},
		{"limit that takes hours", http.MethodPost, "/v1/messages", 429, "3600", "", 1},
		{"marketing frequency", http.MethodPost, "/v1/messages", 429, "", `{"error":{"code":"MARKETING_FREQUENCY_EXCEEDED","message":"x"}}`, 1},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := attemptsFor(t, testCase.method, testCase.path, testCase.status, testCase.retryAfter, testCase.body)
			if got != testCase.want {
				t.Errorf("attempts = %d, want %d", got, testCase.want)
			}
		})
	}
}

func TestPollDeviceToken_SurvivesAServerHiccup(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		attempts++
		if attempts == 1 {
			writer.WriteHeader(http.StatusBadGateway)
			return
		}
		_, _ = writer.Write([]byte(`{"accessToken":"session"}`))
	}))
	t.Cleanup(server.Close)

	token, err := NewClient(server.URL, "").PollDeviceToken(PollOptions{DeviceCode: "d", Sleep: func(time.Duration) {}})

	if err != nil || token.AccessToken != "session" {
		t.Fatalf("token=%+v err=%v", token, err)
	}
}
