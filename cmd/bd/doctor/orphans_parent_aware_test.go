package doctor

import (
	"context"
	"errors"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/steveyegge/beads/internal/types"
)

// mockOrphanProvider implements types.IssueProvider for orphan-detection tests.
type mockOrphanProvider struct {
	issues             []*types.Issue
	parented           map[string]bool
	parentedCandidates []*types.Issue
	observe            func(string, context.Context)
	prefix             func(context.Context) (string, error)
}

func (m *mockOrphanProvider) GetOpenIssues(ctx context.Context) ([]*types.Issue, error) {
	if m.observe != nil {
		m.observe("open", ctx)
	}
	return m.issues, nil
}

func (m *mockOrphanProvider) GetParentedOpenIssueIDs(ctx context.Context, issues []*types.Issue) (map[string]bool, error) {
	m.parentedCandidates = issues
	if m.observe != nil {
		m.observe("parented", ctx)
	}
	return m.parented, nil
}

func (m *mockOrphanProvider) GetIssuePrefix(ctx context.Context) (string, error) {
	if m.observe != nil {
		m.observe("prefix", ctx)
	}
	if m.prefix != nil {
		return m.prefix(ctx)
	}
	return "bd", nil
}

// TestFindOrphanedIssues_ExcludesParentedIssues proves the parent-aware
// contract: an open issue referenced in a commit message is only an orphan
// candidate when it has no parent — a parent-child edge means the issue is
// governed by its parent, never orphaned.
func TestFindOrphanedIssues_ExcludesParentedIssues(t *testing.T) {
	dir := setupGitRepo(t)

	commit := exec.Command(
		"git",
		"-c", "user.email=bd@test.local",
		"-c", "user.name=bd",
		"commit", "--allow-empty", "-m",
		"(bd-1) unparented work still open, (bd-2) governed by its parent",
	)
	commit.Dir = dir
	if out, err := commit.CombinedOutput(); err != nil {
		t.Fatalf("git commit failed: %v\n%s", err, out)
	}

	provider := &mockOrphanProvider{
		issues: []*types.Issue{
			{ID: "bd-1", Title: "Unparented open work", Status: types.StatusOpen},
			{ID: "bd-2", Title: "Governed by its parent", Status: types.StatusOpen},
		},
		parented: map[string]bool{"bd-2": true},
	}

	orphans, err := FindOrphanedIssues(t.Context(), dir, provider)
	if err != nil {
		t.Fatalf("FindOrphanedIssues returned error: %v", err)
	}
	if !slices.Equal(provider.parentedCandidates, provider.issues) {
		t.Fatalf("parent lookup candidates = %v, want the already observed issues %v", provider.parentedCandidates, provider.issues)
	}

	for _, orphan := range orphans {
		if orphan.IssueID == "bd-2" {
			t.Fatalf("parented issue bd-2 must not be reported as orphaned; got %+v", orphans)
		}
	}
	found := false
	for _, orphan := range orphans {
		if orphan.IssueID == "bd-1" {
			found = true
		}
	}
	if !found {
		t.Fatalf("unparented issue bd-1 missing from orphan report: %+v", orphans)
	}
}

func TestFindOrphanedIssues_ExactCandidateReferences(t *testing.T) {
	dir := setupGitRepo(t)
	commit := exec.Command("git", "-c", "user.email=bd@test.local", "-c", "user.name=bd",
		"commit", "--allow-empty", "-m", "implemented (team-x-wisp-yo7) (team-x-wisp-ods) (team-x-abc.1) "+
			"(team-x-custom-part-42) (other-abc) team-x-loose (team-x-abc.10)")
	commit.Dir = dir
	if out, err := commit.CombinedOutput(); err != nil {
		t.Fatalf("git commit failed: %v\n%s", err, out)
	}

	provider := &mockOrphanProvider{
		issues: []*types.Issue{
			{ID: "team-x-wisp-yo7", Status: types.StatusOpen},
			{ID: "team-x-wisp-ods", Status: types.StatusInProgress},
			{ID: "team-x-abc.1", Status: types.StatusOpen},
			{ID: "team-x-custom-part-42", Status: types.StatusOpen},
			{ID: "team-x-loose", Status: types.StatusOpen},
			{ID: "team-x-abc", Status: types.StatusOpen},
			{ID: "other-abc", Status: types.StatusOpen},
		},
		parented: map[string]bool{"team-x-wisp-ods": true},
		prefix:   func(context.Context) (string, error) { return "team-x", nil },
	}
	orphans, err := FindOrphanedIssues(t.Context(), dir, provider)
	if err != nil {
		t.Fatalf("FindOrphanedIssues returned error: %v", err)
	}
	var got []string
	for _, orphan := range orphans {
		got = append(got, orphan.IssueID)
	}
	slices.Sort(got)
	if !slices.Equal(got, []string{"team-x-abc.1", "team-x-custom-part-42", "team-x-wisp-yo7"}) {
		t.Fatalf("unexpected orphan IDs: %v", got)
	}
}

