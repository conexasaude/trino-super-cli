package trino

import (
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client is an HTTP client for the Trino REST API.
type Client struct {
	httpClient *http.Client
	baseURL    string
	user       string
	password   string
	catalog    string
	schema     string
}

// NewClient creates a new Trino client with the given configuration.
func NewClient(baseURL, user, password, catalog, schema string, insecure bool, timeout int) *Client {
	transport := &http.Transport{}
	if insecure {
		transport.TLSClientConfig = &tls.Config{
			InsecureSkipVerify: true, //nolint:gosec // explicitly requested by user via --insecure
		}
	}
	return &Client{
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   time.Duration(timeout) * time.Second,
		},
		baseURL:  baseURL,
		user:     user,
		password: password,
		catalog:  catalog,
		schema:   schema,
	}
}

// maxPages is the maximum number of pagination pages to follow before returning an error.
const maxPages = 1000

// Execute runs a SQL query against Trino and returns the result as JSON-encoded row objects.
// It follows the paginated nextUri protocol until all results are collected.
func (c *Client) Execute(query string) ([]map[string]interface{}, error) {
	if isDDLorDML(query) {
		return nil, &UnsupportedStatementError{Query: query}
	}

	url := c.baseURL + "/v1/statement"
	body := strings.NewReader(query)

	req, err := http.NewRequest(http.MethodPost, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	c.setHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &ConnectionError{Err: err}
	}

	result, err := c.decodeResponse(resp)
	if err != nil {
		resp.Body.Close()
		return nil, err
	}
	resp.Body.Close()

	var allData [][]interface{}
	allData = append(allData, result.Data...)

	// Follow pagination
	pageCount := 1
	for result.NextURI != "" {
		if pageCount >= maxPages {
			return nil, fmt.Errorf("result exceeds maximum page limit (%d); use a more specific query to reduce result size", maxPages)
		}
		pageCount++
		req, err := http.NewRequest(http.MethodGet, result.NextURI, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create pagination request: %w", err)
		}
		c.setHeaders(req)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, &ConnectionError{Err: err}
		}

		result, err = c.decodeResponse(resp)
		if err != nil {
			resp.Body.Close()
			return nil, err
		}
		resp.Body.Close()

		allData = append(allData, result.Data...)
	}

	return mapRows(result.Columns, allData), nil
}

// decodeResponse reads and validates a Trino HTTP response.
func (c *Client) decodeResponse(resp *http.Response) (*StatementResponse, error) {
	if resp.StatusCode == http.StatusUnauthorized {
		respBody, _ := io.ReadAll(resp.Body)
		var errResp StatementResponse
		json.Unmarshal(respBody, &errResp) //nolint:errcheck // best effort
		return nil, &AuthError{Response: errResp}
	}

	var result StatementResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if result.Error != nil {
		return nil, &QueryErrorDetail{QueryError: result.Error}
	}

	return &result, nil
}

// setHeaders sets the required Trino headers on the request.
func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "text/plain")
	req.Header.Set("X-Trino-User", c.user)
	req.Header.Set("X-Trino-Source", "trino-super-cli")
	if c.catalog != "" {
		req.Header.Set("X-Trino-Catalog", c.catalog)
	}
	if c.schema != "" {
		req.Header.Set("X-Trino-Schema", c.schema)
	}
	auth := base64.StdEncoding.EncodeToString([]byte(c.user + ":" + c.password))
	req.Header.Set("Authorization", "Basic "+auth)
}

// mapRows converts positional data arrays into named-key JSON objects.
func mapRows(columns []Column, data [][]interface{}) []map[string]interface{} {
	if len(columns) == 0 || len(data) == 0 {
		return []map[string]interface{}{}
	}

	colNames := make([]string, len(columns))
	for i, col := range columns {
		colNames[i] = col.Name
	}

	rows := make([]map[string]interface{}, 0, len(data))
	for _, row := range data {
		obj := make(map[string]interface{}, len(colNames))
		for i, val := range row {
			if i < len(colNames) {
				obj[colNames[i]] = val
			}
		}
		rows = append(rows, obj)
	}
	return rows
}

// isDDLorDML checks if the query is a DDL or DML statement.
func isDDLorDML(query string) bool {
	trimmed := strings.TrimSpace(strings.ToUpper(query))
	ddlDML := []string{"INSERT", "UPDATE", "DELETE", "CREATE", "DROP", "ALTER"}
	for _, kw := range ddlDML {
		if strings.HasPrefix(trimmed, kw) {
			rest := trimmed[len(kw):]
			if rest == "" || !isWordChar(rest[0]) {
				return true
			}
		}
	}
	return false
}

// isWordChar returns true if the byte is a word character (letter, digit, or underscore).
func isWordChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

// ConnectionError represents a connection failure to the Trino server.
type ConnectionError struct {
	Err error
}

func (e *ConnectionError) Error() string {
	return fmt.Sprintf("connection failed: %v", e.Err)
}

func (e *ConnectionError) Unwrap() error {
	return e.Err
}

// AuthError represents an authentication failure (HTTP 401).
type AuthError struct {
	Response StatementResponse
}

func (e *AuthError) Error() string {
	msg := "Authentication failed: Access Denied (HTTP 401)"
	if e.Response.Error != nil {
		msg = fmt.Sprintf("Authentication failed: %s (HTTP 401)", e.Response.Error.Message)
	}
	return msg
}

// QueryErrorDetail represents a query execution error from Trino.
type QueryErrorDetail struct {
	*QueryError
}

func (e *QueryErrorDetail) Error() string {
	msg := e.Message
	if e.ErrorLocation != nil {
		msg = fmt.Sprintf("%s (line %d, column %d)", msg, e.ErrorLocation.LineNumber, e.ErrorLocation.ColumnNumber)
	}
	return msg
}

// UnsupportedStatementError represents a DDL/DML statement rejection.
type UnsupportedStatementError struct {
	Query string
}

func (e *UnsupportedStatementError) Error() string {
	trimmed := strings.TrimSpace(e.Query)
	parts := strings.Fields(trimmed)
	if len(parts) == 0 {
		return "Unsupported statement type: unknown"
	}
	return fmt.Sprintf("Unsupported statement type: %s", strings.ToUpper(parts[0]))
}
