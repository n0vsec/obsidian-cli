---
date: 2025-12-03T19:58:00-08:00
project_type: "Go CLI for Obsidian vault management via REST API"
technologies: [go, cobra, viper, obsidian-local-rest-api, resty]
platform: "Linux (Fedora 42)"
difficulty: "intermediate"
estimated_setup_time: "2-3 hours for MVP"
tags: [project-research, go, cli, obsidian, rest-api]
status: complete
last_updated: 2025-12-03
---

# Project Startup Guide: obsidian-cli

**Date**: 2025-12-03
**Project Type**: Go CLI for Obsidian vault management
**Target Platform**: Linux (Fedora 42), cross-platform compatible
**Estimated Setup Time**: 2-3 hours for MVP
**Difficulty Level**: Intermediate

## Project Overview

A Go CLI tool for programmatic interaction with Obsidian vaults via the [obsidian-local-rest-api](https://github.com/coddingtonbear/obsidian-local-rest-api) plugin. Designed for both human operators and Claude Code automation, with structured output, multi-vault support, and deep plugin integration (Dataview, Omnisearch).

**Key Technologies**:
- **Go 1.21+** with Cobra (CLI) + Viper (config)
- **HTTP client**: go-resty/resty v2 (recommended)
- **Target API**: obsidian-local-rest-api plugin (HTTPS, Bearer token auth)

---

## Prerequisites

### System Requirements
- **Operating System**: Linux, macOS, or Windows
- **Go**: 1.21 or later
- **Obsidian**: Desktop app with Local REST API plugin installed
- **Storage**: ~50MB for compiled binary and dependencies

### Required Knowledge
- Go programming basics (functions, structs, error handling)
- REST API concepts (HTTP methods, JSON, headers)
- Command-line tool usage

### Required Obsidian Setup
1. Install [Obsidian](https://obsidian.md/) desktop app
2. Install **Local REST API** plugin from Community Plugins
3. Enable the plugin and note the API key from settings
4. Default HTTPS port: `27124`

---

## Technology Stack

### Core Technologies

| Component | Technology | Purpose |
|-----------|------------|---------|
| Language | Go 1.21+ | Primary implementation language |
| CLI Framework | [spf13/cobra](https://github.com/spf13/cobra) | Command structure, flags, completions |
| Configuration | [spf13/viper](https://github.com/spf13/viper) | Config files, env vars, flag binding |
| HTTP Client | [go-resty/resty](https://github.com/go-resty/resty) | REST API calls with retry support |
| Target API | obsidian-local-rest-api | HTTPS REST API for Obsidian vaults |

### Development Tools

| Tool | Purpose |
|------|---------|
| cobra-cli | Command scaffolding generator |
| go test | Unit and integration testing |
| golangci-lint | Code quality and linting |

---

## Step-by-Step Setup Guide

### Phase 1: Environment Preparation

```bash
# Verify Go installation (requires 1.21+)
go version

# Install cobra-cli for scaffolding
go install github.com/spf13/cobra-cli@latest

# Verify cobra-cli installation
cobra-cli --version
```

### Phase 2: Project Initialization

```bash
# Create project directory
mkdir -p ~/Code/obsidian-cli
cd ~/Code/obsidian-cli

# Initialize Go module
go mod init github.com/yourusername/obsidian-cli

# Initialize Cobra project
cobra-cli init

# Add subcommands
cobra-cli add note
cobra-cli add search
cobra-cli add query
cobra-cli add tags
cobra-cli add frontmatter
cobra-cli add command
cobra-cli add completion
```

### Phase 3: Install Dependencies

```bash
# Core dependencies
go get github.com/spf13/cobra@latest
go get github.com/spf13/viper@latest
go get github.com/go-resty/resty/v2@latest

# Optional: Table output formatting
go get github.com/olekukonko/tablewriter

# Tidy dependencies
go mod tidy
```

### Phase 4: Create Project Structure

```bash
# Create recommended directory structure
mkdir -p internal/api
mkdir -p internal/config
mkdir -p internal/output
mkdir -p pkg/cmd/note
mkdir -p pkg/cmd/search
mkdir -p pkg/cmd/query
mkdir -p pkg/cmd/tags
mkdir -p pkg/cmd/frontmatter
mkdir -p pkg/cmd/command
mkdir -p pkg/iostreams
```

---

## Project Structure

```
obsidian-cli/
├── cmd/
│   └── root.go                 # Root command, global flags, config init
├── internal/
│   ├── api/
│   │   └── client.go          # Obsidian REST API client
│   ├── config/
│   │   └── config.go          # Viper configuration logic
│   └── output/
│       └── formatter.go       # JSON/table/markdown output
├── pkg/
│   ├── cmd/
│   │   ├── note/
│   │   │   ├── note.go        # note parent command
│   │   │   ├── read.go
│   │   │   ├── write.go
│   │   │   ├── delete.go
│   │   │   ├── list.go
│   │   │   └── search.go
│   │   ├── search/
│   │   │   ├── search.go      # search parent command
│   │   │   └── omnisearch.go
│   │   ├── query/
│   │   │   ├── query.go       # query parent command
│   │   │   └── dataview.go
│   │   ├── tags/
│   │   │   └── list.go
│   │   ├── frontmatter/
│   │   │   └── get.go
│   │   └── command/
│   │       └── run.go
│   └── iostreams/
│       └── iostreams.go       # Structured stdout/stderr handling
├── main.go
├── go.mod
├── go.sum
└── README.md
```

---

## Configuration Files

### Config File: `~/.config/obsidian-cli/config.yaml`

```yaml
# Default profile
default:
  api:
    host: "127.0.0.1"
    port: 27124
    protocol: "https"
    verify_ssl: false  # Self-signed cert

  # API key stored separately or via env var
  # api_key: "your-api-key-here"

  output:
    format: "text"     # json, jsonl, text, markdown
    color: true
    pager: "less"

# Work vault profile
work:
  api:
    host: "127.0.0.1"
    port: 27125
    protocol: "https"
    verify_ssl: false

  output:
    format: "json"
    color: false

# Research vault profile
research:
  api:
    host: "127.0.0.1"
    port: 27126
    protocol: "https"
    verify_ssl: false
```

### Environment Variables

```bash
# Required
export OBSIDIAN_API_KEY="your-api-key-here"

# Optional (override config file)
export OBSIDIAN_HOST="127.0.0.1"
export OBSIDIAN_PORT="27124"
export OBSIDIAN_PROTOCOL="https"
export OBSIDIAN_VERIFY_SSL="false"
export OBSIDIAN_PROFILE="default"
export OBSIDIAN_OUTPUT_FORMAT="json"
```

---

## Key Implementation Patterns

### Pattern 1: REST API Client

**File**: `internal/api/client.go`

```go
package api

import (
    "crypto/tls"
    "fmt"
    "net/http"
    "time"

    "github.com/go-resty/resty/v2"
)

type Client struct {
    resty   *resty.Client
    baseURL string
}

type Note struct {
    Content     string                 `json:"content"`
    Path        string                 `json:"path"`
    Tags        []string               `json:"tags"`
    Frontmatter map[string]interface{} `json:"frontmatter"`
}

type ErrorResponse struct {
    ErrorCode int    `json:"errorCode"`
    Message   string `json:"message"`
}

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
        }).
        SetHeader("Accept", "application/vnd.olrapi.note+json")

    if !verifySSL {
        client.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
    }

    return &Client{
        resty:   client,
        baseURL: baseURL,
    }
}

// GetNote retrieves a note by path
func (c *Client) GetNote(path string) (*Note, error) {
    var note Note
    var errResp ErrorResponse

    resp, err := c.resty.R().
        SetResult(&note).
        SetError(&errResp).
        Get("/vault/" + path)

    if err != nil {
        return nil, fmt.Errorf("request failed: %w", err)
    }

    if resp.IsError() {
        return nil, fmt.Errorf("API error %d: %s", resp.StatusCode(), errResp.Message)
    }

    return &note, nil
}

// CreateNote creates or updates a note
func (c *Client) CreateNote(path, content string) error {
    var errResp ErrorResponse

    resp, err := c.resty.R().
        SetHeader("Content-Type", "text/markdown").
        SetBody(content).
        SetError(&errResp).
        Put("/vault/" + path)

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
        Delete("/vault/" + path)

    if err != nil {
        return fmt.Errorf("request failed: %w", err)
    }

    if resp.IsError() {
        return fmt.Errorf("API error %d: %s", resp.StatusCode(), errResp.Message)
    }

    return nil
}

// ListDirectory lists contents of a directory
func (c *Client) ListDirectory(path string) ([]string, error) {
    var entries []string
    var errResp ErrorResponse

    endpoint := "/vault/"
    if path != "" {
        endpoint = "/vault/" + path + "/"
    }

    resp, err := c.resty.R().
        SetHeader("Accept", "application/json").
        SetResult(&entries).
        SetError(&errResp).
        Get(endpoint)

    if err != nil {
        return nil, fmt.Errorf("request failed: %w", err)
    }

    if resp.IsError() {
        return nil, fmt.Errorf("API error %d: %s", resp.StatusCode(), errResp.Message)
    }

    return entries, nil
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

type SearchResult struct {
    Filename string   `json:"filename"`
    Matches  []Match  `json:"matches"`
    Score    float64  `json:"score"`
}

type Match struct {
    Match   string `json:"match"`
    Context string `json:"context"`
}

// QueryDataview executes a Dataview DQL query
func (c *Client) QueryDataview(dql string) ([]DataviewResult, error) {
    var results []DataviewResult
    var errResp ErrorResponse

    resp, err := c.resty.R().
        SetHeader("Content-Type", "application/vnd.olrapi.dataview.dql+txt").
        SetBody(dql).
        SetResult(&results).
        SetError(&errResp).
        Post("/search/")

    if err != nil {
        return nil, fmt.Errorf("request failed: %w", err)
    }

    if resp.IsError() {
        return nil, fmt.Errorf("API error %d: %s", resp.StatusCode(), errResp.Message)
    }

    return results, nil
}

type DataviewResult struct {
    Filename string                 `json:"filename"`
    Result   map[string]interface{} `json:"result"`
}

// ListCommands returns available Obsidian commands
func (c *Client) ListCommands() ([]Command, error) {
    var commands []Command
    var errResp ErrorResponse

    resp, err := c.resty.R().
        SetResult(&commands).
        SetError(&errResp).
        Get("/commands/")

    if err != nil {
        return nil, fmt.Errorf("request failed: %w", err)
    }

    if resp.IsError() {
        return nil, fmt.Errorf("API error %d: %s", resp.StatusCode(), errResp.Message)
    }

    return commands, nil
}

type Command struct {
    ID   string `json:"id"`
    Name string `json:"name"`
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
```

### Pattern 2: Cobra Root Command with Viper

**File**: `cmd/root.go`

```go
package cmd

import (
    "fmt"
    "os"
    "path/filepath"
    "strings"

    "github.com/spf13/cobra"
    "github.com/spf13/viper"

    "github.com/yourusername/obsidian-cli/internal/api"
)

var (
    cfgFile  string
    profile  string
    format   string
    verbose  bool

    apiClient *api.Client
)

var rootCmd = &cobra.Command{
    Use:   "obsidian-cli",
    Short: "CLI for interacting with Obsidian vaults",
    Long: `obsidian-cli is a command-line interface for managing Obsidian notes,
executing searches, running Dataview queries, and more via the Local REST API plugin.`,
    PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
        // Skip client init for completion command
        if cmd.Name() == "completion" {
            return nil
        }
        return initClient()
    },
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}

func init() {
    cobra.OnInitialize(initConfig)

    // Global persistent flags
    rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "",
        "config file (default: ~/.config/obsidian-cli/config.yaml)")
    rootCmd.PersistentFlags().StringVarP(&profile, "profile", "p", "default",
        "profile to use from config")
    rootCmd.PersistentFlags().StringVarP(&format, "format", "f", "text",
        "output format: json, jsonl, text, markdown")
    rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false,
        "verbose output")

    // API connection flags
    rootCmd.PersistentFlags().String("host", "127.0.0.1", "API host")
    rootCmd.PersistentFlags().Int("port", 27124, "API port")
    rootCmd.PersistentFlags().String("api-key", "", "API key (or use OBSIDIAN_API_KEY)")

    // Bind to Viper
    viper.BindPFlag("profile", rootCmd.PersistentFlags().Lookup("profile"))
    viper.BindPFlag("output.format", rootCmd.PersistentFlags().Lookup("format"))
    viper.BindPFlag("api.host", rootCmd.PersistentFlags().Lookup("host"))
    viper.BindPFlag("api.port", rootCmd.PersistentFlags().Lookup("port"))
    viper.BindPFlag("api_key", rootCmd.PersistentFlags().Lookup("api-key"))
}

func initConfig() {
    if cfgFile != "" {
        viper.SetConfigFile(cfgFile)
    } else {
        home, err := os.UserHomeDir()
        if err != nil {
            fmt.Fprintln(os.Stderr, "Error finding home directory:", err)
            os.Exit(3)
        }

        configPath := filepath.Join(home, ".config", "obsidian-cli")

        // Create config directory if needed
        if err := os.MkdirAll(configPath, 0755); err != nil {
            fmt.Fprintln(os.Stderr, "Error creating config directory:", err)
            os.Exit(3)
        }

        viper.AddConfigPath(configPath)
        viper.SetConfigType("yaml")
        viper.SetConfigName("config")
    }

    // Environment variable binding
    viper.SetEnvPrefix("OBSIDIAN")
    viper.AutomaticEnv()
    viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

    // Set defaults
    viper.SetDefault("api.host", "127.0.0.1")
    viper.SetDefault("api.port", 27124)
    viper.SetDefault("api.protocol", "https")
    viper.SetDefault("api.verify_ssl", false)
    viper.SetDefault("output.format", "text")
    viper.SetDefault("output.color", true)

    // Read config file
    if err := viper.ReadInConfig(); err != nil {
        if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
            fmt.Fprintln(os.Stderr, "Error reading config:", err)
        }
    }

    // Apply profile-specific settings
    profile := viper.GetString("profile")
    if sub := viper.Sub(profile); sub != nil {
        for k, v := range sub.AllSettings() {
            viper.Set(k, v)
        }
    }
}

func initClient() error {
    apiKey := viper.GetString("api_key")
    if apiKey == "" {
        return fmt.Errorf("API key required: set OBSIDIAN_API_KEY or use --api-key")
    }

    host := viper.GetString("api.host")
    port := viper.GetInt("api.port")
    protocol := viper.GetString("api.protocol")
    verifySSL := viper.GetBool("api.verify_ssl")

    apiClient = api.NewClient(host, port, protocol, apiKey, verifySSL)

    if verbose {
        fmt.Fprintf(os.Stderr, "Connecting to %s://%s:%d\n", protocol, host, port)
    }

    return nil
}

func GetAPIClient() *api.Client {
    return apiClient
}

func GetOutputFormat() string {
    return viper.GetString("output.format")
}
```

### Pattern 3: Output Formatting

**File**: `internal/output/formatter.go`

```go
package output

import (
    "encoding/json"
    "fmt"
    "io"
    "os"

    "github.com/olekukonko/tablewriter"
)

type Format string

const (
    FormatJSON     Format = "json"
    FormatJSONL    Format = "jsonl"
    FormatText     Format = "text"
    FormatMarkdown Format = "markdown"
)

// Formatter handles output formatting
type Formatter struct {
    format Format
    out    io.Writer
    err    io.Writer
}

func NewFormatter(format string) *Formatter {
    return &Formatter{
        format: Format(format),
        out:    os.Stdout,
        err:    os.Stderr,
    }
}

// Output writes data in the configured format
func (f *Formatter) Output(data interface{}) error {
    switch f.format {
    case FormatJSON:
        return f.outputJSON(data)
    case FormatJSONL:
        return f.outputJSONL(data)
    case FormatText:
        return f.outputText(data)
    case FormatMarkdown:
        return f.outputMarkdown(data)
    default:
        return f.outputText(data)
    }
}

func (f *Formatter) outputJSON(data interface{}) error {
    enc := json.NewEncoder(f.out)
    enc.SetIndent("", "  ")
    return enc.Encode(data)
}

func (f *Formatter) outputJSONL(data interface{}) error {
    // Handle slices for JSONL
    switch v := data.(type) {
    case []interface{}:
        enc := json.NewEncoder(f.out)
        for _, item := range v {
            if err := enc.Encode(item); err != nil {
                return err
            }
        }
        return nil
    default:
        return json.NewEncoder(f.out).Encode(data)
    }
}

func (f *Formatter) outputText(data interface{}) error {
    fmt.Fprintln(f.out, data)
    return nil
}

func (f *Formatter) outputMarkdown(data interface{}) error {
    // Implement markdown-specific formatting
    fmt.Fprintln(f.out, data)
    return nil
}

// OutputTable writes tabular data
func (f *Formatter) OutputTable(headers []string, rows [][]string) {
    switch f.format {
    case FormatJSON:
        f.tableToJSON(headers, rows)
    case FormatMarkdown:
        f.tableToMarkdown(headers, rows)
    default:
        f.tableToText(headers, rows)
    }
}

func (f *Formatter) tableToText(headers []string, rows [][]string) {
    table := tablewriter.NewWriter(f.out)
    table.SetHeader(headers)
    table.SetBorder(false)
    table.SetAutoWrapText(false)
    table.AppendBulk(rows)
    table.Render()
}

func (f *Formatter) tableToJSON(headers []string, rows [][]string) {
    result := make([]map[string]string, len(rows))
    for i, row := range rows {
        item := make(map[string]string)
        for j, header := range headers {
            if j < len(row) {
                item[header] = row[j]
            }
        }
        result[i] = item
    }
    f.outputJSON(result)
}

func (f *Formatter) tableToMarkdown(headers []string, rows [][]string) {
    // Header row
    fmt.Fprint(f.out, "|")
    for _, h := range headers {
        fmt.Fprintf(f.out, " %s |", h)
    }
    fmt.Fprintln(f.out)

    // Separator
    fmt.Fprint(f.out, "|")
    for range headers {
        fmt.Fprint(f.out, " --- |")
    }
    fmt.Fprintln(f.out)

    // Data rows
    for _, row := range rows {
        fmt.Fprint(f.out, "|")
        for _, cell := range row {
            fmt.Fprintf(f.out, " %s |", cell)
        }
        fmt.Fprintln(f.out)
    }
}

// Error writes an error message to stderr
func (f *Formatter) Error(err error) {
    if f.format == FormatJSON || f.format == FormatJSONL {
        json.NewEncoder(f.err).Encode(map[string]string{
            "error": err.Error(),
        })
    } else {
        fmt.Fprintln(f.err, "Error:", err)
    }
}
```

### Pattern 4: Note Read Command

**File**: `pkg/cmd/note/read.go`

```go
package note

import (
    "fmt"

    "github.com/spf13/cobra"

    "github.com/yourusername/obsidian-cli/cmd"
    "github.com/yourusername/obsidian-cli/internal/output"
)

var readCmd = &cobra.Command{
    Use:   "read <path>",
    Short: "Read a note from the vault",
    Long:  `Retrieve the contents of a note by its path in the vault.`,
    Args:  cobra.ExactArgs(1),
    RunE: func(c *cobra.Command, args []string) error {
        notePath := args[0]

        client := cmd.GetAPIClient()
        formatter := output.NewFormatter(cmd.GetOutputFormat())

        note, err := client.GetNote(notePath)
        if err != nil {
            formatter.Error(err)
            return err
        }

        return formatter.Output(note)
    },
}

func init() {
    NoteCmd.AddCommand(readCmd)
}
```

---

## obsidian-local-rest-api Reference

### API Endpoints Summary

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/` | GET | Health check (no auth required) |
| `/vault/` | GET | List root directory |
| `/vault/{path}` | GET | Get file content |
| `/vault/{path}` | PUT | Create/replace file |
| `/vault/{path}` | POST | Append to file |
| `/vault/{path}` | DELETE | Delete file |
| `/vault/{path}` | PATCH | Partial update (heading/block targeting) |
| `/search/simple/` | POST | Simple text search |
| `/search/` | POST | Advanced search (Dataview DQL or JsonLogic) |
| `/commands/` | GET | List available commands |
| `/commands/{id}/` | POST | Execute command |
| `/active/` | GET/PUT/POST/DELETE | Active file operations |
| `/periodic/{period}/` | * | Periodic notes (daily, weekly, etc.) |

### Authentication

**Type**: Bearer Token
**Header**: `Authorization: Bearer <api-key>`

### Content Types

| Header Value | Purpose |
|--------------|---------|
| `text/markdown` | Raw markdown content |
| `application/vnd.olrapi.note+json` | Structured note with metadata |
| `application/vnd.olrapi.dataview.dql+txt` | Dataview DQL query |
| `application/vnd.olrapi.jsonlogic+json` | JsonLogic query |

### Multi-Vault Setup

Each vault runs on a separate port:
- Vault 1: `https://localhost:27124`
- Vault 2: `https://localhost:27125`
- Vault 3: `https://localhost:27126`

---

## Plugin Integration Details

### Dataview Integration

**Endpoint**: `POST /search/`
**Content-Type**: `application/vnd.olrapi.dataview.dql+txt`

**Example DQL Queries**:
```
LIST FROM "Projects" WHERE status = "active"

TABLE file.name, file.mtime, tags FROM "Notes" SORT file.mtime DESC

TASK WHERE !completed AND contains(tags, "todo")
```

**Response**: JSON array with filename and result fields.

**Requirements**: Dataview plugin must be installed in Obsidian.

### Omnisearch Integration

**Status**: Not directly exposed via obsidian-local-rest-api.

**Alternative Access**:
1. Omnisearch HTTP server on port `51736` (must be enabled in Omnisearch settings)
2. Use [mcp-server-obsidian-omnisearch](https://github.com/anpigon/mcp-server-obsidian-omnisearch)

**Response Format**:
```json
{
  "score": 0.95,
  "path": "/path/to/note.md",
  "basename": "note",
  "foundWords": ["search", "term"],
  "matches": [...]
}
```

---

## Testing and Validation

### Unit Testing

```go
// internal/api/client_test.go
package api

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestGetNote(t *testing.T) {
    server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path != "/vault/test.md" {
            t.Errorf("unexpected path: %s", r.URL.Path)
        }
        if r.Header.Get("Authorization") != "Bearer test-key" {
            t.Error("missing or invalid auth header")
        }

        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(`{"content": "# Test", "path": "test.md", "tags": []}`))
    }))
    defer server.Close()

    // Extract host and port from server URL for client
    // ... test client against mock server
}
```

### Integration Testing

Requires running Obsidian with Local REST API plugin:

```go
// integration_test.go (skip in CI without Obsidian)
//go:build integration

package main

import (
    "os"
    "testing"

    "github.com/yourusername/obsidian-cli/internal/api"
)

func TestIntegration(t *testing.T) {
    apiKey := os.Getenv("OBSIDIAN_API_KEY")
    if apiKey == "" {
        t.Skip("OBSIDIAN_API_KEY not set")
    }

    client := api.NewClient("127.0.0.1", 27124, "https", apiKey, false)

    // Test vault listing
    entries, err := client.ListDirectory("")
    if err != nil {
        t.Fatalf("list directory failed: %v", err)
    }

    t.Logf("Found %d entries in vault root", len(entries))
}
```

### Running Tests

```bash
# Unit tests only
go test ./...

# With integration tests (requires running Obsidian)
OBSIDIAN_API_KEY="your-key" go test -tags=integration ./...

# With coverage
go test -cover ./...
```

---

## Troubleshooting Guide

### Common Issues

**Issue: "connection refused" error**
- **Cause**: Obsidian not running or plugin disabled
- **Solution**: Start Obsidian and enable Local REST API plugin

**Issue: "certificate signed by unknown authority"**
- **Cause**: Self-signed SSL certificate not trusted
- **Solution**: Set `verify_ssl: false` in config or use `--verify-ssl=false`

**Issue: "401 Unauthorized"**
- **Cause**: Invalid or missing API key
- **Solution**: Copy API key from Obsidian plugin settings, set `OBSIDIAN_API_KEY`

**Issue: "404 Not Found" for notes**
- **Cause**: Incorrect path or file doesn't exist
- **Solution**: Use `obsidian-cli note list` to verify paths, don't include `.md` extension

**Issue: Dataview queries return empty results**
- **Cause**: Dataview plugin not installed or query syntax error
- **Solution**: Install Dataview plugin, test query in Obsidian first

### Platform-Specific Issues

**Linux/Fedora**:
- Ensure Go is installed via `dnf install golang` or official installer
- Use `~/.config/obsidian-cli/` for config (XDG compliant)

**macOS**:
- May need to allow Obsidian in Security preferences for network access
- Config at `~/.config/obsidian-cli/` or `~/Library/Application Support/obsidian-cli/`

**Windows**:
- Use `%APPDATA%\obsidian-cli\` for config
- Paths use backslashes in filesystem but forward slashes in API

---

## Learning Resources

### Official Documentation

| Resource | URL |
|----------|-----|
| obsidian-local-rest-api | https://coddingtonbear.github.io/obsidian-local-rest-api/ |
| Cobra CLI Framework | https://cobra.dev/ |
| Viper Configuration | https://github.com/spf13/viper |
| go-resty HTTP Client | https://github.com/go-resty/resty |
| Dataview Plugin | https://blacksmithgu.github.io/obsidian-dataview/ |
| Omnisearch Plugin | https://publish.obsidian.md/omnisearch/Index |

### Tutorials and Guides

- [Building CLI Apps with Cobra & Viper](https://www.glukhov.org/post/2025/11/go-cli-applications-with-cobra-and-viper/)
- [GitHub CLI Source Code](https://github.com/cli/cli) - Excellent reference implementation
- [go-gh Library](https://github.com/cli/go-gh) - REST client patterns

### Community Resources

| Platform | Resource |
|----------|----------|
| Obsidian Forum | https://forum.obsidian.md/ |
| Obsidian Discord | https://discord.gg/obsidianmd |
| Go Discord | https://discord.gg/golang |
| Stack Overflow | Tags: `go`, `cobra`, `obsidian` |

---

## Example Projects

### Starter Templates

| Project | URL | Description |
|---------|-----|-------------|
| cobra-cli generator | https://github.com/spf13/cobra-cli | Official scaffolding tool |
| GitHub CLI | https://github.com/cli/cli | Production-quality REST API CLI |
| Yakitrak/obsidian-cli | https://github.com/Yakitrak/obsidian-cli | Existing Obsidian CLI (reference) |

### Reference Implementations

Study these for patterns:

1. **GitHub CLI** (`gh`) - Output formatting, error handling, REST client patterns
2. **kubectl** - Flag handling, configuration management
3. **Terraform CLI** - Structured errors, exit codes

---

## Development Phases

### Phase 1: MVP (Core Note Operations)

- [ ] Project setup with Cobra + Viper
- [ ] Config loading (yaml + env vars)
- [ ] REST API client with resty
- [ ] `note read <path>` command
- [ ] `note write <path>` command
- [ ] `note delete <path>` command
- [ ] `note list [path]` command
- [ ] `note search <query>` command (simple search)
- [ ] JSON/text output formatting
- [ ] Error handling (JSONL + exit codes)

### Phase 2: Plugin Integration

- [ ] `query dataview <dql>` command
- [ ] `search omnisearch <query>` command (if Omnisearch HTTP enabled)
- [ ] `command list` command
- [ ] `command run <id>` command
- [ ] `frontmatter get <path>` command
- [ ] `tags list` command

### Phase 3: Polish

- [ ] Shell completions (`completion bash/zsh/fish`)
- [ ] Multi-vault profiles in config
- [ ] Verbose/debug logging
- [ ] Man page generation
- [ ] CI/CD pipeline
- [ ] Release binaries

---

## Success Criteria

1. **Claude Code Integration**: Can read, search, and query Obsidian vault without manual steps
2. **Structured Output**: Dataview queries return valid JSON, parseable by `jq`
3. **Multi-Vault Support**: Switching vaults via `--profile` or `--port` works reliably
4. **Automation-Ready**: Exit codes and JSONL errors are predictable for scripting
5. **Cross-Platform**: Builds and runs on Linux, macOS, and Windows

---

## Quick Start Commands

```bash
# After setup, basic workflow:

# Check connection
obsidian-cli note list

# Read a note
obsidian-cli note read "Daily/2025-12-03.md"

# Create a note
echo "# New Note" | obsidian-cli note write "Inbox/new-note.md"

# Search notes
obsidian-cli note search "project idea"

# Run Dataview query
obsidian-cli query dataview 'LIST FROM "Projects" WHERE status = "active"'

# Execute Obsidian command
obsidian-cli command run "daily-notes:open-today"

# JSON output for automation
obsidian-cli --format json note list | jq '.[]'
```
