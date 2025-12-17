# obsidian-cli Implementation Plan

## Overview

Build a Go CLI for programmatic interaction with Obsidian vaults via the Local REST API plugin. Designed for both human operators and Claude Code automation, with structured output, multi-vault profiles, and deep plugin integration (Dataview, Omnisearch).

## Project Analysis

**Type**: Go CLI application using Cobra/Viper patterns
**Complexity**: Intermediate - well-defined REST API, established Go patterns
**Key Dependencies**:
- obsidian-local-rest-api plugin (already running)
- Go 1.21+, Cobra, Viper, resty

**Scope Decision**: Full MVP + plugin integration in a single push. User is Go-familiar and has Obsidian already configured.

## Current State

- Obsidian desktop running with Local REST API plugin enabled
- API key available
- Go development environment ready
- Comprehensive startup guide with reference implementations
- Project directory exists: `/home/n0v/Code/obsidian-cli`

## Desired End State

A working `obsidian-cli` binary that can:

```bash
# Core note operations
obsidian-cli note read "Projects/my-project.md"
obsidian-cli note write "Inbox/new-note.md" --content "# Title"
obsidian-cli note append "Daily/2025-12-03.md" --content "- New item"
obsidian-cli note delete "Archive/old-note.md"
obsidian-cli note list "Projects/"
obsidian-cli note search "project idea"

# Plugin integration
obsidian-cli query dataview 'LIST FROM "Projects" WHERE status = "active"'
obsidian-cli search omnisearch "memory context"
obsidian-cli command list
obsidian-cli command run "daily-notes:open-today"

# Output control
obsidian-cli --format json note list | jq '.[]'
obsidian-cli --profile work note read "Work/notes.md"
```

### Key Requirements:
- All commands return structured JSON when `--format json` is used
- Exit codes: 0 (success), 1 (error), 2 (not found), 3 (config error)
- JSONL error output for automation parsing
- Multi-vault switching via `--profile` or `--port`
- Shell completions for bash/zsh/fish

## What We're NOT Doing

- GUI or TUI interface
- Real-time file watching or sync
- Direct vault file access (always use REST API)
- Obsidian plugin development
- Mobile/sync integration
- OAuth or complex auth (Bearer token only)

## Implementation Approach

**Strategy**: Build incrementally with working commands at each step. Start with the API client and config, then layer commands on top.

**Pattern**: Follow GitHub CLI (`gh`) patterns for command structure, output formatting, and error handling. The startup guide already adapts these patterns.

---

## Phase 1: Foundation & Core Commands

### Overview
Set up project structure, API client, configuration, and core note CRUD commands. End this phase with a working CLI that can read/write/list notes.

### Tasks Required:

#### 1.1 Project Initialization
**Goal**: Scaffolded Go project with dependencies

```bash
cd /home/n0v/Code/obsidian-cli

# Initialize module (use your GitHub username)
go mod init github.com/n0v/obsidian-cli

# Initialize Cobra
cobra-cli init

# Install dependencies
go get github.com/spf13/cobra@latest
go get github.com/spf13/viper@latest
go get github.com/go-resty/resty/v2@latest
go get github.com/olekukonko/tablewriter

go mod tidy
```

#### 1.2 Project Structure
**Goal**: Create directory layout matching startup guide

```bash
mkdir -p internal/api
mkdir -p internal/config
mkdir -p internal/output
mkdir -p cmd
```

Files to create:
- `internal/api/client.go` - REST API client (from startup guide Pattern 1)
- `internal/config/config.go` - Viper configuration helpers
- `internal/output/formatter.go` - Output formatting (from startup guide Pattern 3)
- `cmd/root.go` - Root command with global flags (from startup guide Pattern 2)

#### 1.3 API Client Implementation
**Goal**: Working REST client that can talk to Obsidian

Implement from startup guide Pattern 1 with these methods:
- `NewClient(host, port, protocol, apiKey, verifySSL)`
- `GetNote(path)` - GET /vault/{path}
- `CreateNote(path, content)` - PUT /vault/{path}
- `AppendNote(path, content)` - POST /vault/{path}
- `DeleteNote(path)` - DELETE /vault/{path}
- `ListDirectory(path)` - GET /vault/{path}/

**Critical**: Handle self-signed cert with `InsecureSkipVerify: true`

