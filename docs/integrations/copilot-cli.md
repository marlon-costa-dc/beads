---
title: GitHub Copilot CLI Integration Design
description: Design rationale and setup for the Copilot CLI integration, which uses a plugin manifest plus repository instructions
---

{/* Documentation revision: 1.1; 2026-11-28; Marlon Costa <marlon.costa@datacosmos.com.br>; context and performance comparison. */}

This document explains design decisions for GitHub Copilot CLI integration in beads.

For **VS Code + MCP**, see [GitHub Copilot](/integrations/github-copilot).

## Integration Approach

**Recommended: Copilot CLI plugin + repository instructions** - Beads uses Copilot CLI's native plugin manifest plus repository instructions:
- `.copilot-plugin/plugin.json` registers `bd prime` hooks natively
- `.github/copilot-instructions.md` provides repository-specific workflow guidance
- Direct CLI commands with `--json` flags remain the primary operational interface

**Alternative: VS Code MCP** - For Copilot Chat in the editor:
- Native tool calling through MCP
- Tool schemas contribute to context according to the client's discovery and loading behavior
- Use when you want editor-native tool access instead of terminal-first workflow

## Why Plugin + Instructions Over Custom Setup Code?

**The plugin manifest already models the behavior we want:**

1. **Hooks belong in the tool's native format**
   - Copilot CLI understands plugin manifests directly
   - `SessionStart` and `PreCompact` can be declared as data instead of custom Go logic
   - This keeps beads core smaller and easier to maintain

2. **Instructions stay explicit and reviewable**
   - Repository guidance still lives in `.github/copilot-instructions.md`
   - Teams can review the instructions like any other project documentation
   - The hook behavior and the human-readable guidance stay separate

3. **Lower maintenance burden**
   - No Copilot-specific install/check/remove implementation in core
   - No Copilot-specific doctor checks
   - The recipe just writes the native plugin file and the instruction file

## Why Copilot CLI Over MCP for Terminal Work?

The plugin reuses the agent's shell tools and supplies workflow guidance through `bd prime`, without registering a separate Beads MCP tool catalog. Consider these dimensions when comparing integrations:

1. **Context budget** - Workflow text, memories, tool definitions, and results all use space; their sizes depend on configuration and client behavior.
2. **Cost and latency** - Model pricing, caching, tool discovery, and round trips affect the result. Measure representative sessions instead of assuming a fixed token or speed ratio.
3. **Resource use** - These docs provide no energy benchmark; token estimates alone do not establish an energy saving.
4. **Relevance** - Load the guidance and issue details needed for the task. A smaller prompt alone does not guarantee better model output.

## Installation

```bash
# Install the Copilot CLI plugin manifest + repository instructions
bd setup copilot

# Check installation status
bd setup copilot --check

# Remove the integration
bd setup copilot --remove
```

**What it installs:**
- `.copilot-plugin/plugin.json`
  - `SessionStart` hook: Runs `bd prime` when Copilot CLI starts a session
  - `PreCompact` hook: Runs `bd prime` before context compaction
- `.github/copilot-instructions.md`
  - Repository workflow guidance for Copilot CLI

## Related Files

- `plugins/beads/.copilot-plugin/plugin.json` - Source plugin manifest for the shared plugin package
- `plugins/beads/copilot_manifest.go` - Embedded manifest source used by `bd setup copilot`
- `internal/recipes/recipes.go` - Lightweight `copilot` recipe definition
- `internal/recipes/template.go` - Static Copilot instructions template used by `bd setup`
- [GitHub Copilot integration](/integrations/github-copilot) - VS Code MCP integration

## References

- [GitHub Copilot CLI docs](https://docs.github.com/en/copilot/how-tos/use-copilot-agents/use-copilot-cli)
- [Adding repository custom instructions for GitHub Copilot CLI](https://docs.github.com/en/copilot/how-tos/copilot-cli/add-custom-instructions)
