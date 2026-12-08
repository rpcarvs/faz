package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var closeReason string

var closeCmd = &cobra.Command{
	Use:   "close <id> [id...]",
	Short: "Close one or more issues",
	Long: `Close one or more issues.

Use --reason to record why the issue is closed: the outcome, conclusions, and checks run.
For work that was not done as described, say why, for example a duplicate or superseded work.
--reason takes exactly one issue ID. The reason cannot be blank.
faz show and the kanban details show the reason after the description.
Run close again with --reason on a closed issue to change the reason. The close date stays.
faz reopen removes the reason. faz close removes a hold.`,
	Example: `  # Close finished work and record the outcome
  faz close faz-ab12.3 --reason "Implemented the parser. go test ./... passes."

  # Close work that is not needed
  faz close faz-ab12.4 --reason "Duplicate of faz-ab12.2"

  # Change the reason of a closed issue; the close date stays
  faz close faz-ab12.3 --reason "Implemented the parser. Follow-up bug faz-cd34 filed."

  # Close several issues without a reason
  faz close faz-ab12.5 faz-ab12.6`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var reason *string
		if cmd.Flags().Changed("reason") {
			if len(args) > 1 {
				return fmt.Errorf("--reason takes exactly one issue ID, got %d", len(args))
			}
			reason = &closeReason
		}

		svc, sqlDB, err := openService()
		if err != nil {
			return err
		}
		defer func() { _ = sqlDB.Close() }()

		ids, err := parseIDs(args)
		if err != nil {
			return err
		}

		for _, id := range ids {
			if err := svc.Close(id, reason); err != nil {
				return err
			}
			stdoutPrintf(cmd, "Closed issue: %s\n", id)
			stdoutPrintf(cmd, "  Status: closed\n")
			if reason == nil {
				continue
			}
			issue, err := svc.Get(id)
			if err != nil {
				return err
			}
			if issue.CloseReason != nil {
				stdoutPrintf(cmd, "  Reason: %s\n", *issue.CloseReason)
			}
		}

		return nil
	},
}

// init wires command flags and registration.
func init() {
	closeCmd.Flags().StringVar(&closeReason, "reason", "", "Why the issue is closed: outcome, conclusions, and checks. Takes one issue ID")
	rootCmd.AddCommand(closeCmd)
}
