package model

// SearchFilter defines a full-text search over the issue text.
type SearchFilter struct {
	// Query is free text. An issue matches when it contains one or more of the query words.
	// Text in double quotes is one exact phrase.
	Query  string
	Type   string
	Status string
	// Limit is the maximum number of hits.
	Limit int
}

// SearchHit is one issue that matches a search.
type SearchHit struct {
	Issue Issue
	// Field is the label of the field that supplies the snippet: "description", "close reason", or "hold reason".
	// Field is empty when only the title matches.
	Field string
	// Snippet is a short part of the field text. Brackets mark the matched words.
	Snippet string
}
