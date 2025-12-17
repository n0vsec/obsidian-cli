# obsidian-cli - Project Instructions

## Session Initialization (MANDATORY)

**Before ANY work on this project:**

1. **Invoke the `project-continuity` skill**
2. **Read `PROGRESS.md`** in project root - contains current status, blockers, and next steps
3. **Read implementation plan** if needed: `obsidian-cli-implementation-plan.md`
4. **Acknowledge context** before proceeding

Do NOT start coding until you understand:
- Current phase and what's complete
- Known blockers and workarounds
- Architecture decisions already made
- What the immediate next action is

## Project Overview

Go CLI for programmatic interaction with Obsidian vaults via the Local REST API plugin. Designed for both human operators and Claude Code automation.

**Key files:**
- `PROGRESS.md` - Session tracking, status, blockers
- `obsidian-cli-implementation-plan.md` - Detailed 4-phase plan
- `obsidian-cli-startup-guide.md` - API reference and code patterns

## Development Guidelines

### Building
```bash
go build -o obsidian-cli .
```

### Testing
Requires running Obsidian with Local REST API plugin:
```bash
# Set API key (get from Obsidian → Settings → Local REST API)
export OBSIDIAN_API_KEY="your-key"

# Test commands
./obsidian-cli note list
./obsidian-cli note read "path/to/note.md"
./obsidian-cli --format json note list | jq '.'
```

### Code Organization
- `cmd/` - Cobra commands (one file per command)
- `internal/api/` - REST API client
- `internal/output/` - Output formatting (JSON, text, tables)

### Adding New Commands
1. Create `cmd/<parent>_<action>.go`
2. Add to parent command in `init()`
3. Follow existing patterns for API calls and output formatting
4. Test with `--format json` to verify structured output

## API Notes

- **Base URL**: `https://127.0.0.1:27124` (self-signed cert)
- **Auth**: Bearer token via `Authorization` header
- **Response wrappers**: API returns `{"files": [...]}` not bare arrays
- **Dataview**: Only TABLE queries supported (not LIST/TASK)
- **Omnisearch**: Separate server on port 51736 (optional)

## Session Handoff

At end of every work session:
1. Update `PROGRESS.md` with session entry
2. Document what was completed
3. Note any new blockers
4. Set clear "Next action" for continuation

Use the session entry format from the `project-continuity` skill.

## Known Constraints

- tablewriter pinned to v0.0.5 (v1.x has incompatible API)
- Omnisearch requires manual enable in Obsidian settings
- Self-signed cert requires `InsecureSkipVerify: true`
