package service

import (
	"testing"

	"github.com/rpcarvs/faz/internal/db"
	"github.com/rpcarvs/faz/internal/model"
	"github.com/rpcarvs/faz/internal/repo"
)

// TestHoldNormalizesIDAndReason verifies ID normalization and the blank-reason rule.
func TestHoldNormalizesIDAndReason(t *testing.T) {
	dbPath, err := db.EnsureProjectFiles(t.TempDir())
	if err != nil {
		t.Fatalf("ensure project files: %v", err)
	}
	sqlDB, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer func() { _ = sqlDB.Close() }()
	if err := db.Migrate(sqlDB); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	svc := NewIssueService(repo.NewIssueRepo(sqlDB), "faz")
	id, err := svc.Create(model.Issue{Title: "Task", Type: "task"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if _, err := svc.Hold(" "+id+" ", testStringPtr("  waiting  ")); err != nil {
		t.Fatalf("hold: %v", err)
	}
	if _, err := svc.Hold(id, testStringPtr("   ")); err != nil {
		t.Fatalf("hold with blank reason: %v", err)
	}
	issue, err := svc.Get(id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if issue.HoldReason == nil || *issue.HoldReason != "waiting" {
		t.Fatalf("hold reason = %v, want trimmed reason kept after blank re-hold", issue.HoldReason)
	}

	if _, err := svc.Unhold(id); err != nil {
		t.Fatalf("unhold: %v", err)
	}
	if _, err := svc.Hold("not an id", nil); err == nil {
		t.Fatalf("hold accepted an invalid ID")
	}
}
