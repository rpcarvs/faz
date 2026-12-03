package repo

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"
)

// ErrIssueNotOnHold reports an unhold request for an issue without its own hold.
var ErrIssueNotOnHold = errors.New("not on hold")

// ErrIssueHeldThroughParent reports an unhold request for an issue that only inherits its parent's hold.
var ErrIssueHeldThroughParent = errors.New("on hold through its parent")

// errHoldTargetMissing tells HoldIssue to diagnose an issue that the hold update did not match.
var errHoldTargetMissing = errors.New("hold target missing")

// HoldIssue puts an open issue on hold and releases the claims it affects.
// A repeated hold keeps the original held_at and replaces the reason only when reason is not nil.
// The issue and its in_progress children return to open with cleared claims.
// It returns the public IDs whose claims it released, sorted.
func (r *IssueRepo) HoldIssue(publicID string, reason *string) ([]string, error) {
	var released []string
	err := r.withWriteTx(func(tx *sql.Tx) error {
		result, err := tx.Exec(`
			UPDATE issues
			   SET held_at = COALESCE(held_at, CURRENT_TIMESTAMP),
			       hold_reason = COALESCE(?, hold_reason)
			 WHERE public_id = ? AND status != 'closed'`, reason, publicID)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return errHoldTargetMissing
		}

		rows, err := tx.Query(`
			UPDATE issues
			   SET status = 'open', claimed_at = NULL, claim_expires_at = NULL
			 WHERE status = 'in_progress'
			   AND (public_id = ? OR parent_id = (SELECT id FROM issues WHERE public_id = ?))
			RETURNING public_id`, publicID, publicID)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		released = released[:0]
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return err
			}
			released = append(released, id)
		}
		return rows.Err()
	})
	if errors.Is(err, errHoldTargetMissing) {
		issue, getErr := r.GetIssue(publicID)
		if getErr != nil {
			return nil, getErr
		}
		return nil, fmt.Errorf("issue %q is %s and cannot be put on hold", publicID, issue.Status)
	}
	if err != nil {
		return nil, fmt.Errorf("hold issue: %w", err)
	}
	sort.Strings(released)
	return released, nil
}

// UnholdIssue removes the hold stored on one issue.
// It returns the parent ID when the issue stays on hold through its parent.
func (r *IssueRepo) UnholdIssue(publicID string) (*string, error) {
	result, err := r.execWithRetry(`
		UPDATE issues
		   SET held_at = NULL, hold_reason = NULL
		 WHERE public_id = ? AND held_at IS NOT NULL`, publicID)
	if err != nil {
		return nil, fmt.Errorf("unhold issue: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("check unhold result: %w", err)
	}

	issue, err := r.GetIssue(publicID)
	if err != nil {
		return nil, err
	}
	heldThroughParent := issue.Status != "closed" && issue.ParentHeldAt != nil
	if affected == 0 {
		if heldThroughParent {
			return nil, fmt.Errorf("issue %q is %w %q", publicID, ErrIssueHeldThroughParent, *issue.ParentID)
		}
		return nil, fmt.Errorf("issue %q is %w", publicID, ErrIssueNotOnHold)
	}
	if heldThroughParent {
		return issue.ParentID, nil
	}
	return nil, nil
}

// withWriteTx runs fn in one transaction and retries the whole transaction on transient lock errors.
// fn must start with a write, so that the transaction takes the write lock before it reads.
func (r *IssueRepo) withWriteTx(fn func(*sql.Tx) error) error {
	var lastErr error
	for attempt := 0; attempt < maxWriteAttempts; attempt++ {
		err := r.runTx(fn)
		if err == nil || !isRetryableWriteError(err) {
			return err
		}
		lastErr = err
		time.Sleep(writeBackoff(attempt))
	}
	return fmt.Errorf("sqlite write failed after %d attempts: %w", maxWriteAttempts, lastErr)
}

// runTx commits fn's changes, or rolls them back when fn fails.
func (r *IssueRepo) runTx(fn func(*sql.Tx) error) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
