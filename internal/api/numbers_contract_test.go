package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// /organizations/me/numbers only accepts the panel session; /v1 takes API keys.
func TestListNumbers_UsesTheRouteThatAcceptsAPIKeys(t *testing.T) {
	var path string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		path = request.URL.Path
		_, _ = writer.Write([]byte(`{"numbers":[{"id":"n1","name":"Main","phoneNumber":"+551100000000"}],"slot":{}}`))
	}))
	t.Cleanup(server.Close)

	numbers, err := NewClient(server.URL, "ara_live_x").ListNumbers()

	if err != nil || path != "/v1/organizations/me/numbers" || len(numbers) != 1 || numbers[0].PhoneNumber != "+551100000000" {
		t.Fatalf("path=%q numbers=%+v err=%v", path, numbers, err)
	}
}
