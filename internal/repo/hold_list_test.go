package repo

import (
	"reflect"
	"testing"

	"github.com/rpcarvs/faz/internal/model"
)

// issueIDs returns issue IDs in their listed order.
func issueIDs(issues []model.Issue) []string {
	ids := make([]string, 0, len(issues))
	for _, issue := range issues {
		ids = append(ids, issue.ID)
	}
	return ids
}

// TestHeldIssuesListLastFilterAndCount verifies held-last order, held filters, children order and counts.
func TestHeldIssuesListLastFilterAndCount(t *testing.T) {
	repo, _ := openTestRepo(t)
	createTestIssues(t, repo,
		model.Issue{ID: "faz-aaaa", Title: "Open epic", Type: "epic", Priority: 1},
		model.Issue{ID: "faz-aaaa.1", Title: "Held child", Type: "task", Priority: 1, ParentID: stringPtr("faz-aaaa")},
		model.Issue{ID: "faz-aaaa.2", Title: "Open child", Type: "task", Priority: 1, ParentID: stringPtr("faz-aaaa")},
		model.Issue{ID: "faz-bbbb", Title: "Held epic", Type: "epic", Priority: 1},
		model.Issue{ID: "faz-bbbb.1", Title: "Inherited child", Type: "task", Priority: 1, ParentID: stringPtr("faz-bbbb")},
		model.Issue{ID: "faz-bbbb.2", Title: "Closed child", Type: "task", Priority: 1, ParentID: stringPtr("faz-bbbb")},
		model.Issue{ID: "faz-cccc", Title: "Held task", Type: "task", Priority: 1},
		model.Issue{ID: "faz-dddd", Title: "Open task", Type: "task", Priority: 1},
	)
	if err := repo.CloseIssue("faz-bbbb.2", nil); err != nil {
		t.Fatalf("close child: %v", err)
	}
	for _, id := range []string{"faz-aaaa.1", "faz-bbbb", "faz-cccc"} {
		if _, err := repo.HoldIssue(id, nil); err != nil {
			t.Fatalf("hold %s: %v", id, err)
		}
	}

	held := true
	active := false
	tests := []struct {
		name   string
		filter model.ListFilter
		want   []string
	}{
		{
			name:   "all with held last",
			filter: model.ListFilter{All: true},
			want:   []string{"faz-aaaa", "faz-aaaa.2", "faz-bbbb.2", "faz-dddd", "faz-aaaa.1", "faz-bbbb", "faz-bbbb.1", "faz-cccc"},
		},
		{
			name:   "only held",
			filter: model.ListFilter{Held: &held},
			want:   []string{"faz-aaaa.1", "faz-bbbb", "faz-bbbb.1", "faz-cccc"},
		},
		{
			name:   "only active",
			filter: model.ListFilter{Held: &active},
			want:   []string{"faz-aaaa", "faz-aaaa.2", "faz-dddd"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			issues, err := repo.ListIssues(tc.filter)
			if err != nil {
				t.Fatalf("list issues: %v", err)
			}
			if got := issueIDs(issues); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("list = %v, want %v", got, tc.want)
			}
		})
	}

	children, err := repo.ListChildren("faz-aaaa")
	if err != nil {
		t.Fatalf("list children: %v", err)
	}
	if got := issueIDs(children); !reflect.DeepEqual(got, []string{"faz-aaaa.2", "faz-aaaa.1"}) {
		t.Fatalf("children = %v, want held child last", got)
	}

	heldCount, err := repo.HeldIssueCount()
	if err != nil || heldCount != 4 {
		t.Fatalf("held issue count = (%d, %v), want 4", heldCount, err)
	}
	workCount, err := repo.HeldWorkCount()
	if err != nil || workCount != 3 {
		t.Fatalf("held work count = (%d, %v), want 3", workCount, err)
	}
}
