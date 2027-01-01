package cmd

import (
	"testing"

	"github.com/ararahq/cli/internal/config"
)

func TestProfileAfterRemoval_NeverPicksAnotherAccount(t *testing.T) {
	withFakeHome(t)
	cfg := &config.Config{
		CurrentProfile: "acme",
		Profiles:       map[string]config.Profile{"acme": {}, "clientB": {}, "clientC": {}},
	}
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}

	if err := removeProfileFromConfig("acme"); err != nil {
		t.Fatal(err)
	}

	reloaded, _ := config.Load()
	if reloaded.CurrentProfile != "" {
		t.Errorf("no profile should be active, got %q", reloaded.CurrentProfile)
	}
	if _, err := config.GetActiveProfile(reloaded, ""); err == nil {
		t.Error("the next command must fail instead of using another account")
	}
}

func TestRemoveProfileFromConfig_DeletesAndLeavesNoneActive(t *testing.T) {
	withFakeHome(t)
	cfg := &config.Config{
		CurrentProfile: "default",
		Profiles: map[string]config.Profile{
			"default": {},
			"prod":    {},
		},
	}
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}

	if err := removeProfileFromConfig("default"); err != nil {
		t.Fatalf("remove: %v", err)
	}

	reloaded, _ := config.Load()
	if _, exists := reloaded.Profiles["default"]; exists {
		t.Error("default should be removed")
	}
	if reloaded.CurrentProfile != "" {
		t.Errorf("prod must not become active by itself, got %q", reloaded.CurrentProfile)
	}
}

func TestRunLogout_RemovesActiveProfile(t *testing.T) {
	withFakeHome(t)
	cfg := &config.Config{
		CurrentProfile: "default",
		Profiles:       map[string]config.Profile{"default": {}, "prod": {}},
	}
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}

	if err := runLogout(nil, nil); err != nil {
		t.Fatalf("runLogout: %v", err)
	}

	reloaded, _ := config.Load()
	if _, exists := reloaded.Profiles["default"]; exists {
		t.Error("default should be removed")
	}
}

// withFakeHome lives in profile_test.go; included here implicitly via package.
// Reference avoids unused-import warning if we add helpers later.
var _ = config.DefaultAPIURL
