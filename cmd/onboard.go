package cmd

import "github.com/spf13/cobra"

var onboardCmd = &cobra.Command{
	Use:   "onboard",
	Short: "Show a quick faz introduction",
	Run: func(cmd *cobra.Command, args []string) {
		stdoutPrintln(cmd, "## Issue Tracking")
		stdoutPrintln(cmd)
		stdoutPrintln(cmd, "This project uses **faz** for issue tracking.")
		stdoutPrintln(cmd, "Run `faz recap` for a fuller command reference.")
		stdoutPrintln(cmd, "Faz resolves the current Git repository root, so commands can run from any subdirectory.")
		stdoutPrintln(cmd)
		stdoutPrintln(cmd, "**Agent quick start:**")
		stdoutPrintln(cmd, "- `faz info` - Show open count and latest completed tasks")
		stdoutPrintln(cmd, "- `faz ready` - Find unblocked work")
		stdoutPrintln(cmd, "- `faz create \"Title\" --type task --priority 2` - Create issue")
		stdoutPrintln(cmd, "- `faz dep add <task-id> <blocker-id>` - Mark blocked work")
		stdoutPrintln(cmd, "- `faz claim <id>` - Claim work and mark in_progress")
		stdoutPrintln(cmd, "- `faz show <id>` - Read details, children, and dependencies")
		stdoutPrintln(cmd, "- `faz search \"<words>\"` - Find why code exists and what was decided or done before, in existing issues")
		stdoutPrintln(cmd, "- `faz close <id> --reason \"...\"` - Complete work and record the outcome, conclusions, and checks")
		stdoutPrintln(cmd, "- `faz hold <id> --reason \"...\"` - Defer an issue when the user says it is for later; `faz unhold <id>` resumes it")
		stdoutPrintln(cmd)
		stdoutPrintln(cmd, "**Rules of use:**")
		stdoutPrintln(cmd, "- Read-only questions, research, exploration, reviews, and diagnosis need no investigation task, claim, or Faz approval")
		stdoutPrintln(cmd, "- Automatically create or reuse issues for identified bugs, including during read-only work; filing does not authorize fixing")
		stdoutPrintln(cmd, "- If Faz or a repository is unavailable, complete read-only requests and report any inability to file bugs; do not initialize a repository solely for tracking")
		stdoutPrintln(cmd, "- Create atomic issues with rich descriptions for planned changes and obtain approval before implementation")
		stdoutPrintln(cmd, "- Classify each issue type: task, bug, feature, chore, decision")
		stdoutPrintln(cmd, "- Use epics as containers and child issues as executable work")
		stdoutPrintln(cmd, "- Set blockers explicitly with `faz dep` when work depends on other work")
		stdoutPrintln(cmd, "- Use `faz update` when requirements change; close finished work with `faz close --reason`, not with closing notes in the description")
		stdoutPrintln(cmd)
		stdoutPrintln(cmd, "**Claim safety:**")
		stdoutPrintln(cmd, "- Claim exactly one non-epic issue before implementation, not for read-only assistance or bug filing")
		stdoutPrintln(cmd, "- `in_progress` is set by `faz claim`, not by `faz update --status`")
		stdoutPrintln(cmd, "- If `faz claim` says the issue is already claimed, pick another ready issue")
		stdoutPrintln(cmd, "- Never claim or work on issues marked `[On Hold]`; hold or unhold issues only on the user's instruction")
	},
}

// init wires command flags and registration.
func init() {
	rootCmd.AddCommand(onboardCmd)
}
