# Fork operations

| Version | Date | Author | Change |
|---|---|---|---|
| 1.0 | 2026-11-28 | Marlon Costa <marlon.costa@datacosmos.com.br> | Record branch roles and the upstream mirror credential requirement. |
| 1.1 | 2026-11-28 | Marlon Costa <marlon.costa@datacosmos.com.br> | Distinguish mirror CI from integrated-fork evidence and identify release entrypoints. |
| 1.2 | 2026-11-28 | Marlon Costa <marlon.costa@datacosmos.com.br> | Document native post-merge owners, strict local census and capability-aware CI alerts. |
| 1.3 | 2026-11-28 | Marlon Costa <marlon.costa@datacosmos.com.br> | Align Bazel cache writers with the fork's default branch and require a successful core test before saving repository downloads. |
| 1.4 | 2026-11-29 | Marlon Costa <marlon.costa@datacosmos.com.br> | Expose the existing fork release publisher through the root Makefile. |
| 1.5 | 2026-12-13 | Marlon Costa <marlon.costa@datacosmos.com.br> | Keep full uncached runs on demand and consolidate CI on the fork. |

This runbook covers `marlon-costa-dc/beads`. The fork's development and
validation rules are in [AGENTS.md](../AGENTS.md) and
[TESTING.md](TESTING.md).

## Branch roles

