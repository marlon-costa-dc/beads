#!/usr/bin/env bash
# main-ci-alert.sh: surface red push CI (.github/workflows/main-ci-alert.yml;
# engdocs/CI_REQUIRED_CHECK_TOPOLOGY.md, "Merge Queue").
#
# A merge group runs the fast set only: the Windows, macOS and Nix jobs and
# the Dolt-tier Bazel lanes first run on main's push, after the merge
# (pr.yml's and pr-risk.yml's push runs, bazel.yml's own push run). The queue
# lands a batch of entries as one push of its last entry, so one push run can
# cover several PRs. This runs once per completed push run on main of a
# tracked workflow. The known fork also tracks its dc-use integration branch;
# both branches import upstream history, whose subjects cannot identify local
# PRs. Subject-based candidate notifications belong to gastownhall/beads only.
# Every event is reported to Actions before any API call. ISSUES_ENABLED must
# be the event repository's JSON boolean, never a guessed capability. With
# Issues disabled, red reports emit an error and exit nonzero. With Issues
# enabled, successful delivery retains the upstream exit-zero behavior: the
# underlying CI run remains red. API errors fail in either mode.
#
# With Issues enabled:
#
#   failure, timed_out, startup_failure
#       open the ci/main-red issue with the workflow, the run, the head
#       commit, the candidate PRs and the failed jobs; while one is open,
#       comment on it instead (one issue at a time). The candidates are every
#       PR a squash subject ("... (#N)") names between this workflow's
#       previous decided push run's head and this run's head (the head
#       commit's alone when there is no earlier run or the range exceeds
#       the bounded fast-forward comparison). Comment on each
#       candidate too, but only when this turns the workflow red (its
#       previous decided push run was green, or there is none) and is the
#       run's first attempt: a later red of the same workflow, or a re-run
#       that went red again, updates the issue alone. A green push run of
#       the workflow newer than this one (each push keys its own concurrency
#       group, so they finish out of order) makes this red stale: it
#       notifies nobody and reports on an open issue only. API errors leave
#       the known event report in Actions and fail without inventing metadata.
#   success
#       with the issue open: comment when this workflow's previous decided
#       push run was red, listing what is still red, and close the issue
#       once no tracked workflow's latest decided push run on main is red
#       or unknown.
#   anything else (cancelled, skipped, ...)
#       nothing: it says nothing about the tree.
#
# A decided run is one that succeeded or went red: a cancelled run (main.yml
# cancels its older runs) is passed over, page after page. This run counts as
# its workflow's latest unless the runs API lists a newer one. The runs API
# lists a workflow's newest 1000 push runs: a workflow none of them decided is
# unknown.
#
# Env: GITHUB_REPOSITORY, GITHUB_STEP_SUMMARY, HEAD_BRANCH, ISSUES_ENABLED;
# GH_TOKEN (issues: write, pull-requests: write,
# actions: read, contents: read); the triggering run's WORKFLOW_NAME, RUN_ID,
# RUN_URL, RUN_CREATED_AT, RUN_ATTEMPT, CONCLUSION, HEAD_SHA and
# HEAD_COMMIT_MESSAGE.

set -euo pipefail
export LC_ALL=C

repo=${GITHUB_REPOSITORY:?GITHUB_REPOSITORY is unset}
summary=${GITHUB_STEP_SUMMARY:?GITHUB_STEP_SUMMARY is unset}
{
	printf '## Push CI report\n\n'
	printf '**%s** concluded **%s** on %s, branch **%s**, at %s: %s\n\n' \
		"${WORKFLOW_NAME:-unknown}" "${CONCLUSION:-unknown}" "$repo" "${HEAD_BRANCH:-unknown}" "${HEAD_SHA:-unknown}" "${RUN_URL:-unknown}"
	printf 'Repository Issues capability: %s.\n\n' "${ISSUES_ENABLED:-unknown}"
} >>"$summary"
branch=${HEAD_BRANCH:-}
if [[ "$branch" != main && !( "$repo" == marlon-costa-dc/beads && "$branch" == dc-use ) ]]; then
	echo "::error::main-ci-alert.sh: untracked integration branch '$branch' for $repo"
	exit 1
