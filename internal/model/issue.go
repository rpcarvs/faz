package model

import (
	"fmt"
	"time"
)

// holdTimeLayout formats hold dates the same way as other issue timestamps.
const holdTimeLayout = "2006-01-02 15:04:05"

// Issue holds a tracked work item and its lifecycle metadata.
type Issue struct {
	ID             string
	Title          string
	Description    string
	Type           string
	Priority       int
	Status         string
	ClaimedAt      *time.Time
	ClaimExpiresAt *time.Time
	ParentID       *string
	PlanID         *string
	WorkID         *string
	// HeldAt and HoldReason describe a hold stored on this issue.
	HeldAt     *time.Time
	HoldReason *string
	// ParentHeldAt and ParentHoldReason describe a hold stored on the direct parent.
	ParentHeldAt     *time.Time
	ParentHoldReason *string
	// CloseReason records why the issue was closed. faz reopen clears it.
	CloseReason    *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	ClosedAt       *time.Time
	InternalID     int64
	ParentInternal *int64
}

// IsHeld reports whether an open issue is on hold directly or through its parent.
// Closed issues are never on hold.
func (i Issue) IsHeld() bool {
	if i.Status == "closed" {
		return false
	}
	return i.HeldAt != nil || i.ParentHeldAt != nil
}

// HoldDetails returns "Label: value" lines that describe the holds in effect.
// It returns no lines when the issue is not on hold.
func (i Issue) HoldDetails() []string {
	if !i.IsHeld() {
		return nil
	}
	lines := make([]string, 0, 4)
	if i.HeldAt != nil {
		lines = append(lines, "Hold: on hold since "+i.HeldAt.Format(holdTimeLayout))
		if i.HoldReason != nil {
			lines = append(lines, "Hold reason: "+*i.HoldReason)
		}
	}
	if i.ParentHeldAt != nil && i.ParentID != nil {
		lines = append(lines, fmt.Sprintf("Parent hold: %s on hold since %s", *i.ParentID, i.ParentHeldAt.Format(holdTimeLayout)))
		if i.ParentHoldReason != nil {
			lines = append(lines, "Parent hold reason: "+*i.ParentHoldReason)
		}
	}
	return lines
}

// ListFilter defines optional filters for list queries.
type ListFilter struct {
	Type     string
	Status   string
	Priority *int
	ParentID string
	PlanID   string
	WorkID   string
	// Held selects only held issues when true and only issues not on hold when false.
	Held *bool
	All  bool
}
