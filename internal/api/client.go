package api

import (
	"crypto/tls"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"

	"github.com/n0v/obsidian-cli/internal/filter"
)

// Client wraps the Obsidian REST API
type Client struct {
	resty   *resty.Client
	baseURL string
}

// Note represents a note with metadata
type Note struct {
	Content     string                 `json:"content"`
	Path        string                 `json:"path,omitempty"`
	Tags        []string               `json:"tags,omitempty"`
	Frontmatter map[string]interface{} `json:"frontmatter,omitempty"`
}

// ErrorResponse represents an API error
type ErrorResponse struct {
	ErrorCode int    `json:"errorCode"`
	Message   string `json:"message"`
}

// DirectoryEntry represents a file or folder in a directory listing
type DirectoryEntry struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Type string `json:"type"` // "file" or "directory"
}

// SearchResult represents a search result
type SearchResult struct {
	Filename string        `json:"filename"`
	Matches  []SearchMatch `json:"matches"`
	Score    float64       `json:"score"`
}

// SearchMatch represents a single match within a search result
type SearchMatch struct {
	Match   MatchPosition `json:"match"`
	Context string        `json:"context"`
}

// MatchPosition represents the position of a match
type MatchPosition struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// DataviewResult represents a Dataview query result
type DataviewResult struct {
	Filename string                 `json:"filename"`
	Result   map[string]interface{} `json:"result"`
}

// Command represents an Obsidian command
type Command struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// NewClient creates a new Obsidian API client
func NewClient(host string, port int, protocol, apiKey string, verifySSL bool) *Client {
	baseURL := fmt.Sprintf("%s://%s:%d", protocol, host, port)

	client := resty.New().
		SetBaseURL(baseURL).
		SetAuthToken(apiKey).
		SetTimeout(30 * time.Second).
		SetRetryCount(3).
		SetRetryWaitTime(1 * time.Second).
		AddRetryCondition(func(r *resty.Response, err error) bool {
			return err != nil || r.StatusCode() >= 500
		})

	if !verifySSL {
		client.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
	}

	return &Client{
		resty:   client,
		baseURL: baseURL,
	}
}

// vaultPath constructs a properly encoded vault API path.
// Each path segment is URL-encoded to handle spaces, special chars, etc.
// Normalizes the path first as defense-in-depth.
func (c *Client) vaultPath(path string, trailingSlash bool) string {
	// Normalize path first (defense-in-depth)
	path = filter.NormalizePath(path)

	if path == "" {
		return "/vault/"
	}

	// Split path into segments and encode each one
	segments := strings.Split(path, "/")
	for i, seg := range segments {
		segments[i] = url.PathEscape(seg)
	}

	encoded := "/vault/" + strings.Join(segments, "/")
	if trailingSlash {
		encoded += "/"
	}
	return encoded
}

// GetNote retrieves a note by path
func (c *Client) GetNote(path string) (*Note, error) {
	var note Note
	var errResp ErrorResponse

	resp, err := c.resty.R().
		SetHeader("Accept", "application/vnd.olrapi.note+json").
		SetResult(&note).
		SetError(&errResp).
		Get(c.vaultPath(path, false))

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode() == 404 {
		return nil, &NotFoundError{Path: path}
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode(), errResp.Message)
	}

	note.Path = path
	return &note, nil
}

// GetNoteContent retrieves raw note content
func (c *Client) GetNoteContent(path string) (string, error) {
	var errResp ErrorResponse

	resp, err := c.resty.R().
		SetHeader("Accept", "text/markdown").
		SetError(&errResp).
		Get(c.vaultPath(path, false))

	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode() == 404 {
		return "", &NotFoundError{Path: path}
	}

	if resp.IsError() {
		return "", fmt.Errorf("API error %d: %s", resp.StatusCode(), errResp.Message)
	}

	return string(resp.Body()), nil
}

