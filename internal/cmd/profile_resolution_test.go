package cmd

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/spf13/cobra"
	"github.com/zalando/go-keyring"

	"github.com/ararahq/cli/internal/config"
	"github.com/ararahq/cli/internal/plugins"
)

const (
	currentKey = "ara_live_current_000000"
	clientBKey = "ara_live_clientb_000000"
)

type recordedCalls struct {
	mutex sync.Mutex
	calls []string
}

func (recorded *recordedCalls) list() []string {
	recorded.mutex.Lock()
	defer recorded.mutex.Unlock()
	return slices.Clone(recorded.calls)
}

// twoProfiles sets up "current" (active) and "clientB", each with its own URL
// and key, and records "<profile server> <method> <path> <bearer>" per request.
func twoProfiles(t *testing.T) *recordedCalls {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Chdir(t.TempDir())
	keyring.MockInit()
	recorded := &recordedCalls{}

	start := func(name string) string {
		server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			recorded.mutex.Lock()
			recorded.calls = append(recorded.calls, strings.Join([]string{name, request.Method, request.URL.RequestURI(), request.Header.Get("Authorization")}, " "))
			recorded.mutex.Unlock()
			writer.Header().Set("Content-Type", "application/json")
			if request.URL.Path == "/v1/api-keys" {
				_, _ = writer.Write([]byte(`{"plainTextKey":"ara_live_new_00000000"}`))
				return
			}
			_, _ = writer.Write([]byte(`{"id":"msg_1","status":"queued"}`))
		}))
		t.Cleanup(server.Close)
		return server.URL
	}

	configuration := &config.Config{
		CurrentProfile: "current",
		Profiles: map[string]config.Profile{
			"current": {APIURL: start("current"), Mode: "test"},
			"clientB": {APIURL: start("clientB"), Mode: "test"},
		},
	}
	if err := config.Save(configuration); err != nil {
		t.Fatal(err)
	}
	for name, key := range map[string]string{"current": currentKey, "clientB": clientBKey} {
		if err := config.StoreAPIKey(name, key); err != nil {
			t.Fatal(err)
		}
	}
	return recorded
}

func resetRootState() {
	globalProfile, globalMode = "", ""
	rootCmd.PersistentFlags().Lookup(profileFlagName).Changed = false
	rootCmd.TraverseChildren = false
	sendToFlag, sendTemplateFlag, sendBodyFlag = "", "", ""
	keysCreateModeFlag = defaultKeyMode
}

func runRoot(t *testing.T, arguments ...string) error {
	t.Helper()
	resetRootState()
	t.Cleanup(func() {
		resetRootState()
		rootCmd.SetArgs(nil)
	})
	rootCmd.SetArgs(arguments)
	parseGlobalsBeforeExternalCommand(rootCmd, arguments)
	return rootCmd.Execute()
}

func sendArguments(extra ...string) []string {
	return append([]string{"send", "--to", "+5511999999999", "--body", "hi"}, extra...)
}

func TestSend_UsesURLAndKeyOfTheResolvedProfile(t *testing.T) {
	cases := []struct {
		name      string
		arguments []string
		want      string
	}{
		{"active profile", sendArguments(), "current POST /v1/messages Bearer " + currentKey},
		{"long flag", sendArguments("--profile", "clientB"), "clientB POST /v1/messages Bearer " + clientBKey},
		{"short flag first", append([]string{"-p", "clientB"}, sendArguments()...), "clientB POST /v1/messages Bearer " + clientBKey},
		{"live mode accepted", sendArguments("--mode", "live"), "current POST /v1/messages Bearer " + currentKey},
		{"production mode accepted", sendArguments("-m", "production"), "current POST /v1/messages Bearer " + currentKey},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			recorded := twoProfiles(t)
			if err := runRoot(t, testCase.arguments...); err != nil {
				t.Fatalf("send: %v", err)
			}
			if got := recorded.list(); !slices.Equal(got, []string{testCase.want}) {
				t.Errorf("calls = %v, want %q", got, testCase.want)
			}
		})
	}
}

func TestSend_RefusedBeforeAnyRequest(t *testing.T) {
	cases := map[string]struct {
		extra []string
		want  string
	}{
		"unknown profile": {[]string{"-p", "typo"}, `profile "typo" not found`},
		"empty profile":   {[]string{"--profile", ""}, "non-empty"},
		"sandbox mode":    {[]string{"--mode", "sandbox"}, "no sandbox"},
		"test mode":       {[]string{"-m", "TEST"}, "Nothing was sent"},
		"garbage mode":    {[]string{"--mode", "staging"}, "--dry-run"},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			recorded := twoProfiles(t)
			err := runRoot(t, sendArguments(testCase.extra...)...)
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("err = %v, want it to contain %q", err, testCase.want)
			}
			if got := recorded.list(); len(got) != 0 {
				t.Errorf("no request expected, got %v", got)
			}
		})
	}
}

