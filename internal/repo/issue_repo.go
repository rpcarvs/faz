package repo

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/rpcarvs/faz/internal/model"
)

// IssueRepo handles issue persistence and graph queries.
type IssueRepo struct {
	db *sql.DB
}

var ErrIssueAlreadyClaimed = errors.New("issue is already claimed")
var ErrIssueTypeNotClaimable = errors.New("issue type is not claimable")
var ErrIssueOnHold = errors.New("issue is on hold")

const (
	maxWriteAttempts = 8
	baseWriteBackoff = 20 * time.Millisecond
)

// issueSelectColumns lists the issue columns in the order that issueScanTargets expects.
const issueSelectColumns = `i.id, i.public_id, i.title, i.description, i.type, i.priority, i.status,
	       i.claimed_at, i.claim_expires_at, i.parent_id, p.public_id, i.plan_id, i.work_id,
	       i.held_at, i.hold_reason, p.held_at, p.hold_reason, i.close_reason,
	       i.created_at, i.updated_at, i.closed_at`

// closeLifecycleSet lists the column changes that every move to closed applies.
// A row that is already closed keeps its closed_at. SQLite evaluates the CASE with the old row values.
const closeLifecycleSet = `closed_at = CASE WHEN status = 'closed' THEN COALESCE(closed_at, CURRENT_TIMESTAMP) ELSE CURRENT_TIMESTAMP END, ` +
	`claimed_at = NULL, claim_expires_at = NULL, held_at = NULL, hold_reason = NULL`

// reopenLifecycleSet lists the column changes that every move to open applies.
const reopenLifecycleSet = `closed_at = NULL, claimed_at = NULL, claim_expires_at = NULL, close_reason = NULL`

// heldCondition matches open issues on hold directly or through the parent joined as p.
const heldCondition = `(i.status != 'closed' AND (i.held_at IS NOT NULL OR p.held_at IS NOT NULL))`

// NewIssueRepo builds a repository backed by sqlite.
func NewIssueRepo(db *sql.DB) *IssueRepo {
	return &IssueRepo{db: db}
}

// CreateIssue inserts an issue with a precomputed public ID.
func (r *IssueRepo) CreateIssue(issue model.Issue) (string, error) {
	var parentInternalID *int64
	if issue.ParentID != nil {
		parentIssue, err := r.GetIssue(*issue.ParentID)
		if err != nil {
			return "", err
		}
		parentInternalID = &parentIssue.InternalID
	}

	_, err := r.execWithRetry(
		`INSERT INTO issues(public_id, title, description, type, priority, status, parent_id, plan_id, work_id)
			 VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		issue.ID,
		issue.Title,
		issue.Description,
		issue.Type,
		issue.Priority,
		issue.Status,
		parentInternalID,
		issue.PlanID,
		issue.WorkID,
	)
	if err != nil {
		return "", fmt.Errorf("insert issue: %w", err)
	}

	return issue.ID, nil
}

// GetIssue loads one issue by public ID.
func (r *IssueRepo) GetIssue(publicID string) (model.Issue, error) {
	var issue model.Issue
	err := r.db.QueryRow(fmt.Sprintf(`
		SELECT %s
		FROM issues i
		LEFT JOIN issues p ON p.id = i.parent_id
		WHERE i.public_id = ?`, issueSelectColumns), publicID).
		Scan(issueScanTargets(&issue)...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Issue{}, fmt.Errorf("issue %q not found", publicID)
		}
		return model.Issue{}, fmt.Errorf("query issue: %w", err)
	}

	return issue, nil
}

// PublicIDExists checks if an ID already exists.
func (r *IssueRepo) PublicIDExists(publicID string) (bool, error) {
	var count int
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM issues WHERE public_id = ?`, publicID).Scan(&count); err != nil {
		return false, fmt.Errorf("check public ID existence: %w", err)
	}
	return count > 0, nil
}

