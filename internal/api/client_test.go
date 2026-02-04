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

func TestVaultPath(t *testing.T) {
	client := NewClient("localhost", 27124, "https", "test-key", false)

	tests := []struct {
		name          string
		path          string
		trailingSlash bool
		expected      string
	}{
		{"empty path", "", false, "/vault/"},
		{"empty path with trailing", "", true, "/vault/"},
		{"simple path", "file.md", false, "/vault/file.md"},
		{"simple path with trailing", "dir", true, "/vault/dir/"},
		{"path with space", "My Notes/file.md", false, "/vault/My%20Notes/file.md"},
		{"path with special chars", "notes[1]/test.md", false, "/vault/notes%5B1%5D/test.md"},
		{"path with unicode", "日記/today.md", false, "/vault/%E6%97%A5%E8%A8%98/today.md"},
		{"nested path", "a/b/c/file.md", false, "/vault/a/b/c/file.md"},
		{"path with percent", "100%/file.md", false, "/vault/100%25/file.md"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := client.vaultPath(tt.path, tt.trailingSlash)
			if got != tt.expected {
				t.Errorf("vaultPath(%q, %v) = %q, want %q", tt.path, tt.trailingSlash, got, tt.expected)
			}
		})
	}
}

func TestGetNote_URLEncoding(t *testing.T) {
	// Verify that paths with special characters are properly encoded in requests
	tests := []struct {
		name         string
		path         string
		expectedPath string
	}{
		{
			name:         "path with space",
			path:         "My Notes/file.md",
			expectedPath: "/vault/My%20Notes/file.md",
		},
		{
			name:         "path with brackets",
			path:         "notes[1].md",
			expectedPath: "/vault/notes%5B1%5D.md",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var receivedPath string
			server, client := testServer(func(w http.ResponseWriter, r *http.Request) {
				// Use EscapedPath to get the encoded path (URL.Path is decoded)
				receivedPath = r.URL.EscapedPath()
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(200)
				json.NewEncoder(w).Encode(Note{Content: "test"})
			})
			defer server.Close()

			_, _ = client.GetNote(tt.path)
			if receivedPath != tt.expectedPath {
				t.Errorf("Request path = %q, want %q", receivedPath, tt.expectedPath)
			}
		})
	}
}

func TestListDirectory_URLEncoding(t *testing.T) {
	// Verify directory listing with special chars
	var receivedPath string
	server, client := testServer(func(w http.ResponseWriter, r *http.Request) {
		// Use EscapedPath to get the encoded path (URL.Path is decoded)
		receivedPath = r.URL.EscapedPath()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(DirectoryListResponse{Files: []string{}})
	})
	defer server.Close()

	_, _ = client.ListDirectory("My Folder")
	expected := "/vault/My%20Folder/"
	if receivedPath != expected {
		t.Errorf("Request path = %q, want %q", receivedPath, expected)
	}
}
