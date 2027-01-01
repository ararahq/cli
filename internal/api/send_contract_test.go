package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendMessage_ReadsTheAPIResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusAccepted)
		_, _ = writer.Write([]byte(`{"id":"ara_msg_1","status":"FAILED","mode":"LIVE","channel":"WHATSAPP",` +
			`"body":null,"cost":null,"reason":"no funds","providerErrorCode":"131026",` +
			`"times":{"createdAt":"2026-01-01T00:00:00Z","sentAt":null}}`))
	}))
	t.Cleanup(server.Close)

	message, err := NewClient(server.URL, "ara_live_x").SendMessage(SendMessageRequest{Receiver: "+551100000000", TemplateName: "hello"})

	if err != nil || message.Channel != "WHATSAPP" || message.Reason != "no funds" || message.ProviderErrorCode != "131026" ||
		message.Times == nil || message.Times.CreatedAt != "2026-01-01T00:00:00Z" {
		t.Fatalf("message=%+v err=%v", message, err)
	}
	// The response has no template name; the CLI shows the one that was sent.
	if message.TemplateName != "hello" {
		t.Errorf("templateName = %q", message.TemplateName)
	}
}
