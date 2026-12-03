package cmd

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/rpcarvs/faz/internal/db"
	"github.com/rpcarvs/faz/internal/model"
	"github.com/rpcarvs/faz/internal/repo"
	"github.com/rpcarvs/faz/internal/service"
	"github.com/spf13/cobra"
)

const (
	ansiReset  = "\033[0m"
	ansiGray   = "\033[90m"
	ansiGreen  = "\033[32m"
	ansiRed    = "\033[31m"
	ansiOrange = "\033[38;5;208m"
	ansiAmber  = "\033[38;5;214m"
	ansiYellow = "\033[33m"
)

// currentProjectDir resolves the Git repository root for project-scoped commands.
func currentProjectDir() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("resolve working directory: %w", err)
	}
	return gitRootDir(cwd)
}

// gitRootDir returns the absolute Git top-level directory for a path.
func gitRootDir(dir string) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = dir

	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("faz requires a Git repository. Run `git init` first")
	}

	root := strings.TrimSpace(string(output))
	if root == "" {
		return "", fmt.Errorf("git repository root was empty")
	}
	return root, nil
}

// openService opens the initialized project DB and builds the issue service.
func openService() (*service.IssueService, *sql.DB, error) {
	projectDir, err := currentProjectDir()
	if err != nil {
		return nil, nil, err
	}

	sqlDB, _, err := db.OpenProjectDB(projectDir)
	if err != nil {
		if err == db.ErrNotInitialized {
			return nil, nil, fmt.Errorf("faz is not initialized for this Git repository. Run `faz init`")
		}
		return nil, nil, err
	}

	projectName := filepath.Base(projectDir)
	issueRepo := repo.NewIssueRepo(sqlDB)
	return service.NewIssueService(issueRepo, projectName), sqlDB, nil
}

// stdoutPrintln writes line-oriented command output to stdout.
func stdoutPrintln(cmd *cobra.Command, args ...any) {
	_, _ = fmt.Fprintln(cmd.OutOrStdout(), args...)
}

// stdoutPrintf writes formatted command output to stdout.
func stdoutPrintf(cmd *cobra.Command, format string, args ...any) {
	_, _ = fmt.Fprintf(cmd.OutOrStdout(), format, args...)
}

// printIssueTable writes tabular issue rows to the provided writer.
func printIssueTable(writer io.Writer, issues []model.Issue) {
	if len(issues) == 0 {
		_, _ = fmt.Fprintln(writer, "No issues found")
		return
	}

	tableWriter := tabwriter.NewWriter(writer, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintln(tableWriter, "ID\tTYPE\tPRIORITY\tSTATUS\tTITLE")
	for _, issue := range issues {
		_, _ = fmt.Fprintf(tableWriter, "%s\t%s\tP%d\t%s\t%s\n", issue.ID, issue.Type, issue.Priority, issue.Status, issue.Title)
	}
	_ = tableWriter.Flush()
}

// printIssueList writes human-friendly issue lines with symbols and colors.
func printIssueList(writer io.Writer, issues []model.Issue) {
	if len(issues) == 0 {
		_, _ = fmt.Fprintln(writer, "No issues found")
		return
	}
	for _, issue := range issues {
		symbol := statusSymbol(issue.Status)

		priority := colorizePriority(issue.Priority)
		typeLabel := "[" + issue.Type + "]"
		title := issue.Title
		if issue.Status == "closed" {
			line := fmt.Sprintf("%s %s [P%d] %s - %s", symbol, issue.ID, issue.Priority, typeLabel, title)
			_, _ = fmt.Fprintln(writer, ansiGray+line+ansiReset)
			continue
		}
		if issue.Type == "epic" {
			typeLabel = colorizeEpic(typeLabel)
			title = colorizeEpic(title)
		}

		_, _ = fmt.Fprintf(writer, "%s %s %s%s %s - %s\n", symbol, issue.ID, holdCue(issue), priority, typeLabel, title)
	}
}

// printIssueReminder writes a compact issue summary for immediate execution context.
func printIssueReminder(writer io.Writer, issue model.Issue) {
	_, _ = fmt.Fprintf(writer, "  Title: %s\n", issue.Title)
	_, _ = fmt.Fprintf(writer, "  Type: %s\n", issue.Type)
	if issue.ParentID != nil {
		_, _ = fmt.Fprintf(writer, "  Parent: %s\n", *issue.ParentID)
	}
	printIssueSDDAssociations(writer, issue)
	if description := strings.TrimSpace(issue.Description); description != "" {
		_, _ = fmt.Fprintln(writer, "  Description:")
		for _, line := range strings.Split(description, "\n") {
			_, _ = fmt.Fprintf(writer, "    %s\n", line)
		}
	}
}

// printIssueSDDAssociations writes populated SDD context without changing unlinked issue output.
func printIssueSDDAssociations(writer io.Writer, issue model.Issue) {
	if issue.PlanID != nil && strings.TrimSpace(*issue.PlanID) != "" {
		_, _ = fmt.Fprintf(writer, "  SDD Plan: %s (faz-specs/%s.md)\n", *issue.PlanID, *issue.PlanID)
	}
	if issue.WorkID != nil && strings.TrimSpace(*issue.WorkID) != "" {
		_, _ = fmt.Fprintf(writer, "  SDD Work: %s\n", *issue.WorkID)
	}
}

// statusSymbol maps issue status values to list glyphs.
func statusSymbol(status string) string {
	switch status {
	case "open":
		return "○"
	case "in_progress":
		return "◐"
	case "closed":
		return "✓"
	default:
		return "?"
	}
}

// holdCue returns a red on-hold label with a trailing space for held issues, or an empty string.
func holdCue(issue model.Issue) string {
	if !issue.IsHeld() {
		return ""
	}
	return ansiRed + "[On Hold]" + ansiReset + " "
}

// colorizeEpic applies epic-specific color styling for list output.
func colorizeEpic(v string) string {
	return ansiGreen + v + ansiReset
}

// colorizePriority applies a priority color gradient label.
func colorizePriority(priority int) string {
	label := fmt.Sprintf("[P%d]", priority)
	switch priority {
	case 0:
		return ansiRed + label + ansiReset
	case 1:
		return ansiOrange + label + ansiReset
	case 2:
		return ansiAmber + label + ansiReset
	default:
		return ansiYellow + label + ansiReset
	}
}

// parseIDs validates and normalizes one or more public issue IDs.
func parseIDs(args []string) ([]string, error) {
	ids := make([]string, 0, len(args))
	for _, raw := range args {
		id, err := service.NormalizeIssueID(raw)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// defaultDescription trims user-provided description text.
func defaultDescription(input string) string {
	return strings.TrimSpace(input)
}

// fazPaths returns .faz directory and DB file paths for a project.
func fazPaths(projectDir string) (string, string) {
	fazDir := filepath.Join(projectDir, db.DirName)
	return fazDir, filepath.Join(fazDir, db.DBFileName)
}
