package cmd

import "github.com/spf13/cobra"

var holdReason string

var holdCmd = &cobra.Command{
	Use:   "hold <id>",
	Short: "Put an issue on hold without deleting it",
	Long: `Put an issue on hold without deleting it.

Use a hold when the work is for later, but you want to keep it.
A held issue stays in faz, but faz ready does not show it and faz claim rejects it.
A hold on a parent issue also applies to all its children.
The hold releases the claim of the issue and of its in_progress children.
Run hold again on a held issue to change the reason. The original hold date stays.
faz close removes the hold.`,
	Example: `  # Defer one issue and record why
  faz hold faz-ab12.3 --reason "waiting for API decision"

  # Defer a whole epic; its children are on hold too
  faz hold faz-ab12

  # Change the reason of a held issue; the hold date stays
  faz hold faz-ab12 --reason "after the release"

  # See all held work
  faz list --held`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		svc, sqlDB, err := openService()
		if err != nil {
			return err
		}
		defer func() { _ = sqlDB.Close() }()

		ids, err := parseIDs(args)
		if err != nil {
			return err
		}

		var reason *string
		if cmd.Flags().Changed("reason") {
			reason = &holdReason
		}
		released, err := svc.Hold(ids[0], reason)
		if err != nil {
			return err
		}
		issue, err := svc.Get(ids[0])
		if err != nil {
			return err
		}

		stdoutPrintf(cmd, "Held issue: %s\n", issue.ID)
		if issue.HoldReason != nil {
			stdoutPrintf(cmd, "  Reason: %s\n", *issue.HoldReason)
		}
		for _, id := range released {
			stdoutPrintf(cmd, "  Released claim: %s\n", id)
		}
		return nil
	},
}

var unholdCmd = &cobra.Command{
	Use:   "unhold <id>",
	Short: "Remove the hold from an issue",
	Long: `Remove the hold stored on an issue.

Use unhold when the deferred work can start again.
An issue that is on hold only through its parent cannot be unheld alone. Unhold the parent instead.
Unhold does not restore released claims.`,
	Example: `  # Resume deferred work
  faz unhold faz-ab12

  # Check which issues are still on hold
  faz list --held`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		svc, sqlDB, err := openService()
		if err != nil {
			return err
		}
		defer func() { _ = sqlDB.Close() }()

		ids, err := parseIDs(args)
		if err != nil {
			return err
		}

		heldParent, err := svc.Unhold(ids[0])
		if err != nil {
			return err
		}

		stdoutPrintf(cmd, "Removed hold: %s\n", ids[0])
		if heldParent != nil {
			stdoutPrintf(cmd, "  Warning: still on hold through parent %s\n", *heldParent)
		}
		return nil
	},
}

// init wires command flags and registration.
func init() {
	holdCmd.Flags().StringVar(&holdReason, "reason", "", "Optional reason for the hold, shown by faz show and the kanban details")
	rootCmd.AddCommand(holdCmd)
	rootCmd.AddCommand(unholdCmd)
}