| Branch | Role | Integration policy |
|---|---|---|
| `dc-use` | Default branch and fork integration lane | Feature branches start here and return through reviewed PRs, native checks, and a merge commit. |
| `main` | Mirror of `gastownhall/beads` `main` | Fast-forward only. Import upstream changes into `dc-use`; do not push fork customizations back into this mirror. |
| `legacy-main` | Historical fork integration head | Its content is already represented in `dc-use`; the remaining historical merge can be absorbed without restoring old files. |
| `wip/sweep-preserve/base-green-20261116-a4e84178` | Preserved work from the base repair lane | Already contained in `dc-use` through [PR #78](https://github.com/marlon-costa-dc/beads/pull/78). |
| `__dolt_remote_info__` | Metadata for this repository's Dolt remote | Independent root history; preserve separately from code branches. It references `refs/dolt/data`. |

The branch inventory above was checked on 2026-11-28. A future integration
must re-read the remote heads before acting. Do not use force pushes or
`--allow-unrelated-histories` to combine the Dolt metadata with source code.

## CI evidence belongs to its tested branch

The `main` mirror contains upstream workflow files exactly as fetched. Those
files may select upstream's private Blacksmith runners or remote-execution
services. The fork-specific runner guards and full-local lanes live on the
integration branch; a successful sync does not copy them into the mirror.
Do not modify `main` to repair such a CI mismatch: that would break its
fast-forward-only mirror contract.

Record the repository, head SHA, workflow run, job and conclusion for every
validation claim. An upstream or mirror result is not evidence for the
integrated fork, and a cancelled earlier head is not evidence for the current
one. [Required Check Topology](CI_REQUIRED_CHECK_TOPOLOGY.md#fork-local-execution)
defines the local lanes and the aggregate gate's treatment of failures,
cancellations and missing results.

On pushes to `dc-use`, `PR` and `PR Risk` run the platform complement,
while `Bazel` runs the Linux tiers in its own push workflow. The `PR`
workflow owns the fork's broad macOS and Windows-small suites both on PRs
and after integration; `Main` keeps its native jobs upstream-only, so it
does not duplicate these fork runs. `CI Gate / Required` explicitly reads
`TEST_MACOS` and `TEST_WINDOWS_SMALL` in this fork. Failure, cancellation,
missing results and unexpected skips are red; only the platform-off
merge-group scope accepts their planned skips. Full-local Dolt lanes also
enforce the runtime skip census and shard coverage.

### Optional checks and maintenance

Use **Actions → Nightly → Run workflow** on `dc-use` for a full Bazel run
with fresh test results. The fork runs this suite on demand. The required
PR and integration checks, the release path and the mirror sync retain
their triggers.

On `dc-use`, PR Risk already builds and runs the Nix package and checks
the flake. Dispatch `nix-build.yml` for the standalone build. The
upstream-only `Main` jobs have no work on this branch.

Stale-issue cleanup and the upstream app's flake update are manual here.
The fork has Issues disabled and the updater targets upstream's `main`.
The worker-environment workflows retain their upstream-only job guards.

### Bazel download caches

In the integrated configuration, `bazel-test` saves the Bazel repository
and binary caches only on pushes to `dc-use` in `marlon-costa-dc/beads`;
other repositories retain the `main` push writer. PRs, `pull_request_target`
and manual dispatches restore but never save these caches. The mirror's
upstream workflow remains unchanged: its `main` cache is in a separate
scope, unavailable to a PR whose base and default branch are `dc-use`.
See GitHub's [cache access restrictions](https://docs.github.com/en/actions/reference/workflows-and-actions/dependency-caching#restrictions-for-accessing-a-cache).

The repository cache holds content-addressed downloads that Bazel verifies
against their hashes. Saving it requires both successful setup and a
successful core test step, avoiding a new immutable entry after a failed
core fetch. This does not prove that every dependency of every lane is in
the entry. The separate Bazel/Bazelisk cache requires successful setup,
which verifies both binary pins; a later test failure does not invalidate
those checked bytes.

Cache key formulas and restore scopes remain unchanged. The repository key hashes
`.bazelversion`, `MODULE.bazel` and `MODULE.bazel.lock`; the binary key hashes
`.bazelversion` and the setup action itself, so editing that action naturally
changes the computed binary key. Existing entries are not overwritten.

The fork's default-branch cache must be warmed by an eligible post-merge
push: a successful PR does not populate it. A miss, an incomplete entry or
eviction still requires the original dependency download; caching does not
guarantee availability or replace native test evidence. No PR or artificial
cache-seeding workflow gains write access through this policy.

### Push CI alerts

`main-ci-alert.yml` reads the default branch's trusted script and reports
completed push workflows separately for `main` and `dc-use`. Every event
writes its repository, branch, SHA, workflow conclusion and run link to
Actions before any API request. Red reports include failed jobs when their
API request succeeds. Repository capability is explicit:

| `repository.has_issues` | Delivery and result |
|---|---|
| `true` | Publish or update `ci/<branch>-red`; successful delivery keeps the existing exit-zero alert behavior while the underlying CI remains red. |
| `false` | Publish the Actions report without issue or PR-comment APIs; a red event emits an error annotation and fails the alert job. |
| Missing, invalid, or an API error | Fail visibly; preserve the known event report and do not synthesize a successful delivery. |

The alert is not a substitute for either required aggregate or the native
push checks. A green report describes its triggering workflow, not an
unverified claim that every workflow passed. Both fork branches import
upstream history, so commit subject numbers never identify local PRs and
never cause candidate-PR comments. The upstream repository retains its
candidate notification policy. This behavior does not change repository
features, token permissions or credentials.

## Release procedures

[FORK.md](../FORK.md) defines the fork's `vX.Y.Z-dc.N` releases and
[fork-release.yml](../.github/workflows/fork-release.yml) verifies that a tag
belongs to `dc-use` before building and publishing its artifacts. The
upstream distribution procedure in [RELEASING.md](../RELEASING.md) targets
`gastownhall/beads`, its registries and its protected release tags; it is not
the fork's publishing procedure.

`make fork-release` delegates to the existing `scripts/fork/fork.sh release`
operation. That publisher owns upstream ancestry, version derivation and tag
publication; the release workflow builds and attests the artifacts before
publishing the draft. The Make entrypoint adds no release policy or bypass.

The current root Makefile has no focused-test verb. The
direct script commands documented for maintainers do not override the agent
entrypoint rule in [AGENTS.md](../AGENTS.md). Record a missing canonical verb
before attempting that operation; do not invent one or run the underlying
publisher directly.

## Why the upstream mirror needs a dedicated App

[upstream-sync.yml](../.github/workflows/upstream-sync.yml) mirrors the
upstream branch, including changes under `.github/workflows/`. The ordinary
workflow token's `contents: write` grant does not supply the GitHub App
`Workflows` repository permission needed for that push. GitHub documents
`Contents` for HTTP Git access and `Workflows` for changes to Actions files
in [Choosing permissions for Git access](https://docs.github.com/en/apps/creating-github-apps/registering-a-github-app/choosing-permissions-for-a-github-app#choosing-permissions-for-git-access).

The workflow requests an installation token restricted to this repository:

| Setting | Required value |
|---|---|
| Installation owner | `marlon-costa-dc` |
| Selected repository | `beads` only |
| Repository permissions | `Contents: Read and write`; `Workflows: Read and write` |
| Actions secret | `UPSTREAM_SYNC_APP_CLIENT_ID`: the App's **Client ID** |
| Actions secret | `UPSTREAM_SYNC_APP_PRIVATE_KEY`: the App's generated PEM private key |

The Client ID is distinct from the numeric App ID. The pinned
[create-github-app-token action inputs](https://github.com/actions/create-github-app-token/blob/bcd2ba49218906704ab6c1aa796996da409d3eb1/action.yml)
declare `client-id`, `permission-contents`, and `permission-workflows`.
The older `app-id` input is deprecated. No autofix credential or token
fallback is used.

## Provision the credential

1. In GitHub's developer settings, register a private GitHub App for the
   account that owns the fork. It needs the two repository permissions in
   the table; no organization, administration, or pull-request permission
   is required for this mirror workflow. Webhook delivery is not needed.
2. Install the App on `marlon-costa-dc`, selecting only the `beads`
   repository. If changing an existing App's permissions, approve the
   updated permissions for this installation too.
3. Generate a private key for the App. In the fork's **Settings → Secrets
   and variables → Actions**, create the two repository secrets above.
   Store the Client ID and PEM key in their respective fields. Do not put
   the key in a commit, PR body, issue, or workflow log.
4. After the updated workflow is present on `dc-use`, open **Actions → Sync
   upstream main → Run workflow** and select `dc-use` as the workflow ref.
   The workflow itself checks out and updates the separate `main` mirror.
5. Inspect the complete run. The credential preflight, token creation,
   fast-forward, push, and remote-head verification must all succeed.
   Record the run URL and mirrored SHA in the integration evidence.

Provisioning is an owner operation. This change **does not provision an
App, install it, create secrets, or prove that a usable credential exists**.
As of this version, the workflow has **not been validated remotely with
the new installation token**. An unset secret produces a clear failure
before the checkout; a misconfigured installation fails when minting or
using the token.

## Execution and verification

The workflow runs daily at 07:37 UTC and supports manual dispatch. Its
ordinary `GITHUB_TOKEN` has read-only contents access and is not persisted
by checkout. The fetch and fast-forward happen before the App token is
created. After token creation, only the inline Git authentication, push,
and remote-head comparison run; no script, action, or build from the
checked-out upstream tree is executed. The token action retains its
default end-of-job revocation.

The mirror update must satisfy both checks:

- After `git merge --ff-only FETCH_HEAD`, local `HEAD` equals the fetched
  upstream SHA.
- After the ordinary push to `refs/heads/main`, that remote ref equals the
  local `HEAD`.

A successful mirror run updates `main` only. Incorporating that code into
`dc-use` remains a separate PR with the fork's quality gates and review.
Do not describe a mirror run as proof that the integrated fork passes CI.

| Failure | Required action |
|---|---|
| Missing `UPSTREAM_SYNC_APP_*` secret | Complete credential provisioning; the workflow deliberately fails. |
| Token creation denied | Check the Client ID/key pair, installation owner, selected repository, and accepted App permissions. |
| Push refuses workflow changes | Confirm the installation has `Workflows: Read and write`, in addition to `Contents: Read and write`. |
| `merge --ff-only` refuses divergence | Inspect and preserve both histories; resolve the mirror policy before rerunning. Do not force the ref. |
| Remote head differs after push | Inspect concurrent branch activity and the run's captured SHAs before attempting another sync. |

Neither credential provisioning nor mirror repair changes branch
protections, CI requirements, release gates, or the integration branch.
