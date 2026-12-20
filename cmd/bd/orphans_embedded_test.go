//go:build cgo

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/steveyegge/beads/internal/storage/embeddeddolt"
)

// bdOrphans runs "bd orphans" with the given args and returns stdout.
func bdOrphans(t *testing.T, bd, dir string, args ...string) string {
	t.Helper()
	fullArgs := append([]string{"orphans"}, args...)
	cmd := exec.Command(bd, fullArgs...)
	cmd.Dir = dir
	cmd.Env = bdEnv(dir)
	stdout, stderr, err := runCommandBuffers(t, cmd)
	if err != nil {
		t.Fatalf("bd orphans %s failed: %v\nstdout:\n%s\nstderr:\n%s", strings.Join(args, " "), err, stdout.String(), stderr.String())
	}
	return stdout.String()
}

func assertOrphanCandidates(t *testing.T, out string, want []string) map[string]orphanIssueOutput {
	t.Helper()
	var rows []orphanIssueOutput
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatalf("decode orphans: %v\n%s", err, out)
	}
	got := make(map[string]orphanIssueOutput, len(rows))
	for _, row := range rows {
		if _, duplicate := got[row.IssueID]; duplicate {
			t.Fatalf("duplicate orphan %s: %s", row.IssueID, out)
		}
		got[row.IssueID] = row
	}
	if len(got) != len(want) {
		t.Fatalf("orphans = %v, want exactly %v", got, want)
	}
	for _, id := range want {
		if _, ok := got[id]; !ok {
			t.Fatalf("orphan %s missing: %v", id, got)
		}
	}
	return got
}

