package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Helper to create a test server with custom handler
func testServer(handler http.HandlerFunc) (*httptest.Server, *Client) {
	server := httptest.NewTLSServer(handler)
	// Parse URL to get host and port
	url := strings.TrimPrefix(server.URL, "https://")
	parts := strings.Split(url, ":")
	host := parts[0]
	port := 443 // default, will be overridden by baseURL

	// Create client pointing to test server
	client := NewClient(host, port, "https", "test-api-key", false)
	client.resty.SetBaseURL(server.URL)

	return server, client
}

func TestListDirectory(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		response   interface{}
		statusCode int
		wantErr    bool
		wantFiles  []string
	}{
		{
			name: "list root directory",
			path: "",
			response: DirectoryListResponse{
				Files: []string{"Daily/", "Projects/", "README.md"},
			},
			statusCode: 200,
			wantErr:    false,
			wantFiles:  []string{"Daily/", "Projects/", "README.md"},
		},
		{
			name: "list subdirectory",
			path: "Daily",
			response: DirectoryListResponse{
				Files: []string{"2025-12-01.md", "2025-12-02.md"},
			},
			statusCode: 200,
			wantErr:    false,
			wantFiles:  []string{"2025-12-01.md", "2025-12-02.md"},
		},
		{
			name:       "directory not found",
			path:       "NonExistent",
			response:   ErrorResponse{ErrorCode: 404, Message: "Not found"},
			statusCode: 404,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, client := testServer(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				json.NewEncoder(w).Encode(tt.response)
			})
			defer server.Close()

			files, err := client.ListDirectory(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("ListDirectory() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if len(files) != len(tt.wantFiles) {
					t.Errorf("ListDirectory() got %d files, want %d", len(files), len(tt.wantFiles))
				}
				for i, f := range files {
					if f != tt.wantFiles[i] {
						t.Errorf("ListDirectory()[%d] = %q, want %q", i, f, tt.wantFiles[i])
					}
				}
			}
		})
	}
}

func TestGetNote(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		response    Note
		statusCode  int
		wantErr     bool
		wantContent string
	}{
		{
			name: "get existing note",
			path: "test.md",
			response: Note{
				Content:     "# Test\n\nContent here",
				Tags:        []string{"test", "demo"},
				Frontmatter: map[string]interface{}{"title": "Test"},
			},
			statusCode:  200,
			wantErr:     false,
			wantContent: "# Test\n\nContent here",
		},
		{
			name:       "note not found",
			path:       "nonexistent.md",
			statusCode: 404,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, client := testServer(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				if tt.statusCode != 404 {
					json.NewEncoder(w).Encode(tt.response)
				} else {
					json.NewEncoder(w).Encode(ErrorResponse{ErrorCode: 404, Message: "Not found"})
				}
			})
			defer server.Close()

			note, err := client.GetNote(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetNote() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && note.Content != tt.wantContent {
				t.Errorf("GetNote() content = %q, want %q", note.Content, tt.wantContent)
			}
		})
	}
}

func TestSearchSimple(t *testing.T) {
	tests := []struct {
		name           string
		query          string
		contextLength  int
		response       []SearchResult
		statusCode     int
		wantErr        bool
		wantResultsLen int
	}{
		{
			name:          "search with results",
			query:         "test query",
			contextLength: 100,
			response: []SearchResult{
				{
					Filename: "test.md",
					Score:    0.95,
					Matches: []SearchMatch{
						{Context: "...test query context..."},
					},
				},
			},
			statusCode:     200,
			wantErr:        false,
			wantResultsLen: 1,
		},
		{
			name:           "search no results",
			query:          "nonexistent",
			contextLength:  100,
			response:       []SearchResult{},
			statusCode:     200,
			wantErr:        false,
			wantResultsLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, client := testServer(func(w http.ResponseWriter, r *http.Request) {
				// Verify query params
				if r.URL.Query().Get("query") != tt.query {
					t.Errorf("SearchSimple() query param = %q, want %q", r.URL.Query().Get("query"), tt.query)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				json.NewEncoder(w).Encode(tt.response)
			})
			defer server.Close()

			results, err := client.SearchSimple(tt.query, tt.contextLength)
			if (err != nil) != tt.wantErr {
				t.Errorf("SearchSimple() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if len(results) != tt.wantResultsLen {
				t.Errorf("SearchSimple() got %d results, want %d", len(results), tt.wantResultsLen)
			}
		})
	}
}

func TestListCommands(t *testing.T) {
	tests := []struct {
		name         string
		response     CommandsListResponse
		statusCode   int
		wantErr      bool
		wantCommands int
	}{
		{
			name: "list commands",
			response: CommandsListResponse{
				Commands: []Command{
					{ID: "editor:save-file", Name: "Save current file"},
					{ID: "daily-notes", Name: "Open daily note"},
				},
			},
			statusCode:   200,
			wantErr:      false,
			wantCommands: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, client := testServer(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				json.NewEncoder(w).Encode(tt.response)
			})
			defer server.Close()

			commands, err := client.ListCommands()
			if (err != nil) != tt.wantErr {
				t.Errorf("ListCommands() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if len(commands) != tt.wantCommands {
				t.Errorf("ListCommands() got %d commands, want %d", len(commands), tt.wantCommands)
			}
		})
	}
}

func TestNotFoundError(t *testing.T) {
	err := &NotFoundError{Path: "test/path.md"}

	if err.Error() != "not found: test/path.md" {
		t.Errorf("NotFoundError.Error() = %q, want %q", err.Error(), "not found: test/path.md")
	}

	if !IsNotFound(err) {
		t.Error("IsNotFound() returned false for NotFoundError")
	}

	if IsNotFound(nil) {
		t.Error("IsNotFound(nil) returned true")
	}
}
