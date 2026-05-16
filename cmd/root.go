package cmd

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/domeepc/context-switch/internal/config"
	"github.com/domeepc/context-switch/internal/env"
	"github.com/domeepc/context-switch/internal/tui"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "context-switch",
	Short: "Interactively switch project environment variable contexts",
	Long: `context-switch lets you define named contexts — each holding a set of
environment variables — and switch between them by writing a .env file
in the current directory.

Run without arguments to open the interactive picker.

Shell completion (subcommands, flags, and context names where applicable):

  Bash:   source <(context-switch completion bash)
  Zsh:    source <(context-switch completion zsh)
  Fish:   context-switch completion fish | source

For Bash, you can install the script once under bash-completion (see
"context-switch completion bash --help").`,
	RunE: runPicker,
}

// SetVersion sets the version string shown by --version (wired from main via ldflags in releases).
func SetVersion(v string) {
	if v != "" {
		rootCmd.Version = v
	}
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(useCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(deleteCmd)
	rootCmd.AddCommand(updateCmd)
}

// pickContext runs the interactive context list. It returns (nil, nil) if the user
// quits without choosing.
func pickContext(contexts []config.Context) (*config.Context, error) {
	m := tui.New(contexts)
	p := tea.NewProgram(m, tea.WithAltScreen())

	result, err := p.Run()
	if err != nil {
		return nil, fmt.Errorf("TUI error: %w", err)
	}

	final, ok := result.(tui.Model)
	if !ok || final.Chosen() == nil {
		return nil, nil
	}
	return final.Chosen(), nil
}

func runPicker(_ *cobra.Command, _ []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	if len(cfg.Contexts) == 0 {
		fmt.Fprintln(os.Stderr, "No contexts defined. Use `context-switch add <name> --var KEY=VALUE` to add one.")
		return nil
	}

	chosen, err := pickContext(cfg.Contexts)
	if err != nil {
		return err
	}
	if chosen == nil {
		return nil
	}

	if err := env.Write(chosen.Vars); err != nil {
		return err
	}

	fmt.Print(tui.SuccessBanner(chosen.Name))
	return nil
}

// useCmd mirrors the root behaviour under an explicit `use` sub-command.
var useCmd = &cobra.Command{
	Use:   "use",
	Short: "Interactively pick a context and write its vars to .env",
	RunE:  runPicker,
}
