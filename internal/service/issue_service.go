package service

import (
	"fmt"
	"math/rand"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/rpcarvs/faz/internal/model"
	"github.com/rpcarvs/faz/internal/repo"
)

var validTypes = map[string]struct{}{
	"epic":     {},
	"task":     {},
	"bug":      {},
	"feature":  {},
	"chore":    {},
	"decision": {},
}

var validStatuses = map[string]struct{}{
	"open":        {},
	"in_progress": {},
	"closed":      {},
}

var publicIDRegex = regexp.MustCompile(`^[a-z0-9_]+-[a-z0-9]{4}(\.[0-9]+)?$`)

const idAlphabet = "abcdefghijklmnopqrstuvwxyz0123456789"

const (
	maxCreateAttempts = 8
	baseCreateBackoff = 20 * time.Millisecond
)

// IssueService contains business rules for task lifecycle operations.
type IssueService struct {
	repo         *repo.IssueRepo
	projectToken string
	randSource   *rand.Rand
}

// NewIssueService builds a service with repository and project context.
func NewIssueService(repo *repo.IssueRepo, projectName string) *IssueService {
	token := normalizeProjectToken(projectName)
	return &IssueService{
		repo:         repo,
		projectToken: token,
		randSource:   rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Create validates input, assigns a public ID, and stores a new issue.
func (s *IssueService) Create(issue model.Issue) (string, error) {
	issue.Title = strings.TrimSpace(issue.Title)
	issue.Type = strings.TrimSpace(issue.Type)
	if issue.Status == "" {
		issue.Status = "open"
	}
	issue.Status = strings.TrimSpace(issue.Status)

	if issue.Title == "" {
		return "", fmt.Errorf("title is required")
	}
	if _, ok := validTypes[issue.Type]; !ok {
		return "", fmt.Errorf("invalid type %q", issue.Type)
	}
	if _, ok := validStatuses[issue.Status]; !ok {
		return "", fmt.Errorf("invalid status %q", issue.Status)
	}
	if issue.Priority < 0 || issue.Priority > 3 {
		return "", fmt.Errorf("priority must be between 0 and 3")
	}
	if issue.ParentID != nil {
		parentID, err := NormalizeIssueID(*issue.ParentID)
		if err != nil {
			return "", err
		}
		issue.ParentID = &parentID
	}
	if err := validateIssueAssociations(issue.PlanID, issue.WorkID); err != nil {
		return "", err
	}
	if err := s.inheritParentAssociations(&issue); err != nil {
		return "", err
	}

	var lastRetryErr error
	for attempt := 0; attempt < maxCreateAttempts; attempt++ {
		publicID, err := s.nextPublicID(issue.ParentID)
		if err != nil {
			return "", err
		}
		issue.ID = publicID

		id, err := s.repo.CreateIssue(issue)
		if err == nil {
			return id, nil
		}
		if !isRetryableCreateError(err) {
			return "", err
		}

		lastRetryErr = err
		time.Sleep(createBackoff(attempt))
	}

	if lastRetryErr != nil {
		return "", fmt.Errorf("create issue failed after %d attempts: %w", maxCreateAttempts, lastRetryErr)
	}
	return "", fmt.Errorf("create issue failed after %d attempts", maxCreateAttempts)
}

// Update validates requested fields and applies changes.
func (s *IssueService) Update(publicID string, fields map[string]any) error {
	clean := make(map[string]any)
	for key, value := range fields {
		switch key {
		case "title":
			title := strings.TrimSpace(value.(string))
			if title == "" {
				return fmt.Errorf("title cannot be empty")
			}
			clean[key] = title
		case "description":
			clean[key] = value
		case "type":
			typ := strings.TrimSpace(value.(string))
			if _, ok := validTypes[typ]; !ok {
				return fmt.Errorf("invalid type %q", typ)
			}
			clean[key] = typ
		case "status":
			status := strings.TrimSpace(value.(string))
			if _, ok := validStatuses[status]; !ok {
				return fmt.Errorf("invalid status %q", status)
			}
			if status == "in_progress" {
				return fmt.Errorf("status %q can only be set via `faz claim`", status)
			}
			clean[key] = status
		case "priority":
			priority := value.(int)
			if priority < 0 || priority > 3 {
				return fmt.Errorf("priority must be between 0 and 3")
			}
			clean[key] = priority
		case "parent_public_id":
			clean[key] = value
		case "plan_id":
			association, err := associationUpdateValue("plan ID", value, validatePlanID)
			if err != nil {
				return err
			}
			clean[key] = association
		case "work_id":
			association, err := associationUpdateValue("work ID", value, validateWorkID)
			if err != nil {
				return err
			}
			clean[key] = association
		default:
			return fmt.Errorf("unsupported field %q", key)
		}
	}

	if len(clean) == 0 {
		return fmt.Errorf("no updates provided")
	}

	return s.repo.UpdateIssue(publicID, clean)
}

// Get returns one issue by ID.
func (s *IssueService) Get(publicID string) (model.Issue, error) {
	return s.repo.GetIssue(publicID)
}

// Close marks an issue as closed.
// A nil reason closes without a new reason. A non-nil reason must contain text after trimming.
func (s *IssueService) Close(publicID string, reason *string) error {
	if reason != nil {
		trimmed := strings.TrimSpace(*reason)
		if trimmed == "" {
			return fmt.Errorf("close reason cannot be empty")
		}
		reason = &trimmed
	}
	return s.repo.CloseIssue(publicID, reason)
}

// Reopen marks an issue as open.
func (s *IssueService) Reopen(publicID string) error {
	return s.repo.ReopenIssue(publicID)
}

// Claim atomically assigns an issue lease and marks it in_progress.
func (s *IssueService) Claim(publicID string, lease time.Duration) error {
	if lease <= 0 {
		return fmt.Errorf("claim lease must be greater than zero")
	}
	return s.repo.ClaimIssue(publicID, lease)
}

// Delete permanently removes an issue.
func (s *IssueService) Delete(publicID string) error {
	return s.repo.DeleteIssue(publicID)
}

// Ready returns work that has no open blockers.
func (s *IssueService) Ready() ([]model.Issue, error) {
	return s.repo.ReadyIssues()
}

// List returns issues with optional filters.
func (s *IssueService) List(filter model.ListFilter) ([]model.Issue, error) {
	if err := validateTypeAndStatusFilter(filter.Type, filter.Status); err != nil {
		return nil, err
	}
	if filter.Priority != nil {
		if *filter.Priority < 0 || *filter.Priority > 3 {
			return nil, fmt.Errorf("priority must be between 0 and 3")
		}
	}
	if filter.ParentID != "" {
		if _, err := NormalizeIssueID(filter.ParentID); err != nil {
			return nil, err
		}
	}
	if filter.PlanID != "" {
		if err := validatePlanID(filter.PlanID); err != nil {
			return nil, err
		}
	}
	if filter.WorkID != "" {
		if err := validateWorkID(filter.WorkID); err != nil {
			return nil, err
		}
	}

	return s.repo.ListIssues(filter)
}

// validateTypeAndStatusFilter checks the optional type and status values of a query filter.
// An empty value means no filter.
func validateTypeAndStatusFilter(issueType, status string) error {
	if issueType != "" {
		if _, ok := validTypes[issueType]; !ok {
			return fmt.Errorf("invalid type %q", issueType)
		}
	}
	if status != "" {
		if _, ok := validStatuses[status]; !ok {
			return fmt.Errorf("invalid status %q", status)
		}
	}
	return nil
}

// Info returns the open issue count, the held part of it, and the latest completed items.
func (s *IssueService) Info() (openCount int64, heldCount int64, completed []model.Issue, err error) {
	openCount, err = s.repo.OpenIssueCount()
	if err != nil {
		return 0, 0, nil, err
	}
	heldCount, err = s.repo.HeldIssueCount()
	if err != nil {
		return 0, 0, nil, err
	}
	completed, err = s.repo.RecentCompleted(5)
	if err != nil {
		return 0, 0, nil, err
	}
	return openCount, heldCount, completed, nil
}

// HeldWorkCount returns the number of non-epic issues that faz ready hides because of a hold.
func (s *IssueService) HeldWorkCount() (int64, error) {
	return s.repo.HeldWorkCount()
}

// Children returns direct child issues for a parent.
func (s *IssueService) Children(parentID string) ([]model.Issue, error) {
	return s.repo.ListChildren(parentID)
}

// Dependencies returns blockers for an issue.
func (s *IssueService) Dependencies(publicID string) ([]model.Issue, error) {
	return s.repo.ListDependencies(publicID)
}

// Dependents returns issues blocked by an issue.
func (s *IssueService) Dependents(publicID string) ([]model.Issue, error) {
	return s.repo.ListDependents(publicID)
}

// AddDependency links a blocker to an issue.
func (s *IssueService) AddDependency(issueID, dependsOnID string) error {
	return s.repo.AddDependency(issueID, dependsOnID)
}

// RemoveDependency unlinks a blocker from an issue.
func (s *IssueService) RemoveDependency(issueID, dependsOnID string) error {
	return s.repo.RemoveDependency(issueID, dependsOnID)
}

// NormalizeIssueID validates and normalizes a public issue ID.
func NormalizeIssueID(raw string) (string, error) {
	id := strings.ToLower(strings.TrimSpace(raw))
	if !publicIDRegex.MatchString(id) {
		return "", fmt.Errorf("invalid issue ID %q", raw)
	}
	return id, nil
}

// ValidTypes lists allowed issue types.
func ValidTypes() []string {
	out := make([]string, 0, len(validTypes))
	for t := range validTypes {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

// ValidStatuses lists allowed statuses.
func ValidStatuses() []string {
	out := make([]string, 0, len(validStatuses))
	for s := range validStatuses {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// nextPublicID chooses the next root or child ID for a new issue.
func (s *IssueService) nextPublicID(parentID *string) (string, error) {
	if parentID != nil {
		parentPublicID, err := NormalizeIssueID(*parentID)
		if err != nil {
			return "", err
		}
		if strings.Contains(parentPublicID, ".") {
			return "", fmt.Errorf("nested child issues are not supported")
		}
		nextIndex, err := s.repo.NextChildIndex(parentPublicID)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s.%d", parentPublicID, nextIndex), nil
	}

	for i := 0; i < 30; i++ {
		candidate := fmt.Sprintf("%s-%s", s.projectToken, s.randomSuffix(4))
		exists, err := s.repo.PublicIDExists(candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("could not generate unique issue ID")
}

// randomSuffix generates a random alphanumeric suffix for root issue IDs.
func (s *IssueService) randomSuffix(size int) string {
	builder := strings.Builder{}
	builder.Grow(size)
	for i := 0; i < size; i++ {
		builder.WriteByte(idAlphabet[s.randSource.Intn(len(idAlphabet))])
	}
	return builder.String()
}

// normalizeProjectToken converts a directory name into a stable ID prefix token.
func normalizeProjectToken(projectName string) string {
	clean := strings.ToLower(strings.TrimSpace(projectName))
	if clean == "" {
		return "project"
	}

	builder := strings.Builder{}
	for _, r := range clean {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
		case r == '_' || r == '-':
			builder.WriteRune('_')
		default:
			builder.WriteRune('_')
		}
	}

	result := strings.Trim(builder.String(), "_")
	if result == "" {
		return "project"
	}
	return result
}

// isRetryableCreateError reports whether create should retry this error chain.
func isRetryableCreateError(err error) bool {
	if err == nil {
		return false
	}

	for current := err; current != nil; current = unwrap(current) {
		if isRetryableCreateText(strings.ToLower(current.Error())) {
			return true
		}
	}

	return false
}

// createBackoff computes bounded exponential delay between create retries.
func createBackoff(attempt int) time.Duration {
	if attempt < 0 {
		return baseCreateBackoff
	}
	multiplier := 1 << attempt
	if multiplier > 16 {
		multiplier = 16
	}
	return time.Duration(multiplier) * baseCreateBackoff
}

// isRetryableCreateText classifies SQLite contention and ID collision errors.
func isRetryableCreateText(text string) bool {
	if strings.Contains(text, "sqlite_busy") || strings.Contains(text, "database is locked") {
		return true
	}
	return strings.Contains(text, "unique constraint failed: issues.public_id")
}

// unwrap returns the next wrapped error when available.
func unwrap(err error) error {
	type unwrapper interface {
		Unwrap() error
	}
	w, ok := err.(unwrapper)
	if !ok {
		return nil
	}
	return w.Unwrap()
}
