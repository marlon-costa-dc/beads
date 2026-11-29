<!-- AIHUB-INVIOLABLE-LAW-PRELUDE v1 -->
# AIHUB Inviolable Law — Strict Prelude

1. Truth: never claim done/green/resolved without command, exit code, decisive output.
2. Root cause: exterminate bypass, fallback, shim, suppression, stub, hardcode, catch-based normalization, retry, compatibility, partial execution, keyring, or old+new coexistence.
3. Tracker boundary: without repository `.beads/`, invoke neither `bd` nor `gc` and create no substitute. Otherwise use only the selected, available canonical tracker. If explicitly suspended, preserve authorized Git/PR/CI evidence and never declare DONE.
4. Research first: inspect code, docs, canonical sources before acting; never invent APIs, flags, facts, or behavior.
5. Owner first: use the project's declared facades/primitives; do not reimplement them locally.
6. Gate persistence: a failure stops only that invocation. Correct its owner,
   republish, and rerun until green; never switch phase or repository because a
   check, review, approval, or merge is pending. Escalate only after every
   authorized technical action is exhausted and the remaining condition is
   genuinely external or requires new authority.
7. Landing: native gates, commit, fast-forward push, bead evidence.
8. Divergence: FF push rejected → integrate by cooperation: `git merge --no-ff` the integration base into your lane, resolve conflicts, revalidate, land. Never rebase or force-push an authorized change or integration branch; adopt all current worktree state and fix it forward.
9. Escalation: impossible rule → exact error. Rule conflict → present both with numbers. Unclear → one targeted question. Never guess.
10. Precedence: NEWEST > OLDEST. USER REQUEST > BEADS > ADRs > SKILLs > DOCS > default. Adjust lower/older to higher/newer. Doubt → ASK USER FIRST.
11. Workspaces: follow the city operating contract in the Gas City checkout. Every manual task uses a dedicated Git worktree, branch, and physical `.venv`, never the primary checkout. Gas City suspension keeps orchestration inactive. Worktrees and staging stay on the destination filesystem, never `/tmp`; no borrowed environment, backup, or archive. Retire worktrees after verified integration.
12. Phase closure: keep the phase active through check repair, review resolution,
    independent approval, merge into the configured integration branch, and
    post-merge proof. Only then, with its Bead closed with evidence, is it DONE.
    When the operator states that no independent reviewer exists and authorizes
    an administrative merge, that authorization replaces the approval row alone;
    every other row stays mandatory and closure records the approval as
    operator-authorized, never as satisfied.
13. Root Make only: diagnostics, validation, generation, tests, Waza,
    publication, and deployment run only through selector-free verbs in the
    repository root Makefile; bare verbs perform their declared operation. Test
    verbs: the canonical-commands rule in the agents repository.
14. Red means red: a warning, skip, empty output, missing tool, missing report,
    zero collection, caught exception, retry, or normalized failure is RED. The
    only acceptable zero-execution test result is a typed `make test` cache hit
    with an integrity-checked database and complete deselection
    accounting; it is never reported as tests passed. The first exception and
    raw traceback escape unchanged.
<!-- /AIHUB-INVIOLABLE-LAW-PRELUDE -->

# AGENTS.md — beads

<!-- Datacosmos contribution guidance revision: 1.1; 2026-11-28; Marlon Costa <marlon.costa@datacosmos.com.br>. -->

> Packaged governance `agents-governance` `0.6.3` owns the capability indexes: 71 agents, 112 rules, 141 skills. Consume them through `GovernanceBundle`; do not copy their bodies here.

<!-- AIHUB-AGENTS-SCOPE-LOCAL-BEGIN -->
# Agent Instructions