// NextChildIndex returns the lowest child suffix whose public ID is unoccupied.
func (r *IssueRepo) NextChildIndex(parentPublicID string) (int, error) {
	if _, err := r.GetIssue(parentPublicID); err != nil {
		return 0, err
	}

	// Public IDs remain occupied after detachment or reparenting. The range
	// matches the literal prefix using the unique index; '/' sorts just after '.'.
	prefix := parentPublicID + "."
	rows, err := r.db.Query(`SELECT public_id FROM issues WHERE public_id >= ? AND public_id < ?`,
		prefix, parentPublicID+"/")
	if err != nil {
		return 0, fmt.Errorf("query child IDs: %w", err)
	}
	defer func() { _ = rows.Close() }()

	used := make(map[int]struct{})
	for rows.Next() {
		var childID string
		if err := rows.Scan(&childID); err != nil {
			return 0, fmt.Errorf("scan child ID: %w", err)
		}
		raw := strings.TrimPrefix(childID, prefix)
		suffix, err := strconv.Atoi(raw)
		if err != nil {
			continue
		}
		if suffix >= 0 && strconv.Itoa(suffix) == raw {
			used[suffix] = struct{}{}
		}
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("iterate child IDs: %w", err)
	}

	for idx := 0; ; idx++ {
		if _, ok := used[idx]; !ok {
			return idx, nil
		}
	}
}

// ListChildren returns direct child issues, with held children last.
func (r *IssueRepo) ListChildren(parentPublicID string) ([]model.Issue, error) {
	rows, err := r.db.Query(fmt.Sprintf(`
		SELECT %s
		FROM issues i
		JOIN issues p ON p.id = i.parent_id
		WHERE p.public_id = ?
		ORDER BY %s ASC, i.priority ASC, i.id ASC`, issueSelectColumns, heldCondition), parentPublicID)
	if err != nil {
		return nil, fmt.Errorf("query child issues: %w", err)
	}
	defer func() { _ = rows.Close() }()

	return scanIssues(rows)
}

// ListDependencies returns blockers for an issue.
func (r *IssueRepo) ListDependencies(publicID string) ([]model.Issue, error) {
	rows, err := r.db.Query(fmt.Sprintf(`
		SELECT %s
		FROM dependencies d
		JOIN issues source ON source.id = d.issue_id
		JOIN issues i ON i.id = d.depends_on_id
		LEFT JOIN issues p ON p.id = i.parent_id
		WHERE source.public_id = ?
		ORDER BY i.priority ASC, i.id ASC`, issueSelectColumns), publicID)
	if err != nil {
		return nil, fmt.Errorf("query dependencies: %w", err)
	}
	defer func() { _ = rows.Close() }()

	return scanIssues(rows)
}

// ListDependents returns issues blocked by a target issue.
func (r *IssueRepo) ListDependents(publicID string) ([]model.Issue, error) {
	rows, err := r.db.Query(fmt.Sprintf(`
		SELECT %s
		FROM dependencies d
		JOIN issues source ON source.id = d.depends_on_id
		JOIN issues i ON i.id = d.issue_id
		LEFT JOIN issues p ON p.id = i.parent_id
		WHERE source.public_id = ?
		ORDER BY i.priority ASC, i.id ASC`, issueSelectColumns), publicID)
	if err != nil {
		return nil, fmt.Errorf("query dependents: %w", err)
	}
	defer func() { _ = rows.Close() }()

	return scanIssues(rows)
}

// ListIssues returns issues filtered by optional criteria.
// Held issues come last; the epic and child order applies inside each group.
func (r *IssueRepo) ListIssues(filter model.ListFilter) ([]model.Issue, error) {
	query := `
		SELECT ` + issueSelectColumns + `
		FROM issues i
		LEFT JOIN issues p ON p.id = i.parent_id
		LEFT JOIN issues root ON root.id = COALESCE(i.parent_id, i.id)`

	where := make([]string, 0)
	args := make([]any, 0)

	if filter.Type != "" {
		where = append(where, "i.type = ?")
		args = append(args, filter.Type)
	}
	if filter.Status != "" {
		where = append(where, "i.status = ?")
		args = append(args, filter.Status)
	} else if !filter.All {
		where = append(where, "i.status != 'closed'")
	}
	if filter.Priority != nil {
		where = append(where, "i.priority = ?")
		args = append(args, *filter.Priority)
	}
	if filter.ParentID != "" {
		where = append(where, "p.public_id = ?")
		args = append(args, filter.ParentID)
	}
	if filter.PlanID != "" {
		where = append(where, "i.plan_id = ?")
		args = append(args, filter.PlanID)
	}
	if filter.WorkID != "" {
		where = append(where, "i.work_id = ?")
		args = append(args, filter.WorkID)
	}
	if filter.Held != nil {
		if *filter.Held {
			where = append(where, heldCondition)
		} else {
			where = append(where, "NOT "+heldCondition)
		}
	}

	if len(where) > 0 {
		query = query + " WHERE " + strings.Join(where, " AND ")
	}
	query = query + `
		ORDER BY
			` + heldCondition + ` ASC,
			CASE
				WHEN root.type = 'epic' AND root.title GLOB 'E[0-9]*:*'
					THEN printf('0-%09d', CAST(SUBSTR(root.title, 2, INSTR(root.title, ':') - 2) AS INTEGER))
				ELSE printf('1-%s', root.public_id)
			END ASC,
			CASE
				WHEN INSTR(i.public_id, '.') = 0 THEN i.public_id
				ELSE SUBSTR(i.public_id, 1, INSTR(i.public_id, '.') - 1)
			END ASC,
			CASE
				WHEN INSTR(i.public_id, '.') = 0 THEN -1
				ELSE CAST(SUBSTR(i.public_id, INSTR(i.public_id, '.') + 1) AS INTEGER)
			END ASC,
			i.public_id ASC`

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list issues: %w", err)
	}
	defer func() { _ = rows.Close() }()

	return scanIssues(rows)
}

