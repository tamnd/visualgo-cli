package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) listCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all algorithm visualizations on VisualAlgo",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			algs, err := a.client.List(cmd.Context())
			if err != nil {
				return mapFetchErr(err)
			}
			if a.limit > 0 && len(algs) > a.limit {
				algs = algs[:a.limit]
			}
			return a.renderOrEmpty(algs, len(algs))
		},
	}
	return cmd
}
