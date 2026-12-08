package repo

import (
	"errors"
	"strings"
	"testing"

	"github.com/rpcarvs/faz/internal/model"
)

// searchIDs runs a search and returns the hit IDs in rank order.
func searchIDs(t *testing.T, repo *IssueRepo, filter model.SearchFilter) []string {
	t.Helper()
	if filter.Limit == 0 {
		filter.Limit = 10
	}
	hits, err := repo.SearchIssues(filter)
	if err != nil {
		t.Fatalf("search %q: %v", filter.Query, err)
	}
	ids := make([]string, 0, len(hits))
	for _, hit := range hits {
		ids = append(ids, hit.Issue.ID)
	}
	return ids
}

// searchHit returns the hit of one issue, or fails when the search does not find it.
func searchHit(t *testing.T, repo *IssueRepo, query string, id string) model.SearchHit {
	t.Helper()
	hits, err := repo.SearchIssues(model.SearchFilter{Query: query, Limit: 10})
	if err != nil {
		t.Fatalf("search %q: %v", query, err)
	}
	for _, hit := range hits {
		if hit.Issue.ID == id {
			return hit
		}
	}
	t.Fatalf("search %q did not find %s", query, id)
	return model.SearchHit{}
}

// TestSearchIssues verifies ranking, stemming, phrases, snippet fields, filters, and operator-safe input.
// The test database has one connection, so each search also proves that the previous search dropped its index.
func TestSearchIssues(t *testing.T) {
	repo, _ := openTestRepo(t)
	createTestIssues(t, repo,
		model.Issue{ID: "faz-titl", Title: "Add monitor filter", Description: "Show only the claimed rows when the user sets the flag.", Type: "feature", Priority: 1},
		model.Issue{ID: "faz-desc", Title: "Kanban colors", Description: "Use a\nfilter   for the card color. The filter is optional.", Type: "task", Priority: 1},
		model.Issue{ID: "faz-clos", Title: "Parser cleanup", Description: "Refactor the tokenizer code.", Type: "chore", Priority: 2},
		model.Issue{ID: "faz-hold", Title: "Export API", Description: "Write JSON output.", Type: "feature", Priority: 2},
		model.Issue{ID: "faz-phra", Title: "Release notes", Description: "Keep the release checklist current.", Type: "task", Priority: 3},
		model.Issue{ID: "faz-word", Title: "Docs pass", Description: "Add a checklist for each release.", Type: "task", Priority: 3},
	)
	if err := repo.CloseIssue("faz-clos", stringPtr("Superseded by the new tokenizer.")); err != nil {
		t.Fatalf("close: %v", err)
	}
	if _, err := repo.HoldIssue("faz-hold", stringPtr("Waiting for the vendor contract.")); err != nil {
		t.Fatalf("hold: %v", err)
	}

	// The title weight ranks one title match above two description matches in rows of equal length.
	// "filters" finds "filter" through stemming.
	if got := searchIDs(t, repo, model.SearchFilter{Query: "filters"}); strings.Join(got, ",") != "faz-titl,faz-desc" {
		t.Fatalf("filters = %v, want title match first", got)
	}
	if hit := searchHit(t, repo, "filters", "faz-titl"); hit.Field != "" || hit.Snippet != "" {
		t.Fatalf("title-only hit = %q %q, want no snippet", hit.Field, hit.Snippet)
	}
	if hit := searchHit(t, repo, "filters", "faz-desc"); hit.Field != "description" || hit.Snippet != "Use a [filter] for the card color. The [filter] is optional." {
		t.Fatalf("description hit = %q %q", hit.Field, hit.Snippet)
	}

	// Closed and held issues are found by default, with the label of the matched field.
	// A tie between fields goes to the close reason. More matched words win over the tie order.
	if hit := searchHit(t, repo, "tokenizer", "faz-clos"); hit.Field != "close reason" || !strings.Contains(hit.Snippet, "[tokenizer]") {
		t.Fatalf("close reason hit = %q %q", hit.Field, hit.Snippet)
	}
	if hit := searchHit(t, repo, "refactor tokenizer", "faz-clos"); hit.Field != "description" || hit.Snippet != "[Refactor] the [tokenizer] code." {
		t.Fatalf("description with more matches = %q %q", hit.Field, hit.Snippet)
	}
	if hit := searchHit(t, repo, "vendor", "faz-hold"); hit.Field != "hold reason" || !strings.Contains(hit.Snippet, "[vendor]") {
		t.Fatalf("hold reason hit = %q %q", hit.Field, hit.Snippet)
	}

	// A quoted phrase finds only the exact word order. Words without quotes match any of them.
	if got := searchIDs(t, repo, model.SearchFilter{Query: `"release checklist"`}); strings.Join(got, ",") != "faz-phra" {
		t.Fatalf("phrase = %v, want faz-phra only", got)
	}
	if got := searchIDs(t, repo, model.SearchFilter{Query: "release checklist"}); len(got) != 2 {
		t.Fatalf("words = %v, want both release issues", got)
	}

	// Type, status, and limit filters.
	if got := searchIDs(t, repo, model.SearchFilter{Query: "filter", Type: "task"}); strings.Join(got, ",") != "faz-desc" {
		t.Fatalf("type filter = %v", got)
	}
	if got := searchIDs(t, repo, model.SearchFilter{Query: "filter tokenizer", Status: "closed"}); strings.Join(got, ",") != "faz-clos" {
		t.Fatalf("status filter = %v", got)
	}
	if got := searchIDs(t, repo, model.SearchFilter{Query: "filter", Limit: 1}); strings.Join(got, ",") != "faz-titl" {
		t.Fatalf("limit = %v", got)
	}

	// FTS5 operators and punctuation are plain text.
	for _, query := range []string{"NOT filter", "a:b filter", "filter*", "(filter", `filter "lone quote`, `NEAR(filter) ^filter -filter`} {
		if got := searchIDs(t, repo, model.SearchFilter{Query: query}); len(got) == 0 {
			t.Fatalf("query %q found nothing", query)
		}
	}
	for _, query := range []string{"(", `"`, `"" *`} {
		if _, err := repo.SearchIssues(model.SearchFilter{Query: query, Limit: 10}); !errors.Is(err, ErrSearchNoWords) {
			t.Fatalf("query %q error = %v, want ErrSearchNoWords", query, err)
		}
	}
}

// TestSearchMatchExpression verifies that the query text becomes quoted terms joined with OR.
func TestSearchMatchExpression(t *testing.T) {
	cases := map[string]string{
		`why the monitor-filter?`:       `"why" OR "the" OR "monitor" OR "filter"`,
		`claim "hold reason" later`:     `"claim" OR "hold reason" OR "later"`,
		`a:b NOT x* "unbalanced phrase`: `"a" OR "b" OR "NOT" OR "x" OR "unbalanced phrase"`,
		`café naïve 2026`:               `"café" OR "naïve" OR "2026"`,
	}
	for query, want := range cases {
		got, err := searchMatchExpression(query)
		if err != nil || got != want {
			t.Fatalf("searchMatchExpression(%q) = %q, %v; want %q", query, got, err, want)
		}
	}
}
