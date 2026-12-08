package repo

import (
	"errors"
	"testing"
	"time"

	"github.com/rpcarvs/faz/internal/model"
)

// readyIDs returns the set of IDs that ReadyIssues reports.
func readyIDs(t *testing.T, repo *IssueRepo) map[string]bool {
	t.Helper()
	issues, err := repo.ReadyIssues()
	if err != nil {
		t.Fatalf("ready issues: %v", err)
	}
	ids := make(map[string]bool, len(issues))
	for _, issue := range issues {
		ids[issue.ID] = true
	}
	return ids
}

// TestHoldExcludesIssuesFromReadyAndClaim verifies own and inherited holds in ready and claim.
func TestHoldExcludesIssuesFromReadyAndClaim(t *testing.T) {
	repo, _ := openTestRepo(t)
	createTestIssues(t, repo,
		model.Issue{ID: "faz-epic", Title: "Epic", Type: "epic", Priority: 1},
		model.Issue{ID: "faz-epic.1", Title: "Child", Type: "task", Priority: 1, ParentID: stringPtr("faz-epic")},
		model.Issue{ID: "faz-solo", Title: "Solo", Type: "task", Priority: 1},
		model.Issue{ID: "faz-free", Title: "Free", Type: "task", Priority: 1},
	)
	if _, err := repo.HoldIssue("faz-epic", nil); err != nil {
		t.Fatalf("hold epic: %v", err)
	}
	if _, err := repo.HoldIssue("faz-solo", nil); err != nil {
		t.Fatalf("hold solo: %v", err)
	}

	ready := readyIDs(t, repo)
	if ready["faz-epic.1"] || ready["faz-solo"] || !ready["faz-free"] {
		t.Fatalf("ready while held = %v", ready)
	}
	for _, id := range []string{"faz-epic.1", "faz-solo"} {
		if err := repo.ClaimIssue(id, time.Hour); !errors.Is(err, ErrIssueOnHold) {
			t.Fatalf("claim %s error = %v, want ErrIssueOnHold", id, err)
		}
		if issue := mustGetIssue(t, repo, id); issue.Status != "open" || issue.ClaimedAt != nil {
			t.Fatalf("rejected claim changed %s: status %s, claimed_at %v", id, issue.Status, issue.ClaimedAt)
		}
	}

	for _, id := range []string{"faz-epic", "faz-solo"} {
		if _, err := repo.UnholdIssue(id); err != nil {
			t.Fatalf("unhold %s: %v", id, err)
		}
	}
	ready = readyIDs(t, repo)
	if !ready["faz-epic.1"] || !ready["faz-solo"] {
		t.Fatalf("ready after unhold = %v", ready)
	}
	if err := repo.ClaimIssue("faz-epic.1", time.Hour); err != nil {
		t.Fatalf("claim after unhold: %v", err)
	}
}

// TestCloseClearsHoldAndReopenFollowsParent verifies close and reopen behavior for held issues.
func TestCloseClearsHoldAndReopenFollowsParent(t *testing.T) {
	repo, _ := openTestRepo(t)
	createTestIssues(t, repo,
		model.Issue{ID: "faz-epic", Title: "Epic", Type: "epic", Priority: 1},
		model.Issue{ID: "faz-epic.1", Title: "Child", Type: "task", Priority: 1, ParentID: stringPtr("faz-epic")},
		model.Issue{ID: "faz-solo", Title: "Solo", Type: "task", Priority: 1},
	)
	for _, id := range []string{"faz-solo", "faz-epic.1", "faz-epic"} {
		if _, err := repo.HoldIssue(id, stringPtr("later")); err != nil {
			t.Fatalf("hold %s: %v", id, err)
		}
	}
	for _, id := range []string{"faz-solo", "faz-epic.1"} {
		if err := repo.CloseIssue(id, nil); err != nil {
			t.Fatalf("close %s: %v", id, err)
		}
		closed := mustGetIssue(t, repo, id)
		if closed.HeldAt != nil || closed.HoldReason != nil {
			t.Fatalf("close kept hold on %s: (%v, %v)", id, closed.HeldAt, closed.HoldReason)
		}
		if err := repo.ReopenIssue(id); err != nil {
			t.Fatalf("reopen %s: %v", id, err)
		}
	}
	if mustGetIssue(t, repo, "faz-solo").IsHeld() {
		t.Fatalf("reopened standalone issue is still held")
	}
	child := mustGetIssue(t, repo, "faz-epic.1")
	if child.HeldAt != nil || !child.IsHeld() {
		t.Fatalf("reopened child must be held only through its held epic")
	}
}

