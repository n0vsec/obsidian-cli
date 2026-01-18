# obsidian-cli - Progress Tracking

**Created**: 2025-12-03
**Last Updated**: 2026-01-17 16:57 PST

## Current Status

**Phase**: Complete (All 4 phases done)
**State**: Production Ready

## Summary

Go CLI for Obsidian vault management via Local REST API plugin. All features implemented: CRUD, search, Dataview queries, command execution, frontmatter access, tag aggregation, shell completions, and config management.

Includes unit tests with 72% coverage for formatter and 42.7% for API client.

## Next Steps

1. Tag and publish first release (`git tag v1.0.0 && goreleaser release --clean`)
2. Optional: CI/CD pipeline for automated releases
3. Project is feature-complete and documented

## Known Blockers

- **Omnisearch HTTP server**: Not enabled in user's Obsidian
  - Status: Workaround Found (command implemented, gracefully fails)
  - Impact: Low - optional feature

- **Dataview API limitation**: Only TABLE queries supported (not LIST/TASK)
  - Status: Documented
  - Impact: Low - documented in help text

## Architecture Decisions

### Use tablewriter v0.0.5 (2025-12-03)
**Context**: tablewriter v1.x has completely new API
**Decision**: Pin to v0.0.5 for stable table formatting
**Rationale**: v1.x API incompatible, v0.0.5 matches reference code
**Alternatives Considered**: Update to v1.x (too much rework), remove tables (less readable)
**Impact**: Adds older dependency, but provides stable output

### API response wrappers (2025-12-03)
**Context**: API returns `{"files": [...]}` and `{"commands": [...]}` not bare arrays
**Decision**: Create wrapper types for API responses
**Rationale**: Match actual API behavior discovered through testing
**Impact**: Added `DirectoryListResponse` type to client

## Technology Stack

**Core Technologies**:
- Go 1.24
- Cobra CLI framework
- Viper configuration
- go-resty/resty v2 HTTP client

**Dependencies**:
- `github.com/spf13/cobra` - CLI structure
- `github.com/spf13/viper` - Config management
- `github.com/go-resty/resty/v2` - REST client with retry
- `github.com/olekukonko/tablewriter@v0.0.5` - Table output

**Target API**:
- obsidian-local-rest-api plugin (HTTPS, port 27124)
- Omnisearch HTTP server (HTTP, port 51736) - optional

## Project Structure

```
obsidian-cli/
├── main.go                    - Entry point
├── cmd/
│   ├── root.go               - Root command, global flags, config
│   ├── note.go               - Note parent command
│   ├── note_read.go          - note read <path>
│   ├── note_write.go         - note write <path>
│   ├── note_append.go        - note append <path>
│   ├── note_delete.go        - note delete <path>
│   ├── note_list.go          - note list [path]
│   ├── search.go             - Search parent command
│   ├── search_simple.go      - search simple <query>
│   ├── search_omnisearch.go  - search omnisearch <query>
│   ├── query.go              - Query parent command
│   ├── query_dataview.go     - query dataview <dql>
│   ├── command.go            - Command parent
│   ├── command_list.go       - command list [--filter]
│   ├── command_run.go        - command run <id>
│   ├── frontmatter.go        - Frontmatter parent
│   ├── frontmatter_get.go    - frontmatter get <path> [--key]
│   ├── tags.go               - Tags parent
│   ├── tags_list.go          - tags list [--sort]
│   ├── completion.go         - Shell completion generation
│   ├── config.go             - Config parent
│   ├── config_init.go        - config init
│   ├── config_show.go        - config show
│   └── man.go                - Man page generation
├── internal/
│   ├── api/
│   │   └── client.go         - REST API client
│   └── output/
│       └── formatter.go      - JSON/text/table output
├── go.mod
├── go.sum
├── obsidian-cli              - Built binary
├── man/                      - Generated man pages
├── README.md                 - Project documentation
├── CLAUDE.md                 - Project instructions for Claude Code
├── PROGRESS.md               - This file
├── SESSION_ERRORS.md         - Bug reports from real-world usage
├── .goreleaser.yaml          - Release packaging config
├── obsidian-cli-implementation-plan.md
└── obsidian-cli-startup-guide.md
```

## Recent Sessions

### 2026-01-17 16:26-16:57 - Local Setup & Release Packaging

**Context:** Setting up obsidian-cli on new machine and configuring goreleaser for release packaging.

**Work completed:**
- ✅ Built binary and symlinked to `~/.local/bin/obsidian-cli`
- ✅ Created config at `~/.config/obsidian-cli/config.yaml` with API key
- ✅ Installed zsh completions to `~/.zsh/completions/_obsidian-cli`
- ✅ Added fpath to `.zshrc` for custom completions
- ✅ Installed goreleaser v2
- ✅ Created `.goreleaser.yaml` for cross-platform builds (linux/darwin/windows × amd64/arm64)
- ✅ Added version info via ldflags (`main.go`, `cmd/root.go`)
- ✅ Tested snapshot build - all 6 binaries built successfully

