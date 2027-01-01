package api

import (
	"strings"
	"testing"
)

func TestParseErrorResponse_EveryBodyShape(t *testing.T) {
	cases := []struct {
		name, body, code, message string
		status                    int
	}{
		{"flat text", `{"error":"window is closed"}`, "", "window is closed", 400},
		{"flat code and text", `{"error":"configure_webhook_first","message":"set a URL"}`, "configure_webhook_first", "set a URL", 400},
		{"no details", `{"error":{"code":"INVALID_PHONE","message":"bad phone"}}`, "INVALID_PHONE", "bad phone", 400},
		{"auth filter", `{"timestamp":"2026-01-01T00:00:00+00:00","status":401,"error":"Unauthorized","path":"/v1/x"}`, "", "arara login", 401},
		{"empty 403", ``, "", "permission", 403},
		{"empty 404", ``, "", "not found", 404},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			parsed := ParseErrorResponse(testCase.status, []byte(testCase.body))
			if parsed.Code != testCase.code || !strings.Contains(parsed.Message, testCase.message) {
				t.Errorf("code=%q message=%q", parsed.Code, parsed.Message)
			}
			if strings.Contains(parsed.Error(), "{") {
				t.Errorf("raw JSON leaked to the user: %s", parsed.Error())
			}
		})
	}
}
