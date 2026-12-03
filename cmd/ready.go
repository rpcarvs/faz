package cmd

import "github.com/spf13/cobra"

var readyCmd = &cobra.Command{
	Use:   "ready",
	Short: "List unblocked open work that is not on hold",
	RunE: func(cmd *cobra.Command, args []string) error {
		svc, sqlDB, err := openService()
		if err != nil {
			return err
		}
		defer func() { _ = sqlDB.Close() }()

		issues, err := svc.Ready()
		if err != nil {
			return err
		}

		heldCount, err := svc.HeldWorkCount()
		if err != nil {
			return err
		}

		if len(issues) == 0 {
			stdoutPrintln(cmd, "No ready work")
		} else {
			printIssueList(cmd.OutOrStdout(), issues)
		}
		switch {
		case heldCount == 1:
			stdoutPrintln(cmd, "1 held issue is not shown (faz list --held)")
		case heldCount > 1:
			stdoutPrintf(cmd, "%d held issues are not shown (faz list --held)\n", heldCount)
		}
		return nil
	},
}

// init wires command flags and registration.
func init() {
	rootCmd.AddCommand(readyCmd)
}
