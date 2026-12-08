package repo

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/rpcarvs/faz/internal/model"
)

// seedHoldFamily stores an epic with three children and one standalone task.
func seedHoldFamily(t *testing.T, repo *IssueRepo) {
	t.Helper()
	epic := stringPtr("faz-epic")
	createTestIssues(t, repo,
		model.Issue{ID: "faz-epic", Title: "Epic", Type: "epic", Priority: 1},
		model.Issue{ID: "faz-epic.1", Title: "Claimed child", Type: "task", Priority: 1, ParentID: epic},
		model.Issue{ID: "faz-epic.2", Title: "Open child", Type: "task", Priority: 1, ParentID: epic},
		model.Issue{ID: "faz-epic.3", Title: "Closed child", Type: "task", Priority: 1, ParentID: epic},
		model.Issue{ID: "faz-solo", Title: "Solo", Type: "task", Priority: 1},
	)
	if err := repo.ClaimIssue("faz-epic.1", time.Hour); err != nil {
		t.Fatalf("claim child: %v", err)
	}
	if err := repo.CloseIssue("faz-epic.3", nil); err != nil {
		t.Fatalf("close child: %v", err)
	}
}

// mustGetIssue loads an issue or fails the test.
func mustGetIssue(t *testing.T, repo *IssueRepo, id string) model.Issue {
	t.Helper()
	issue, err := repo.GetIssue(id)
	if err != nil {
		t.Fatalf("get %s: %v", id, err)
	}
	return issue
}

// TestHoldIssueStoresHoldAndKeepsDateOnRepeat verifies dates, reasons and repeat holds.
func TestHoldIssueStoresHoldAndKeepsDateOnRepeat(t *testing.T) {
	repo, sqlDB := openTestRepo(t)
	seedHoldFamily(t, repo)

	if _, err := repo.HoldIssue("faz-solo", stringPtr("waiting for API")); err != nil {
		t.Fatalf("hold: %v", err)
	}
	first := mustGetIssue(t, repo, "faz-solo")
	if first.HeldAt == nil || first.HoldReason == nil || *first.HoldReason != "waiting for API" {
		t.Fatalf("hold fields = (%v, %v)", first.HeldAt, first.HoldReason)
	}
	if _, err := sqlDB.Exec(`UPDATE issues SET held_at = '2026-01-01 00:00:00' WHERE public_id = 'faz-solo'`); err != nil {
		t.Fatalf("backdate hold: %v", err)
	}

	if _, err := repo.HoldIssue("faz-solo", nil); err != nil {
		t.Fatalf("repeat hold without reason: %v", err)
	}
	kept := mustGetIssue(t, repo, "faz-solo")
	if kept.HoldReason == nil || *kept.HoldReason != "waiting for API" {
		t.Fatalf("repeat hold without reason changed reason to %v", kept.HoldReason)
	}

	if _, err := repo.HoldIssue("faz-solo", stringPtr("new reason")); err != nil {
		t.Fatalf("repeat hold with reason: %v", err)
	}
	updated := mustGetIssue(t, repo, "faz-solo")
	if updated.HoldReason == nil || *updated.HoldReason != "new reason" {
		t.Fatalf("repeat hold reason = %v, want new reason", updated.HoldReason)
	}
	if updated.HeldAt == nil || updated.HeldAt.Format("2006-01-02") != "2026-01-01" {
		t.Fatalf("repeat hold changed held_at to %v", updated.HeldAt)
	}
}

