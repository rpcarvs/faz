package repo

import (
	"database/sql"
	"testing"

	"github.com/rpcarvs/faz/internal/db"
	"github.com/rpcarvs/faz/internal/model"
)

// openTestRepo returns a repository on a fresh migrated database and its raw handle for direct SQL setup.
func openTestRepo(t *testing.T) (*IssueRepo, *sql.DB) {
	t.Helper()
	dbPath, err := db.EnsureProjectFiles(t.TempDir())
	if err != nil {
		t.Fatalf("ensure project files: %v", err)
	}
	sqlDB, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.Migrate(sqlDB); err != nil {
		t.Fatalf("migrate db: %v", err)
	}
	return NewIssueRepo(sqlDB), sqlDB
}

// createTestIssues stores issues in order so that parents exist before their children.
func createTestIssues(t *testing.T, repo *IssueRepo, issues ...model.Issue) {
	t.Helper()
	for _, issue := range issues {
		if issue.Status == "" {
			issue.Status = "open"
		}
		if _, err := repo.CreateIssue(issue); err != nil {
			t.Fatalf("create %s: %v", issue.ID, err)
		}
	}
}

// TestHoldFieldsRoundTripThroughReaders verifies own and parent hold fields on single and list reads.
func TestHoldFieldsRoundTripThroughReaders(t *testing.T) {
	repo, sqlDB := openTestRepo(t)
	createTestIssues(t, repo,
		model.Issue{ID: "faz-hold", Title: "Epic", Type: "epic", Priority: 1},
		model.Issue{ID: "faz-hold.1", Title: "Child", Type: "task", Priority: 1, ParentID: stringPtr("faz-hold")},
		model.Issue{ID: "faz-free", Title: "Free", Type: "task", Priority: 1},
	)
	if _, err := sqlDB.Exec(`UPDATE issues SET held_at = '2026-12-01 10:00:00', hold_reason = 'waiting' WHERE public_id = 'faz-hold'`); err != nil {
		t.Fatalf("hold epic: %v", err)
	}
	if _, err := sqlDB.Exec(`UPDATE issues SET held_at = '2026-12-02 11:00:00' WHERE public_id = 'faz-hold.1'`); err != nil {
		t.Fatalf("hold child: %v", err)
	}

	child, err := repo.GetIssue("faz-hold.1")
	if err != nil {
		t.Fatalf("get child: %v", err)
	}
	if child.HeldAt == nil || child.HeldAt.Format("2006-01-02 15:04") != "2026-12-02 11:00" || child.HoldReason != nil {
		t.Fatalf("child own hold = (%v, %v)", child.HeldAt, child.HoldReason)
	}
	if child.ParentHeldAt == nil || child.ParentHoldReason == nil || *child.ParentHoldReason != "waiting" {
		t.Fatalf("child parent hold = (%v, %v)", child.ParentHeldAt, child.ParentHoldReason)
	}

	issues, err := repo.ListIssues(model.ListFilter{})
	if err != nil {
		t.Fatalf("list issues: %v", err)
	}
	held := make(map[string]bool, len(issues))
	for _, issue := range issues {
		held[issue.ID] = issue.IsHeld()
	}
	want := map[string]bool{"faz-hold": true, "faz-hold.1": true, "faz-free": false}
	for id, expected := range want {
		if held[id] != expected {
			t.Fatalf("%s IsHeld = %v, want %v (all: %v)", id, held[id], expected, held)
		}
	}

	if _, err := sqlDB.Exec(`UPDATE issues SET status = 'closed' WHERE public_id = 'faz-hold.1'`); err != nil {
		t.Fatalf("close child: %v", err)
	}
	closed, err := repo.GetIssue("faz-hold.1")
	if err != nil {
		t.Fatalf("get closed child: %v", err)
	}
	if closed.IsHeld() {
		t.Fatalf("closed child reports a hold")
	}
}
