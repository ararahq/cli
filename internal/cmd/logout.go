package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ararahq/cli/internal/config"
	"github.com/ararahq/cli/internal/output"
)

const fallbackProfileName = "default"

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove stored credentials for the current profile",
	Long:  "Remove the API key from the OS keyring and delete the profile from the config file.\nThis does not revoke the key on the server — use 'arara keys revoke' for that.",
	RunE:  runLogout,
}

func init() {
	rootCmd.AddCommand(logoutCmd)
}

func runLogout(command *cobra.Command, arguments []string) error {
	profileName := GetProfile()

	if deleteKeyError := config.DeleteAPIKey(profileName); deleteKeyError != nil {
		output.PrintError(fmt.Sprintf("Failed to remove API key from keyring: %s", deleteKeyError.Error()))
		return deleteKeyError
	}

	if removeError := removeProfileFromConfig(profileName); removeError != nil {
		output.PrintError(fmt.Sprintf("Failed to remove profile from config: %s", removeError.Error()))
		return removeError
	}

	output.PrintSuccess(fmt.Sprintf("Logged out from profile %q. Credentials removed.", profileName))

	return nil
}

func removeProfileFromConfig(profileName string) error {
	configuration, loadError := config.Load()
	if loadError != nil {
		return fmt.Errorf("failed to load configuration: %w", loadError)
	}

	delete(configuration.Profiles, profileName)

	if configuration.CurrentProfile == profileName {
		configuration.CurrentProfile = profileAfterRemoval(configuration)
	}

	if saveError := config.Save(configuration); saveError != nil {
		return fmt.Errorf("failed to save configuration after profile removal: %w", saveError)
	}
	announceProfileAfterRemoval(configuration)

	return nil
}

// profileAfterRemoval never picks another account on the user's behalf: the next
// send would be billed to it. Only "default", the documented fallback, takes over.
func profileAfterRemoval(configuration *config.Config) string {
	if _, exists := configuration.Profiles[fallbackProfileName]; exists {
		return fallbackProfileName
	}

	return ""
}

func announceProfileAfterRemoval(configuration *config.Config) {
	if configuration.CurrentProfile != "" {
		output.PrintInfo(fmt.Sprintf("Active profile is now %q", configuration.CurrentProfile))
		return
	}
	if len(configuration.Profiles) == 0 {
		output.PrintWarning("No profiles remain — run 'arara login' to create one.")
		return
	}
	output.PrintWarning("No profile is active — choose one with 'arara config set profile <name>' or pass --profile.")
}