#### 1.4 Configuration System
**Goal**: Load config from file, env vars, and flags

Config file location: `~/.config/obsidian-cli/config.yaml`

Priority (highest to lowest):
1. Command-line flags
2. Environment variables (`OBSIDIAN_*`)
3. Profile-specific config
4. Default profile config
5. Built-in defaults

#### 1.5 Note Commands
**Goal**: Working note subcommands

```bash
# Add note parent command
cobra-cli add note

# Create subcommand files manually in cmd/
```

Commands to implement:
- `note read <path>` - Display note content
- `note write <path>` - Create/replace note (--content flag or stdin)
- `note append <path>` - Append to note (--content flag or stdin)
- `note delete <path>` - Delete note (--force to skip confirmation)
- `note list [path]` - List directory contents

#### 1.6 Output Formatting
**Goal**: JSON, JSONL, text, markdown output modes

Implement from startup guide Pattern 3:
- `--format json` - Pretty JSON
- `--format jsonl` - Newline-delimited JSON
- `--format text` - Human-readable (default)
- `--format markdown` - Markdown tables

### Success Criteria:

#### Automated Verification:
```bash
# Build succeeds
go build -o obsidian-cli .

# Config loads without API key error (with env var set)
OBSIDIAN_API_KEY="your-key" ./obsidian-cli --help

# List vault root
./obsidian-cli note list

# Read a known note
./obsidian-cli note read "some-existing-note.md"

# JSON output parses correctly
./obsidian-cli --format json note list | jq '.'
```

#### Manual Verification:
- [ ] Can create a new note and see it in Obsidian
- [ ] Can append to an existing note
- [ ] Can delete a note (appears in Obsidian trash)
- [ ] Error messages are clear and actionable
- [ ] `--verbose` shows connection details

---

## Phase 2: Search & Query Commands

### Overview
Add simple search, Dataview queries, and Omnisearch integration. These are critical for the "memory vault" use case.

### Tasks Required:

#### 2.1 Simple Search Command
**Goal**: Text search across vault

```bash
obsidian-cli search simple "project idea" --context 100
```

API: `POST /search/simple/` with query params

#### 2.2 Dataview Query Command
**Goal**: Execute DQL queries and return structured results

```bash
obsidian-cli query dataview 'LIST FROM "Projects" WHERE status = "active"'
obsidian-cli query dataview 'TABLE file.name, tags FROM "Notes" SORT file.mtime DESC'
```

API: `POST /search/` with Content-Type: `application/vnd.olrapi.dataview.dql+txt`

**Important**: Dataview plugin must be installed in Obsidian for this to work.

#### 2.3 Omnisearch Integration
**Goal**: Semantic search via Omnisearch HTTP server

```bash
obsidian-cli search omnisearch "relevant context for task"
```

**Note**: Omnisearch runs on port `51736` (must enable HTTP server in Omnisearch settings). This is separate from the Local REST API.

Add config options:
```yaml
omnisearch:
  enabled: true
  port: 51736
```

#### 2.4 Search Result Formatting
**Goal**: Consistent output for all search types

JSON output structure:
```json
{
  "results": [
    {
      "path": "Notes/example.md",
      "score": 0.95,
      "matches": [
        {"context": "...matching text...", "position": 123}
      ]
    }
  ],
  "query": "search term",
  "count": 1
}
```

### Success Criteria:

#### Automated Verification:
```bash
# Simple search returns results
./obsidian-cli search simple "test" | jq '.results | length'

# Dataview query executes
./obsidian-cli query dataview 'LIST FROM ""' | jq '.results'

# Omnisearch works (if enabled)
./obsidian-cli search omnisearch "context" --format json
```

#### Manual Verification:
- [ ] Simple search finds notes containing search term
- [ ] Dataview queries match results shown in Obsidian
- [ ] Omnisearch returns semantically relevant results
- [ ] Context snippets are useful for understanding matches

---

## Phase 3: Command Execution & Frontmatter

### Overview
Add Obsidian command execution, frontmatter extraction, and tag listing. Completes plugin integration.

### Tasks Required:

#### 3.1 Command List
**Goal**: List available Obsidian commands

```bash
obsidian-cli command list
obsidian-cli command list --filter "daily"
```

API: `GET /commands/`

