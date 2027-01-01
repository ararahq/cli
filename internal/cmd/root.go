package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/ararahq/cli/internal/config"
	"github.com/ararahq/cli/internal/output"
	"github.com/ararahq/cli/internal/tui"
	"github.com/ararahq/cli/internal/version"
)

const (
	defaultOutputFormat = "text"
	profileFlagName     = "profile"
)

var (
	globalOutputFormat string
	globalProfile      string
	globalMode         string
	globalTheme        string
	globalJQ           string
	globalVerbose      bool
	globalNoColor      bool
)

var rootCmd = &cobra.Command{
	Use:           "arara",
	Short:         "AraraHQ CLI \u2014 WhatsApp API Platform",
	Long:          "AraraHQ CLI is the command-line interface for the AraraHQ Revenue OS.\nManage WhatsApp templates, send messages, configure API keys,\nand interact with the full WhatsApp Business API from your terminal.",
	Version:       version.Version,
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(command *cobra.Command, arguments []string) error {
		applyGlobalFlags()
		if validationError := validateGlobalFlags(command); validationError != nil {
			output.PrintError(validationError.Error())
			return validationError
		}
		maybePrintOAuthNudge(command)
		return nil
	},
	RunE: func(command *cobra.Command, arguments []string) error {
		if term.IsTerminal(int(os.Stdin.Fd())) {
			return tui.RunREPL(globalProfile)
		}

		output.PrintHeader()
		fmt.Println()
		return command.Help()
	},
}

const helpTemplate = `{{with .Long}}{{. | trimTrailingWhitespaces}}{{end}}

{{if .HasAvailableSubCommands}}Commands:{{range .Commands}}{{if .IsAvailableCommand}}
  {{rpad .Name .NamePadding}} {{.Short}}{{end}}{{end}}{{end}}

{{if .HasAvailableLocalFlags}}Flags:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}

{{if and .HasAvailableInheritedFlags (not .HasParent)}}Flags:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{else if .HasAvailableInheritedFlags}}Global Flags:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}

Use "{{.CommandPath}} [command] --help" for more information about a command.
`

func init() {
	rootCmd.SetHelpTemplate(helpTemplate)

	rootCmd.PersistentFlags().StringVarP(&globalOutputFormat, "output", "o", defaultOutputFormat, "output format: text, json, table, stream-json")
	rootCmd.PersistentFlags().StringVarP(&globalProfile, profileFlagName, "p", "", "configuration profile name (default: the active profile)")
	rootCmd.PersistentFlags().StringVarP(&globalMode, "mode", "m", "", "operating mode: live or production (there is no sandbox; preview with 'send --dry-run')")
	rootCmd.PersistentFlags().StringVar(&globalTheme, "theme", "", "color theme: auto (default), mono. Overrides ARARA_THEME and NO_COLOR.")
	rootCmd.PersistentFlags().StringVar(&globalJQ, "jq", "", "filter JSON output through a jq expression (e.g. '.[] | .name')")
	rootCmd.PersistentFlags().BoolVarP(&globalVerbose, "verbose", "v", false, "enable verbose output for debugging")
	rootCmd.PersistentFlags().BoolVar(&globalNoColor, "no-color", false, "disable colored output (alias for --theme=mono)")
}

func Execute() error {
	registerDiscoveredPlugins(rootCmd)
	registerDiscoveredCommands(rootCmd)
	parseGlobalsBeforeExternalCommand(rootCmd, os.Args[1:])
	return rootCmd.Execute()
}

// parseGlobalsBeforeExternalCommand covers plugins and user commands. They run
// with flag parsing disabled, so without traversal "arara -p x <plugin>" would
// hand -p to the plugin and leave the global flags unset and unvalidated.
// Arguments after the command name still go through verbatim.
func parseGlobalsBeforeExternalCommand(root *cobra.Command, arguments []string) {
	target, _, findError := root.Find(arguments)
	if findError != nil || !target.DisableFlagParsing {
		return
	}
	root.InitDefaultHelpFlag()
	root.TraverseChildren = true
}

func validateGlobalFlags(command *cobra.Command) error {
	if modeError := validateGlobalMode(globalMode); modeError != nil {
		return modeError
	}
	return validateProfileFlag(command)
}

func validateGlobalMode(mode string) error {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "live", "production":
		return nil
	default:
		return fmt.Errorf("invalid --mode %q: there is no sandbox mode, every send is real and billed. "+
			"Nothing was sent. To preview, use 'arara send --dry-run'", mode)
	}
}

// validateProfileFlag rejects an explicit --profile that names no profile.
// login is exempt because it is how a new profile gets created.
func validateProfileFlag(command *cobra.Command) error {
	flag := command.Root().PersistentFlags().Lookup(profileFlagName)
	explicit := globalProfile != "" || (flag != nil && flag.Changed)
	if !explicit {
		return nil
	}
	if strings.TrimSpace(globalProfile) == "" {
		return fmt.Errorf("--profile needs a non-empty name")
	}
	if command == loginCmd {
		return nil
	}

	configuration, loadError := config.Load()
	if loadError != nil {
		return loadError
	}
	if _, exists := configuration.Profiles[globalProfile]; !exists {
		return fmt.Errorf("profile %q not found — known profiles: %s", globalProfile, profileNamesForError(configuration))
	}
	return nil
}

func applyGlobalFlags() {
	if globalNoColor {
		os.Setenv("NO_COLOR", "1")
		output.ApplyTheme(output.ThemeMono)
		return
	}

	if globalTheme != "" {
		output.ApplyTheme(output.ParseThemeName(globalTheme))
		return
	}

	if envTheme := os.Getenv("ARARA_THEME"); envTheme != "" {
		output.ApplyTheme(output.ParseThemeName(envTheme))
		return
	}

	if os.Getenv("NO_COLOR") != "" {
		output.ApplyTheme(output.ThemeMono)
	}
}

func GetOutputFormat() output.Format {
	return output.ParseFormat(globalOutputFormat)
}

// GetJQ returns the jq expression configured via --jq, or empty string when
// the user did not opt in. Commands that produce JSON output should pass
// this through ApplyJQ before rendering so the filter is honored uniformly.
func GetJQ() string {
	return globalJQ
}

// GetProfile returns the profile this invocation acts on. An unreadable config
// yields the flag or "default"; the command then reports the load error itself.
func GetProfile() string {
	configuration, loadError := config.Load()
	if loadError != nil {
		configuration = nil
	}
	return config.ResolveProfileName(configuration, globalProfile)
}

func GetMode() string {
	return globalMode
}

func IsVerbose() bool {
	return globalVerbose
}
