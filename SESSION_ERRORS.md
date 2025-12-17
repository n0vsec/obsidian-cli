# Session Errors - 2025-12-03

Issues encountered during Obsidian task cleanup session that should be addressed in obsidian-cli.

---

## 1. Dataview TASK Query Not Supported

**Context:** Attempted to query incomplete tasks directly.

**Command:**
```bash
obsidian-cli query dataview "TASK FROM \"\" WHERE !completed"
```

**Error:**
```
API error 400: The query you provided could not be processed.
-- PARSING FAILED --------------------------------------------------
> 1 | TASK FROM "" WHERE \!completed
    |                    ^
Expected: WHERE <expression>
```

**Root Cause:** The Local REST API only supports TABLE queries, not TASK/LIST/CALENDAR queries.

**Current Workaround:** Use TABLE with `file.tasks` field and filter with jq:
```bash
obsidian-cli --format json query dataview 'TABLE file.tasks WHERE file.tasks' | \
  jq '[.[] | {file: .filename, tasks: [.result."file.tasks"[] | select(.completed == false) | .text]}]'
```

**Suggested Fix:**
- Add clear error message when non-TABLE queries are attempted
- Consider adding a dedicated `tasks` subcommand that wraps this pattern:
  ```bash
  obsidian-cli tasks list --incomplete
  obsidian-cli tasks list --from "Daily/"
  ```

---

## 2. Search Command Flag Parsing Issue

**Context:** Searching for checkbox patterns like `- [ ]`.

**Command:**
```bash
obsidian-cli search simple "- [ ]"
```

**Error:**
```
Error: unknown shorthand flag: ' ' in - [ ]
```

**Root Cause:** The leading `-` in the search query is interpreted as a flag by the argument parser.

**Workaround:** Put global flags before the subcommand:
```bash
obsidian-cli --format json search simple -- '- [ ]'
```

**Suggested Fix:**
- Ensure search query argument is not parsed for flags
- Add documentation noting this edge case
- Consider requiring quotes or using `--query` flag for complex patterns

---

## 3. File Path Escaping with Special Characters

**Context:** Writing to files with `!` in the filename.

**File:** `2025 Winter Prep!.md`

**Behavior:** Inconsistent results - sometimes the file wasn't found or write failed silently.

**Observations:**
- Shell escaping of `!` varies between single/double quotes
- URL encoding in the API may not handle `!` consistently
- The error message showed `2025 Winter Prep\!.md` (escaped) vs `2025 Winter Prep!.md`

**Suggested Fix:**
- Audit URL encoding for special characters in file paths
- Add test cases for filenames with: `!`, `#`, `&`, `(`, `)`, `[`, `]`, spaces
- Consider normalizing path handling before API calls

---

## 4. Empty Task Text in Results

**Context:** Dataview query returns tasks with empty text.

**Example output:**
```json
{
  "file": "2025 Goals.md",
  "tasks": [
    "Setup study plan for HAM License",
    "",
    "Remove non-content posts"
  ]
}
```

**Root Cause:** Likely orphan checkbox markers or whitespace-only tasks in source files.

**Suggested Fix:**
- Filter empty strings in task output
- Or: flag these as warnings for the user to clean up source files

---

## 5. SKILL.md YAML Multi-line Description Not Parsed (Claude Code Issue)

**Context:** The obsidian-cli skill wasn't auto-invoked because the description was empty.

**Original SKILL.md:**
```yaml
description: |
  CLI tool for managing Obsidian vaults...
```

**What Claude Code saw:**
```
<description>
| (user)
</description>
```

**Fix Applied:** Changed to single-line string:
```yaml
description: "CLI tool for managing Obsidian vaults... (user)"
```

**Note:** This is a Claude Code skill loader bug, not obsidian-cli. Documenting here for reference.

---

## Priority

1. ~~**High:** Search flag parsing (#2) - breaks common use cases~~ **FIXED** (documented `--` workaround)
2. ~~**High:** TASK query error message (#1) - confusing for users~~ **FIXED** (added helpful error with workaround)
3. ~~**Medium:** Special character paths (#3) - affects some users~~ **NOT A BUG** (shell quoting issue, documented)
4. **Low:** Empty task filtering (#4) - cosmetic (won't fix, data from Obsidian)

---

## Test Commands for Verification

```bash
# Test 1: Search with special characters
./obsidian-cli search simple '- [ ]'
./obsidian-cli search simple '#tag'

# Test 2: File with special characters
./obsidian-cli note read '2025 Winter Prep!.md'
./obsidian-cli note read 'Test (1).md'
./obsidian-cli note read 'Notes #tagged.md'

# Test 3: TASK query error message
./obsidian-cli query dataview 'TASK FROM "" WHERE !completed'

# Test 4: Tasks helper command (if implemented)
./obsidian-cli tasks list --incomplete
```