#### 3.2 Command Execution
**Goal**: Run Obsidian commands by ID

```bash
obsidian-cli command run "daily-notes:open-today"
obsidian-cli command run "app:open-settings"
```

API: `POST /commands/{id}/`

#### 3.3 Frontmatter Extraction
**Goal**: Parse and return note frontmatter as JSON

```bash
obsidian-cli frontmatter get "Projects/my-project.md"
```

This uses the `application/vnd.olrapi.note+json` Accept header which returns structured note data including parsed frontmatter.

#### 3.4 Tags Command
**Goal**: List all tags in vault or note

```bash
obsidian-cli tags list                    # All vault tags
obsidian-cli tags list "Projects/"        # Tags in directory
```

Implementation: Use Dataview query or parse notes for `#tag` patterns.

### Success Criteria:

#### Automated Verification:
```bash
# List commands returns array
./obsidian-cli command list --format json | jq 'length > 0'

# Frontmatter extracts correctly
./obsidian-cli frontmatter get "note-with-frontmatter.md" | jq '.frontmatter'

# Tags list works
./obsidian-cli tags list --format json | jq '.tags'
```

#### Manual Verification:
- [ ] Running a command triggers visible action in Obsidian
- [ ] Frontmatter matches what's in the note
- [ ] Tags list is comprehensive

---

## Phase 4: Polish & Shell Integration

### Overview
Add shell completions, improve error handling, add convenience features, and prepare for regular use.

### Tasks Required:

#### 4.1 Shell Completions
**Goal**: Tab completion for bash, zsh, fish

```bash
obsidian-cli completion bash > /etc/bash_completion.d/obsidian-cli
obsidian-cli completion zsh > ~/.zsh/completions/_obsidian-cli
obsidian-cli completion fish > ~/.config/fish/completions/obsidian-cli.fish
```

Cobra provides this mostly for free via `cobra.Command.GenBashCompletion()`.

#### 4.2 Dynamic Path Completion
**Goal**: Tab-complete note paths from vault

Implement custom completion function that calls `ListDirectory` to provide path suggestions.

#### 4.3 Error Handling Improvements
**Goal**: Consistent, actionable error messages

