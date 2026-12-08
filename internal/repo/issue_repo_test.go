package repo

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/rpcarvs/faz/internal/db"
	"github.com/rpcarvs/faz/internal/model"
)

func stringPtr(value string) *string {
	return &value
}

// TestIssueAssociationsRoundTripAcrossRepositoryPaths verifies optional associations across every issue reader.
func TestIssueAssociationsRoundTripAcrossRepositoryPaths(t *testing.T) {
	projectDir := t.TempDir()
	dbPath, err := db.EnsureProjectFiles(projectDir)
	if err != nil {
		t.Fatalf("ensure project files: %v", err)
	}

	sqlDB, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer func() { _ = sqlDB.Close() }()
	if err := db.Migrate(sqlDB); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	repo := NewIssueRepo(sqlDB)
	planID := stringPtr("PLAN01")
	workID := stringPtr("W01")
	issues := []model.Issue{
		{ID: "faz-sdd1", Title: "Epic", Type: "epic", Priority: 1, Status: "open", PlanID: planID, WorkID: workID},
		{ID: "faz-sdd1.0", Title: "Task", Type: "task", Priority: 1, Status: "open", ParentID: stringPtr("faz-sdd1"), PlanID: planID, WorkID: workID},
		{ID: "faz-sdd2", Title: "Bug", Type: "bug", Priority: 1, Status: "open", PlanID: planID, WorkID: workID},
		{ID: "faz-sdd3", Title: "Feature", Type: "feature", Priority: 1, Status: "open", PlanID: planID, WorkID: workID},
		{ID: "faz-sdd4", Title: "Chore", Type: "chore", Priority: 1, Status: "open", PlanID: planID, WorkID: workID},
		{ID: "faz-sdd5", Title: "Decision", Type: "decision", Priority: 1, Status: "open", PlanID: planID, WorkID: workID},
	}
	for _, issue := range issues {
		if _, err := repo.CreateIssue(issue); err != nil {
			t.Fatalf("create %s: %v", issue.Type, err)
		}
	}
	if err := repo.AddDependency("faz-sdd1.0", "faz-sdd2"); err != nil {
		t.Fatalf("add dependency: %v", err)
	}

	loaded, err := repo.GetIssue("faz-sdd1.0")
	if err != nil {
		t.Fatalf("get child: %v", err)
	}
	if loaded.PlanID == nil || *loaded.PlanID != "PLAN01" || loaded.WorkID == nil || *loaded.WorkID != "W01" {
		t.Fatalf("get associations = (%v, %v), want (PLAN01, W01)", loaded.PlanID, loaded.WorkID)
	}

	children, err := repo.ListChildren("faz-sdd1")
	if err != nil || len(children) != 1 || children[0].PlanID == nil || *children[0].PlanID != "PLAN01" {
		t.Fatalf("list children = %#v, %v", children, err)
	}
	dependencies, err := repo.ListDependencies("faz-sdd1.0")
	if err != nil || len(dependencies) != 1 || dependencies[0].WorkID == nil || *dependencies[0].WorkID != "W01" {
		t.Fatalf("list dependencies = %#v, %v", dependencies, err)
	}
	dependents, err := repo.ListDependents("faz-sdd2")
	if err != nil || len(dependents) != 1 || dependents[0].PlanID == nil || *dependents[0].PlanID != "PLAN01" {
		t.Fatalf("list dependents = %#v, %v", dependents, err)
	}

	listed, err := repo.ListIssues(model.ListFilter{PlanID: "PLAN01", WorkID: "W01"})
	if err != nil || len(listed) != len(issues) {
		t.Fatalf("list matching associations returned %d issues, err=%v", len(listed), err)
	}
	if exact, err := repo.ListIssues(model.ListFilter{PlanID: "PLAN01", WorkID: "W1"}); err != nil || len(exact) != 0 {
		t.Fatalf("exact work filter returned %d issues, err=%v", len(exact), err)
	}

	if err := repo.UpdateIssue("faz-sdd3", map[string]any{"plan_id": "PLAN02", "work_id": "W02"}); err != nil {
		t.Fatalf("update associations: %v", err)
	}
	updated, err := repo.GetIssue("faz-sdd3")
	if err != nil || updated.PlanID == nil || *updated.PlanID != "PLAN02" || updated.WorkID == nil || *updated.WorkID != "W02" {
		t.Fatalf("updated associations = %#v, err=%v", updated, err)
	}

	if err := repo.CloseIssue("faz-sdd2", nil); err != nil {
		t.Fatalf("close associated issue: %v", err)
	}
	completed, err := repo.RecentCompleted(1)
	if err != nil || len(completed) != 1 || completed[0].PlanID == nil || *completed[0].PlanID != "PLAN01" {
		t.Fatalf("recent completed = %#v, %v", completed, err)
	}
	ready, err := repo.ReadyIssues()
	if err != nil {
		t.Fatalf("ready issues: %v", err)
	}
	foundReadyChild := false
	for _, issue := range ready {
		if issue.ID == "faz-sdd1.0" && (issue.PlanID == nil || *issue.PlanID != "PLAN01" || issue.WorkID == nil || *issue.WorkID != "W01") {
			t.Fatalf("ready issue lost associations: %#v", issue)
		}
		if issue.ID == "faz-sdd1.0" {
			foundReadyChild = true
		}
	}
	if !foundReadyChild {
		t.Fatalf("ready issues did not include unblocked child")
	}
	filteredOpen, err := repo.ListIssues(model.ListFilter{PlanID: "PLAN01", WorkID: "W01"})
	if err != nil || len(filteredOpen) != len(issues)-2 {
		t.Fatalf("open matching associations returned %d issues, err=%v", len(filteredOpen), err)
	}

	all, err := repo.ListIssues(model.ListFilter{PlanID: "PLAN01", WorkID: "W01", All: true})
	if err != nil || len(all) != len(issues)-1 {
		t.Fatalf("all matching associations returned %d issues, err=%v", len(all), err)
	}
	if err := repo.UpdateIssue("faz-sdd3", map[string]any{"plan_id": nil, "work_id": nil}); err != nil {
		t.Fatalf("clear associations: %v", err)
	}
	cleared, err := repo.GetIssue("faz-sdd3")
	if err != nil || cleared.PlanID != nil || cleared.WorkID != nil {
		t.Fatalf("cleared associations = %#v, err=%v", cleared, err)
	}
}