func TestFindOrphanedIssues_Context(t *testing.T) {
	dir := setupGitRepo(t)
	for _, shorter := range []bool{false, true} {
		name := "shared_30_second_deadline"
		if shorter {
			name = "earlier_parent_deadline"
		}
		t.Run(name, func(t *testing.T) {
			type contextKey struct{}
			ctx := context.WithValue(t.Context(), contextKey{}, "command")
			var parentDeadline time.Time
			if shorter {
				var cancel context.CancelFunc
				parentDeadline = time.Now().Add(10 * time.Second)
				ctx, cancel = context.WithDeadline(ctx, parentDeadline)
				defer cancel()
			}
			var calls []string
			var contexts []context.Context
			provider := &mockOrphanProvider{observe: func(call string, got context.Context) {
				calls = append(calls, call)
				contexts = append(contexts, got)
			}}
			started := time.Now()
			if _, err := FindOrphanedIssues(ctx, dir, provider); err != nil {
				t.Fatalf("FindOrphanedIssues: %v", err)
			}
			finished := time.Now()
			if !slices.Equal(calls, []string{"prefix", "open", "parented"}) {
				t.Fatalf("provider calls = %v", calls)
			}
			deadline, ok := contexts[0].Deadline()
			if !ok {
				t.Fatal("provider context has no deadline")
			}
			if shorter {
				if !deadline.Equal(parentDeadline) {
					t.Fatalf("deadline = %v, want parent deadline %v", deadline, parentDeadline)
				}
			} else if deadline.Before(started.Add(30*time.Second)) || deadline.After(finished.Add(30*time.Second)) {
				t.Fatalf("deadline = %v, want one 30-second budget established during the call", deadline)
			}
			for _, got := range contexts {
				if got != contexts[0] || got.Value(contextKey{}) != "command" {
					t.Fatal("provider calls did not share the inherited command context")
				}
			}
		})
	}

	for _, tc := range []struct {
		name string
		err  error
	}{
		{name: "canceled_parent", err: context.Canceled},
		{name: "expired_parent", err: context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			if tc.err == context.DeadlineExceeded {
				cancel()
				ctx, cancel = context.WithDeadline(t.Context(), time.Unix(0, 0))
			} else {
				cancel()
			}
			defer cancel()
			provider := &mockOrphanProvider{observe: func(string, context.Context) {
				t.Fatal("canceled Git probe reached the issue provider")
			}}
			if _, err := FindOrphanedIssues(ctx, dir, provider); !errors.Is(err, tc.err) {
				t.Fatalf("FindOrphanedIssues error = %v, want %v", err, tc.err)
			}
		})
	}

	for _, canceled := range []bool{false, true} {
		name := "prefix_read_failure"
		if canceled {
			name = "cancellation_during_prefix_read"
		}
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			wantErr := errors.New("prefix query failed")
			if canceled {
				wantErr = context.Canceled
			}
			var calls []string
			provider := &mockOrphanProvider{
				observe: func(call string, _ context.Context) { calls = append(calls, call) },
				prefix: func(got context.Context) (string, error) {
					if canceled {
						cancel()
						if !errors.Is(got.Err(), context.Canceled) {
							t.Fatalf("prefix context after command cancellation = %v", got.Err())
						}
						return "", got.Err()
					}
					return "", wantErr
				},
			}
			_, err := FindOrphanedIssues(ctx, dir, provider)
			if !errors.Is(err, wantErr) || !strings.Contains(err.Error(), "getting issue prefix") {
				t.Fatalf("prefix failure = %v, want wrapped %v", err, wantErr)
			}
			if !slices.Equal(calls, []string{"prefix"}) {
				t.Fatalf("provider continued after prefix failure: %v", calls)
			}
		})
	}

	t.Run("outside_git", func(t *testing.T) {
		provider := &mockOrphanProvider{observe: func(string, context.Context) {
			t.Fatal("non-Git directory reached the issue provider")
		}}
		orphans, err := FindOrphanedIssues(t.Context(), t.TempDir(), provider)
		if err != nil || len(orphans) != 0 {
			t.Fatalf("non-Git result = %v, %v; want no findings", orphans, err)
		}
	})
}