This file is for agents and humans **developing beads** (`bd`). If you are
using `bd` to track work in your own project, read the user docs instead:
[docs site](https://beads.gascity.com/) and
[IDE and agent setup](docs/getting-started/ide-setup.md).

<!-- Contributor-only file. Do not run `bd setup` or `bd init` against this
checkout: they would inject the end-user beads integration block here. -->

Nested `AGENTS.md` files hold area-specific rules; the routing table at the
end lists them. `CLAUDE.md` files are symlinks to their sibling `AGENTS.md`.

## How work flows here

GitHub Issues is the upstream public tracker. Check the destination
repository's issue availability before filing; fork operations are described
in [FORK.md](FORK.md). Use an issue when it adds context
reviewers need: a user-visible bug, a behavior or design change worth
discussing, or work that spans several PRs. The issue carries the
reproduction, impact, and evidence for a bug, or the motivation, impact, risk,
and verification plan for a change. Small, self-explanatory changes (typos,
flaky tests, refactors, CI or docs tweaks) can go straight to a PR whose body
explains the why.

1. If the change warrants an issue, find or file one with the bug or feature
   form. It does not need maintainer approval first; file it before or
   alongside the PR.
2. Work on a branch and open a PR against the integration branch defined in
   [Fork lane and language boundary](#fork-lane-and-language-boundary).
   Its body says `Closes #<issue>` when there is one; let CI and review run.
3. Maintainers triage issues with `status/needs-triage`, `status/needs-info`,
   `status/needs-repro`, `status/needs-design`, and `status/accepted`
   (confirmed); see [CONTRIBUTING.md](CONTRIBUTING.md).

Maintainers also keep an internal bd ledger. It is optional for contributors
and not a substitute for the GitHub issue.

## Agent contribution policy

## Fork lane and language boundary

This fork integrates on `dc-use` (rig `beads` in the Gas City at `~/gc`). Every change
uses a dedicated worktree and a change branch cut from `origin/dc-use`, published with
`git push -u origin <branch>` (the fresh branch's upstream starts as `dc-use`, so a
bare `git push` is refused under `push.default=simple`), a PR against
`dc-use`, and `merge --no-ff`; never rebase or force-push (see the agents repository’s ADR-0036 and the city operating contract). Code here is idiomatic Go
validated by this repository's root Makefile; no flext/Python facade rule applies.


- File an issue when the change warrants one (see above). When you do, use
  the bug or feature form fields, fill each from evidence, and answer
  `NOT_ENOUGH_INFO` where the evidence runs out.
- A human reviews and stands behind every issue and PR an agent drafts.
  Evidence that the change works end-to-end is required; "unit tests pass"
  alone is not evidence.
- Before implementing work, opening a PR, or merging/closing a PR, run the PR
  preflight:
  ```bash
  scripts/pr-preflight.sh --search "<topic keywords>" --repo marlon-costa-dc/beads
  scripts/pr-preflight.sh <pr-number> --repo marlon-costa-dc/beads
  ```
  The preflight is the agent gate for PR handling; do not rely on
  auto-discovery of CONTRIBUTING.md. These are the underlying maintainer/CI
  commands; agent execution follows the root Make entrypoint rule above.
  Inspect upstream prior art separately with `--repo gastownhall/beads`;
  a fork PR number must be checked against the fork repository.
- Use `gh` for GitHub issues and PRs, not browser tools. Write PR, issue,
  comment, and review bodies to a file, run `scripts/gh-body-lint <body-file>`,
  and pass the file with `gh ... --body-file`. Sign agent-written GitHub
  comments and reviews per [engdocs/AGENT_SIGNING.md](engdocs/AGENT_SIGNING.md).

## Contributor protection

External contributor PRs have priority. Read [CONTRIBUTING.md](CONTRIBUTING.md)
— it contains promises we've made to contributors — and, before triaging,
reviewing, landing, closing, or otherwise maintaining PRs,
[PR_MAINTAINER_GUIDELINES.md](PR_MAINTAINER_GUIDELINES.md). The maintainer
policy is to maximize community throughput: find useful contributor value,
absorb or transform it locally when practical, preserve attribution, and use
request-changes only as a last resort.

Before implementing any feature or fix, check for existing open PRs on the
same topic. If one exists:

1. **Review it first** — read the diff, understand the approach.
2. **Build on their work, don't rewrite it** — check out their branch,
   fix/adapt as needed.
3. **Preserve their tests** — keep them unless they're wrong.
4. **Attribute properly** — `Co-authored-by:` in commits, reference their PR.
5. **Never close or supersede their PR silently.** If a rewrite is
   unavoidable, explain why on the original PR and credit their design/tests.

## Scope: where a change belongs

Read [engdocs/PROJECT_CHARTER.md](engdocs/PROJECT_CHARTER.md) before adding
feature surface area. Beads owns issue tracking primitives and should not
encode orchestration-layer policy, become a storage engine, or casually expand
the database schema when metadata would work. Prefer, in order: issue
metadata over new fields, a flag on an existing command over a new command,
an integration or plugin over core, and leave orchestration policy to the
orchestration layer.

**Storage boundary.** Beads talks to storage through a driver interface
(`dolthub/driver` for Dolt). Do not add beads-side flocks, engine
introspection, storage-specific retry or crash-recovery logic, or public SDK
return types that leak driver internals. If the boundary is too narrow, widen
the interface or route the issue to the driver instead of patching around it
in beads. One maintainer-granted exception: `databaseLocked` in
`internal/doltserver` takes a shared, non-blocking lock on Dolt's own
`.dolt/noms/LOCK` and releases it at once (it never creates or writes the
file), only to decide whether the workspace's Dolt database directory (the
store's CLI directory: `.beads/dolt/<db>` by default, or `<db>` under a
custom `dolt_data_dir` or under the shared server's data directory) is served
by a live dolt process, so bd runs the dolt CLI there only for a served
directory. A busy lock (another process holds it, as every dolt process with
the database open does) counts as served. A probe
that cannot open the file, or whose lock call fails for any other reason,
counts as not served, which sends bd through the SQL server (the safe
direction). The exception ends once the Dolt driver can report whether a
directory is served, and covers no other lock (the test-only
`testutil.HoldDoltDatabaseLock` is outside it). The same proof also reads
Dolt's `.dolt/sql-server.info` for the port and PID it names, as the dolt CLI
does, the way bd already reads the remotes in Dolt's repo state file
(`PersistedRemoteInfos`). `bd doctor` support for
embedded mode is enabled one subcommand at a time, each human-vetted
(GH#3794): do not lift the embedded-mode gate in
`cmd/bd/doctor.go` wholesale, and keep database-layer checks and fixes
server-gated until the driver interface covers them.

**Layering.** Schema → `internal/storage/issueops` → `cmd/bd`. Add new
primitives at the lowest layer first, one layer per PR, stacked when a fix
spans layers. See
[CONTRIBUTING_PR_GUIDELINES.md](CONTRIBUTING_PR_GUIDELINES.md).

## Build, test, lint

Bazel is the build and test system: CI gates on the `bazel test` lanes in
`.github/workflows/bazel.yml`, and nogo (lint + vet), gofmt and the repository
guards exist only as Bazel targets. Install
[Bazelisk](https://github.com/bazelbuild/bazelisk) as `bazel`; the pre-commit
and pre-push hooks need it.

```bash
make test          # bazel test //... --config=ci: the CI test lane (nogo, gofmt, guards, unit tests)
make check         # testing.Short policy + make ci-pr-lint + make test
make ci-pr-lint    # nogo lint + vet gate, native plus windows/darwin
make check-docs    # bazel docsync + doc freshness, then the CLI flag check
make bazel-sync    # after adding/removing/renaming Go files or changing imports/go.mod
make install       # build and install bd to ~/.local/bin (canonical)
```

- Each other tier has its own lane (`--config=integration`, `doltserver`,
  `embedded`, ...); [engdocs/TESTING.md](engdocs/TESTING.md) lists the exact
  command per lane and is the canonical source for test selection, design,
  and PR-readiness gates.
- Where actions run: contributors add `--config=fork-cache` (rbe-west's
  anonymous read-only cache; nothing is uploaded), maintainers with an rbe-west
  certificate `--config=remote-exec`, agent hosts whose `~/.bazelrc` names the
  executor neither. Make yours the default with a `build --config=...` line in
  the gitignored `.bazelrc.local`, or pass `BAZEL_FLAGS=...` to make.
- Agents execute tests through declared, selector-free root Make verbs,
  under prelude rule 13. The underlying Bazel lanes and focused filters in
  [engdocs/TESTING.md](engdocs/TESTING.md) are maintainer/CI references. If a
  required operation has no Make entrypoint, record that limitation and use
  its native CI evidence; do not invent a target or bypass the facade.

  A target also passes when the test never ran (a filter that matches
  nothing, a skip, a file the configuration does not compile), so count a run
  only when its log shows `--- PASS: TestName` and no `--- SKIP` for the test
  or a `TestName/...` subtest: Go prints `--- PASS` for a test whose every
  subtest skipped. "Check That the Test Ran" in
  [engdocs/TESTING.md](engdocs/TESTING.md) names the tests `--config=ci` does
  not run (Dolt-backed, `-short`-gated, integration-tagged, `TestEmbedded*`
  and embedded-Dolt, files `BUILD.bazel` does not list) and the way into
  each. Record cache hits separately under prelude rule 14 rather than
  claiming a new execution. Finish with `make test`.
- Direct `go test` and `./scripts/test.sh` are human inner-loop conveniences,
  not the full CI gate: they omit nogo, gofmt and repository guards. Declared
  root facades such as `make check-pr-gates`, `make corpus-regen` and
  `make githooks-regen` own their specific checks or generation steps; none
  replaces the final Bazel-backed gate. See "Regenerating Golden Files" in
  [engdocs/TESTING.md](engdocs/TESTING.md).
- **Do NOT** use `go build -o bd ./cmd/bd`, `go install ./cmd/bd`, or raw
  `go run ./cmd/bd ...`: they bypass the canonical build path, leave stale
  binaries, and raw `go run` misses the `gms_pure_go` tag. Build with
  `make install` and use the resulting executable for authorized CLI work.
- All new features need tests.
- **Never pollute a production database with test issues.** Use `t.TempDir()`
  in Go tests and a disposable working directory for manual `bd` experiments.
- `make ci-pr-lint` must pass with zero issues; see
  [engdocs/LINTING.md](engdocs/LINTING.md).
- If BUILD files are out of sync and you cannot run `make bazel-sync`, CI
  syncs them: on same-repo PRs the bazel-autofix workflow pushes the fix to
  your branch (pull before pushing again); fork PRs get a comment with an
  apply recipe.
- If you changed behavior, update the user docs (`docs/`, via the
  `beads-docs` skill) or README in the same PR.

## Commits and PRs

- Conventional Commits: `type(scope): summary` (`fix`, `feat`, `docs`,
  `test`, `refactor`, `chore`, `ci`, `perf`).
- For agent-prepared commits, include the `Agent-Signature:` trailer described
  in [engdocs/AGENT_SIGNING.md](engdocs/AGENT_SIGNING.md). Use
  `unknown-model` or `unknown-reasoning` when reliable runtime metadata is
  unavailable.
- Maintainers working from the internal ledger may also end the subject with
  the bead ID, e.g. `(bd-abc)`, so `bd doctor` can detect orphaned issues.
- Follow [FORK.md](FORK.md) for the destination branch: fork changes return
  to `dc-use` through a reviewed PR; `main` receives only upstream mirror
  fast-forwards. Separate upstream contributions target upstream `main`.
- When the user asks to bump the version, follow [RELEASING.md](RELEASING.md).
  Its `./scripts/bump-version.sh` command is a maintainer reference; agents
  use a declared Make facade when available and record one that is missing.

## Ending a session

Publish fork work on its change branch and PR. Mirror maintenance follows
[FORK.md](FORK.md); it does not publish fork customizations. Before handing off:

1. Run the quality gates your change needs (`make test`, `make ci-pr-lint`,
   and the other Bazel lanes [engdocs/TESTING.md](engdocs/TESTING.md)
   selects). Treat broken gates on the configured integration branch as P0,
   reporting their repository, branch and tested SHA; distinguish the upstream
   mirror from `dc-use`.
2. Record follow-up work as GitHub issues (or ledger beads, for maintainers).
3. Commit, push, or open a PR only when the person you are working for asked
   you to. Report changed files, validation run, and anything left open.

## CLI output

**NEVER use emoji-style icons** (🔴🟠🟡🔵⚪) in CLI output. **ALWAYS use small
Unicode symbols** with semantic colors: status `○ ◐ ● ✓ ❄`; priority as a
`P0`–`P4` label with color (no status glyph). The full visual design system
and CLI design principles are in
[engdocs/UI_PHILOSOPHY.md](engdocs/UI_PHILOSOPHY.md).

## Non-interactive shell commands

Agents cannot answer prompts. Use `cp -f`, `mv -f`, `rm -f`, `rm -rf`,
`cp -rf` (these may be aliased to `-i`); `scp`/`ssh -o BatchMode=yes`;
`apt-get -y`; `HOMEBREW_NO_AUTO_UPDATE=1 brew`. **DO NOT use `bd edit`** — it
opens `$EDITOR`; use `bd update <id> --title/--description/--design/--acceptance/--append-notes`
(pipe text with special characters via `--description=-`).

## Routing table

| When you are touching… | Read first |
|---|---|
| `cmd/bd/` (commands, output, proxied-server routes) | [cmd/bd/AGENTS.md](cmd/bd/AGENTS.md) |
| `engdocs/` (contributor and internals docs) | [engdocs/AGENTS.md](engdocs/AGENTS.md) |
| `docs/` (the published user docs) | `.claude/skills/beads-docs/SKILL.md` |
| Any Go test | [engdocs/TESTING.md](engdocs/TESTING.md) |
| Lint failures or `.golangci.yml` | [engdocs/LINTING.md](engdocs/LINTING.md) |
| A new storage operation or issueops role | [engdocs/ADDING_AN_ISSUEOPS_ROLE.md](engdocs/ADDING_AN_ISSUEOPS_ROLE.md) |
| Schema migrations | [internal/storage/schema/migrations/README.md](internal/storage/schema/migrations/README.md) |
| Dolt concurrency, server vs embedded mode | [engdocs/design/dolt-concurrency.md](engdocs/design/dolt-concurrency.md) |
| Errors returned to users | [engdocs/ERROR_HANDLING.md](engdocs/ERROR_HANDLING.md) |
| The `bd serve` HTTP surface | [engdocs/SERVE_RUNBOOK.md](engdocs/SERVE_RUNBOOK.md) |
| BDP, the Beads Protocol (bring-up, `third_party/bdp/` and its pin bumps) | [engdocs/design/bdp.md](engdocs/design/bdp.md) |
| A new example under `examples/` | `examples/README.md` — give the example its own README and link it there |
| Releases and version bumps | [RELEASING.md](RELEASING.md) |
| Scope questions | [engdocs/PROJECT_CHARTER.md](engdocs/PROJECT_CHARTER.md) |
| Planned work and priorities | [ROADMAP.md](ROADMAP.md) |
