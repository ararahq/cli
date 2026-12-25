package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ararahq/cli/internal/config"
	"github.com/ararahq/cli/internal/output"
)

const noSandboxNotice = "TEST is not a sandbox: sends from an authenticated profile are real and billed. " +
	"Preview with 'arara send --dry-run'."

var modeCmd = &cobra.Command{
	Use:   "mode [live|test]",
	Short: "Switch the active profile between LIVE and TEST",
	Long: `Show the active profile mode, or switch between LIVE and TEST without
copying API keys around.

  arara mode          show the current mode
  arara mode live     create (or reuse) a LIVE key and persist it in the keyring
  arara mode test     remove the stored key and label the profile TEST (re-run 'arara login' to authenticate again)

TEST is only a local label, not a sandbox. The API has none: once you are
authenticated again, sends are real and billed. To preview one without paying,
use 'arara send --dry-run'.

This command authenticates with whatever credential is already configured
(OAuth session or existing API key) and stores the result in the OS keyring.
The plaintext key is never printed.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runMode,
}

func init() {
	rootCmd.AddCommand(modeCmd)
}

func runMode(_ *cobra.Command, arguments []string) error {
	if len(arguments) == 0 {
		return showCurrentMode()
	}

	target := strings.ToLower(strings.TrimSpace(arguments[0]))
	switch target {
	case "live":
		return promoteToLive()
	case "test":
		return demoteToTest()
	default:
		return fmt.Errorf("invalid mode %q -- use 'live' or 'test'", arguments[0])
	}
}

func showCurrentMode() error {
	configuration, loadError := config.Load()
	if loadError != nil {
		return loadError
	}
	profileName := config.ResolveProfileName(configuration, globalProfile)
	profile := configuration.Profiles[profileName]
	mode := strings.ToUpper(profile.Mode)
	if mode == "" {
		mode = strings.ToUpper(config.DefaultMode)
	}
	fmt.Fprintf(os.Stdout, "Profile %s -- %s\n", profileName, mode)
	if mode == "TEST" {
		output.PrintInfo(noSandboxNotice)
	}
	return nil
}

func promoteToLive() error {
	client, clientError := newClientForCmd()
	if clientError != nil {
		output.PrintError(fmt.Sprintf("Failed to create API client: %s", clientError.Error()))
		return clientError
	}
	client.SetVerbose(IsVerbose())

	if client.IsLiveMode() {
		output.PrintInfo("Already in LIVE mode.")
		return nil
	}

	generatedKey, createError := client.CreateAPIKey(resolveKeyName(""))
	if createError != nil {
		output.PrintError(fmt.Sprintf("Failed to create LIVE key: %s", createError.Error()))
		return createError
	}

	profileName := GetProfile()
	if storeError := config.StoreAPIKey(profileName, generatedKey.PlainTextKey); storeError != nil {
		output.PrintError(fmt.Sprintf("Failed to store LIVE key: %s", storeError.Error()))
		return storeError
	}

	if updateError := updateProfileMode(profileName, "live", config.AuthTypeAPIKey); updateError != nil {
		output.PrintError(fmt.Sprintf("Failed to update profile: %s", updateError.Error()))
		return updateError
	}

	output.PrintSuccess(fmt.Sprintf("Switched profile %q to LIVE.", profileName))
	output.PrintInfo("Run 'arara mode test' to revert.")
	return nil
}

func demoteToTest() error {
	profileName := GetProfile()
	configuration, loadError := config.Load()
	if loadError != nil {
		return loadError
	}
	profile := configuration.Profiles[profileName]

	if strings.EqualFold(profile.Mode, "test") {
		output.PrintInfo(fmt.Sprintf("Profile %q is already labelled TEST.", profileName))
		output.PrintInfo(noSandboxNotice)
		return nil
	}

	if deleteError := config.DeleteAPIKey(profileName); deleteError != nil {
		output.PrintError(fmt.Sprintf("Failed to remove LIVE key from keyring: %s", deleteError.Error()))
		return deleteError
	}

	if updateError := updateProfileMode(profileName, "test", config.AuthTypeOAuth); updateError != nil {
		output.PrintError(fmt.Sprintf("Failed to update profile: %s", updateError.Error()))
		return updateError
	}

	output.PrintSuccess(fmt.Sprintf("Removed the stored key and labelled profile %q as TEST.", profileName))
	output.PrintInfo("Run 'arara login' to authenticate again before making requests.")
	output.PrintInfo(noSandboxNotice)
	return nil
}

func updateProfileMode(profileName, mode, authType string) error {
	configuration, loadError := config.Load()
	if loadError != nil {
		return loadError
	}
	profile, exists := configuration.Profiles[profileName]
	if !exists {
		profile = config.Profile{
			APIURL: config.DefaultAPIURL,
			Mode:   config.DefaultMode,
		}
	}
	profile.Mode = mode
	profile.AuthType = authType
	configuration.Profiles[profileName] = profile
	return config.Save(configuration)
}
