package cmd

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/ararahq/cli/internal/settings"
)

// runCampaignWithHooks runs campaigns create with one marker hook per event and
// reports which hooks fired and how many requests reached the API.
func runCampaignWithHooks(t *testing.T, exitCodes map[string]string, status int) (map[string]bool, int, error) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell script hooks")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Chdir(t.TempDir())

	configured := map[string][]string{}
	for _, name := range []string{"preCampaign", "postCampaign", "onError"} {
		exitCode := exitCodes[name]
		if exitCode == "" {
			exitCode = "0"
		}
		path := filepath.Join(home, name+".sh")
		script := "#!/bin/sh\n: > '" + filepath.Join(home, name+".ran") + "'\nexit " + exitCode + "\n"
		if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
		configured[name] = []string{path}
	}
	encoded, _ := json.Marshal(map[string]any{"hooks": configured})
	settingsPath := filepath.Join(home, ".arara", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settingsPath, encoded, 0o600); err != nil {
		t.Fatal(err)
	}
	if resolved, err := settings.Load(""); err != nil || len(resolved.Settings.Hooks.PreCampaign) == 0 {
		t.Fatalf("hooks not loaded: %v", err)
	}

	requests := 0
	_, client := fakeAPIServer(t, func(writer http.ResponseWriter, _ *http.Request) {
		requests++
		writer.WriteHeader(status)
		_, _ = writer.Write([]byte(`{"id":"camp_1","name":"q1"}`))
	})
	withFakeAPIClient(t, client)

	originalName, originalTemplate, originalContacts := campaignCreateNameFlag, campaignCreateTemplateFlag, campaignCreateContactsFlag
	t.Cleanup(func() {
		campaignCreateNameFlag, campaignCreateTemplateFlag, campaignCreateContactsFlag = originalName, originalTemplate, originalContacts
	})
	campaignCreateNameFlag, campaignCreateTemplateFlag = "q1", "promo"
	campaignCreateContactsFlag = `[{"to":"+551199"}]`

	runError := runCampaignsCreate(nil, nil)

	ran := map[string]bool{}
	for name := range configured {
		if _, err := os.Stat(filepath.Join(home, name+".ran")); err == nil {
			ran[name] = true
		}
	}
	return ran, requests, runError
}

func TestCampaignsCreate_FailingPreHookCancels(t *testing.T) {
	ran, requests, err := runCampaignWithHooks(t, map[string]string{"preCampaign": "1"}, http.StatusCreated)
	if err == nil {
		t.Fatal("expected the hook to cancel")
	}
	if requests != 0 {
		t.Errorf("API must not be called, got %d requests", requests)
	}
	if ran["postCampaign"] {
		t.Error("postCampaign must not run")
	}
}

func TestCampaignsCreate_PostHookRunsAndItsFailureOnlyWarns(t *testing.T) {
	ran, requests, err := runCampaignWithHooks(t, map[string]string{"postCampaign": "1"}, http.StatusCreated)
	if err != nil {
		t.Fatalf("a failing postCampaign must not fail the command: %v", err)
	}
	if requests != 1 || !ran["preCampaign"] || !ran["postCampaign"] || ran["onError"] {
		t.Errorf("requests=%d ran=%v", requests, ran)
	}
}

func TestCampaignsCreate_APIFailureRunsOnError(t *testing.T) {
	ran, _, err := runCampaignWithHooks(t, nil, http.StatusBadRequest)
	if err == nil {
		t.Fatal("expected API error")
	}
	if !ran["onError"] || ran["postCampaign"] {
		t.Errorf("ran=%v", ran)
	}
}