func TestReadyIssuesRespectsOpenBlockers(t *testing.T) {
	projectDir := t.TempDir()
	dbPath, err := db.EnsureProjectFiles(projectDir)
	if err != nil {
		t.Fatalf("ensure project files: %v", err)
	}

	sqlDB, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer func() { _ = sqlDB.Close() }()

	if err := db.Migrate(sqlDB); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	repo := NewIssueRepo(sqlDB)

	blockerID, err := repo.CreateIssue(model.Issue{ID: "faz-ab12", Title: "Blocker", Type: "task", Priority: 1, Status: "open"})
	if err != nil {
		t.Fatalf("create blocker: %v", err)
	}
	blockedID, err := repo.CreateIssue(model.Issue{ID: "faz-ab12.0", Title: "Blocked", Type: "task", Priority: 1, Status: "open"})
	if err != nil {
		t.Fatalf("create blocked: %v", err)
	}
	readyID, err := repo.CreateIssue(model.Issue{ID: "faz-cd34", Title: "Ready", Type: "task", Priority: 2, Status: "open"})
	if err != nil {
		t.Fatalf("create ready: %v", err)
	}

	if err := repo.AddDependency(blockedID, blockerID); err != nil {
		t.Fatalf("add dependency: %v", err)
	}

	ready, err := repo.ReadyIssues()
	if err != nil {
		t.Fatalf("query ready: %v", err)
	}
	if len(ready) != 2 {
		t.Fatalf("expected 2 ready issues, got %d", len(ready))
	}

	if err := repo.CloseIssue(blockerID, nil); err != nil {
		t.Fatalf("close blocker: %v", err)
	}

	ready, err = repo.ReadyIssues()
	if err != nil {
		t.Fatalf("query ready after close: %v", err)
	}

	foundBlocked := false
	foundReady := false
	for _, issue := range ready {
		if issue.ID == blockedID {
			foundBlocked = true
		}
		if issue.ID == readyID {
			foundReady = true
		}
	}
	if !foundBlocked || !foundReady {
		t.Fatalf("expected both blocked and ready issues in ready list after blocker close")
	}

}