**Files created/modified:**
- `.goreleaser.yaml` - **NEW** Release configuration
- `main.go` - Added version/commit/date variables
- `cmd/root.go` - Added `SetVersionInfo()` and version handling
- `~/.zshrc` - Added fpath for completions
- `~/.zsh/completions/_obsidian-cli` - **NEW** Zsh completions
- `~/.config/obsidian-cli/config.yaml` - **NEW** User config

**Testing status:**
- ✅ `obsidian-cli note list` - connected to Obsidian successfully
- ✅ `obsidian-cli --version` - shows version info
- ✅ `goreleaser build --snapshot` - all 6 platform builds succeeded

**Next action:** Tag v1.0.0 and run `goreleaser release --clean` to publish

---

### 2025-12-03 22:36-22:50 - Bug Fixes & Test Infrastructure

**Context:** Addressing bugs discovered during real-world usage and adding test infrastructure.

**Work completed:**
- ✅ Fixed search flag parsing - documented `--` workaround in help and README
- ✅ Improved TASK/LIST/CALENDAR query error messages with helpful workarounds
- ✅ Audited special character handling - works correctly with single quotes (shell quoting issue)
- ✅ Added Tips section to README for shell quoting and search patterns
- ✅ Created unit tests for API client (42.7% coverage)
- ✅ Created unit tests for output formatter (72% coverage)

**Files created/modified:**
- `cmd/search_simple.go` - Added SetInterspersed(false), updated docs
- `cmd/search_omnisearch.go` - Added SetInterspersed(false)
- `cmd/query_dataview.go` - Added unsupported query type detection with helpful errors
- `README.md` - Added Tips section for shell quoting
- `SESSION_ERRORS.md` - Marked issues as fixed/documented
- `internal/api/client_test.go` - **NEW** Unit tests for API client
- `internal/output/formatter_test.go` - **NEW** Unit tests for formatter

**Testing status:**
- ✅ All unit tests pass: `go test ./...`
- ✅ Manual verification of search with `-- '- [ ]'`
- ✅ Manual verification of TASK query error message
- ✅ Special characters work with single quotes

**Next action:** Project complete - optional release packaging or CI/CD

---

### 2025-12-03 21:45-22:33 - Real-World Usage Testing & Bug Discovery

**Context**: Used obsidian-cli to clean up incomplete tasks across vault and migrate to Todoist.

**Work completed**:
- ✅ Processed 20+ files, marking stale tasks complete
- ✅ Migrated 23 actionable tasks to Todoist
- ✅ Fixed obsidian-cli SKILL.md (YAML multi-line parsing issue)

**Bugs discovered** (see `SESSION_ERRORS.md` for details):
1. **Search flag parsing**: Queries starting with `-` (like `- [ ]`) interpreted as flags
2. **TASK query error**: Confusing error message when using unsupported TASK queries
3. **Special character paths**: Files with `!` have inconsistent escaping behavior
4. **Empty task text**: Dataview returns empty strings in task arrays

**Workarounds documented**:
- Use `--format json` before subcommand for searches with `-` prefix
- Use TABLE + jq filter instead of TASK queries
- Single quotes for paths with special characters

**Files created**:
- `SESSION_ERRORS.md` - Detailed bug reports with reproduction steps and suggested fixes

**Next action**: Address bugs in SESSION_ERRORS.md, prioritizing search flag parsing and TASK query UX

---

### 2025-12-03 20:21-20:43 - Initial Implementation (Phases 1-2)

**Context**: Implementing obsidian-cli from approved plan. Goal is working CLI for vault management.

**Work completed**:
- ✅ Go module initialized with Cobra/Viper
- ✅ API client (`internal/api/client.go`) - full CRUD + search + dataview
- ✅ Output formatter (`internal/output/formatter.go`) - JSON/JSONL/text/markdown
- ✅ Root command with global flags (--format, --profile, --api-key, --verbose)
- ✅ Note commands: list, read, write, append, delete
- ✅ Search commands: simple, omnisearch
- ✅ Query commands: dataview
- ✅ All Phase 1 commands tested against live Obsidian API

**Decisions made**:
- Downgraded tablewriter to v0.0.5 (v1.x incompatible API)
- Fixed API response parsing (`{"files": [...]}` wrapper)
- Exit codes: 0=success, 1=error, 2=not found, 3=config error

**Blockers/Issues**:
- ⚠️ Phase 3 in progress: `command list/run` started but not finished

**Files created/modified**:
- `main.go` - Entry point (cobra-cli generated)
- `cmd/root.go` - Heavily customized from template
- `cmd/note*.go` - All note subcommands
- `cmd/search*.go` - Search commands
- `cmd/query*.go` - Query commands
- `cmd/command.go` - Parent command (partial)
- `internal/api/client.go` - Full API client
- `internal/output/formatter.go` - Output formatting
- `CLAUDE.md` - Project instructions for future sessions
- `PROGRESS.md` - Session tracking