// CreateNote creates or replaces a note
func (c *Client) CreateNote(path, content string) error {
	var errResp ErrorResponse

	resp, err := c.resty.R().
		SetHeader("Content-Type", "text/markdown").
		SetBody(content).
		SetError(&errResp).
		Put(c.vaultPath(path, false))

	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		return fmt.Errorf("API error %d: %s", resp.StatusCode(), errResp.Message)
	}

	return nil
}

// AppendNote appends content to a note
func (c *Client) AppendNote(path, content string) error {
	var errResp ErrorResponse

	resp, err := c.resty.R().
		SetHeader("Content-Type", "text/markdown").
		SetBody(content).
		SetError(&errResp).
		Post(c.vaultPath(path, false))

	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		return fmt.Errorf("API error %d: %s", resp.StatusCode(), errResp.Message)
	}

	return nil
}

// DeleteNote removes a note
func (c *Client) DeleteNote(path string) error {
	var errResp ErrorResponse

	resp, err := c.resty.R().
		SetError(&errResp).
		Delete(c.vaultPath(path, false))

	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode() == 404 {
		return &NotFoundError{Path: path}
	}

	if resp.IsError() {
		return fmt.Errorf("API error %d: %s", resp.StatusCode(), errResp.Message)
	}

	return nil
}

// DirectoryListResponse represents the API response for directory listings
type DirectoryListResponse struct {
	Files []string `json:"files"`
}

// CommandsListResponse represents the API response for commands listing
type CommandsListResponse struct {
	Commands []Command `json:"commands"`
}

// ListDirectory lists contents of a vault directory
func (c *Client) ListDirectory(path string) ([]string, error) {
	var result DirectoryListResponse
	var errResp ErrorResponse

	endpoint := c.vaultPath(path, true)

	resp, err := c.resty.R().
		SetHeader("Accept", "application/json").
		SetResult(&result).
		SetError(&errResp).
		Get(endpoint)

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode() == 404 {
		return nil, &NotFoundError{Path: path}
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode(), errResp.Message)
	}

	return result.Files, nil
}

// SearchSimple performs a simple text search
func (c *Client) SearchSimple(query string, contextLength int) ([]SearchResult, error) {
	var results []SearchResult
	var errResp ErrorResponse

	resp, err := c.resty.R().
		SetQueryParams(map[string]string{
			"query":         query,
			"contextLength": fmt.Sprintf("%d", contextLength),
		}).
		SetResult(&results).
		SetError(&errResp).
		Post("/search/simple/")

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode(), errResp.Message)
	}

	return results, nil
}

// QueryDataview executes a Dataview DQL query
func (c *Client) QueryDataview(dql string) (interface{}, error) {
	var result interface{}
	var errResp ErrorResponse

	resp, err := c.resty.R().
		SetHeader("Content-Type", "application/vnd.olrapi.dataview.dql+txt").
		SetBody(dql).
		SetResult(&result).
		SetError(&errResp).
		Post("/search/")

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode(), errResp.Message)
	}

	return result, nil
}

// ListCommands returns available Obsidian commands
func (c *Client) ListCommands() ([]Command, error) {
	var result CommandsListResponse
	var errResp ErrorResponse

	resp, err := c.resty.R().
		SetResult(&result).
		SetError(&errResp).
		Get("/commands/")

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode(), errResp.Message)
	}

	return result.Commands, nil
}

// ExecuteCommand runs an Obsidian command
func (c *Client) ExecuteCommand(commandID string) error {
	var errResp ErrorResponse

	resp, err := c.resty.R().
		SetError(&errResp).
		Post("/commands/" + commandID + "/")

	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		return fmt.Errorf("API error %d: %s", resp.StatusCode(), errResp.Message)
	}

	return nil
}

// NotFoundError indicates a resource was not found
type NotFoundError struct {
	Path string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("not found: %s", e.Path)
}

// IsNotFound checks if an error is a NotFoundError
func IsNotFound(err error) bool {
	_, ok := err.(*NotFoundError)
	return ok
}