func TestClaimIssueSetsInProgressAndPreventsSecondClaim(t *testing.T) {
	projectDir := t.TempDir()
	dbPath, err := db.EnsureProjectFiles(projectDir)
	if err != nil {
		t.Fatalf("ensure project files: %v", err)
	}

	sqlDB, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer func() { _ = sqlDB.Close() }()

	if err := db.Migrate(sqlDB); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	repo := NewIssueRepo(sqlDB)
	issueID, err := repo.CreateIssue(model.Issue{
		ID:       "faz-ab12",
		Title:    "Claimable task",
		Type:     "task",
		Priority: 1,
		Status:   "open",
	})
	if err != nil {
		t.Fatalf("create issue: %v", err)
	}

	if err := repo.ClaimIssue(issueID, time.Hour); err != nil {
		t.Fatalf("first claim should succeed: %v", err)
	}

	claimed, err := repo.GetIssue(issueID)
	if err != nil {
		t.Fatalf("get claimed issue: %v", err)
	}
	if claimed.Status != "in_progress" {
		t.Fatalf("expected in_progress after claim, got %s", claimed.Status)
	}
	if claimed.ClaimedAt == nil || claimed.ClaimExpiresAt == nil {
		t.Fatalf("expected claim timestamps to be set")
	}

	if err := repo.ClaimIssue(issueID, time.Hour); err == nil {
		t.Fatalf("second claim should fail")
	}
}

func TestReadyIssuesIncludesExpiredInProgressClaims(t *testing.T) {
	projectDir := t.TempDir()
	dbPath, err := db.EnsureProjectFiles(projectDir)
	if err != nil {
		t.Fatalf("ensure project files: %v", err)
	}

	sqlDB, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer func() { _ = sqlDB.Close() }()

	if err := db.Migrate(sqlDB); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	repo := NewIssueRepo(sqlDB)
	issueID, err := repo.CreateIssue(model.Issue{
		ID:       "faz-r111",
		Title:    "Reclaimable task",
		Type:     "task",
		Priority: 1,
		Status:   "open",
	})
	if err != nil {
		t.Fatalf("create issue: %v", err)
	}

	if err := repo.ClaimIssue(issueID, 50*time.Millisecond); err != nil {
		t.Fatalf("claim issue: %v", err)
	}

	time.Sleep(80 * time.Millisecond)

	ready, err := repo.ReadyIssues()
	if err != nil {
		t.Fatalf("query ready: %v", err)
	}

	found := false
	for _, issue := range ready {
		if issue.ID == issueID {
			found = true
			if issue.Status != "in_progress" {
				t.Fatalf("expected in_progress status to remain until reclaim, got %s", issue.Status)
			}
			break
		}
	}
	if !found {
		t.Fatalf("expected expired in_progress issue %q to be in ready list", issueID)
	}
}

func TestCloseIssueClearsClaimFields(t *testing.T) {
	projectDir := t.TempDir()
	dbPath, err := db.EnsureProjectFiles(projectDir)
	if err != nil {
		t.Fatalf("ensure project files: %v", err)
	}

	sqlDB, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer func() { _ = sqlDB.Close() }()

	if err := db.Migrate(sqlDB); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	repo := NewIssueRepo(sqlDB)
	issueID, err := repo.CreateIssue(model.Issue{
		ID:       "faz-cd34",
		Title:    "Closable claimed task",
		Type:     "task",
		Priority: 1,
		Status:   "open",
	})
	if err != nil {
		t.Fatalf("create issue: %v", err)
	}

	if err := repo.ClaimIssue(issueID, time.Hour); err != nil {
		t.Fatalf("claim issue: %v", err)
	}
	if err := repo.CloseIssue(issueID, nil); err != nil {
		t.Fatalf("close issue: %v", err)
	}

	closed, err := repo.GetIssue(issueID)
	if err != nil {
		t.Fatalf("get closed issue: %v", err)
	}
	if closed.Status != "closed" {
		t.Fatalf("expected closed status, got %s", closed.Status)
	}
	if closed.ClaimedAt != nil || closed.ClaimExpiresAt != nil {
		t.Fatalf("expected claim fields to be cleared on close")
	}
}

func TestClaimIssueRejectsEpic(t *testing.T) {
	projectDir := t.TempDir()
	dbPath, err := db.EnsureProjectFiles(projectDir)
	if err != nil {
		t.Fatalf("ensure project files: %v", err)
	}

	sqlDB, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer func() { _ = sqlDB.Close() }()

	if err := db.Migrate(sqlDB); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	repo := NewIssueRepo(sqlDB)
	epicID, err := repo.CreateIssue(model.Issue{
		ID:       "faz-z111",
		Title:    "Epic container",
		Type:     "epic",
		Priority: 1,
		Status:   "open",
	})
	if err != nil {
		t.Fatalf("create epic: %v", err)
	}

	err = repo.ClaimIssue(epicID, time.Hour)
	if !errors.Is(err, ErrIssueTypeNotClaimable) {
		t.Fatalf("expected ErrIssueTypeNotClaimable, got %v", err)
	}
}