func loadConfig(t *testing.T) *config.Config {
	t.Helper()
	configuration, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	return configuration
}

func TestLogout_RemovesTheActiveProfileNotDefault(t *testing.T) {
	twoProfiles(t)
	if err := runRoot(t, "logout"); err != nil {
		t.Fatal(err)
	}
	if _, exists := loadConfig(t).Profiles["current"]; exists {
		t.Error("logout without -p must remove the active profile")
	}
	if _, err := keyring.Get(config.ServiceName, "current"); err == nil {
		t.Error("key of the active profile must be deleted")
	}
}

func TestModeLive_ActsOnTheResolvedProfileAndKeepsTheActiveOne(t *testing.T) {
	recorded := twoProfiles(t)
	configuration := loadConfig(t)
	if err := config.StoreAPIKey("clientB", "ara_test_clientb_000000"); err != nil {
		t.Fatal(err)
	}

	if err := runRoot(t, "-p", "clientB", "mode", "live"); err != nil {
		t.Fatal(err)
	}

	want := "clientB POST /v1/api-keys Bearer ara_test_clientb_000000"
	if got := recorded.list(); !slices.Equal(got, []string{want}) {
		t.Errorf("calls = %v, want %q (no ?mode=)", got, want)
	}
	reloaded := loadConfig(t)
	if reloaded.CurrentProfile != configuration.CurrentProfile {
		t.Errorf("-p must not switch the active profile, got %q", reloaded.CurrentProfile)
	}
	if reloaded.Profiles["clientB"].Mode != "live" {
		t.Errorf("clientB mode = %q", reloaded.Profiles["clientB"].Mode)
	}
}

func TestLoginTargetProfile_DefaultWithoutFlag(t *testing.T) {
	twoProfiles(t)
	resetRootState()
	t.Cleanup(resetRootState)

	if got := loginTargetProfile(); got != "default" {
		t.Errorf("login without -p writes to default, got %q", got)
	}
	globalProfile = "brand-new"
	if got := loginTargetProfile(); got != "brand-new" {
		t.Errorf("login -p: got %q", got)
	}
	if err := validateProfileFlag(loginCmd); err != nil {
		t.Errorf("login may create a profile: %v", err)
	}
}

func TestKeysCreateTest_RefusedBeforeAnyRequest(t *testing.T) {
	recorded := twoProfiles(t)
	err := runRoot(t, "keys", "create", "--mode", "TEST")
	if err == nil || !strings.Contains(err.Error(), "No key was created") {
		t.Fatalf("err = %v", err)
	}
	if got := recorded.list(); len(got) != 0 {
		t.Errorf("no request expected, got %v", got)
	}
}

func TestExternalCommand_GetsGlobalFlagsAndRefusesSandbox(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script plugin")
	}
	directory := t.TempDir()
	outputPath := filepath.Join(directory, "out")
	scriptPath := filepath.Join(directory, "arara-probe")
	script := "#!/bin/sh\nprintf '%s %s' \"$ARARA_PROFILE\" \"$*\" > '" + outputPath + "'\n"
	if err := os.WriteFile(scriptPath, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	registerPluginCommands(rootCmd, []plugins.Plugin{{Name: "probe", BinaryPath: scriptPath}})
	t.Cleanup(func() {
		for _, child := range rootCmd.Commands() {
			if child.Name() == "probe" {
				rootCmd.RemoveCommand(child)
			}
		}
	})

	cases := []struct {
		arguments []string
		want      string
	}{
		{[]string{"probe", "--mode", "own-flag"}, "current --mode own-flag"},
		{[]string{"-p", "clientB", "probe", "a"}, "clientB a"},
	}
	for _, testCase := range cases {
		twoProfiles(t)
		if err := runRoot(t, testCase.arguments...); err != nil {
			t.Fatalf("%v: %v", testCase.arguments, err)
		}
		got, _ := os.ReadFile(outputPath)
		if string(got) != testCase.want {
			t.Errorf("%v: plugin saw %q, want %q", testCase.arguments, got, testCase.want)
		}
		_ = os.Remove(outputPath)
	}

	twoProfiles(t)
	if err := runRoot(t, "--mode", "sandbox", "probe"); err == nil {
		t.Fatal("plugin must refuse --mode sandbox")
	}
	if _, err := os.Stat(outputPath); err == nil {
		t.Error("plugin must not have run")
	}
}

func TestParseGlobalsBeforeExternalCommand_LeavesBuiltinsAlone(t *testing.T) {
	root := &cobra.Command{Use: "arara"}
	root.AddCommand(&cobra.Command{Use: "send", Run: func(*cobra.Command, []string) {}})

	parseGlobalsBeforeExternalCommand(root, []string{"send"})

	if root.TraverseChildren {
		t.Error("built-in commands must keep the default parsing")
	}
}
