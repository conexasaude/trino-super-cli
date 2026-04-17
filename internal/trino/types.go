package trino

// StatementResponse represents a page of results from the Trino statement API.
type StatementResponse struct {
	ID      string       `json:"id"`
	InfoURI string       `json:"infoUri"`
	NextURI string       `json:"nextUri,omitempty"`
	Columns []Column     `json:"columns,omitempty"`
	Data    [][]interface{} `json:"data,omitempty"`
	Error   *QueryError  `json:"error,omitempty"`
	Stats   QueryStats   `json:"stats"`
}

// Column holds metadata for a single result column.
type Column struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// QueryError contains error details returned by Trino.
type QueryError struct {
	Message       string         `json:"message"`
	ErrorCode     int            `json:"errorCode"`
	ErrorName     string         `json:"errorName"`
	ErrorType     string         `json:"errorType"`
	ErrorLocation *ErrorLocation `json:"errorLocation,omitempty"`
}

// ErrorLocation pinpoints the position of an error in the SQL query.
type ErrorLocation struct {
	LineNumber   int `json:"lineNumber"`
	ColumnNumber int `json:"columnNumber"`
}

// QueryStats holds execution statistics from Trino.
type QueryStats struct {
	State           string `json:"state"`
	ProcessedRows   int64  `json:"processedRows"`
	WallTimeMillis  int64  `json:"wallTimeMillis"`
}