// TestHoldIssueReleasesClaims verifies own and child claim release and the reported IDs.
func TestHoldIssueReleasesClaims(t *testing.T) {
	repo, _ := openTestRepo(t)
	seedHoldFamily(t, repo)
	if err := repo.ClaimIssue("faz-solo", time.Hour); err != nil {
		t.Fatalf("claim solo: %v", err)
	}

	released, err := repo.HoldIssue("faz-solo", nil)
	if err != nil {
		t.Fatalf("hold solo: %v", err)
	}
	if !reflect.DeepEqual(released, []string{"faz-solo"}) {
		t.Fatalf("solo released = %v", released)
	}

	released, err = repo.HoldIssue("faz-epic", nil)
	if err != nil {
		t.Fatalf("hold epic: %v", err)
	}
	if !reflect.DeepEqual(released, []string{"faz-epic.1"}) {
		t.Fatalf("epic released = %v, want only the claimed child", released)
	}
	for _, id := range []string{"faz-solo", "faz-epic.1"} {
		issue := mustGetIssue(t, repo, id)
		if issue.Status != "open" || issue.ClaimedAt != nil || issue.ClaimExpiresAt != nil {
			t.Fatalf("%s after hold = status %s, claim (%v, %v)", id, issue.Status, issue.ClaimedAt, issue.ClaimExpiresAt)
		}
	}
	child := mustGetIssue(t, repo, "faz-epic.2")
	if child.HeldAt != nil || !child.IsHeld() {
		t.Fatalf("epic hold must apply to the child without storing a child hold")
	}
	if closed := mustGetIssue(t, repo, "faz-epic.3"); closed.Status != "closed" || closed.IsHeld() {
		t.Fatalf("closed child changed: status %s, held %v", closed.Status, closed.IsHeld())
	}
}

// TestHoldIssueRejectsClosedAndUnknownIssues verifies invalid hold targets change nothing.
func TestHoldIssueRejectsClosedAndUnknownIssues(t *testing.T) {
	repo, _ := openTestRepo(t)
	seedHoldFamily(t, repo)

	if _, err := repo.HoldIssue("faz-epic.3", nil); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Fatalf("hold closed issue error = %v", err)
	}
	if closed := mustGetIssue(t, repo, "faz-epic.3"); closed.HeldAt != nil {
		t.Fatalf("closed issue got a hold")
	}
	if _, err := repo.HoldIssue("faz-none", nil); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("hold unknown issue error = %v", err)
	}
}

// TestUnholdIssueRules verifies own, inherited and combined holds.
func TestUnholdIssueRules(t *testing.T) {
	repo, _ := openTestRepo(t)
	seedHoldFamily(t, repo)

	if _, err := repo.UnholdIssue("faz-solo"); !errors.Is(err, ErrIssueNotOnHold) {
		t.Fatalf("unhold unheld issue error = %v", err)
	}

	if _, err := repo.HoldIssue("faz-epic.2", stringPtr("own")); err != nil {
		t.Fatalf("hold child: %v", err)
	}
	if _, err := repo.HoldIssue("faz-epic", nil); err != nil {
		t.Fatalf("hold epic: %v", err)
	}

	_, err := repo.UnholdIssue("faz-epic.1")
	if !errors.Is(err, ErrIssueHeldThroughParent) || !strings.Contains(err.Error(), "faz-epic") {
		t.Fatalf("unhold inherited-only child error = %v", err)
	}

	stillHeldBy, err := repo.UnholdIssue("faz-epic.2")
	if err != nil {
		t.Fatalf("unhold child with own hold: %v", err)
	}
	if stillHeldBy == nil || *stillHeldBy != "faz-epic" {
		t.Fatalf("still held by = %v, want faz-epic", stillHeldBy)
	}
	child := mustGetIssue(t, repo, "faz-epic.2")
	if child.HeldAt != nil || child.HoldReason != nil || !child.IsHeld() {
		t.Fatalf("child after own unhold = own (%v, %v), held %v", child.HeldAt, child.HoldReason, child.IsHeld())
	}

	if _, err := repo.HoldIssue("faz-epic.2", nil); err != nil {
		t.Fatalf("hold child again: %v", err)
	}
	stillHeldBy, err = repo.UnholdIssue("faz-epic")
	if err != nil || stillHeldBy != nil {
		t.Fatalf("unhold epic = (%v, %v)", stillHeldBy, err)
	}
	if !mustGetIssue(t, repo, "faz-epic.2").IsHeld() {
		t.Fatalf("child own hold did not survive the epic unhold")
	}
	if mustGetIssue(t, repo, "faz-epic.1").IsHeld() {
		t.Fatalf("child without own hold stayed held after the epic unhold")
	}
	if _, err := repo.UnholdIssue("faz-none"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("unhold unknown issue error = %v", err)
	}
}