Exit codes:
- 0: Success
- 1: General error
- 2: Not found (note doesn't exist)
- 3: Configuration error (missing API key, can't connect)
- 4: API error (Obsidian returned error)

JSONL error format:
```json
{"error": "note not found", "code": 2, "path": "Missing/note.md"}
```

#### 4.4 Stdin Support
**Goal**: Pipe content to write/append commands

```bash
echo "# New Note" | obsidian-cli note write "Inbox/piped.md"
cat template.md | obsidian-cli note write "Projects/new.md"
```

#### 4.5 Config Generation
**Goal**: Generate default config file

```bash
obsidian-cli config init          # Create default config
obsidian-cli config show          # Display current config
obsidian-cli config set api.port 27125
```

### Success Criteria:

#### Automated Verification:
```bash
# Completions generate without error
./obsidian-cli completion bash > /dev/null

# Exit codes are correct
./obsidian-cli note read "nonexistent.md"; echo "Exit: $?"  # Should be 2

# Stdin works
echo "test" | ./obsidian-cli note write "test-stdin.md"
```

#### Manual Verification:
- [ ] Tab completion works in shell
- [ ] Path completion suggests real vault paths
- [ ] Error messages tell you how to fix the problem
- [ ] Config commands work correctly

---

## Memory Vault Use Case

Once complete, the CLI enables a "DAx memory vault" workflow:

```bash
# Append to session log
obsidian-cli note append "DAx/sessions/$(date +%Y-%m-%d).md" \
  --content "## Session $(date +%H:%M)\n- Discussed: project planning\n- Decided: use Go for CLI"

# Query for relevant context
obsidian-cli query dataview 'LIST FROM "DAx/memories" WHERE contains(tags, "go") SORT file.mtime DESC LIMIT 5'

# Search for related memories
obsidian-cli search omnisearch "Go CLI patterns error handling"

# Read specific memory
obsidian-cli note read "DAx/memories/go-patterns.md"
```

This would allow me to:
- Log session summaries and decisions
- Query structured data about past work
- Search semantically for relevant context
- Build persistent memory across sessions

---

## Testing Strategy

### Unit Tests
- API client methods with httptest mock server
- Config loading with various input combinations
- Output formatting for each format type

### Integration Tests
Tag with `//go:build integration` - require running Obsidian:
- Full CRUD cycle on test notes
- Search and query operations
- Command execution

### Test Commands
```bash
# Unit tests
go test ./...

# Integration tests (requires Obsidian)
OBSIDIAN_API_KEY="key" go test -tags=integration ./...

# Coverage
go test -cover ./...
```

---

## Risk Management

### Technical Risks:

**Self-signed certificate issues**
- Mitigation: Default `verify_ssl: false`, document in config

**Omnisearch HTTP server not enabled**
- Mitigation: Graceful fallback, clear error message with setup instructions

**Dataview plugin not installed**
- Mitigation: Check for specific error response, suggest installing plugin

**Rate limiting or connection issues**
- Mitigation: Retry logic in resty client (already in reference implementation)

### Workflow Risks:

**API changes in obsidian-local-rest-api**
- Mitigation: Pin to known working version, document compatibility

**Multiple Obsidian instances on same port**
- Mitigation: Profile system with explicit port configuration

---

## File Checklist

### Must Create:
- [ ] `main.go` - Entry point
- [ ] `cmd/root.go` - Root command, config init, global flags
- [ ] `cmd/note.go` - Note parent command
- [ ] `cmd/note_read.go` - Read subcommand
- [ ] `cmd/note_write.go` - Write subcommand
- [ ] `cmd/note_append.go` - Append subcommand
- [ ] `cmd/note_delete.go` - Delete subcommand
- [ ] `cmd/note_list.go` - List subcommand
- [ ] `cmd/search.go` - Search parent command
- [ ] `cmd/search_simple.go` - Simple search
- [ ] `cmd/search_omnisearch.go` - Omnisearch integration
- [ ] `cmd/query.go` - Query parent command
- [ ] `cmd/query_dataview.go` - Dataview DQL
- [ ] `cmd/command.go` - Command parent
- [ ] `cmd/command_list.go` - List commands
- [ ] `cmd/command_run.go` - Run command
- [ ] `cmd/frontmatter.go` - Frontmatter get
- [ ] `cmd/tags.go` - Tags list
- [ ] `cmd/completion.go` - Shell completions
- [ ] `cmd/config.go` - Config management
- [ ] `internal/api/client.go` - REST API client
- [ ] `internal/api/types.go` - API response types
- [ ] `internal/config/config.go` - Viper helpers
- [ ] `internal/output/formatter.go` - Output formatting

### Must Configure:
- [ ] `~/.config/obsidian-cli/config.yaml` - User config
- [ ] `go.mod` - Module definition
- [ ] `.gitignore` - Ignore binaries, config with secrets

---

## Quick Reference

### API Endpoints Used:
| Command | Endpoint | Method |
|---------|----------|--------|
| note read | `/vault/{path}` | GET |
| note write | `/vault/{path}` | PUT |
| note append | `/vault/{path}` | POST |
| note delete | `/vault/{path}` | DELETE |
| note list | `/vault/{path}/` | GET |
| search simple | `/search/simple/` | POST |
| query dataview | `/search/` | POST |
| command list | `/commands/` | GET |
| command run | `/commands/{id}/` | POST |

### Environment Variables:
```bash
OBSIDIAN_API_KEY      # Required: API key from plugin
OBSIDIAN_HOST         # Default: 127.0.0.1
OBSIDIAN_PORT         # Default: 27124
OBSIDIAN_PROTOCOL     # Default: https
OBSIDIAN_VERIFY_SSL   # Default: false
OBSIDIAN_PROFILE      # Default: default
OBSIDIAN_OUTPUT_FORMAT # Default: text
```

---

## Next Steps

1. **Review this plan** - Any adjustments needed?
2. **Run `/project_implement`** - Execute phase by phase
3. **Test with real vault** - Verify against your Obsidian setup
4. **Iterate** - Add features as workflow needs emerge

---

## References

- Startup guide: `obsidian-cli-startup-guide.md`
- API docs: https://coddingtonbear.github.io/obsidian-local-rest-api/
- Cobra docs: https://cobra.dev/
- Viper docs: https://github.com/spf13/viper
- Resty docs: https://github.com/go-resty/resty
