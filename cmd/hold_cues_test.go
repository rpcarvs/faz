package cmd

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/rpcarvs/faz/internal/model"
)

// TestPrintIssueListShowsHoldCue verifies the cue position and that closed issues never show it.
func TestPrintIssueListShowsHoldCue(t *testing.T) {
	heldAt := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	parent := "faz-epic"
	issues := []model.Issue{
		{ID: "faz-held", Title: "Held", Type: "task", Priority: 1, Status: "open", HeldAt: &heldAt},
		{ID: "faz-epic.1", Title: "Inherited", Type: "task", Priority: 2, Status: "open", ParentID: &parent, ParentHeldAt: &heldAt},
		{ID: "faz-epic.2", Title: "Closed", Type: "task", Priority: 2, Status: "closed", ParentID: &parent, ParentHeldAt: &heldAt},
		{ID: "faz-free", Title: "Free", Type: "task", Priority: 1, Status: "open"},
	}
	var out bytes.Buffer
	printIssueList(&out, issues)
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	cue := ansiRed + "[On Hold]" + ansiReset + " "

	wants := []struct {
		line   string
		prefix string
		held   bool
	}{
		{line: lines[0], prefix: "○ faz-held " + cue + colorizePriority(1), held: true},
		{line: lines[1], prefix: "○ faz-epic.1 " + cue + colorizePriority(2), held: true},
		{line: lines[2], prefix: ansiGray + "✓ faz-epic.2 [P2]", held: false},
		{line: lines[3], prefix: "○ faz-free " + colorizePriority(1), held: false},
	}
	for _, want := range wants {
		if !strings.HasPrefix(want.line, want.prefix) {
			t.Fatalf("line = %q, want prefix %q", want.line, want.prefix)
		}
		if strings.Contains(want.line, "[On Hold]") != want.held {
			t.Fatalf("line %q hold cue presence != %v", want.line, want.held)
		}
	}

	frame, err := buildMonitorFrame(newMonitorStubService([][]model.Issue{issues}), model.ListFilter{})
	if err != nil {
		t.Fatalf("build monitor frame: %v", err)
	}
	if strings.Count(frame, "[On Hold]") != 2 {
		t.Fatalf("monitor frame = %q, want two hold cues", frame)
	}
}

// TestShowPrintsHoldDetails verifies own, inherited and combined holds and unchanged output without holds.
func TestShowPrintsHoldDetails(t *testing.T) {
	svc := setupHoldProject(t)
	epic := mustCreate(t, svc, model.Issue{Title: "Epic", Type: "epic"})
	child := mustCreate(t, svc, model.Issue{Title: "Child", Type: "task", ParentID: &epic})
	free := mustCreate(t, svc, model.Issue{Title: "Free", Type: "task"})

	out := assertStdout(t, []string{"show", free})
	if strings.Contains(out, "Hold") {
		t.Fatalf("show of an unheld issue printed hold lines: %q", out)
	}

	if _, err := svc.Hold(epic, stringPointer("epic reason")); err != nil {
		t.Fatalf("hold epic: %v", err)
	}
	out = assertStdout(t, []string{"show", child}, "Parent hold: "+epic+" on hold since ", "Parent hold reason: epic reason")
	if strings.Contains(out, "\nHold:") {
		t.Fatalf("inherited-only hold printed an own hold line: %q", out)
	}

	if _, err := svc.Hold(child, stringPointer("own reason")); err != nil {
		t.Fatalf("hold child: %v", err)
	}
	assertStdout(t, []string{"show", child}, "Hold: on hold since ", "Hold reason: own reason", "Parent hold: "+epic)
	assertStdout(t, []string{"show", epic}, "Hold: on hold since ", "Hold reason: epic reason", "  "+child+" "+ansiRed+"[On Hold]")
}

// TestInfoReadyAndListReportHolds verifies the info count, the ready note and the list hold filters.
func TestInfoReadyAndListReportHolds(t *testing.T) {
	svc := setupHoldProject(t)
	epic := mustCreate(t, svc, model.Issue{Title: "Epic", Type: "epic"})
	child := mustCreate(t, svc, model.Issue{Title: "Child", Type: "task", ParentID: &epic})
	free := mustCreate(t, svc, model.Issue{Title: "Free", Type: "task"})

	out := assertStdout(t, []string{"info"}, "Open issues: 3\n")
	if strings.Contains(out, "on hold") {
		t.Fatalf("info without holds mentions holds: %q", out)
	}
	out = assertStdout(t, []string{"ready"}, child, free)
	if strings.Contains(out, "not shown") {
		t.Fatalf("ready without holds printed a note: %q", out)
	}

	if _, err := svc.Hold(epic, nil); err != nil {
		t.Fatalf("hold epic: %v", err)
	}
	assertStdout(t, []string{"info"}, "Open issues: 3 (2 on hold)")
	assertStdout(t, []string{"ready"}, free, "1 held issue is not shown (faz list --held)")

	held := assertStdout(t, []string{"list", "--held"}, epic, child)
	if strings.Contains(held, free) {
		t.Fatalf("list --held includes an unheld issue: %q", held)
	}
	active := assertStdout(t, []string{"list", "--active"}, free)
	if strings.Contains(active, child) || strings.Contains(active, epic) {
		t.Fatalf("list --active includes held issues: %q", active)
	}
	assertCommandError(t, []string{"list", "--held", "--active"}, "none of the others can be")

	if _, err := svc.Hold(free, nil); err != nil {
		t.Fatalf("hold free task: %v", err)
	}
	assertStdout(t, []string{"ready"}, "No ready work", "2 held issues are not shown (faz list --held)")
}
