package api

import "testing"

func TestMode_ASignedInSessionIsLive(t *testing.T) {
	for credential, want := range map[string]string{"eyJ.session.token": "LIVE", "ara_live_x": "LIVE", "ara_test_x": "TEST"} {
		if got := NewClient("http://x", credential).Mode(); got != want {
			t.Errorf("Mode(%q) = %q, want %q", credential, got, want)
		}
	}
}
