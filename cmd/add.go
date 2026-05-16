package cmd

import (
	"fmt"
	"strings"

	"github.com/domeepc/context-switch/internal/config"
	"github.com/spf13/cobra"
)

var varFlags []string

var addCmd = &cobra.Command{
	Use:   "add <name>",
	Short: "Add a new named context",
	Long: `Add a named context to ~/.context-switch.yaml.

Provide environment variables with --var KEY=VALUE (repeatable).

Example:
  context-switch add staging --var DATABASE_URL=postgres://... --var API_KEY=abc`,
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		vars := make(map[string]string, len(varFlags))
		for _, kv := range varFlags {
			k, v, found := strings.Cut(kv, "=")
			if !found {
				return fmt.Errorf("invalid --var value %q: expected KEY=VALUE", kv)
			}
			vars[k] = v
		}

		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("loading config: %w", err)
		}

		if err := cfg.AddContext(config.Context{Name: name, Vars: vars}); err != nil {
			return err
		}

		if err := config.Save(cfg); err != nil {
			return err
		}

		fmt.Printf("Context %q added with %d variable(s).\n", name, len(vars))
		return nil
	},
}

func init() {
	addCmd.Flags().StringArrayVar(&varFlags, "var", nil, "KEY=VALUE pair to include in the context (repeatable)")
}