// TestReparentUnderHeldParentReleasesClaim verifies claim release when a claimed issue moves under a held parent.
func TestReparentUnderHeldParentReleasesClaim(t *testing.T) {
	repo, _ := openTestRepo(t)
	createTestIssues(t, repo,
		model.Issue{ID: "faz-held", Title: "Held epic", Type: "epic", Priority: 1},
		model.Issue{ID: "faz-open", Title: "Open epic", Type: "epic", Priority: 1},
		model.Issue{ID: "faz-move", Title: "Moved", Type: "task", Priority: 1},
		model.Issue{ID: "faz-stay", Title: "Stays claimed", Type: "task", Priority: 1},
	)
	if _, err := repo.HoldIssue("faz-held", nil); err != nil {
		t.Fatalf("hold epic: %v", err)
	}
	for _, id := range []string{"faz-move", "faz-stay"} {
		if err := repo.ClaimIssue(id, time.Hour); err != nil {
			t.Fatalf("claim %s: %v", id, err)
		}
	}

	if err := repo.UpdateIssue("faz-stay", map[string]any{"parent_public_id": stringPtr("faz-open")}); err != nil {
		t.Fatalf("move under open epic: %v", err)
	}
	if stay := mustGetIssue(t, repo, "faz-stay"); stay.Status != "in_progress" || stay.ClaimedAt == nil {
		t.Fatalf("move under unheld parent changed claim: status %s", stay.Status)
	}

	if err := repo.UpdateIssue("faz-move", map[string]any{"parent_public_id": stringPtr("faz-held"), "title": "Moved task"}); err != nil {
		t.Fatalf("move under held epic: %v", err)
	}
	moved := mustGetIssue(t, repo, "faz-move")
	if moved.Status != "open" || moved.ClaimedAt != nil || moved.ClaimExpiresAt != nil || !moved.IsHeld() {
		t.Fatalf("moved issue = status %s, claim (%v, %v), held %v", moved.Status, moved.ClaimedAt, moved.ClaimExpiresAt, moved.IsHeld())
	}
	if moved.Title != "Moved task" {
		t.Fatalf("other updated fields were lost: title %q", moved.Title)
	}
}

// TestStatusUpdateFollowsCloseAndReopenRules verifies that status updates store the same lifecycle state as close and reopen.
func TestStatusUpdateFollowsCloseAndReopenRules(t *testing.T) {
	repo, _ := openTestRepo(t)
	createTestIssues(t, repo,
		model.Issue{ID: "faz-held", Title: "Held epic", Type: "epic", Priority: 1},
		model.Issue{ID: "faz-task", Title: "Task", Type: "task", Priority: 1},
		model.Issue{ID: "faz-move", Title: "Moved", Type: "task", Priority: 1},
	)
	if err := repo.ClaimIssue("faz-task", time.Hour); err != nil {
		t.Fatalf("claim: %v", err)
	}
	if _, err := repo.HoldIssue("faz-task", stringPtr("later")); err != nil {
		t.Fatalf("hold: %v", err)
	}
	if err := repo.UpdateIssue("faz-task", map[string]any{"status": "closed"}); err != nil {
		t.Fatalf("update to closed: %v", err)
	}
	closed := mustGetIssue(t, repo, "faz-task")
	if closed.Status != "closed" || closed.ClosedAt == nil || closed.ClaimedAt != nil || closed.ClaimExpiresAt != nil || closed.HeldAt != nil || closed.HoldReason != nil {
		t.Fatalf("update to closed = status %s, closed_at %v, claim (%v, %v), hold (%v, %v)",
			closed.Status, closed.ClosedAt, closed.ClaimedAt, closed.ClaimExpiresAt, closed.HeldAt, closed.HoldReason)
	}
	recent, err := repo.RecentCompleted(1)
	if err != nil || len(recent) != 1 || recent[0].ID != "faz-task" {
		t.Fatalf("recent completed = (%v, %v), want faz-task first", issueIDs(recent), err)
	}

	if err := repo.UpdateIssue("faz-task", map[string]any{"status": "open"}); err != nil {
		t.Fatalf("update to open: %v", err)
	}
	if reopened := mustGetIssue(t, repo, "faz-task"); reopened.Status != "open" || reopened.ClosedAt != nil || reopened.ClaimedAt != nil {
		t.Fatalf("update to open = status %s, closed_at %v, claimed_at %v", reopened.Status, reopened.ClosedAt, reopened.ClaimedAt)
	}

	if _, err := repo.HoldIssue("faz-held", nil); err != nil {
		t.Fatalf("hold epic: %v", err)
	}
	if err := repo.ClaimIssue("faz-move", time.Hour); err != nil {
		t.Fatalf("claim moved task: %v", err)
	}
	if err := repo.UpdateIssue("faz-move", map[string]any{"status": "open", "parent_public_id": stringPtr("faz-held")}); err != nil {
		t.Fatalf("update status and parent together: %v", err)
	}
	if moved := mustGetIssue(t, repo, "faz-move"); moved.Status != "open" || moved.ClaimedAt != nil || !moved.IsHeld() {
		t.Fatalf("status and parent update = status %s, claimed_at %v, held %v", moved.Status, moved.ClaimedAt, moved.IsHeld())
	}
}

