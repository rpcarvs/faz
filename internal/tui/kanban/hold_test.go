package kanban

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/rpcarvs/faz/internal/model"
)

var ansiSequence = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// useDarkANSI256 renders with a dark 256-color profile for the duration of a test.
func useDarkANSI256(t *testing.T) {
	t.Helper()
	oldProfile := lipgloss.ColorProfile()
	oldDark := lipgloss.HasDarkBackground()
	lipgloss.SetColorProfile(termenv.ANSI256)
	lipgloss.SetHasDarkBackground(true)
	t.Cleanup(func() {
		lipgloss.SetColorProfile(oldProfile)
		lipgloss.SetHasDarkBackground(oldDark)
	})
}

// holdTestIssues returns held, inherited, closed and free issues created one minute apart.
func holdTestIssues() []model.Issue {
	base := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	heldAt := base.Add(time.Hour)
	epic := "p-epic"
	reason := "waiting for API"
	return []model.Issue{
		{ID: "p-epic", Title: "Epic", Type: "epic", Priority: 1, Status: "open", CreatedAt: base, HeldAt: &heldAt, HoldReason: &reason},
		{ID: "p-epic.1", Title: "Inherited", Type: "task", Priority: 1, Status: "open", ParentID: &epic, ParentHeldAt: &heldAt, ParentHoldReason: &reason, CreatedAt: base.Add(4 * time.Minute)},
		{ID: "p-epic.2", Title: "Closed", Type: "task", Priority: 1, Status: "closed", ParentID: &epic, ParentHeldAt: &heldAt, CreatedAt: base.Add(time.Minute)},
		{ID: "p-held", Title: "Held", Type: "task", Priority: 1, Status: "open", HeldAt: &heldAt, CreatedAt: base.Add(3 * time.Minute)},
		{ID: "p-free", Title: "Free", Type: "task", Priority: 1, Status: "open", CreatedAt: base.Add(2 * time.Minute)},
		{ID: "p-old", Title: "Old", Type: "task", Priority: 1, Status: "open", CreatedAt: base.Add(time.Second)},
	}
}

// TestRenderCardShowsHoldCueAtLowerRight verifies the cue color, the bottom-right position and narrow widths.
func TestRenderCardShowsHoldCueAtLowerRight(t *testing.T) {
	useDarkANSI256(t)
	m := NewModel(stubService{})
	byID := make(map[string]model.Issue)
	for _, issue := range holdTestIssues() {
		byID[issue.ID] = issue
	}

	for _, id := range []string{"p-held", "p-epic.1"} {
		card := m.renderCard(byID[id], false, 32)
		assertMarkerStyleContains(t, card, holdLabel, "38;5;203")
		lines := strings.Split(ansiSequence.ReplaceAllString(card, ""), "\n")
		bottomRow := lines[len(lines)-2]
		if !strings.HasSuffix(strings.TrimRight(bottomRow, " │"), holdLabel) {
			t.Fatalf("%s bottom row = %q, want the cue at the right edge", id, bottomRow)
		}
		if len(lines) != cardContentHeight+2 {
			t.Fatalf("%s card has %d rows, want %d", id, len(lines), cardContentHeight+2)
		}
	}
	for _, id := range []string{"p-free", "p-epic.2"} {
		if card := m.renderCard(byID[id], true, 32); strings.Contains(card, holdLabel) {
			t.Fatalf("%s card shows the hold cue", id)
		}
	}

	for _, width := range []int{14, 16, 20} {
		long := byID["p-held"]
		long.Title = "A long title that wraps over two card rows"
		card := m.renderCard(long, false, width)
		if !strings.Contains(card, holdLabel) {
			t.Fatalf("width %d card lost the cue: %q", width, card)
		}
		if rows := strings.Count(card, "\n") + 1; rows != cardContentHeight+2 {
			t.Fatalf("width %d card has %d rows, want %d", width, rows, cardContentHeight+2)
		}
		if maxRenderedLineWidth(card) > width {
			t.Fatalf("width %d card renders %d columns", width, maxRenderedLineWidth(card))
		}
	}
}

// TestColumnsSortHeldIssuesLast verifies held cards go last while each group keeps newest-first order.
func TestColumnsSortHeldIssuesLast(t *testing.T) {
	catalog := buildCatalog(holdTestIssues())
	todo := make([]string, 0)
	for _, issue := range catalog.Columns[scopeAll].Todo {
		todo = append(todo, issue.ID)
	}
	want := []string{"p-free", "p-old", "p-epic.1", "p-held"}
	if !reflect.DeepEqual(todo, want) {
		t.Fatalf("todo order = %v, want %v", todo, want)
	}
}

