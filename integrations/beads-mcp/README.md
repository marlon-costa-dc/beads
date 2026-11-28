# beads-mcp

Revision 1.1 — 2026-11-28 — Marlon Costa <marlon.costa@datacosmos.com.br>. Context comparison, host prerequisites, configuration, and workspace routing.

MCP server for [beads](https://github.com/gastownhall/beads) issue tracker and agentic memory system.
Enables AI agents to manage tasks using bd CLI through Model Context Protocol.

> **Note:** For environments with shell access (Claude Code, Cursor, Windsurf), the **CLI + hooks approach is recommended** over MCP. It reuses the agent's shell tools and injects workflow guidance with `bd prime`. Context use, cost, and latency depend on the client and workload; the historical estimates in [Context Engineering](CONTEXT_ENGINEERING.md) are not a benchmark or a fixed reduction ratio. See the [main README](../../README.md) for CLI setup.
>
> **Use this MCP server** for environments like Claude Desktop where the agent lacks direct shell access. The MCP server host still needs the `bd` CLI because `beads-mcp` invokes it for operations.

## Installing

Install the [bd CLI](../../docs/getting-started/installation.md) on the MCP server host first. Ensure it is discoverable there, or set `BEADS_PATH` to its executable.

Install from PyPI:

```bash
# Using uv (recommended)
uv tool install beads-mcp

# Or using pip
pip install beads-mcp
```

Add to your Claude Desktop config:

```json
{
  "mcpServers": {
    "beads": {
      "command": "beads-mcp"
    }
  }
}
```

### Development Installation

For development, clone the repository:

```bash
git clone https://github.com/gastownhall/beads
cd beads/integrations/beads-mcp
uv sync
```

Then use in Claude Desktop config:

```json
{
  "mcpServers": {
    "beads": {
      "command": "uv",
      "args": [
        "--directory",
        "/path/to/beads-mcp",
        "run",
        "beads-mcp"
      ]
    }
  }
}
```

**Environment Variables** (all optional):
- `BEADS_PATH` - Path to the `bd` executable. By default, search `PATH` first, then try `~/.local/bin/bd`.
- `BEADS_DIR` - Existing `.beads` directory to use instead of normal workspace discovery.
- `BEADS_DB` - Deprecated database-file selector; prefer `BEADS_DIR`. The Python client still accepts and forwards it for legacy configurations.
- `BEADS_WORKING_DIR` - Default workspace for `bd` commands when no request or session workspace is selected; otherwise discovery starts from the MCP process's current directory.
- `BEADS_ACTOR` - Actor override forwarded to `bd`; when unset, the CLI resolves the actor.
- `BEADS_NO_AUTO_FLUSH` - Legacy option that adds `--no-auto-flush` to CLI calls (default: `false`).
- `BEADS_NO_AUTO_IMPORT` - Legacy option that adds `--no-auto-import` to CLI calls (default: `false`).

The current CLI does not register `--no-auto-flush` or `--no-auto-import`. Enabling either legacy option produces a CLI flag error, which the MCP client reports; it is not silently ignored or translated into a current configuration key. Keep them disabled with the current CLI. Their Python support remains for compatible older binaries.

`BEADS_DIR` and `BEADS_DB` are process-wide database selectors. Passing a different `workspace_root` to an operation tool does not clear them. `context(action="set")` does update `BEADS_DB`: it sets a detected SQLite file or clears the value for Dolt, unknown, or missing databases. It leaves `BEADS_DIR` unchanged, and clients already cached retain the configuration captured when they were created. Leave these selectors unset for normal per-request discovery, or scope them to an MCP instance intentionally fixed to one database.

## Multi-Repository Setup

**Recommended:** Use a single MCP server instance for multiple beads projects and select the workspace for each request. The server invokes `bd` in that workspace; the CLI's configuration determines the storage backend and Dolt server, if one is needed.

### Single MCP Server (Recommended)

**Simple config - works for all projects:**
```json
{
  "mcpServers": {
    "beads": {
      "command": "beads-mcp"
    }
  }
}
```

**How it works:**
1. The MCP wrapper selects an explicit request workspace, the session default, or `BEADS_WORKING_DIR`; otherwise the client searches from its current directory.
2. A canonical workspace path selects a cached `BdCliClient` instance.
3. Each operation starts a `bd` subprocess with that working directory and the configured environment.
4. `bd` opens the workspace's configured store. Embedded, managed-server, and external-server configurations have different lifecycles; MCP itself does not start or own one Dolt server per project.

**Architecture:**

| Layer | Responsibility |
|-------|----------------|
| MCP server | Request tools and workspace selection |
| Cached CLI client per canonical workspace | Launch `bd` subprocesses in the selected directory |
| `bd` and its configured store | Database access and any Dolt server lifecycle |

**Why workspace-specific clients?**
- Explicit workspace targets let one MCP configuration serve multiple projects.
- Canonical paths deduplicate aliases to the same workspace.
- Separate request contexts keep workspace selection local to each operation.

Older descriptions used an LSP analogy and assumed one isolated Dolt server per project. That topology is not guaranteed by this subprocess client; process-wide selectors and the CLI's store configuration still determine the actual database. See the [Dolt architecture guide](../../docs/architecture/dolt.md).

### Alternative: Per-Project MCP Instances (Not Recommended)

Configure separate MCP servers for specific projects using `BEADS_WORKING_DIR`:

```json
{
  "mcpServers": {
    "beads-webapp": {
      "command": "beads-mcp",
      "env": {
        "BEADS_WORKING_DIR": "/Users/yourname/projects/webapp"
      }
    },
    "beads-api": {
      "command": "beads-mcp",
      "env": {
        "BEADS_WORKING_DIR": "/Users/yourname/projects/api"
      }
    }
  }
}
```

⚠️ **Problem**: AI may select the wrong MCP server for your workspace, causing commands to operate on the wrong database. Use single MCP server instead.

## Multi-Project Support

The MCP server supports managing multiple beads projects in a single session using per-request workspace routing.

### Using `workspace_root` Parameter

Workspace operation tools accept an optional `workspace_root` parameter for explicit project targeting. For example, these are MCP tool names and argument objects; the two `ready` calls can be issued concurrently:

```json
[
  {"name": "ready", "arguments": {"workspace_root": "/Users/you/project-a"}},
  {"name": "ready", "arguments": {"workspace_root": "/Users/you/project-b"}},
  {"name": "create", "arguments": {"title": "Fix auth bug", "priority": 1, "workspace_root": "/Users/you/project-a"}}
]
```

Pass workspace arguments through the MCP tools. The internal `beads_ready_work` and `beads_create_issue` helpers read the request context and do not accept `workspace_root` themselves.

### Architecture

**Client Cache**: The `_connection_pool` mapping holds `BdCliClient` wrappers keyed by canonical workspace path, not persistent Dolt connections:
- Each wrapper launches a new `bd` subprocess for an operation
- Paths are canonicalized (symlinks resolved, git toplevel detected)
- `asyncio.Lock` serializes cache creation and replacement
- No LRU eviction; cached wrappers remain for the session

**ContextVar Routing**: Per-request workspace context is managed via Python's `ContextVar`:
- Each tool call sets the workspace for its duration
- Each concurrent request has its own context binding
- Falls back to the session default, then `BEADS_WORKING_DIR`, if `workspace_root` is not provided

**Path Canonicalization**:
- Symlinks are resolved to physical paths (prevents duplicate connections)
- Git submodules with `.beads` directories use local context
- Git toplevel is used for non-initialized directories
- Results are cached for performance

### Default Workspace and Legacy Tool Names

The current MCP tool is `context`, which combines the former context-selection, inspection, and initialization tools. Set a session default with `action="set"`, then omit `workspace_root` on subsequent operations when that default is intended:

```json
[
  {"name": "context", "arguments": {"action": "set", "workspace_root": "/Users/you/project-a"}},
  {"name": "ready", "arguments": {}},
  {"name": "ready", "arguments": {"workspace_root": "/Users/you/project-b"}}
]
```

Historical instructions called `set_context(workspace_root=...)`. That name is not registered as a tool by the current server; use `context` instead. Explicit `workspace_root` remains preferable for concurrent work across projects because the session default is shared mutable state.

### Concurrency Gotchas

[`asyncio.create_task()`](https://docs.python.org/3.11/library/asyncio-task.html#asyncio.create_task) copies the current context when the task is created unless a `context` is supplied explicitly. It does propagate `ContextVar` bindings; later changes to the parent's binding do not update that task's snapshot.

The copy is [shallow](https://docs.python.org/3/library/contextvars.html#contextvars.Context.copy): mutable values can still be shared, and module globals such as the session-default dictionary are not made task-local. The workspace binding here is a string, but switching shared defaults during concurrent work remains unsafe as a routing strategy.

Keep workspace operations within the request's awaited lifetime. If adding concurrent tasks, establish their workspace before creating them or pass `workspace_root` explicitly through the MCP wrapper, and await their completion or cancellation. Avoid untracked background work that can outlive the request and its intended workspace.

### Troubleshooting

**Symlink aliasing**: Different paths to same project are deduplicated automatically via `realpath`.

**Submodule handling**: Submodules with their own `.beads` directory are treated as separate projects.

**Client health**: `tools.py` already has health-check and reconnect helpers. They call `ping()` only on clients that provide it; the current `BdCliClient` does not, so its cached wrapper is accepted without a database health probe. A failing `bd` subprocess returns `BdCommandError` with stderr and the exit code. These helpers do not provide automatic retry of failed issue operations or prove Dolt server health.

**Version mismatches**: `_check_version()` runs `bd version`, parses the CLI version, and rejects versions below its minimum. It does not check a running Dolt server's version or restart that server. Any Dolt server compatibility or lifecycle behavior belongs to the CLI.

## Features

**Resource:**
- `beads://quickstart` - Quickstart guide for using beads

**Workspace and discovery tools:**
- `context` - Set or show the workspace, or initialize with `action="init"`. Initialization fails when git origin already has Dolt issue history and no Dolt remote is configured: `bd init` does not adopt that history without consent, so run `bd init --yes` (adopt it) or `bd init --no-adopt` (fresh database) in a shell instead
- `create` - Create new issue (bug, feature, task, epic, chore, decision)
- `claim` - Atomically claim an issue for work
- `list` - List issues with filters (status, priority, type, assignee)
- `ready` - Find tasks with no blockers ready to work on
- `show` - Show detailed issue info including dependencies. Comments are count-only by default (`comment_count`, plus `comments_omitted: true` when the bodies are left out); pass `include_comments=True` or `fields=["comments"]` to get the bodies (bd 1.0.5 or later). `null` means unknown, not "no comments"
- `update` - Update issue (status, priority, design, notes, etc). Note: `status="closed"` routes to the `close` tool to respect approval workflows. `status="open"` reopens a closed issue through `bd reopen` (`notes` become the reason) and still applies the other fields of the same call; on an open, deferred or blocked issue it is an ordinary update that also clears `defer_until`, so a dated defer shows in `ready` again. Either way it returns one issue
- `close` - Close completed issue
- `dep` - Add dependency (blocks, related, parent-child, discovered-from)
- `comment` - Add a durable, timestamped comment to an issue (a record of work/decisions)
- `comments` - List all comments on an issue (`show` reports `comment_count`/`comments_omitted`, and the bodies only with `include_comments=True`)
- `note` - Append a note to an issue's notes field
- `blocked` - Get blocked issues
- `stats` - Get project statistics
- `reopen` - Reopen a closed issue with optional reason
- `admin` - Administrative and diagnostic operations, including validation, repair, schema inspection, and migration inspection
- `discover_tools` / `get_tool_info` - Discover the current tool names and their arguments

## Known Issues

### ~~MCP Tools Not Loading in Claude Code~~ (Issue [#346](https://github.com/gastownhall/beads/issues/346)) - RESOLVED

**Status:** ✅ Fixed in v0.24.0+

This issue affected versions prior to v0.24.0. The problem was caused by self-referential Pydantic models (`Issue` with `dependencies: list["Issue"]`) generating invalid MCP schemas with `$ref` at root level.

**Solution:** The issue was fixed in commit f3a678f by refactoring the data models:
- Created `IssueBase` with common fields
- Created `LinkedIssue(IssueBase)` for dependency references
- Changed `Issue` to use `list[LinkedIssue]` instead of `list["Issue"]`

This breaks the circular reference and ensures all tool outputSchemas have `type: object` at root level.

**Upgrade:** If you're running beads-mcp < 0.24.0:
```bash
pip install --upgrade beads-mcp
```

All MCP tools now load correctly in Claude Code with v0.24.0+.


## Development

Baseline validation:
```bash
uv sync
uv run pytest
uv run python -m build
```

Integration tests require a current `bd` binary from this repository. In
particular, `bd init --help` must include `--non-interactive`, `--skip-agents`,
and `--skip-hooks`; older installed versions are skipped with a clear pytest
message.

Run MCP inspector:
```bash
# inside beads-mcp dir
uv run fastmcp dev inspector src/beads_mcp/server.py
```

Type checking (source maintenance, not part of baseline validation yet):
```bash
uv run mypy src/beads_mcp
```

Linting and formatting (source maintenance, not part of baseline validation yet):
```bash
uv run ruff check src/beads_mcp
uv run ruff format src/beads_mcp
```

## Testing

Run all tests:
```bash
uv run pytest
```

With coverage:
```bash
uv run pytest --cov=beads_mcp tests/
```

Test suite includes both mocked unit tests and integration tests with real `bd` CLI.

### Multi-Repo Integration Test

Test Dolt server with multiple repositories:
```bash
# Start the Dolt server first
cd /path/to/beads
bd dolt start

# Run multi-repo test
cd integrations/beads-mcp
uv run python test_multi_repo.py
```

This test verifies that the Dolt server can handle operations across multiple repositories simultaneously using per-request context routing.
