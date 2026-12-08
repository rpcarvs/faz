package service

import (
	"testing"

	"github.com/rpcarvs/faz/internal/db"
	"github.com/rpcarvs/faz/internal/model"
	"github.com/rpcarvs/faz/internal/repo"
)

// TestSearchValidatesFilter verifies that bad search input fails before the search and that a valid search runs.
func TestSearchValidatesFilter(t *testing.T) {
	dbPath, err := db.EnsureProjectFiles(t.TempDir())
	if err != nil {
		t.Fatalf("ensure project files: %v", err)
	}
	sqlDB, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer func() { _ = sqlDB.Close() }()
	if err := db.Migrate(sqlDB); err != nil {
		t.Fatalf("migrate db: %v", err)
	}
	svc := NewIssueService(repo.NewIssueRepo(sqlDB), "faz")
	if _, err := svc.Create(model.Issue{Title: "Plan the epic", Type: "epic", Priority: 1, Status: "open"}); err != nil {
		t.Fatalf("create issue: %v", err)
	}

	invalid := map[string]model.SearchFilter{
		"blank query": {Query: " \t\n ", Limit: 10},
		"zero limit":  {Query: "epic", Limit: 0},
		"bad type":    {Query: "epic", Type: "story", Limit: 10},
		"bad status":  {Query: "epic", Status: "done", Limit: 10},
		"no words":    {Query: "*", Limit: 10},
	}
	for name, filter := range invalid {
		if _, err := svc.Search(filter); err == nil {
			t.Fatalf("%s: expected an error", name)
		}
	}

	hits, err := svc.Search(model.SearchFilter{Query: "  epic  ", Type: "epic", Status: "open", Limit: 10})
	if err != nil || len(hits) != 1 {
		t.Fatalf("valid search = %d hits, err %v; want 1 hit", len(hits), err)
	}
}