fi
case "${ISSUES_ENABLED:-}" in
	true | false) issues_enabled=$ISSUES_ENABLED ;;
	*)
		echo "::error::main-ci-alert.sh: ISSUES_ENABLED must be repository.has_issues as a JSON boolean"
		exit 1
		;;
esac
label="ci/$branch-red"
title="CI is red on $branch"
subject_candidates=false
if [[ "$repo" == gastownhall/beads ]]; then
	subject_candidates=true
fi
mirror=false
if [[ "$repo" == marlon-costa-dc/beads && "$branch" == main ]]; then
	mirror=true
fi

# The tracked workflows, by the name workflow_run matches, and their files
# (main-ci-alert.yml's workflow_run list names the same four).
names=("PR" "PR Risk" "Bazel" "Main")
files=(pr.yml pr-risk.yml bazel.yml main.yml)
tracked=$(printf '%s, ' "${names[@]}")
tracked=${tracked%, }

workflow=${WORKFLOW_NAME:?WORKFLOW_NAME is unset}
file=
for i in "${!names[@]}"; do
	if [[ "${names[$i]}" == "$workflow" ]]; then
		file=${files[$i]}
	fi
done
[[ -n "$file" ]] || {
	echo "::error::main-ci-alert.sh: '$workflow' is not a tracked workflow ($tracked)"
	exit 1
}
[[ "${RUN_ID:-}" =~ ^[0-9]+$ ]] || {
	echo "::error::main-ci-alert.sh: RUN_ID '${RUN_ID:-}' is not a run id"
	exit 1
}
[[ "${RUN_CREATED_AT:-}" =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$ ]] || {
	echo "::error::main-ci-alert.sh: RUN_CREATED_AT '${RUN_CREATED_AT:-}' is not a UTC timestamp"
	exit 1
}
[[ "${RUN_ATTEMPT:-}" =~ ^[1-9][0-9]*$ ]] || {
	echo "::error::main-ci-alert.sh: RUN_ATTEMPT '${RUN_ATTEMPT:-}' is not a run attempt"
	exit 1
}
run_url=${RUN_URL:?RUN_URL is unset}
sha=${HEAD_SHA:?HEAD_SHA is unset}
conclusion=${CONCLUSION:?CONCLUSION is unset}

is_red() {
	case "$1" in
		failure | timed_out | startup_failure) return 0 ;;
	esac
	return 1
}

# previous_run RUNS: the newest run of decided_runs' RUNS created before this
# one, as "conclusion head_sha html_url"; nothing when there is none.
previous_run() {
	local created run_conclusion run_sha run_url
	while read -r created run_conclusion run_sha run_url; do
		if [[ -n "$created" && "$created" < "$RUN_CREATED_AT" ]]; then
			printf '%s %s %s\n' "$run_conclusion" "$run_sha" "$run_url"
			return
		fi
	done <<<"$1"
}

# newer_green RUNS: the html_url of the newest green run of decided_runs'
# RUNS created after this one; nothing when there is none.
newer_green() {
	local created run_conclusion run_sha run_url
	while read -r created run_conclusion run_sha run_url; do
		if [[ "$created" > "$RUN_CREATED_AT" && "$run_conclusion" == success ]]; then
			printf '%s\n' "$run_url"
			return
		fi
	done <<<"$1"
}