**Testing status**:
- ✅ `note list` - works, JSON output works
- ✅ `note read` - works with --raw flag
- ✅ `note write` - tested create/replace
- ✅ `note append` - tested append to existing
- ✅ `note delete --force` - tested deletion
- ✅ `search simple` - returns results with context
- ✅ `query dataview` - TABLE queries work

**Next action**: Finish Phase 3 - implement `command list`, `command run`, `frontmatter get`, `tags list`

### 2025-12-03 20:47-20:52 - Phase 3 Completion

**Context**: Finishing Phase 3 commands—command execution, frontmatter access, and tag listing.

**Work completed**:
- ✅ `command list` with `--filter` flag for searching commands
- ✅ `command run <id>` to execute Obsidian commands
- ✅ `frontmatter get <path>` with `--key` flag for specific keys
- ✅ `tags list` with `--sort count|alpha` for tag aggregation
- ✅ Fixed API response wrapper for commands (`{"commands": [...]}`)
- ✅ Created config file at `~/.config/obsidian-cli/config.yaml`
- ✅ Normalized tag output (strip `#` prefix from all sources)

**Decisions made**:
- Added `CommandsListResponse` wrapper type (same pattern as `DirectoryListResponse`)
- Tags normalized by stripping `#` prefix from both frontmatter and inline tags

**Blockers/Issues**:
- None

**Files created/modified**:
- `cmd/command_list.go` - List commands with filter
- `cmd/command_run.go` - Execute commands
- `cmd/frontmatter.go` - Parent command
- `cmd/frontmatter_get.go` - Get frontmatter
- `cmd/tags.go` - Parent command
- `cmd/tags_list.go` - List and count tags
- `internal/api/client.go` - Added `CommandsListResponse` wrapper
- `~/.config/obsidian-cli/config.yaml` - User config with API key

**Testing status**:
- ✅ `command list` - works, filter works
- ✅ `command list --format json` - structured output
- ✅ `command run "editor:save-file"` - executes successfully
- ✅ `frontmatter get` - works with JSON and text output
- ✅ `frontmatter get --key` - extracts specific keys
- ✅ `tags list` - aggregates tags from vault
- ✅ `tags list --sort count` - sorts by usage

**Next action**: Phase 4 - implement shell completions and config management commands

### 2025-12-03 20:54-20:56 - Phase 4 Completion

**Context**: Final phase—shell completions and config management to finish the CLI.

**Work completed**:
- ✅ `completion bash/zsh/fish/powershell` - shell completion generation via Cobra
- ✅ `config` parent command with help text
- ✅ `config init` - creates config file with prompts for API key, `--force` flag
- ✅ `config show` - displays current config, masks API key by default (`--show-secrets`)
- ✅ Updated `persistentPreRunE` to skip API init for config commands

**Decisions made**:
- Used Cobra's built-in completion generation (works great, no custom logic needed)
- Config file uses 0600 permissions (secrets protection)
- API key masked in `config show` output unless `--show-secrets` flag used

**Blockers/Issues**:
- None

**Files created/modified**:
- `cmd/completion.go` - Shell completion generation
- `cmd/config.go` - Config parent command
- `cmd/config_init.go` - Initialize config file
- `cmd/config_show.go` - Display current configuration
- `cmd/root.go` - Added config commands to skip list

**Testing status**:
- ✅ `completion bash/zsh/fish/powershell` - all generate valid scripts
- ✅ `config show` - text and JSON output work, API key masked
- ✅ `config init --help` - shows correct flags
- ✅ All commands visible in `--help` output

**Next action**: Project complete! Optional: README, man pages, release packaging

### 2025-12-03 20:59-21:02 - Documentation & Man Pages

**Context**: Adding documentation and man page generation to polish the project.

**Work completed**:
- ✅ Created comprehensive README.md with installation, configuration, and usage docs
- ✅ Added `man` command using cobra/doc for man page generation
- ✅ Generated 24 man pages covering all commands and subcommands
- ✅ Added "man" to skip list in persistentPreRunE

**Files created/modified**:
- `README.md` - Full documentation with examples
- `cmd/man.go` - Man page generation command
- `cmd/root.go` - Added "man" to skip list
- `man/*.1` - Generated man pages (24 files)

**Testing status**:
- ✅ `man` command generates all pages correctly
- ✅ Man pages have proper formatting and content

**Next action**: Optional: goreleaser for release packaging, or project is done!

---

## Implementation Plan Reference

See `obsidian-cli-implementation-plan.md` for detailed phase breakdown.
See `obsidian-cli-startup-guide.md` for API reference and patterns.

## Notes & Lessons Learned

- Obsidian Local REST API returns wrapped responses (`{"files": [...]}`) not bare arrays
- API only supports TABLE dataview queries, not LIST/TASK
- Self-signed cert requires `InsecureSkipVerify: true`
- Omnisearch runs on separate port (51736) from main API (27124)

## Future Enhancements

- Dynamic path completion (tab-complete vault paths)
- Config file generation (`config init`)
- Man page generation
- CI/CD pipeline for releases
- Cross-platform binaries
