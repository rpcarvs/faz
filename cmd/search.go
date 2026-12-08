package cmd

import (
	"strings"

	"github.com/rpcarvs/faz/internal/model"
	"github.com/spf13/cobra"
)

var (
	searchLimit  int
	searchType   string
	searchStatus string
)

var searchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search issue titles, descriptions, and reasons",
	Long: `Search the existing issues for project history. The search does not change issues.

The search reads the title, description, close reason, and hold reason of all issues,
also closed and held issues. An issue matches when it contains one or more of the query words.
The best matches come first, and a title match counts more than a match in the other fields.
The search finds other forms of a word, for example "filters" finds "filter".
Text in double quotes matches only that exact phrase.

Each result shows the ID, type, status, and date: the close date for closed issues, else the create date.
A second line shows the matched part of the description, close reason, or hold reason. Brackets mark the matched words.
Run faz show <id> to read the full issue.`,
	Example: `  # Find why something exists: use a few specific words, not a full question
  faz search monitor claimed filter

  # Find an exact phrase in decisions only
  faz search '"claim lease"' --type decision

  # Show the five best closed matches
  faz search schema migration --status closed --limit 5`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		svc, sqlDB, err := openService()
		if err != nil {
			return err
		}
		defer func() { _ = sqlDB.Close() }()

		query := strings.Join(args, " ")
		hits, err := svc.Search(model.SearchFilter{
			Query:  query,
			Type:   searchType,
			Status: searchStatus,
			Limit:  searchLimit,
		})
		if err != nil {
			return err
		}
		if len(hits) == 0 {
			stdoutPrintf(cmd, "No issues match: %s\n", strings.TrimSpace(query))
			return nil
		}

		for _, hit := range hits {
			issue := hit.Issue
			date := issue.CreatedAt
			if issue.Status == "closed" && issue.ClosedAt != nil {
				date = *issue.ClosedAt
			}
			stdoutPrintf(cmd, "%s [%s %s %s] %s%s\n", issue.ID, issue.Type, issue.Status, date.Format("2006-01-02"), holdCue(issue), issue.Title)
			if hit.Field != "" {
				stdoutPrintf(cmd, "  %s: %s\n", hit.Field, hit.Snippet)
			}
		}

		noun := "results"
		if len(hits) == 1 {
			noun = "result"
		}
		stdoutPrintf(cmd, "\n%d %s. Run faz show <id> for details.\n", len(hits), noun)
		return nil
	},
}

// init wires command flags and registration.
func init() {
	searchCmd.Flags().IntVar(&searchLimit, "limit", 10, "Maximum number of results")
	searchCmd.Flags().StringVar(&searchType, "type", "", "Filter by issue type")
	searchCmd.Flags().StringVar(&searchStatus, "status", "", "Filter by issue status")
	rootCmd.AddCommand(searchCmd)
}
