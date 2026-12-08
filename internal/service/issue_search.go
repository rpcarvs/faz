package service

import (
	"fmt"
	"strings"

	"github.com/rpcarvs/faz/internal/model"
)

// Search finds the issues whose title, description, close reason, or hold reason match the query.
// An issue matches when it contains one or more of the query words. The best matches come first.
func (s *IssueService) Search(filter model.SearchFilter) ([]model.SearchHit, error) {
	filter.Query = strings.TrimSpace(filter.Query)
	if filter.Query == "" {
		return nil, fmt.Errorf("search query cannot be empty")
	}
	if filter.Limit <= 0 {
		return nil, fmt.Errorf("search limit must be greater than 0")
	}
	if err := validateTypeAndStatusFilter(filter.Type, filter.Status); err != nil {
		return nil, err
	}

	return s.repo.SearchIssues(filter)
}
