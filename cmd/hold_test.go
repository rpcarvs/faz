package cmd

import (
	"strings"
	"testing"

	"github.com/rpcarvs/faz/internal/model"
	"github.com/rpcarvs/faz/internal/service"
)

// setupHoldProject initializes faz in a temporary repository and returns an open service.
func setupHoldProject(t *testing.T) *service.IssueService {
	t.Helper()
	root := initGitRepo(t)
	restore := chdir(t, root)
	t.Cleanup(restore)
	runInitForTest(t)

	svc, sqlDB, err := openService()
	if err != nil {
		t.Fatalf("open service: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return svc
}

// mustCreate stores an issue through the service or fails the test.
func mustCreate(t *testing.T, svc *service.IssueService, issue model.Issue) string {
	t.Helper()
	id, err := svc.Create(issue)
	if err != nil {
		t.Fatalf("create %q: %v", issue.Title, err)
	}
	return id
}

// assertStdout runs a command and checks that it succeeds with the wanted stdout lines and no stderr.
func assertStdout(t *testing.T, args []string, want ...string) string {
	t.Helper()
	stdout, stderr, err := executeRootCommand(t, args...)
	if err != nil {
		t.Fatalf("%v failed: %v", args, err)
	}
	if stderr != "" {
		t.Fatalf("%v stderr = %q", args, stderr)
	}
	for _, line := range want {
		if !strings.Contains(stdout, line) {
			t.Fatalf("%v stdout = %q, want substring %q", args, stdout, line)
		}
	}
	return stdout
}

// assertCommandError runs a command and checks that it fails with the wanted message.
func assertCommandError(t *testing.T, args []string, want string) {
	t.Helper()
	_, _, err := executeRootCommand(t, args...)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("%v error = %v, want substring %q", args, err, want)
	}
}

// TestHoldAndUnholdCommands verifies hold output, claim release, claim rejection and unhold rules.
func TestHoldAndUnholdCommands(t *testing.T) {
	svc := setupHoldProject(t)
	epic := mustCreate(t, svc, model.Issue{Title: "Epic", Type: "epic"})
	claimed := mustCreate(t, svc, model.Issue{Title: "Claimed", Type: "task", ParentID: &epic})
	own := mustCreate(t, svc, model.Issue{Title: "Own hold", Type: "task", ParentID: &epic})
	if _, _, err := executeRootCommand(t, "claim", claimed); err != nil {
		t.Fatalf("claim child: %v", err)
	}

	assertStdout(t, []string{"hold", own, "--reason", "waiting for review"}, "Held issue: "+own, "Reason: waiting for review")
	out := assertStdout(t, []string{"hold", own}, "Reason: waiting for review")
	if strings.Contains(out, "Released claim") {
		t.Fatalf("hold without claims reported a release: %q", out)
	}
	assertStdout(t, []string{"hold", epic}, "Held issue: "+epic, "Released claim: "+claimed)

	assertCommandError(t, []string{"claim", claimed}, "is on hold and cannot be claimed")
	assertCommandError(t, []string{"unhold", claimed}, "on hold through its parent")
	assertStdout(t, []string{"unhold", own}, "Removed hold: "+own, "Warning: still on hold through parent "+epic)
	out = assertStdout(t, []string{"unhold", epic}, "Removed hold: "+epic)
	if strings.Contains(out, "Warning") {
		t.Fatalf("unhold of a root issue printed a warning: %q", out)
	}
	assertCommandError(t, []string{"unhold", epic}, "is not on hold")
	assertCommandError(t, []string{"hold", own, claimed}, "accepts 1 arg")
	if _, _, err := executeRootCommand(t, "close", own); err != nil {
		t.Fatalf("close: %v", err)
	}
	assertCommandError(t, []string{"hold", own}, "is closed and cannot be put on hold")
}

// TestHoldHintsAppearInHelpRecapAndOnboard verifies that agents and users can discover the hold commands.
func TestHoldHintsAppearInHelpRecapAndOnboard(t *testing.T) {
	setupHoldProject(t)
	tests := []struct {
		args []string
		want []string
	}{
		{args: []string{"help", "hold"}, want: []string{"faz hold faz-ab12.3 --reason", "faz list --held"}},
		{args: []string{"help", "unhold"}, want: []string{"faz unhold faz-ab12"}},
		{args: []string{"recap"}, want: []string{"  hold     ", "  unhold   ", "Hold rules"}},
		{args: []string{"onboard"}, want: []string{"`faz hold <id> --reason", "`faz unhold <id>`", "[On Hold]"}},
	}
	for _, tc := range tests {
		assertStdout(t, tc.args, tc.want...)
	}
}
