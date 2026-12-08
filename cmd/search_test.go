package cmd

import (
	"strings"
	"testing"

	"github.com/rpcarvs/faz/internal/model"
)

// TestSearchCommand verifies the result format, argument join, filters, the no-match message, and errors.
func TestSearchCommand(t *testing.T) {
	svc := setupHoldProject(t)
	decision := mustCreate(t, svc, model.Issue{Title: "Choose lease TTL for claims", Type: "decision", Description: "Pick a length."})
	bug := mustCreate(t, svc, model.Issue{Title: "Fix stale monitor refreshes", Type: "bug", Description: "Monitor misses WAL events."})
	mustCreate(t, svc, model.Issue{Title: "Write docs", Type: "task", Description: "Explain the lease command."})
	reason := "We keep a claim lease of 10m so stale workers release work."
	if err := svc.Close(decision, &reason); err != nil {
		t.Fatalf("close decision: %v", err)
	}
	holdReason := "Waiting for the upstream fix."
	if _, err := svc.Hold(bug, &holdReason); err != nil {
		t.Fatalf("hold bug: %v", err)
	}
	closed, err := svc.Get(decision)
	if err != nil {
		t.Fatalf("get decision: %v", err)
	}

	out := assertStdout(t, []string{"search", "lease"},
		decision+" [decision closed "+closed.ClosedAt.Format("2006-01-02")+"] Choose lease TTL for claims\n"+
			"  close reason: We keep a claim [lease] of 10m so stale workers release work.\n",
		"\n2 results. Run faz show <id> for details.\n")
	if !strings.HasPrefix(out, decision+" ") {
		t.Fatalf("title match is not first: %q", out)
	}

	// Several arguments form one query. A title-only match has no snippet line. Held issues show the hold cue.
	assertStdout(t, []string{"search", "monitor", "refreshes"},
		bug+" [bug open ", "] "+ansiRed+"[On Hold]"+ansiReset+" Fix stale monitor refreshes\n",
		"  description: [Monitor] misses WAL events.\n", "\n1 result. Run faz show <id> for details.\n")
	out = assertStdout(t, []string{"search", "refreshes"}, "\n1 result.")
	if strings.Contains(out, "  ") {
		t.Fatalf("title-only match printed a snippet line: %q", out)
	}

	// Filters and limit.
	assertStdout(t, []string{"search", "lease", "--type", "task"}, "Write docs", "\n1 result.")
	assertStdout(t, []string{"search", "lease", "--status", "open"}, "Write docs", "\n1 result.")
	assertStdout(t, []string{"search", "lease", "--limit", "1"}, "Choose lease TTL", "\n1 result.")

	// No match is not an error. Bad input is an error.
	assertStdout(t, []string{"search", "zebra", "unicorn"}, "No issues match: zebra unicorn\n")
	assertCommandError(t, []string{"search", "   "}, "search query cannot be empty")
	assertCommandError(t, []string{"search", "lease", "--limit", "0"}, "search limit must be greater than 0")
	assertCommandError(t, []string{"search", "lease", "--type", "story"}, `invalid type "story"`)
}