// DeleteIssue permanently removes an issue.
func (r *IssueRepo) DeleteIssue(publicID string) error {
	result, err := r.execWithRetry(`DELETE FROM issues WHERE public_id = ?`, publicID)
	if err != nil {
		return fmt.Errorf("delete issue: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check delete issue result: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("issue %q not found", publicID)
	}
	return nil
}

// UpdateIssue updates selected fields on an issue.
func (r *IssueRepo) UpdateIssue(publicID string, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}

	setClauses := make([]string, 0, len(fields))
	args := make([]any, 0, len(fields)+1)

	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, column := range keys {
		if column == "parent_public_id" {
			parentPublicID, ok := fields[column].(*string)
			if !ok {
				return fmt.Errorf("invalid parent_public_id value")
			}
			if parentPublicID == nil {
				setClauses = append(setClauses, "parent_id = NULL")
				continue
			}
			parentIssue, err := r.GetIssue(*parentPublicID)
			if err != nil {
				return err
			}
			setClauses = append(setClauses, "parent_id = ?")
			args = append(args, parentIssue.InternalID)
			if parentIssue.HeldAt != nil {
				setClauses = append(setClauses, releaseClaimClauses(fields)...)
			}
			continue
		}

		setClauses = append(setClauses, fmt.Sprintf("%s = ?", column))
		args = append(args, fields[column])
		if column == "status" {
			clauses, err := statusLifecycleClauses(fields[column])
			if err != nil {
				return err
			}
			setClauses = append(setClauses, clauses...)
		}
	}
	args = append(args, publicID)

	query := fmt.Sprintf("UPDATE issues SET %s WHERE public_id = ?", strings.Join(setClauses, ", "))
	result, err := r.execWithRetry(query, args...)
	if err != nil {
		return fmt.Errorf("update issue: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check update issue result: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("issue %q not found", publicID)
	}

	return nil
}

// releaseClaimClauses returns SET clauses that move an in_progress issue back to open without its claim.
// An explicit status in fields already clears the claim through statusLifecycleClauses, so it returns none.
func releaseClaimClauses(fields map[string]any) []string {
	if _, ok := fields["status"]; ok {
		return nil
	}
	return []string{
		"claimed_at = CASE WHEN status = 'in_progress' THEN NULL ELSE claimed_at END",
		"claim_expires_at = CASE WHEN status = 'in_progress' THEN NULL ELSE claim_expires_at END",
		"status = CASE WHEN status = 'in_progress' THEN 'open' ELSE status END",
	}
}

// statusLifecycleClauses returns the SET clauses that make a status update match faz close or faz reopen.
func statusLifecycleClauses(status any) ([]string, error) {
	switch status {
	case "closed":
		return []string{closeLifecycleSet}, nil
	case "open":
		return []string{reopenLifecycleSet}, nil
	default:
		return nil, fmt.Errorf("unsupported status update %v", status)
	}
}

// CloseIssue marks an issue as closed and removes its claim and hold.
// A non-nil reason replaces the stored close reason. A nil reason keeps it.
// A repeated close keeps the original closed_at.
func (r *IssueRepo) CloseIssue(publicID string, reason *string) error {
	result, err := r.execWithRetry(
		`UPDATE issues
			 SET status = 'closed', `+closeLifecycleSet+`, close_reason = COALESCE(?, close_reason)
		 WHERE public_id = ?`, reason, publicID,
	)
	if err != nil {
		return fmt.Errorf("close issue: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check close result: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("issue %q not found", publicID)
	}

	return nil
}

// ReopenIssue marks an issue as open.
func (r *IssueRepo) ReopenIssue(publicID string) error {
	result, err := r.execWithRetry(
		`UPDATE issues
			 SET status = 'open', `+reopenLifecycleSet+`
		 WHERE public_id = ?`, publicID,
	)
	if err != nil {
		return fmt.Errorf("reopen issue: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check reopen result: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("issue %q not found", publicID)
	}

	return nil
}

// AddDependency links issue with a blocker.
func (r *IssueRepo) AddDependency(issueID, dependsOnID string) error {
	result, err := r.execWithRetry(
		`INSERT INTO dependencies(issue_id, depends_on_id)
			 SELECT child.id, blocker.id
		 FROM issues child, issues blocker
		 WHERE child.public_id = ? AND blocker.public_id = ?`,
		issueID,
		dependsOnID,
	)
	if err != nil {
		return fmt.Errorf("add dependency: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check add dependency result: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("issue %q or blocker %q not found", issueID, dependsOnID)
	}
	return nil
}

// RemoveDependency unlinks a blocker.
func (r *IssueRepo) RemoveDependency(issueID, dependsOnID string) error {
	result, err := r.execWithRetry(
		`DELETE FROM dependencies
			 WHERE issue_id = (SELECT id FROM issues WHERE public_id = ?)
		   AND depends_on_id = (SELECT id FROM issues WHERE public_id = ?)`,
		issueID,
		dependsOnID,
	)
	if err != nil {
		return fmt.Errorf("remove dependency: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check remove dependency result: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("dependency from %q to %q not found", issueID, dependsOnID)
	}
	return nil
}

// ReadyIssues lists open work with no open blockers that is not on hold directly or through its parent.
func (r *IssueRepo) ReadyIssues() ([]model.Issue, error) {
	rows, err := r.db.Query(fmt.Sprintf(`
		SELECT %s
		FROM issues i
		LEFT JOIN issues p ON p.id = i.parent_id
		WHERE i.status IN ('open', 'in_progress')
		  AND (i.claim_expires_at IS NULL OR i.claim_expires_at <= CURRENT_TIMESTAMP)
		  AND i.type != 'epic'
		  AND i.held_at IS NULL
		  AND p.held_at IS NULL
		  AND NOT EXISTS (
			SELECT 1
			FROM dependencies d
			JOIN issues b ON b.id = d.depends_on_id
			WHERE d.issue_id = i.id
			  AND b.status != 'closed'
		  )
		ORDER BY i.priority ASC, i.id ASC`, issueSelectColumns))
	if err != nil {
		return nil, fmt.Errorf("query ready issues: %w", err)
	}
	defer func() { _ = rows.Close() }()

	return scanIssues(rows)
}

// OpenIssueCount returns the number of non-closed issues.
func (r *IssueRepo) OpenIssueCount() (int64, error) {
	var count int64
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM issues WHERE status != 'closed'`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count open issues: %w", err)
	}
	return count, nil
}

// HeldIssueCount returns the number of open issues on hold directly or through their parent, epics included.
func (r *IssueRepo) HeldIssueCount() (int64, error) {
	return r.countHeld(``)
}

// HeldWorkCount returns the number of open non-epic issues on hold directly or through their parent.
// These are the issues that ReadyIssues hides because of a hold; blockers and claims are not considered.
func (r *IssueRepo) HeldWorkCount() (int64, error) {
	return r.countHeld(` AND i.type != 'epic'`)
}

// countHeld counts held issues that also match the extra SQL condition.
func (r *IssueRepo) countHeld(extraCondition string) (int64, error) {
	var count int64
	query := `SELECT COUNT(*) FROM issues i LEFT JOIN issues p ON p.id = i.parent_id WHERE ` + heldCondition + extraCondition
	if err := r.db.QueryRow(query).Scan(&count); err != nil {
		return 0, fmt.Errorf("count held issues: %w", err)
	}
	return count, nil
}

// RecentCompleted returns latest closed issues.
func (r *IssueRepo) RecentCompleted(limit int) ([]model.Issue, error) {
	rows, err := r.db.Query(fmt.Sprintf(`
		SELECT %s
		FROM issues i
		LEFT JOIN issues p ON p.id = i.parent_id
		WHERE i.status = 'closed'
		ORDER BY i.closed_at DESC, i.id DESC
		LIMIT ?`, issueSelectColumns), limit)
	if err != nil {
		return nil, fmt.Errorf("query completed issues: %w", err)
	}
	defer func() { _ = rows.Close() }()

	return scanIssues(rows)
}

// issueScanTargets returns the scan destinations for one row of issueSelectColumns.
func issueScanTargets(issue *model.Issue) []any {
	return []any{
		&issue.InternalID,
		&issue.ID,
		&issue.Title,
		&issue.Description,
		&issue.Type,
		&issue.Priority,
		&issue.Status,
		&issue.ClaimedAt,
		&issue.ClaimExpiresAt,
		&issue.ParentInternal,
		&issue.ParentID,
		&issue.PlanID,
		&issue.WorkID,
		&issue.HeldAt,
		&issue.HoldReason,
		&issue.ParentHeldAt,
		&issue.ParentHoldReason,
		&issue.CloseReason,
		&issue.CreatedAt,
		&issue.UpdatedAt,
		&issue.ClosedAt,
	}
}

// scanIssues consumes query rows into issue models.
func scanIssues(rows *sql.Rows) ([]model.Issue, error) {
	issues := make([]model.Issue, 0)
	for rows.Next() {
		var issue model.Issue
		if err := rows.Scan(issueScanTargets(&issue)...); err != nil {
			return nil, fmt.Errorf("scan issue row: %w", err)
		}
		issues = append(issues, issue)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate issue rows: %w", err)
	}

	return issues, nil
}

// ClaimIssue atomically claims an issue by moving it to in_progress with a TTL.
// Closed issues, epics and issues on hold directly or through their parent are not claimable.
func (r *IssueRepo) ClaimIssue(publicID string, lease time.Duration) error {
	modifier := fmt.Sprintf("+%d seconds", int(lease.Seconds()))
	result, err := r.execWithRetry(
		`UPDATE issues
			 SET status = 'in_progress',
		     claimed_at = CURRENT_TIMESTAMP,
		     claim_expires_at = DATETIME(CURRENT_TIMESTAMP, ?)
		 WHERE public_id = ?
		   AND status != 'closed'
		   AND type != 'epic'
		   AND held_at IS NULL
		   AND NOT EXISTS (
			SELECT 1 FROM issues parent
			WHERE parent.id = issues.parent_id AND parent.held_at IS NOT NULL
		   )
		   AND (
			(claim_expires_at IS NULL)
			OR (claim_expires_at <= CURRENT_TIMESTAMP)
		   )`,
		modifier,
		publicID,
	)
	if err != nil {
		return fmt.Errorf("claim issue: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check claim result: %w", err)
	}
	if rowsAffected > 0 {
		return nil
	}

	issue, getErr := r.GetIssue(publicID)
	if getErr != nil {
		return getErr
	}
	if issue.Status == "closed" {
		return fmt.Errorf("issue %q is closed", publicID)
	}
	if issue.Type == "epic" {
		return ErrIssueTypeNotClaimable
	}
	if issue.IsHeld() {
		return ErrIssueOnHold
	}
	if issue.ClaimExpiresAt != nil && issue.ClaimExpiresAt.After(time.Now()) {
		return ErrIssueAlreadyClaimed
	}
	return ErrIssueAlreadyClaimed
}

// execWithRetry retries transient sqlite busy/locked write errors.
func (r *IssueRepo) execWithRetry(query string, args ...any) (sql.Result, error) {
	var lastErr error
	for attempt := 0; attempt < maxWriteAttempts; attempt++ {
		result, err := r.db.Exec(query, args...)
		if err == nil {
			return result, nil
		}
		if !isRetryableWriteError(err) {
			return nil, err
		}
		lastErr = err
		time.Sleep(writeBackoff(attempt))
	}
	if lastErr != nil {
		return nil, fmt.Errorf("sqlite write failed after %d attempts: %w", maxWriteAttempts, lastErr)
	}
	return nil, fmt.Errorf("sqlite write failed after %d attempts", maxWriteAttempts)
}

// isRetryableWriteError reports whether a write should retry.
func isRetryableWriteError(err error) bool {
	if err == nil {
		return false
	}
	for current := err; current != nil; current = unwrap(current) {
		text := strings.ToLower(current.Error())
		if strings.Contains(text, "sqlite_busy") || strings.Contains(text, "database is locked") {
			return true
		}
	}
	return false
}

// writeBackoff computes bounded exponential delay between write retries.
func writeBackoff(attempt int) time.Duration {
	if attempt < 0 {
		return baseWriteBackoff
	}
	multiplier := 1 << attempt
	if multiplier > 16 {
		multiplier = 16
	}
	return time.Duration(multiplier) * baseWriteBackoff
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