func TestEmbeddedOrphans(t *testing.T) {
	if os.Getenv("BEADS_TEST_EMBEDDED_DOLT") != "1" {
		t.Skip("set BEADS_TEST_EMBEDDED_DOLT=1 to run embedded dolt integration tests")
	}
	t.Parallel()

	bd := buildEmbeddedBD(t)
	dir, beadsDir, _ := bdInit(t, bd, "--prefix", "or")

	// Create some issues so the db isn't empty
	bdCreate(t, bd, dir, "Orphans test issue 1", "--type", "task")
	bdCreate(t, bd, dir, "Orphans test issue 2", "--type", "task")

	// ===== Default =====

	t.Run("orphans_default", func(t *testing.T) {
		out := bdOrphans(t, bd, dir)
		// On a clean db, should report no orphans or empty output
		_ = out
	})

	// ===== --json =====

	t.Run("orphans_json", func(t *testing.T) {
		out := bdOrphans(t, bd, dir, "--json")
		s := strings.TrimSpace(out)
		// orphans --json may return "null", "[]", or a JSON array/object
		if !json.Valid([]byte(s)) {
			t.Errorf("invalid JSON in orphans --json output: %s", s[:min(200, len(s))])
		}
	})

	// ===== --details =====

	t.Run("orphans_details", func(t *testing.T) {
		out := bdOrphans(t, bd, dir, "--details")
		_ = out // Should succeed without crashing
	})

	// ===== --label =====

	t.Run("orphans_label", func(t *testing.T) {
		// --label with a label that matches no issues should return no orphans
		out := bdOrphans(t, bd, dir, "--label", "nonexistent-label-xyz")
		_ = out // Should succeed without crashing
	})

	t.Run("orphans_label_json", func(t *testing.T) {
		out := bdOrphans(t, bd, dir, "--label", "nonexistent-label-xyz", "--json")
		s := strings.TrimSpace(out)
		if !json.Valid([]byte(s)) {
			t.Errorf("invalid JSON with --label --json: %s", s[:min(200, len(s))])
		}
	})

	t.Run("orphans_label_any", func(t *testing.T) {
		out := bdOrphans(t, bd, dir, "--label-any", "nonexistent-label-xyz")
		_ = out // Should succeed without crashing
	})

	t.Run("candidate_selection", func(t *testing.T) {
		open := bdCreate(t, bd, dir, "Open candidate", "--labels", "shared,alpha")
		progress := bdCreate(t, bd, dir, "In-progress candidate", "--status", "in_progress", "--labels", "shared,beta")
		blocked := bdCreate(t, bd, dir, "Blocked control", "--status", "blocked", "--labels", "shared,alpha")
		parent := bdCreate(t, bd, dir, "Parent", "--type", "epic")
		child := bdCreate(t, bd, dir, "Durable child", "--status", "in_progress")
		wispChild := bdCreate(t, bd, dir, "Wisp child", "--ephemeral", "--status", "in_progress")
		missing := bdCreate(t, bd, dir, "Missing parent target")
		missingWisp := bdCreate(t, bd, dir, "Missing wisp parent target", "--ephemeral")
		collision := bdCreate(t, bd, dir, "Stale durable copy", "--status", "in_progress")
		bdDep(t, bd, dir, "add", child.ID, parent.ID, "--type", "parent-child")
		bdDep(t, bd, dir, "add", wispChild.ID, parent.ID, "--type", "parent-child")
		bdDep(t, bd, dir, "add", missing.ID, "other-missing", "--type", "parent-child")
		bdDep(t, bd, dir, "add", missingWisp.ID, "other-missing", "--type", "parent-child")

		// Replication can leave an ID in both planes. The wisp is canonical,
		// but a parent edge in dependencies must still exclude that candidate.
		db, cleanup, err := embeddeddolt.OpenSQL(t.Context(), filepath.Join(beadsDir, "embeddeddolt"), "or", "main")
		if err != nil {
			t.Fatalf("open collision fixture: %v", err)
		}
		_, seedErr := db.ExecContext(t.Context(),
			"INSERT INTO wisps (id, title, status, ephemeral) VALUES (?, 'Canonical wisp', 'open', TRUE), (?, 'Canonical child wisp', 'open', TRUE)",
			collision.ID, child.ID)
		closeErr := cleanup()
		if seedErr != nil || closeErr != nil {
			t.Fatalf("collision fixture: seed=%v close=%v", seedErr, closeErr)
		}

		ids := []string{open.ID, progress.ID, blocked.ID, child.ID, wispChild.ID, missing.ID, missingWisp.ID, collision.ID}
		commit := gitCommand("commit", "--allow-empty", "-m", "implemented ("+strings.Join(ids, ") (")+")")
		commit.Dir = dir
		if out, err := commit.CombinedOutput(); err != nil {
			t.Fatalf("git commit: %v\n%s", err, out)
		}

		// The legacy metadata reader omits edges whose target has no local row.
		wantAll := []string{open.ID, progress.ID, missing.ID, missingWisp.ID, collision.ID}
		for _, tc := range []struct {
			name string
			args []string
			want []string
		}{
			{"all", nil, wantAll},
			{"labels_all", []string{"--label", "shared,alpha"}, []string{open.ID}},
			{"labels_any", []string{"--label-any", "alpha,beta"}, []string{open.ID, progress.ID}},
			{"labels_combined", []string{"--label", "shared", "--label-any", "beta,absent"}, []string{progress.ID}},
			{"labels_no_match", []string{"--label", "absent"}, nil},
		} {
			t.Run(tc.name, func(t *testing.T) {
				got := assertOrphanCandidates(t, bdOrphans(t, bd, dir, append([]string{"--json"}, tc.args...)...), tc.want)
				if tc.name == "all" {
					if got[open.ID].Status != "open" || got[progress.ID].Status != "in_progress" {
						t.Fatalf("candidate statuses changed: %v", got)
					}
					if got[collision.ID].Title != "Canonical wisp" || got[collision.ID].Status != "open" {
						t.Fatalf("canonical wisp was not retained: %+v", got[collision.ID])
					}
				}
			})
		}
		t.Run("text_order", func(t *testing.T) {
			out := bdOrphans(t, bd, dir)
			ordered := slices.Clone(wantAll)
			slices.Sort(ordered)
			last := -1
			for _, id := range ordered {
				at := strings.Index(out, id)
				if at <= last {
					t.Fatalf("text is not ordered by issue ID: %s", out)
				}
				last = at
			}
		})
	})
}

// TestEmbeddedOrphansConcurrent exercises orphans concurrently.
func TestEmbeddedOrphansConcurrent(t *testing.T) {
	if os.Getenv("BEADS_TEST_EMBEDDED_DOLT") != "1" {
		t.Skip("set BEADS_TEST_EMBEDDED_DOLT=1 to run embedded dolt integration tests")
	}
	t.Parallel()

	bd := buildEmbeddedBD(t)
	dir, _, _ := bdInit(t, bd, "--prefix", "ox")

	bdCreate(t, bd, dir, "Orphans concurrent issue", "--type", "task")

	const numWorkers = 8
	type workerResult struct {
		worker int
		err    error
	}
	results := make([]workerResult, numWorkers)
	var wg sync.WaitGroup
	wg.Add(numWorkers)

	for w := 0; w < numWorkers; w++ {
		go func(worker int) {
			defer wg.Done()
			r := workerResult{worker: worker}
			cmd := exec.Command(bd, "orphans")
			cmd.Dir = dir
			cmd.Env = bdEnv(dir)
			out, err := cmd.CombinedOutput()
			if err != nil {
				r.err = fmt.Errorf("orphans (worker %d): %v\n%s", worker, err, out)
			}
			results[worker] = r
		}(w)
	}
	wg.Wait()
	for _, r := range results {
		if r.err != nil && !strings.Contains(r.err.Error(), "one writer at a time") {
			t.Errorf("worker %d failed: %v", r.worker, r.err)
		}
	}
}
