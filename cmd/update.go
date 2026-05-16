package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/domeepc/context-switch/internal/config"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update [name]",
	Short: "Merge variables into an existing context",
	Long: `Merge KEY=VALUE pairs from --var into a context's stored variables.
Repeat --var for each variable you want to set in one run. Any key that already
exists in the context is updated; any key that does not exist yet is added.
Variables you do not mention are left unchanged.

Provide the context name as an argument, or omit it to pick interactively.

Examples:
  context-switch update staging --var API_KEY=new --var REGION=us-east-1
  context-switch update prod --var NEW_FEATURE_FLAG=1 --var LOG_LEVEL=debug
  context-switch update --var DATABASE_URL=postgres://localhost/db`,
	Args:              cobra.RangeArgs(0, 1),
	ValidArgsFunction: completeOptionalContextName,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(varFlags) == 0 {
			return fmt.Errorf("provide at least one --var KEY=VALUE")
		}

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

		var name string
		if len(args) == 1 {
			name = args[0]
		} else {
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
			name = chosen.Name
		}

		if err := cfg.UpdateContext(name, vars); err != nil {
			return err
		}

		if err := config.Save(cfg); err != nil {
			return err
		}

		fmt.Printf("Context %q updated with %d variable(s).\n", name, len(vars))
		return nil
	},
}

func init() {
	updateCmd.Flags().StringArrayVar(&varFlags, "var", nil, "KEY=VALUE to set or add (repeat --var for multiple variables)")
}