// TestNextChildIndexUsesLiteralNamespace checks ID ownership independently of hierarchy.
func TestNextChildIndexUsesLiteralNamespace(t *testing.T) {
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

	repo := NewIssueRepo(sqlDB)
	parentID := "faz_project-p111"
	for _, issue := range []model.Issue{
		{ID: parentID, Title: "Parent", Type: "epic", Status: "open"},
		{ID: parentID + ".0", Title: "Unattached occupied ID", Type: "task", Status: "open"},
		{ID: "fazXproject-p111.1", Title: "Different namespace", Type: "task", Status: "open"},
		{ID: parentID + ".01", Title: "Noncanonical suffix", Type: "task", Status: "open"},
		{ID: "faz-other.1", Title: "Reparented here", Type: "task", Status: "open", ParentID: &parentID},
	} {
		if _, err := repo.CreateIssue(issue); err != nil {
			t.Fatalf("create %s: %v", issue.ID, err)
		}
	}
	next, err := repo.NextChildIndex(parentID)
	if err != nil || next != 1 {
		t.Fatalf("next child index=%d, err=%v; want 1", next, err)
	}
	if _, err := repo.NextChildIndex("faz-miss"); err == nil {
		t.Fatal("expected missing parent error")
	}
}

func TestNextChildIndexReusesDeletedGap(t *testing.T) {
	projectDir := t.TempDir()
	dbPath, err := db.EnsureProjectFiles(projectDir)
	if err != nil {
		t.Fatalf("ensure project files: %v", err)
	}

	sqlDB, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer func() { _ = sqlDB.Close() }()

	if err := db.Migrate(sqlDB); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	repo := NewIssueRepo(sqlDB)
	parentID, err := repo.CreateIssue(model.Issue{
		ID:       "faz-p111",
		Title:    "Parent",
		Type:     "epic",
		Priority: 1,
		Status:   "open",
	})
	if err != nil {
		t.Fatalf("create parent: %v", err)
	}
	if _, err := repo.CreateIssue(model.Issue{
		ID:       "faz-p111.0",
		Title:    "Child 0",
		Type:     "task",
		Priority: 1,
		Status:   "open",
		ParentID: &parentID,
	}); err != nil {
		t.Fatalf("create child 0: %v", err)
	}
	if _, err := repo.CreateIssue(model.Issue{
		ID:       "faz-p111.1",
		Title:    "Child 1",
		Type:     "task",
		Priority: 1,
		Status:   "open",
		ParentID: &parentID,
	}); err != nil {
		t.Fatalf("create child 1: %v", err)
	}

	if err := repo.DeleteIssue("faz-p111.0"); err != nil {
		t.Fatalf("delete child 0: %v", err)
	}

	next, err := repo.NextChildIndex(parentID)
	if err != nil {
		t.Fatalf("next child index: %v", err)
	}
	if next != 0 {
		t.Fatalf("expected reused index 0, got %d", next)
	}
}

