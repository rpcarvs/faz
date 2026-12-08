package cmd

import (
	"strings"
	"testing"

	"github.com/rpcarvs/faz/internal/model"
)

// TestCloseReasonCommands verifies close --reason output, the faz show block, amend and reopen, and the flag rules.
func TestCloseReasonCommands(t *testing.T) {
	svc := setupHoldProject(t)
	task := mustCreate(t, svc, model.Issue{Title: "Task", Type: "task", Description: "Task description."})
	first := mustCreate(t, svc, model.Issue{Title: "First", Type: "task"})
	second := mustCreate(t, svc, model.Issue{Title: "Second", Type: "task"})

	assertCommandError(t, []string{"close", first, second, "--reason", "batch"}, "--reason takes exactly one issue ID")
	assertCommandError(t, []string{"close", task, "--reason", "   "}, "close reason cannot be empty")
	for _, id := range []string{task, first, second} {
		if issue, err := svc.Get(id); err != nil || issue.Status != "open" {
			t.Fatalf("rejected close changed %s: status %q, err %v", id, issue.Status, err)
		}
	}

	assertStdout(t, []string{"close", task, "--reason", "  Implemented. Tests pass.  "}, "Closed issue: "+task, "Reason: Implemented. Tests pass.")
	show := assertStdout(t, []string{"show", task}, "Close reason:\nImplemented. Tests pass.\n")
	description := strings.Index(show, "Description:")
	reason := strings.Index(show, "Close reason:")
	children := strings.Index(show, "Children:")
	if description < 0 || reason <= description || children <= reason {
		t.Fatalf("show must print the close reason between description and children: %q", show)
	}

	assertStdout(t, []string{"close", task, "--reason", "Amended."}, "Reason: Amended.")
	assertStdout(t, []string{"show", task}, "Close reason:\nAmended.\n")

	assertStdout(t, []string{"reopen", task}, "Reopened issue: "+task)
	if out := assertStdout(t, []string{"show", task}, "Status: open"); strings.Contains(out, "Close reason:") {
		t.Fatalf("reopened issue still shows a close reason: %q", out)
	}

	if out := assertStdout(t, []string{"close", first, second}, "Closed issue: "+first, "Closed issue: "+second); strings.Contains(out, "Reason:") {
		t.Fatalf("close without --reason printed a reason: %q", out)
	}
}
