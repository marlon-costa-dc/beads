#!/usr/bin/env bash
# Copyright 2026 Datacosmos.
# SPDX-License-Identifier: MIT

# Capture the native command-golden renderer's complete output for review.
# This artifact has no privileged autofix consumer. Drift still fails CI.
set -euo pipefail
export LC_ALL=C

out="${1:?usage: command-goldens-artifact.sh <out-dir>}"
mkdir -p "$out"
{
    echo "repository=$GITHUB_REPOSITORY"
    echo "run_id=$GITHUB_RUN_ID"
    echo "run_attempt=$GITHUB_RUN_ATTEMPT"
    echo "checkout_sha=$(git rev-parse HEAD)"
    echo "checkout_tree=$(git rev-parse HEAD^{tree})"
    echo "pr=${PR_NUMBER:-}"
    echo "head_sha=${PR_HEAD_SHA:-}"
    echo "base_sha=${PR_BASE_SHA:-}"
} > "$out/source.txt"

# Keep the temporary index beside the checkout's index, on the same
# filesystem, and leave the real index untouched throughout both snapshots.
index="$(mktemp "$(git rev-parse --git-path index).command-goldens.XXXXXX")"
trap 'rm -f "$index"' EXIT
cp "$(git rev-parse --git-path index)" "$index"
GIT_INDEX_FILE="$index" git read-tree HEAD
GIT_INDEX_FILE="$index" git add -A -- .
input_tree="$(GIT_INDEX_FILE="$index" git write-tree)"
echo "input_tree=$input_tree" >> "$out/source.txt"
git status --porcelain --untracked-files=all > "$out/input-status.txt"
GIT_INDEX_FILE="$index" git diff --cached --binary --full-index --no-renames HEAD -- > "$out/input-diff.patch"

status=0
make command-goldens-regen 2>&1 | tee "$out/generator.log" || status=$?
echo "$status" > "$out/generator-exit-code.txt"

GIT_INDEX_FILE="$index" git read-tree HEAD
GIT_INDEX_FILE="$index" git add -A -- .
output_tree="$(GIT_INDEX_FILE="$index" git write-tree)"
echo "output_tree=$output_tree" >> "$out/source.txt"
git status --porcelain --untracked-files=all > "$out/output-status.txt"
GIT_INDEX_FILE="$index" git diff --cached --binary --full-index --no-renames HEAD -- > "$out/output-diff.patch"
git diff --name-status --no-renames "$input_tree" "$output_tree" > "$out/generation-paths.txt"
git diff --name-only -z --no-renames "$input_tree" "$output_tree" > "$out/generation-paths.zlist"

if [ "$status" -ne 0 ]; then
    exit "$status"
fi
for test in TestCommandTreeGolden TestCommandHelpGolden; do
    if ! grep -Eq "^--- PASS: $test \\(" "$out/generator.log"; then
        echo "::error::the native renderer did not report PASS for $test" >&2
        exit 1
    fi
done
if grep -Eq '^[[:space:]]*--- SKIP: TestCommand(Tree|Help)Golden(/|[[:space:]])' "$out/generator.log"; then
    echo "::error::a command-golden renderer or subtest skipped" >&2
    exit 1
fi

while IFS= read -r -d '' path; do
    case "$path" in
        cmd/bd/testdata/command_tree/tree.golden) ;;
        *)
            if ! [[ "$path" =~ ^cmd/bd/testdata/command_tree/help/[A-Za-z0-9_-]+\.golden$ ]]; then
                echo "native command generation changed an unexpected path: $path" >&2
                exit 1
            fi
            ;;
    esac
done < "$out/generation-paths.zlist"

# The selected patch excludes BUILD drift captured in input-diff.patch.
GIT_INDEX_FILE="$index" git diff --cached --binary --full-index --no-renames -- cmd/bd/testdata/command_tree > "$out/command-goldens.patch"
GIT_INDEX_FILE="$index" git diff --cached --raw --no-abbrev --no-renames -- cmd/bd/testdata/command_tree > "$out/changes.raw"
GIT_INDEX_FILE="$index" git ls-files --stage -- cmd/bd/testdata/command_tree > "$out/generated-blobs.txt"
GIT_INDEX_FILE="$index" git ls-files -z -- cmd/bd/testdata/command_tree > "$out/generated-files.zlist"
mkdir -p "$out/files"
while IFS= read -r -d '' path; do
    case "$path" in
        cmd/bd/testdata/command_tree/tree.golden) ;;
        *)
            if ! [[ "$path" =~ ^cmd/bd/testdata/command_tree/help/[A-Za-z0-9_-]+\.golden$ ]]; then
                echo "unexpected command-golden output: $path" >&2
                exit 1
            fi
            ;;
    esac
    if [ ! -f "$path" ] || [ -L "$path" ]; then
        echo "command-golden output is not a regular file: $path" >&2
        exit 1
    fi
    cp --parents -- "$path" "$out/files/"
done < "$out/generated-files.zlist"
(
    cd "$out"
    find . -type f ! -name SHA256SUMS -print0 | sort -z | xargs -0 sha256sum
) > "$out/SHA256SUMS"

if [ -s "$out/command-goldens.patch" ]; then
    echo "::error title=Command goldens out of sync::run 'make command-goldens-regen' and review the generated diff"
    exit 1
fi