func TestListIssuesOrdersByPublicIDNaturalChildOrder(t *testing.T) {
	projectDir := t.TempDir()
	dbPath, err := db.EnsureProjectFiles(projectDir)
	if err != nil {
		t.Fatalf("ensure project files: %v", err)
	}

	sqlDB, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer func() { _ = sqlDB.Close() }()

	if err := db.Migrate(sqlDB); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	repo := NewIssueRepo(sqlDB)

	parentA, err := repo.CreateIssue(model.Issue{
		ID:       "faz-a111",
		Title:    "Parent A",
		Type:     "epic",
		Priority: 3,
		Status:   "open",
	})
	if err != nil {
		t.Fatalf("create parent A: %v", err)
	}
	parentB, err := repo.CreateIssue(model.Issue{
		ID:       "faz-b111",
		Title:    "Parent B",
		Type:     "epic",
		Priority: 1,
		Status:   "open",
	})
	if err != nil {
		t.Fatalf("create parent B: %v", err)
	}

	if _, err := repo.CreateIssue(model.Issue{
		ID:       "faz-a111.0",
		Title:    "A child low priority",
		Type:     "task",
		Priority: 3,
		Status:   "open",
		ParentID: &parentA,
	}); err != nil {
		t.Fatalf("create a child 0: %v", err)
	}
	if _, err := repo.CreateIssue(model.Issue{
		ID:       "faz-a111.1",
		Title:    "A child high priority",
		Type:     "task",
		Priority: 1,
		Status:   "open",
		ParentID: &parentA,
	}); err != nil {
		t.Fatalf("create a child 1: %v", err)
	}
	if _, err := repo.CreateIssue(model.Issue{
		ID:       "faz-a111.10",
		Title:    "A child ten",
		Type:     "task",
		Priority: 2,
		Status:   "open",
		ParentID: &parentA,
	}); err != nil {
		t.Fatalf("create a child 10: %v", err)
	}
	if _, err := repo.CreateIssue(model.Issue{
		ID:       "faz-a111.2",
		Title:    "A child two",
		Type:     "task",
		Priority: 2,
		Status:   "open",
		ParentID: &parentA,
	}); err != nil {
		t.Fatalf("create a child 2: %v", err)
	}
	if _, err := repo.CreateIssue(model.Issue{
		ID:       "faz-b111.0",
		Title:    "B child",
		Type:     "task",
		Priority: 2,
		Status:   "open",
		ParentID: &parentB,
	}); err != nil {
		t.Fatalf("create b child: %v", err)
	}

	issues, err := repo.ListIssues(model.ListFilter{All: true})
	if err != nil {
		t.Fatalf("list issues: %v", err)
	}

	gotIDs := make([]string, 0, len(issues))
	for _, issue := range issues {
		gotIDs = append(gotIDs, issue.ID)
	}
	wantIDs := []string{
		"faz-a111",
		"faz-a111.0",
		"faz-a111.1",
		"faz-a111.2",
		"faz-a111.10",
		"faz-b111",
		"faz-b111.0",
	}
	if !reflect.DeepEqual(gotIDs, wantIDs) {
		t.Fatalf("unexpected list ordering, got=%v want=%v", gotIDs, wantIDs)
	}
}

func TestListIssuesOrdersEpicsByTitleSequence(t *testing.T) {
	projectDir := t.TempDir()
	dbPath, err := db.EnsureProjectFiles(projectDir)
	if err != nil {
		t.Fatalf("ensure project files: %v", err)
	}

	sqlDB, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer func() { _ = sqlDB.Close() }()

	if err := db.Migrate(sqlDB); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	repo := NewIssueRepo(sqlDB)

	epicTwo, err := repo.CreateIssue(model.Issue{
		ID:       "faz-a111",
		Title:    "E2: Second epic",
		Type:     "epic",
		Priority: 1,
		Status:   "open",
	})
	if err != nil {
		t.Fatalf("create epic two: %v", err)
	}
	epicTen, err := repo.CreateIssue(model.Issue{
		ID:       "faz-b111",
		Title:    "E10: Tenth epic",
		Type:     "epic",
		Priority: 1,
		Status:   "open",
	})
	if err != nil {
		t.Fatalf("create epic ten: %v", err)
	}
	epicOne, err := repo.CreateIssue(model.Issue{
		ID:       "faz-z111",
		Title:    "E1: First epic",
		Type:     "epic",
		Priority: 1,
		Status:   "open",
	})
	if err != nil {
		t.Fatalf("create epic one: %v", err)
	}

	if _, err := repo.CreateIssue(model.Issue{
		ID:       "faz-a111.0",
		Title:    "Second epic child",
		Type:     "task",
		Priority: 2,
		Status:   "open",
		ParentID: &epicTwo,
	}); err != nil {
		t.Fatalf("create epic two child: %v", err)
	}
	if _, err := repo.CreateIssue(model.Issue{
		ID:       "faz-b111.0",
		Title:    "Tenth epic child",
		Type:     "task",
		Priority: 2,
		Status:   "open",
		ParentID: &epicTen,
	}); err != nil {
		t.Fatalf("create epic ten child: %v", err)
	}
	if _, err := repo.CreateIssue(model.Issue{
		ID:       "faz-z111.0",
		Title:    "First epic child",
		Type:     "task",
		Priority: 2,
		Status:   "open",
		ParentID: &epicOne,
	}); err != nil {
		t.Fatalf("create epic one child: %v", err)
	}

	issues, err := repo.ListIssues(model.ListFilter{All: true})
	if err != nil {
		t.Fatalf("list issues: %v", err)
	}

	gotIDs := make([]string, 0, len(issues))
	for _, issue := range issues {
		gotIDs = append(gotIDs, issue.ID)
	}

	wantIDs := []string{
		"faz-z111",
		"faz-z111.0",
		"faz-a111",
		"faz-a111.0",
		"faz-b111",
		"faz-b111.0",
	}
	if !reflect.DeepEqual(gotIDs, wantIDs) {
		t.Fatalf("unexpected epic sequence ordering, got=%v want=%v", gotIDs, wantIDs)
	}
}