# decided_runs FILE: set runs to the workflow's decided push runs on branch,
# newest first, one "created_at conclusion head_sha html_url" line each, and
# runs_listed to how far back they reach: "before" to the newest one created
# before this run, "all" when the workflow has no such run, "cut" when the
# runs API's window ended first (a filtered list stops at the newest 1000
# runs: 10 pages of 100). Cancelled runs can fill whole pages, so it reads
# page after page until one of those. Call directly so set -e and pipefail
# preserve API and decoding failures instead of using partial metadata.
decided_runs() {
	local page listed count
	runs=
	runs_listed="cut"
	for ((page = 1; page <= 10; page++)); do
		# The page's run count, then its decided runs.
		listed=$(gh api "repos/$repo/actions/workflows/$1/runs?branch=$branch&event=push&status=completed&per_page=100&page=$page&exclude_pull_requests=true" |
			jq -r 'if (.workflow_runs | type) != "array" then error("workflow_runs is not an array") else
				(.workflow_runs | length), (.workflow_runs[]
				| select(.conclusion == "success" or .conclusion == "failure" or .conclusion == "timed_out" or .conclusion == "startup_failure")
				| "\(.created_at) \(.conclusion) \(.head_sha) \(.html_url)") end')
		count=${listed%%$'\n'*}
		[[ "$count" =~ ^[0-9]+$ ]] || return 1
		if [[ "$listed" == *$'\n'* ]]; then
			runs+=${runs:+$'\n'}${listed#*$'\n'}
		fi
		if [[ -n "$(previous_run "$runs")" ]]; then
			runs_listed="before"
			return 0
		fi
		if ((count < 100)); then
			runs_listed="all"
			return 0
		fi
	done
}

open_issue() {
	gh issue list --repo "$repo" --label "$label" --state open --json number --jq '.[0].number // empty'
}

case "$conclusion" in
	failure | timed_out | startup_failure | success) ;;
	*)
		echo "$workflow concluded $conclusion on $branch at $sha: no decided tree result"
		exit 0
		;;
esac

body=$(mktemp)
trap 'rm -f "$body"' EXIT
issue=
if [[ "$issues_enabled" == true ]]; then
	issue=$(open_issue)
fi