// TestModalsAndPickerShowHoldDetails verifies hold lines in both modals and the epic picker cue.
func TestModalsAndPickerShowHoldDetails(t *testing.T) {
	useDarkANSI256(t)
	m := visibilityModel(holdTestIssues())
	byID := make(map[string]model.Issue)
	for _, issue := range holdTestIssues() {
		byID[issue.ID] = issue
	}

	inherited := strings.Join(m.detailsModalLines(byID["p-epic.1"], issueDetails{}), "\n")
	for _, want := range []string{"Parent hold: p-epic on hold since 2026-12-03 11:00:00", "Parent hold reason: waiting for API"} {
		if !strings.Contains(inherited, want) {
			t.Fatalf("inherited details = %q, want %q", inherited, want)
		}
	}
	if strings.Contains(inherited, "\nHold:") {
		t.Fatalf("inherited-only details show an own hold: %q", inherited)
	}
	combined := byID["p-epic.1"]
	combined.HeldAt = combined.ParentHeldAt
	combined.HoldReason = stringPtr("own reason")
	combinedText := strings.Join(m.detailsModalLines(combined, issueDetails{}), "\n")
	for _, want := range []string{"Hold: on hold since", "Hold reason: own reason", "Parent hold: p-epic"} {
		if !strings.Contains(combinedText, want) {
			t.Fatalf("combined details = %q, want %q", combinedText, want)
		}
	}
	if free := strings.Join(m.detailsModalLines(byID["p-free"], issueDetails{}), "\n"); strings.Contains(free, "hold") {
		t.Fatalf("unheld details mention a hold: %q", free)
	}

	for index, scope := range m.catalog.Scopes {
		if scope.Key == "p-epic" {
			m.scopeIndex = index
		}
	}
	epicText := strings.Join(m.epicModalLines(), "\n")
	if !strings.Contains(epicText, "Hold: on hold since 2026-12-03 11:00:00") || !strings.Contains(epicText, "Hold reason: waiting for API") {
		t.Fatalf("epic details = %q, want hold lines", epicText)
	}

	picker := m.renderPicker()
	if strings.Count(picker, holdLabel) != 1 || !strings.Contains(ansiSequence.ReplaceAllString(picker, ""), "Epic "+holdLabel) {
		t.Fatalf("picker = %q, want one cue after the held epic", picker)
	}
	assertMarkerStyleContains(t, picker, holdLabel, "38;5;203")

	row := heldPickerRow("> ", "A very long epic title that does not fit in the picker", 30)
	if lipgloss.Width(row) > 30 || !strings.HasSuffix(ansiSequence.ReplaceAllString(row, ""), holdLabel) {
		t.Fatalf("narrow picker row = %q (width %d)", row, lipgloss.Width(row))
	}
}

// stringPtr returns a pointer to a copy of value.
func stringPtr(value string) *string {
	return &value
}

// TestFitLinesKeepsEllipsisRowWithinWidth verifies the truncated row when its words fill the width exactly.
func TestFitLinesKeepsEllipsisRowWithinWidth(t *testing.T) {
	got := fitLines("A long title that wraps over two card rows", 10, 2)
	rows := strings.Split(got, "\n")
	if len(rows) != 2 {
		t.Fatalf("fitLines rows = %q, want 2 rows", got)
	}
	for _, row := range rows {
		if width := lipgloss.Width(row); width > 10 {
			t.Fatalf("fitLines row %q is %d cells wide, want at most 10", row, width)
		}
	}
	if !strings.HasSuffix(rows[1], "…") {
		t.Fatalf("fitLines last row = %q, want an ellipsis", rows[1])
	}
}

// TestModalsShowCloseReasonAfterDescription verifies the close reason block in task and epic details.
func TestModalsShowCloseReasonAfterDescription(t *testing.T) {
	issues := holdTestIssues()
	for index := range issues {
		if issues[index].ID == "p-epic" || issues[index].ID == "p-free" {
			issues[index].Status = "closed"
			issues[index].Description = issues[index].ID + " description"
			issues[index].CloseReason = stringPtr(issues[index].ID + " is done")
		}
	}
	m := visibilityModel(issues)
	byID := make(map[string]model.Issue)
	for _, issue := range issues {
		byID[issue.ID] = issue
	}

	assertBlockAfterDescription := func(name, text, description, reason string) {
		t.Helper()
		descriptionAt := strings.Index(text, description)
		reasonAt := strings.Index(text, "\n\nClose reason:\n"+reason)
		if descriptionAt < 0 || reasonAt < descriptionAt {
			t.Fatalf("%s details = %q, want the close reason block after the description", name, text)
		}
	}
	task := strings.Join(m.detailsModalLines(byID["p-free"], issueDetails{}), "\n")
	assertBlockAfterDescription("task", task, "p-free description", "p-free is done")
	if other := strings.Join(m.detailsModalLines(byID["p-old"], issueDetails{}), "\n"); strings.Contains(other, "Close reason:") {
		t.Fatalf("details without a close reason show the block: %q", other)
	}

	// Closed epics are hidden by default; the c key shows them, as a user does.
	m = visibilityKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")})
	m.selectScopeByKey("p-epic")
	epic := strings.Join(m.epicModalLines(), "\n")
	assertBlockAfterDescription("epic", epic, "p-epic description", "p-epic is done")
}
