package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/rpcarvs/faz/internal/model"
)

// ErrSearchNoWords tells that a search query has no letters or digits to match.
var ErrSearchNoWords = errors.New("search query has no words to match")

// Snippet markers. Issue text does not contain these control characters,
// so their count in a snippet is the number of matched words.
const (
	snippetOpen  = "\x02"
	snippetClose = "\x03"
)

// searchTitleWeight makes a title match count more than a match in the other fields.
const searchTitleWeight = 5.0

// searchSnippetFields lists the index columns that can supply a snippet, with their labels.
// The order decides between two fields with the same number of matched words.
var searchSnippetFields = []struct {
	column int
	label  string
}{
	{column: 2, label: "close reason"},
	{column: 1, label: "description"},
	{column: 3, label: "hold reason"},
}

// snippetMarkerReplacer changes the internal snippet markers into the brackets that users see.
var snippetMarkerReplacer = strings.NewReplacer(snippetOpen, "[", snippetClose, "]")

// SearchIssues finds the issues whose title, description, close reason, or hold reason match the query.
// It builds a temporary FTS5 index on one connection, because the temp schema is per connection.
// The index is dropped before the connection goes back to the pool. Hits come best match first.
func (r *IssueRepo) SearchIssues(filter model.SearchFilter) (hits []model.SearchHit, err error) {
	match, err := searchMatchExpression(filter.Query)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	conn, err := r.db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("open search connection: %w", err)
	}
	defer func() {
		if _, dropErr := conn.ExecContext(ctx, `DROP TABLE IF EXISTS temp.issue_search`); dropErr != nil && err == nil {
			hits, err = nil, fmt.Errorf("drop search index: %w", dropErr)
		}
		if closeErr := conn.Close(); closeErr != nil && err == nil {
			hits, err = nil, fmt.Errorf("close search connection: %w", closeErr)
		}
	}()

	for _, statement := range []string{
		`DROP TABLE IF EXISTS temp.issue_search`,
		`CREATE VIRTUAL TABLE temp.issue_search USING fts5(
			title, description, close_reason, hold_reason, tokenize = 'porter unicode61')`,
		`INSERT INTO temp.issue_search(rowid, title, description, close_reason, hold_reason)
			SELECT id, title, description, COALESCE(close_reason, ''), COALESCE(hold_reason, '')
			FROM main.issues`,
	} {
		if _, err := conn.ExecContext(ctx, statement); err != nil {
			return nil, fmt.Errorf("build search index: %w", err)
		}
	}

	snippetColumns := make([]string, 0, len(searchSnippetFields))
	for _, field := range searchSnippetFields {
		snippetColumns = append(snippetColumns,
			fmt.Sprintf("snippet(issue_search, %d, '%s', '%s', '...', 12)", field.column, snippetOpen, snippetClose))
	}
	conditions := []string{"issue_search MATCH ?"}
	args := []any{match}
	if filter.Type != "" {
		conditions = append(conditions, "i.type = ?")
		args = append(args, filter.Type)
	}
	if filter.Status != "" {
		conditions = append(conditions, "i.status = ?")
		args = append(args, filter.Status)
	}
	args = append(args, filter.Limit)

	rows, err := conn.QueryContext(ctx, fmt.Sprintf(`
		SELECT %s, %s
		FROM temp.issue_search s
		JOIN issues i ON i.id = s.rowid
		LEFT JOIN issues p ON p.id = i.parent_id
		WHERE %s
		ORDER BY bm25(issue_search, %.1f, 1.0, 1.0, 1.0), i.id
		LIMIT ?`,
		issueSelectColumns, strings.Join(snippetColumns, ", "), strings.Join(conditions, " AND "), searchTitleWeight),
		args...)
	if err != nil {
		return nil, fmt.Errorf("search issues: %w", err)
	}
	defer func() { _ = rows.Close() }()

	hits = make([]model.SearchHit, 0)
	for rows.Next() {
		var hit model.SearchHit
		snippets := make([]string, len(searchSnippetFields))
		targets := issueScanTargets(&hit.Issue)
		for i := range snippets {
			targets = append(targets, &snippets[i])
		}
		if err := rows.Scan(targets...); err != nil {
			return nil, fmt.Errorf("scan search row: %w", err)
		}
		hit.Field, hit.Snippet = pickSearchSnippet(snippets)
		hits = append(hits, hit)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate search rows: %w", err)
	}

	return hits, nil
}

// pickSearchSnippet returns the label and the text of the snippet with the most matched words.
// The snippets follow the order of searchSnippetFields. It returns empty values when no snippet has a match.
func pickSearchSnippet(snippets []string) (string, string) {
	best, bestCount := -1, 0
	for i, snippet := range snippets {
		if count := strings.Count(snippet, snippetOpen); count > bestCount {
			best, bestCount = i, count
		}
	}
	if best < 0 {
		return "", ""
	}

	text := strings.Join(strings.Fields(snippets[best]), " ")
	return searchSnippetFields[best].label, snippetMarkerReplacer.Replace(text)
}

// searchMatchExpression changes free text into an FTS5 query that matches any of its terms.
// Text in double quotes is one phrase. A quote without a pair makes the remaining text one phrase.
// Other text splits into words at characters that are not letters, marks, or numbers.
// Each term becomes an FTS5 string, so FTS5 operators and punctuation in the text cannot cause syntax errors.
func searchMatchExpression(query string) (string, error) {
	var terms []string
	addTerm := func(text string, phrase bool) {
		words := strings.FieldsFunc(text, isSearchSeparator)
		if phrase && len(words) > 0 {
			words = []string{strings.Join(words, " ")}
		}
		for _, word := range words {
			terms = append(terms, `"`+strings.ReplaceAll(word, `"`, `""`)+`"`)
		}
	}

	rest := query
	for {
		start := strings.IndexByte(rest, '"')
		if start < 0 {
			addTerm(rest, false)
			break
		}
		addTerm(rest[:start], false)
		rest = rest[start+1:]
		end := strings.IndexByte(rest, '"')
		if end < 0 {
			addTerm(rest, true)
			break
		}
		addTerm(rest[:end], true)
		rest = rest[end+1:]
	}

	if len(terms) == 0 {
		return "", ErrSearchNoWords
	}
	return strings.Join(terms, " OR "), nil
}

// isSearchSeparator reports whether a rune separates search words.
func isSearchSeparator(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsNumber(r)
}