if [[ "$conclusion" != success ]]; then
	# The head commit's subject, inert in Markdown: an inline code span, so
	# it can neither mention anyone nor format; backticks would end the span.
	subject=${HEAD_COMMIT_MESSAGE-}
	subject=${subject%%$'\n'*}
	subject=${subject//\`/\'}
	head_pr=
	if [[ "$subject_candidates" == true && "$subject" =~ \(#([0-9]+)\)$ ]]; then
		head_pr=${BASH_REMATCH[1]}
	fi
	decided_runs "$file"
	if [[ "$runs_listed" == cut ]]; then
		echo "::warning::main-ci-alert.sh: none of the runs API's newest 1000 push runs of $workflow on $branch is a decided run before this one; the candidate range is unavailable"
	fi
	read -r prev_conclusion prev_sha prev_url <<<"$(previous_run "$runs")" || true
	# A green push run of this workflow newer than this one (push runs
	# overlap, each push keying its own concurrency group, and finish out of
	# order) means main went green after this run's head: this red is stale,
	# so it notifies nobody and reports on an open issue only. A newer red
	# run does not stand in for this one: when it decided after this run, its
	# alert took this run as its previous one and notified nobody.
	newer=$(newer_green "$runs")
	if [[ -n "$newer" && -z "$issue" && "$issues_enabled" == true ]]; then
		echo "$workflow is $conclusion on $branch at $sha, but a newer push run of it is green ($newer): nothing to report" | tee -a "$summary"
		exit 0
	fi
	# The candidates: every PR the push range names, oldest first, from this
	# workflow's previous decided push run's head to this run's (a batch
	# lands as one push; earlier runs that were cancelled or are still
	# running widen the range). The head commit's alone when there is no
	# such run, or the range is not a fast-forward, or is
	# longer than one page of the compare API (100 commits).
	prs=()
	range="the head commit's alone: no earlier decided push run of $workflow to compare with"
	if [[ "$subject_candidates" != true ]]; then
		range="fork history: commit subjects are not mapped to local PRs"
	else
		if [[ -n "$head_pr" ]]; then
			prs=("$head_pr")
		fi
		if [[ "${prev_sha:-}" =~ ^[0-9a-f]{40}$ ]]; then
			compare=$(gh api "repos/$repo/compare/$prev_sha...$sha?per_page=100")
			bounded=$(jq -r 'if (.status | type) != "string" or (.total_commits | type) != "number" or (.commits | type) != "array" then error("invalid compare metadata") elif .status == "ahead" and .total_commits <= 100 then "true" else "false" end' <<<"$compare")
			if [[ "$bounded" == true ]]; then
				candidates=$(jq -r '[.commits[].commit.message | split("\n")[0] | capture("\\(#(?<n>[0-9]+)\\)$").n]
					| reduce .[] as $n ([]; if index([$n]) then . else . + [$n] end) | .[]' <<<"$compare")
				prs=()
				while IFS= read -r pr; do
					if [[ -n "$pr" ]]; then prs+=("$pr"); fi
				done <<<"$candidates"
				range="every PR in https://github.com/$repo/compare/${prev_sha:0:12}...${sha:0:12}, since $workflow's previous decided push run on $branch: $prev_url"
			else
				range="the head commit's alone: the compare range is not a fast-forward of at most 100 commits"
			fi
		fi
	fi
	candidates=
	if ((${#prs[@]} > 0)); then
		candidates=$(printf '#%s, ' "${prs[@]}")
		candidates=${candidates%, }
	fi
	# Notify the candidates only when this turns the workflow red (and no
	# newer push run is green), on the run's first attempt (a re-run that
	# went red again reached them, or was kept from them, the first time),
	# and at most the newest ten of them (a range that long means earlier
	# runs never decided; the issue lists them all).
	notify=true
	quiet=
	if [[ -n "$newer" ]]; then
		notify=false
		quiet="A newer push run of $workflow is green already ($newer), so the candidates were not notified."
	elif [[ -n "${prev_conclusion:-}" && "$prev_conclusion" != success ]]; then
		notify=false
		quiet="$workflow was already red on $branch before this push ($prev_url), so the candidates were not notified."
	elif ((RUN_ATTEMPT > 1)); then
		notify=false
		quiet="This is attempt $RUN_ATTEMPT of this run, so the candidates were not notified again."
	fi
	notified=(${prs[@]+"${prs[@]}"})
	if ((${#notified[@]} > 10)); then
		notified=("${notified[@]: -10}")
	fi
	jobs=$(gh api --paginate "repos/$repo/actions/runs/$RUN_ID/jobs?per_page=100" |
		jq -r 'if (.jobs | type) != "array" then error("jobs is not an array") else .jobs[] | select(.conclusion == "failure" or .conclusion == "timed_out" or .conclusion == "cancelled") | "- [\(.name)](\(.html_url)): \(.conclusion)" end')
	{
		printf '**%s** is %s on %s at %s: %s\n\n' "$workflow" "$conclusion" "$branch" "$sha" "$run_url"
		# shellcheck disable=SC2016 # Markdown backticks, not a command
		printf 'Head commit: `%s`\n' "$subject"
		if [[ "$subject_candidates" != true ]]; then
			printf 'Candidates: not mapped (%s).\n' "$range"
		elif [[ -n "$candidates" ]]; then
			printf 'Candidates: %s (%s)\n' "$candidates" "$range"
		else
			printf 'Candidates: none, no PR number in the pushed commits'"'"' subjects (%s; a direct push?)\n' "$range"
		fi
		if [[ "$notify" != true ]]; then
			printf '%s\n' "$quiet"
		elif ((${#notified[@]} < ${#prs[@]})); then
			printf 'Candidate notification is limited to the newest %s of them.\n' "${#notified[@]}"
		fi
		printf '\n'
		if [[ -n "$jobs" ]]; then
			printf 'Failed jobs:\n%s\n' "$jobs"
		else
			printf 'Failed jobs: none listed (no job ran: a startup failure, or the run was cut short).\n'
		fi
		if [[ "$mirror" == true ]]; then
			printf '\nThis branch mirrors gastownhall/beads/main. Its CI does not replace dc-use integration checks; repair the integration branch without rewriting the mirror.\n'
		elif [[ "$branch" == dc-use ]]; then
			printf '\nThis is the fork integration branch. PR and Bazel push runs validate the merged head. Fix forward or revert the integration change.\n'
		elif [[ -z "$issue" ]]; then
			printf '\nThe merge queue tested these PRs on the fast set only; the push runs are the first run of the rest (Windows, macOS, Nix, the Dolt-tier Bazel lanes) on the pushed tree. Fix forward or revert. Later reds comment here, and the issue closes itself once no tracked workflow'"'"'s latest push run on main (%s) is red (engdocs/CI_REQUIRED_CHECK_TOPOLOGY.md, "Merge Queue").\n' "$tracked"
		fi
	} >"$body"
	cat "$body" >>"$summary"
	if [[ "$issues_enabled" == false ]]; then
		printf '\nIssues is disabled. This Actions report is the alert; no issue or PR comment was published.\n' >>"$summary"
		echo "::error::main-ci-alert.sh: $workflow is $conclusion on $branch at $sha; Issues is disabled, see the Actions report and $run_url"
		exit 1
	fi
	if [[ -n "$issue" ]]; then
		gh issue comment "$issue" --repo "$repo" --body-file "$body"
	else
		# The label may not exist yet; an existing one is left as it is.
		labels=$(gh label list --repo "$repo" --search "$label" --limit 100 --json name)
		label_exists=$(jq -r --arg label "$label" 'if type != "array" then error("labels is not an array") else any(.[]; .name == $label) end' <<<"$labels")
		if [[ "$label_exists" == false ]]; then
			gh label create "$label" --repo "$repo" --color b60205 \
				--description "A push run on $branch is red (main-ci-alert.yml)"
		fi
		url=$(gh issue create --repo "$repo" --title "$title" --label "$label" --body-file "$body")
		issue=${url##*/}
	fi
	echo "$workflow is $conclusion on $branch at $sha: reported on #$issue (candidates: ${candidates:-none}; notified: $notify)"
	if [[ "$notify" == true && -n "$candidates" ]]; then
		printf 'A push to %s that includes this PR is %s in **%s** at %s: %s\n\nCandidates: %s. Tracked in #%s.\n' \
			"$branch" "$conclusion" "$workflow" "$sha" "$run_url" "$candidates" "$issue" >"$body"
		for pr in "${notified[@]}"; do
			gh pr comment "$pr" --repo "$repo" --body-file "$body"
		done
	fi
	exit 0
fi

# success
if [[ -z "$issue" ]]; then
	if [[ "$issues_enabled" == false ]]; then
		echo "$workflow is green on $branch at $sha; reported in Actions (Issues enabled: false)" | tee -a "$summary"
	else
		echo "$workflow is green on $branch at $sha; no $label issue is open" | tee -a "$summary"
	fi
	exit 0
fi
# This workflow's previous decided run, and every tracked workflow's latest
# (this run when the API lists nothing newer of its workflow). A runs API
# error ends the script and leaves the issue open. A workflow with no
# decided run in the runs API's window is unknown, not green: it keeps the
# issue open too.
previous=
red=()
unknown=()
for i in "${!names[@]}"; do
	decided_runs "${files[$i]}"
	if [[ "${names[$i]}" == "$workflow" ]]; then
		read -r previous _ <<<"$(previous_run "$runs")" || true
	fi
	read -r created latest_conclusion _ latest_url <<<"${runs%%$'\n'*}" || true
	if [[ "${names[$i]}" == "$workflow" && ! "${created:-}" > "$RUN_CREATED_AT" ]]; then
		continue
	fi
	if is_red "${latest_conclusion:-}"; then
		red+=("${names[$i]} ($latest_url)")
	elif [[ -z "$runs" && "$runs_listed" == cut ]]; then
		unknown+=("${names[$i]}")
	fi
done
printf '\nLatest decided runs on %s: red %s; not known %s.\n' "$branch" "${red[*]:-none}" "${unknown[*]:-none}" >>"$summary"
if is_red "${previous:-}"; then
	{
		printf '**%s** is green again on %s at %s: %s\n' "$workflow" "$branch" "$sha" "$run_url"
		if ((${#red[@]} > 0)); then
			still=$(printf '%s, ' "${red[@]}")
			printf '\nStill red: %s\n' "${still%, }"
		fi
		if ((${#unknown[@]} > 0)); then
			still=$(printf '%s, ' "${unknown[@]}")
			printf '\nNot known: %s (no decided push run on %s among the newest 1000 the runs API lists)\n' "${still%, }" "$branch"
		fi
	} >"$body"
	cat "$body" >>"$summary"
	gh issue comment "$issue" --repo "$repo" --body-file "$body"
fi
if ((${#red[@]} == 0 && ${#unknown[@]} == 0)); then
	gh issue close "$issue" --repo "$repo" --comment "No tracked workflow's latest push run on $branch ($tracked) is red: closing. $workflow is green at $sha: $run_url"
	echo "closed #$issue"
else
	echo "#$issue stays open: red ${red[*]:-none}; not known ${unknown[*]:-none}"
fi