// TestCloseReasonLifecycle verifies how close, repeated close, status updates and reopen treat the close reason and closed_at.
func TestCloseReasonLifecycle(t *testing.T) {
	repo, sqlDB := openTestRepo(t)
	createTestIssues(t, repo,
		model.Issue{ID: "faz-task", Title: "Task", Type: "task", Priority: 1},
		model.Issue{ID: "faz-stale", Title: "Stale close date", Type: "task", Priority: 1},
	)
	const pastClose = "2020-01-02 03:04:05"
	setClosedAt := func(id, value string) {
		t.Helper()
		if _, err := sqlDB.Exec(`UPDATE issues SET closed_at = ? WHERE public_id = ?`, value, id); err != nil {
			t.Fatalf("set closed_at on %s: %v", id, err)
		}
	}
	assertClosed := func(step, wantReason string, wantPastDate bool) {
		t.Helper()
		issue := mustGetIssue(t, repo, "faz-task")
		reason := "NULL"
		if issue.CloseReason != nil {
			reason = *issue.CloseReason
		}
		if issue.Status != "closed" || issue.ClosedAt == nil || reason != wantReason {
			t.Fatalf("%s: status %s, closed_at %v, reason %q, want closed with reason %q", step, issue.Status, issue.ClosedAt, reason, wantReason)
		}
		if gotPast := issue.ClosedAt.UTC().Format("2006-01-02 15:04:05") == pastClose; gotPast != wantPastDate {
			t.Fatalf("%s: closed_at %v, want original date %v", step, issue.ClosedAt, wantPastDate)
		}
	}

	if err := repo.CloseIssue("faz-task", stringPtr("done")); err != nil {
		t.Fatalf("close with reason: %v", err)
	}
	assertClosed("first close", "done", false)
	recent, err := repo.RecentCompleted(1)
	if err != nil || len(recent) != 1 || recent[0].CloseReason == nil || *recent[0].CloseReason != "done" {
		t.Fatalf("list read of close reason = (%v, %v)", recent, err)
	}

	setClosedAt("faz-task", pastClose)
	if err := repo.CloseIssue("faz-task", stringPtr("amended")); err != nil {
		t.Fatalf("repeated close with reason: %v", err)
	}
	assertClosed("repeated close with reason", "amended", true)
	if err := repo.CloseIssue("faz-task", nil); err != nil {
		t.Fatalf("repeated close without reason: %v", err)
	}
	assertClosed("repeated close without reason", "amended", true)
	if err := repo.UpdateIssue("faz-task", map[string]any{"status": "closed"}); err != nil {
		t.Fatalf("update closed issue to closed: %v", err)
	}
	assertClosed("status update on closed issue", "amended", true)

	if err := repo.ReopenIssue("faz-task"); err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if issue := mustGetIssue(t, repo, "faz-task"); issue.CloseReason != nil || issue.ClosedAt != nil {
		t.Fatalf("reopen kept close state: reason %v, closed_at %v", issue.CloseReason, issue.ClosedAt)
	}
	if err := repo.CloseIssue("faz-task", stringPtr("again")); err != nil {
		t.Fatalf("close after reopen: %v", err)
	}
	if err := repo.UpdateIssue("faz-task", map[string]any{"status": "open"}); err != nil {
		t.Fatalf("update to open: %v", err)
	}
	if issue := mustGetIssue(t, repo, "faz-task"); issue.CloseReason != nil {
		t.Fatalf("update to open kept close reason %q", *issue.CloseReason)
	}

	// An open row with a stale closed_at from older data gets a new close date.
	setClosedAt("faz-stale", pastClose)
	if err := repo.CloseIssue("faz-stale", nil); err != nil {
		t.Fatalf("close stale issue: %v", err)
	}
	stale := mustGetIssue(t, repo, "faz-stale")
	if stale.ClosedAt == nil || stale.ClosedAt.UTC().Format("2006-01-02 15:04:05") == pastClose || stale.CloseReason != nil {
		t.Fatalf("stale close = closed_at %v, reason %v", stale.ClosedAt, stale.CloseReason)
	}
}
