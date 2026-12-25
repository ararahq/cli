package tui

import (
	"strings"
	"testing"

	"github.com/zalando/go-keyring"

	"github.com/ararahq/cli/internal/api"
	"github.com/ararahq/cli/internal/config"
)

func TestInitializeClient_HonorsTheRequestedProfile(t *testing.T) {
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

	model := NewREPLModel()
	model.requestedProfile = "other"
	message, ok := model.initializeClient()().(initClientMsg)

	if !ok || message.profileName != "other" || message.client.BaseURL() != "https://other.invalid" {
		t.Errorf("got %+v", message)
	}
}

func TestREPLKeysCreateTest_Refused(t *testing.T) {
	model := NewREPLModel()
	model.apiClient = api.NewClient("http://127.0.0.1:1", "ara_live_x")

	message, ok := model.executeKeysCreateCommand("test")().(commandErrorMsg)

	if !ok || !strings.Contains(message.errorText, "No key was created") {
		t.Errorf("got %+v", message)
	}
}
