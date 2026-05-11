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

Run without arguments to open the interactive picker.`,
	RunE: runPicker,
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

	m := tui.New(cfg.Contexts)
	p := tea.NewProgram(m, tea.WithAltScreen())

	result, err := p.Run()
	if err != nil {
		return fmt.Errorf("TUI error: %w", err)
	}

	final, ok := result.(tui.Model)
	if !ok || final.Chosen() == nil {
		return nil
	}

	chosen := final.Chosen()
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
