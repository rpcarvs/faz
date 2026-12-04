package cmd

import (
	"strings"
	"testing"

	"github.com/rpcarvs/faz/internal/model"
)

// TestPriorityFlagsShowOnlyRealDefaults verifies help defaults and the optional list priority filter.
func TestPriorityFlagsShowOnlyRealDefaults(t *testing.T) {
	svc := setupHoldProject(t)
	urgent := mustCreate(t, svc, model.Issue{Title: "Urgent", Type: "task", Priority: 0})
	normal := mustCreate(t, svc, model.Issue{Title: "Normal", Type: "task", Priority: 2})

	for _, command := range []string{"list", "update"} {
		help := assertStdout(t, []string{command, "--help"}, "--priority")
		for _, line := range strings.Split(help, "\n") {
			if strings.Contains(line, "--priority") && strings.Contains(line, "default") {
				t.Fatalf("%s help shows a priority default it does not apply: %q", command, line)
			}
		}
	}
	assertStdout(t, []string{"create", "--help"}, "(default 2)")

	assertStdout(t, []string{"list"}, urgent, normal)
	filtered := assertStdout(t, []string{"list", "--priority", "0"}, urgent)
	if strings.Contains(filtered, normal) {
		t.Fatalf("list --priority 0 kept a P2 issue: %q", filtered)
	}
}
