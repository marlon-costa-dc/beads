# OSS Contributor Workflow Example

Revision 1.1 — 2026-11-28 — Marlon Costa <marlon.costa@datacosmos.com.br>. Interfaces reviewed against v1.3.4 and the fork's integrated source.

This example demonstrates how to use beads' contributor workflow to keep your planning issues separate from upstream PRs when contributing to open-source projects.

## Problem

When contributing to OSS projects, you want to:
- Track your planning, todos, and design notes
- Keep experimental work organized
- **NOT** pollute upstream PRs with your personal planning issues

## Solution

Use `bd init --contributor` to set up a separate planning repository that never gets committed to the upstream project.

## Setup

### Step 1: Fork and Clone

```bash
# Fork the project on GitHub, then clone your fork
git clone https://github.com/YOUR_USERNAME/project.git
cd project

# Add upstream remote (important for fork detection!)
git remote add upstream https://github.com/ORIGINAL_OWNER/project.git
```

### Step 2: Initialize Beads with Contributor Wizard

```bash
# Run the contributor setup wizard
bd init --contributor
```

The wizard will:
1. ✅ Detect that you're in a fork (checks for 'upstream' remote)
2. ✅ Prompt you to create a planning repo (`~/.beads-planning` by default)
3. ✅ Configure auto-routing so your planning stays separate
4. ✅ Initialize the planning repo with git

### Step 3: Start Working

```bash
# Create a planning issue
bd create "Plan how to fix bug X" -p 2

# This issue goes to ~/.beads-planning automatically!
```

## How It Works

### Auto-Routing

When you create issues as a contributor:

```bash
bd create "Fix authentication bug" -p 1
```

Beads automatically routes this to your planning repo (`~/.beads-planning/.beads/`), not the current repo.

### Viewing Issues

`bd list` and `bd ready` read the store selected by routing. With contributor routing enabled, that is the planning store; they do not automatically combine both stores.

```bash
# See issues in the auto-routed planning store
bd list

# Read the current project store without contributor routing for this command
BD_ROUTING_MODE=explicit BD_ROUTING_DEFAULT=. bd -C . list

# Read the planning store explicitly
BD_ROUTING_MODE=explicit BD_ROUTING_DEFAULT=. bd -C "$HOME/.beads-planning" list
```

### Discovered Work

When you discover work while implementing:

```bash
# The new issue inherits source_repo from parent
bd create "Found edge case in auth" -p 1 --deps discovered-from:bd-42
```

### Committing Code (Not Planning)

Your code changes get committed to the fork, but planning issues stay separate:

```bash
# Only commits to fork (not planning repo)
git add src/auth.go
git commit -m "Fix: authentication bug"
git push origin my-feature-branch
```

Planning issues remain in `~/.beads-planning` unless you explicitly import or export them into the project. Commit the intended code files to keep those changes separate.

## Example Workflow

```bash
# 1. Create fork and clone
git clone https://github.com/you/upstream-project.git
cd upstream-project
git remote add upstream https://github.com/upstream/upstream-project.git

# 2. Run contributor setup
bd init --contributor
# Wizard detects fork ✓
# Creates ~/.beads-planning ✓
# Configures auto-routing ✓

# 3. Plan your work (routes to planning repo)
bd create "Research how auth module works" -p 2
bd create "Design fix for bug #123" -p 1
bd ready  # Shows planning issues

# 4. Implement (commit code only)
git checkout -b fix-auth-bug
# ... make changes ...
git add src/auth.go && git commit -m "Fix: auth bug"

# 5. Track discovered work (stays in planning repo)
bd create "Found related issue in logout" -p 2 --deps discovered-from:bd-abc

# 6. Push the code changes
git push origin fix-auth-bug
# Create PR on GitHub - zero planning pollution!

# 7. Clean up after PR merges
bd close bd-abc --reason "PR merged"
```

## Configuration

The wizard writes `routing.mode` and `routing.contributor` through the active Dolt store's configuration and adds the planning path to `repos.additional` in `.beads/config.yaml`. `routing.maintainer` defaults to `.`. It does not write a SQLite `.beads/beads.db` file.

The equivalent routing values can be set in `.beads/config.yaml`, as the manual commands below do. Explicit YAML or environment values take precedence over the wizard's stored values:

```yaml
routing:
  mode: auto
  contributor: ~/.beads-planning
  maintainer: .
```

### Manual Configuration

If you prefer manual setup:

```bash
# Initialize beads normally
bd init

# Configure routing
bd config set routing.mode auto
bd config set routing.contributor ~/.beads-planning
bd config set routing.maintainer .
```

### Legacy Configuration (Deprecated)

Older versions used `contributor.*` keys. These still work for backward compatibility:

```bash
# Old keys (deprecated but functional)
bd config set contributor.planning_repo ~/.beads-planning
bd config set contributor.auto_route true

# New keys (preferred)
bd config set routing.mode auto
bd config set routing.contributor ~/.beads-planning
```

Older documentation named `.beads/beads.db`, the former SQLite database, and showed these source filters:

```bash
# Historical examples only: --source-repo is not a current bd list flag
bd list --source-repo .
bd list --source-repo ~/.beads-planning
```

Use the explicit store commands under [Viewing Issues](#viewing-issues) for v1.3.4 and the integrated source.

## Multi-Repository View

Routing selects one store. For an intentional imported view, `bd repo sync` can copy issues from repositories configured in `repos.additional` into the current store:

```bash
# Inspect the configured repositories
bd repo list

# Import configured sources when you want their data in this store
bd repo sync --verbose
```

For local paths, this command reads each source's `.beads/issues.jsonl` export and skips missing or unchanged exports. Remote URL sources are read from their cached Dolt stores. It is not a live union of every store: the imported issues become part of the current store. Keep this import step out of the private-planning workflow if the project must not receive planning issues.

## Benefits

✅ **Clean PRs** - No personal todos in upstream contributions
✅ **Private planning** - Experimental work stays local
✅ **Dolt ledger** - Issue history belongs to the planning store; configure its backup and sync separately
✅ **Store selection** - Follow contributor routing or inspect a specific store with `-C`
✅ **Auto-routing** - No manual sorting needed

## Common Questions

### Q: What if I want some issues in the upstream repo?

A: Override auto-routing with `--repo` flag:

```bash
bd create "Document new API" -p 2 --repo .
```

### Q: Can I change the planning repo location?

A: Yes, configure it:

```bash
bd config set routing.contributor /path/to/my-planning
```

### Q: What if I have push access to upstream?

A: The wizard infers likely access from the `origin` URL, which usually names your fork: `git@` URLs are treated as writable, `https://` URLs as read-only, and other forms as writable. It does not test authorization. When the heuristic suggests write access, it asks whether you want a planning repo anyway; you can say "no" to leave issues in the current repository. This inference says nothing about access to the separate `upstream` remote.

### Q: How do I disable auto-routing?

A: Change routing mode to explicit:

```bash
bd config set routing.mode explicit
bd config set routing.default .  # Default to current repo
```

## See Also

- [Contributor wizard implementation (v1.3.4)](https://github.com/gastownhall/beads/blob/v1.3.4/cmd/bd/init_contributor.go)
- [Read routing implementation (v1.3.4)](https://github.com/gastownhall/beads/blob/v1.3.4/cmd/bd/routing_read.go)
- [Multi-Repo Migration Guide](../../docs/multi-agent/multi-repo-migration.md)
- [Team Workflow Example](../team-workflow/)
- [Protected Branch Setup](../protected-branch/)
