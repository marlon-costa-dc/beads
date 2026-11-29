# Security Policy

<!-- Factual documentation revision: 1.1; 2026-11-28; Marlon Costa <marlon.costa@datacosmos.com.br>. Disclosure, response SLA, and support policy retained. -->

## Reporting Security Issues

If you discover a security vulnerability in bd, please report it privately
through GitHub: open the upstream `gastownhall/beads` **Security** tab and choose
**Report a vulnerability**
([direct link](https://github.com/gastownhall/beads/security/advisories/new)).
Only the maintainers can see the report. Please don't open a public issue,
pull request or discussion for a security problem.

Please include:
- Description of the vulnerability
- Steps to reproduce
- Potential impact
- Suggested fix (if any)

We will respond within 48 hours and work with you to address the issue.

## Malicious "fix" attachments in issues, PRs, and discussions

Automated spam accounts have been posting on newly-opened issues across GitHub —
including in this project — with a friendly, issue-specific message and an
attached archive (for example a file named like `*_fix.zip`, `fix_win.zip`, or a
"patched build") that claims to solve your problem. **These files are malware. Do
not download or run them.**

How to stay safe:

- **Official upstream builds and releases come only from the upstream
  [Releases](https://github.com/gastownhall/beads/releases) page** and the project's documented install
  instructions. Maintainers will never ask you to download a zip or executable
  posted in an issue, pull request, or discussion comment.
- A link that points to `github.com/user-attachments/files/...` is a file
  someone attached to a comment — it is **not** a vetted release asset, even
  though the URL is hosted on `github.com`.
- Be especially wary of a brand-new account offering a "fix" as a download
  within minutes of your post, or telling you to run an install command for a
  package or module that is not an official project source.

If you see one of these comments, please **report it** (the comment's `...` menu
→ *Report content*) and do not click the attachment. Note that deleting the
comment does not remove the uploaded file from GitHub's servers, so also report
the attachment to GitHub Support so it can be taken down.

## Security Considerations

### Database Security

Local backends store issue data in a gitignored Dolt database:
`.beads/embeddeddolt/` in embedded mode, or `.beads/dolt/` in server mode.
An HTTP workspace uses the database behind its configured `bd serve` endpoint.

**Important**:
- Do not store sensitive information (passwords, API keys, secrets) in issue descriptions or metadata
- Dolt pushes, shared servers, and committed exports expose issue data to
  everyone with access to those destinations; gitignoring the local database
  does not protect data you publish separately
- bd does not encrypt data at rest (it's a local development tool)
- The `.beads/` directory contains server state files (PID, port) and should have restrictive permissions (0700) to prevent other local users from tampering with process lifecycle

### Git Workflow Security

- Repository integration uses git; database replication uses Dolt remotes
- JSONL exports and imports are plaintext files or streams; protect their
  destinations and any copies committed to git
- HTTP workspaces, tracker integrations, and configured online features can
  make network requests independently of git and Dolt (see Network & Privacy below)
- Git hooks (if used) run with your local user permissions

### Network & Privacy

Beads supports local storage, but it is not a network-free application.
HTTP-backed workspaces contact `bd serve`, tracker sync contacts the selected
tracker's API, and configured AI features can call their model provider.

There are three separate metrics controls:

- **Beads command-usage metrics** are enabled by default, subject to the
  user's saved preference and the macOS configuration checks. Events contain
  the command name, bd version, OS platform, and a machine-derived distinct
  ID, and are queued under `~/.beads/eventsData` for upload to
  `https://gastownhall-eventsapi.com/mp/collect` by default. Run
  `bd metrics off` to save an opt-out, or set `BD_DISABLE_METRICS=1` in your
  shell. `DO_NOT_TRACK=1` also opts out unless `BD_DISABLE_METRICS` explicitly
  overrides it. See the [metrics FAQ](docs/reference/faq.md#does-bd-collect-usage-metrics)
  and [configuration reference](docs/reference/configuration.md).
- **OpenTelemetry** is a separate opt-in: `BD_OTEL_ENABLED=true` or a legacy
  `BD_OTEL_*` selector activates it. `OTEL_SDK_DISABLED=true` disables it.
  Metrics can be exported to your configured OTLP HTTP endpoint; see
  [Observability](docs/reference/observability.md).
- **Dolt usage metrics** belong to the database engine and use its own
  controls below. Disabling one metrics system does not disable the others.

The **Dolt** database engine (a beads dependency) collects usage
metrics by default, contacting `doltremoteapi.dolthub.com` even when no
remotes are configured.

To disable Dolt metrics collection, use either method:

```sh
# Method 1: Dolt config (persistent)
dolt config --global --add metrics.disabled true

# Method 2: Environment variable (per-session or export in shell profile)
export DOLT_DISABLE_EVENT_FLUSH=1
```

Verify the opt-out with network monitoring. Firewall or DNS rules must also
account for the Dolt remotes and other online features your workflow uses;
blocking a metrics endpoint is not a guarantee that all beads networking is off.

### Tracker Integration Trust Model

When syncing with external trackers (GitHub Issues, Jira, Linear, GitLab, Azure DevOps), all data crossing the integration boundary is treated as **untrusted input**.

**Trust boundaries:**
- Issue titles and descriptions from external trackers may contain arbitrary content, including ANSI escape sequences, control characters, or prompt injection payloads targeting AI agents
- External content is sanitized before terminal display (ANSI stripping, control character removal)
- API responses are size-limited to prevent out-of-memory conditions from malformed responses
- External issue identifiers are validated before use in SQL queries

**Credential handling:**
- Recognized tracker secret keys set with `bd config set` are routed to local
  `config.yaml`, not the replicated database. They remain **plaintext** there;
  writing them to a git-tracked file is refused unless explicitly overridden.
  Older databases can still contain leaked secret rows: unset them and rotate
  any credential already shared. See
  [where secrets live](docs/reference/configuration.md#security-where-secrets-live).
- Prefer platform-native authentication when available (`gh auth`, `glab auth`, Azure CLI) — these use the platform's secure credential store
- Never store tokens in environment variables in shared environments
- Tokens are scoped to the permissions you grant — use minimal required scopes

**Sync security model:**
- Tracker sync runs when invoked, directly or through automation you configure;
  for example, `bd github sync` contacts GitHub. `bd dolt push` instead
  replicates the database to its Dolt remote.
- `bd serve` explicitly starts an HTTP listener, and server-mode storage uses
  a Dolt SQL listener. HTTP-backed commands contact their configured server
  during ordinary reads and writes; the metrics uploader above can run in
  the background independently of tracker sync.
- Conflict resolution strategies are deterministic and auditable via Dolt history

**Content safety for AI agents:**
- Issue descriptions imported from external trackers may contain prompt injection payloads
- Consuming agents should treat all issue content as untrusted input
- The `--json` output flag provides structured data that separates metadata from free-text content
- beads does not execute or interpret issue content — it is stored and displayed only

### Command Injection Protection

bd uses parameterized SQL queries to prevent SQL injection. However:
- Do not pass untrusted input directly to `bd` commands
- Issue IDs include hash, numeric, and hierarchical forms such as `bd-a3f8.1`;
  do not assume that only lowercase letters, digits, and hyphens are valid
- File paths are validated before reading/writing

### Dependency Security

The dependency graph includes:
- Go standard library
- Dolt (version-controlled SQL database)
- Cobra CLI framework

Go module requirements are recorded in `go.mod`, with checksums in `go.sum`;
`go mod verify` checks downloaded module integrity. Dependabot is configured
to propose dependency updates. Integrity verification is not a vulnerability
scan; follow the repository's native dependency and validation gates.

## Supported Versions

We provide security updates for:

| Version | Supported          |
| ------- | ------------------ |
| main    | :white_check_mark: |
| < 1.0   | :x:                |

For releases from 1.0 onward, the support policy is the latest major version
and one previous major version, subject to the pre-1.0 exclusion above.

## Best Practices

1. **Don't commit secrets** - Never put API keys, passwords, or credentials in issue descriptions
2. **Review before sharing** - Check issue content before sharing project details
3. **Use private repos** - If your issues contain proprietary information, use private git repositories
4. **Validate git hooks** - If using automated export/import hooks, review them for safety
5. **Regular updates** - Keep bd updated with your package manager, or re-run the install script from [docs/getting-started/installation.md](docs/getting-started/installation.md).

## Known Limitations

- bd is designed for **development/internal use**, not production secret management
- Issue data is stored in plain text in the Dolt database
- Local data is not encrypted by bd; protect the filesystem and remote
  storage. `bd serve` supports shared bearer tokens, but not per-user or
  per-issue authorization. Loopback is unauthenticated by default; binding
  beyond it requires a token file unless explicitly opting out with
  `--insecure-no-auth`. See the [serve runbook](engdocs/SERVE_RUNBOOK.md).
- Per-issue audit history and the optional
  [events journal](docs/reference/events-journal.md) exist, but they are not
  a tamper-proof security log. HTTP actor names are caller-asserted, and
  journal retention can remove old records.

For sensitive workflows, consider using bd only for non-sensitive task tracking.

## Security Updates

Security updates will be announced via:
- GitHub Security Advisories
- Release notes on GitHub
- Git commit messages (tagged with `[security]`)

Subscribe to the repository for notifications.
