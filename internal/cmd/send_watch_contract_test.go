package cmd

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ararahq/cli/internal/api"
)

// A queued send can answer 404 for a moment after being accepted.
func TestRunSendWatch_ToleratesAMessageNotYetStored(t *testing.T) {
	calls := 0
	_, client := fakeAPIServer(t, func(writer http.ResponseWriter, _ *http.Request) {
		calls++
		if calls == 1 {
			writer.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = writer.Write([]byte(`{"id":"ara_msg_1","status":"FAILED","reason":"blocked"}`))
	})
	original := sendWatchTimeoutFlag
	t.Cleanup(func() { sendWatchTimeoutFlag = original })
	sendWatchTimeoutFlag = time.Minute

	err := runSendWatch(client, &api.MessageResponse{ID: "ara_msg_1", Status: "PENDING"})

	if err == nil || !strings.Contains(err.Error(), "FAILED") || !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("err = %v", err)
	}
}
