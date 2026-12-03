package service

import "strings"

// Hold puts an issue on hold with an optional reason.
// An empty or blank reason counts as no reason and keeps any existing reason.
// It returns the IDs whose claims the hold released.
func (s *IssueService) Hold(publicID string, reason *string) ([]string, error) {
	id, err := NormalizeIssueID(publicID)
	if err != nil {
		return nil, err
	}
	var cleanReason *string
	if reason != nil {
		if trimmed := strings.TrimSpace(*reason); trimmed != "" {
			cleanReason = &trimmed
		}
	}
	return s.repo.HoldIssue(id, cleanReason)
}

// Unhold removes the hold stored on an issue.
// It returns the parent ID when the issue stays on hold through its parent.
func (s *IssueService) Unhold(publicID string) (*string, error) {
	id, err := NormalizeIssueID(publicID)
	if err != nil {
		return nil, err
	}
	return s.repo.UnholdIssue(id)
}
