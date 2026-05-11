package cmd

import (
	"fmt"
	"os"
	"sort"

	"github.com/domeepc/context-switch/internal/config"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all defined contexts",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("loading config: %w", err)
		}

		if len(cfg.Contexts) == 0 {
			fmt.Fprintln(os.Stderr, "No contexts defined. Use `context-switch add <name> --var KEY=VALUE` to add one.")
			return nil
		}

		for _, ctx := range cfg.Contexts {
			keys := make([]string, 0, len(ctx.Vars))
			for k := range ctx.Vars {
				keys = append(keys, k)
			}
			sort.Strings(keys)

			fmt.Printf("%s (%d var(s)):\n", ctx.Name, len(ctx.Vars))
			for _, k := range keys {
				fmt.Printf("  %s=%s\n", k, ctx.Vars[k])
			}
		}
		return nil
	},
}
