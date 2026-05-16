package cmd

import (
	"strings"

	"github.com/domeepc/context-switch/internal/config"
	"github.com/spf13/cobra"
)

// completeContextNames suggests configured context names for shell completion.
func completeContextNames(_ *cobra.Command, _ []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
	cfg, err := config.Load()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	var out []cobra.Completion
	for _, ctx := range cfg.Contexts {
		if toComplete == "" || strings.HasPrefix(ctx.Name, toComplete) {
			out = append(out, cobra.CompletionWithDesc(ctx.Name, "named context"))
		}
	}
	return out, cobra.ShellCompDirectiveNoFileComp
}

// completeOptionalContextName completes at most one positional context name (for `update [name]`).
func completeOptionalContextName(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return completeContextNames(cmd, args, toComplete)
}
