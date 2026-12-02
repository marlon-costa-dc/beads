package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/steveyegge/beads/cmd/bd/doctor"
	"github.com/steveyegge/beads/internal/types"
)

// mockProvider implements types.IssueProvider for testing
type mockProvider struct {
	issues    []*types.Issue
	prefix    string
	prefixErr error
	parented  map[string]bool
}

func (m *mockProvider) GetOpenIssues(ctx context.Context) ([]*types.Issue, error) {
	return m.issues, nil
}

func (m *mockProvider) GetParentedOpenIssueIDs(ctx context.Context, issues []*types.Issue) (map[string]bool, error) {
	return m.parented, nil
}

func (m *mockProvider) GetIssuePrefix(context.Context) (string, error) {
	if m.prefixErr != nil {
		return "", m.prefixErr
	}
	if m.prefix == "" {
		return "bd", nil
	}
	return m.prefix, nil
}

func TestFindOrphanedIssues_ConvertsDoctorOutput(t *testing.T) {
	orig := doctorFindOrphanedIssues
	ctx := t.Context()
	doctorFindOrphanedIssues = func(got context.Context, path string, provider types.IssueProvider) ([]doctor.OrphanIssue, error) {
		if got != ctx {
			t.Fatal("command context was not propagated")
		}
		if path != "/tmp/repo" {
			t.Fatalf("unexpected path %q", path)
		}
		return []doctor.OrphanIssue{{
			IssueID:             "bd-123",
			Title:               "Fix login",
			Status:              "open",
			LatestCommit:        "abc123",
			LatestCommitMessage: "(bd-123) implement fix",
		}}, nil
	}
	t.Cleanup(func() { doctorFindOrphanedIssues = orig })

	provider := &mockProvider{prefix: "bd"}
	orphans, err := findOrphanedIssuesWithProvider(ctx, "/tmp/repo", provider)
	if err != nil {
		t.Fatalf("doctorFindOrphanedIssues returned error: %v", err)
	}
	if len(orphans) != 1 {
		t.Fatalf("expected 1 orphan, got %d", len(orphans))
	}
	orphan := orphans[0]
	if orphan.IssueID != "bd-123" || orphan.Title != "Fix login" || orphan.Status != "open" {
		t.Fatalf("unexpected orphan output: %#v", orphan)
	}
	if orphan.LatestCommit != "abc123" || !strings.Contains(orphan.LatestCommitMessage, "implement") {
		t.Fatalf("commit metadata not preserved: %#v", orphan)
	}
}

func TestFindOrphanedIssues_ErrorWrapped(t *testing.T) {
	orig := doctorFindOrphanedIssues
	wantErr := errors.New("boom")
	doctorFindOrphanedIssues = func(context.Context, string, types.IssueProvider) ([]doctor.OrphanIssue, error) {
		return nil, wantErr
	}
	t.Cleanup(func() { doctorFindOrphanedIssues = orig })

	provider := &mockProvider{prefix: "bd"}
	_, err := findOrphanedIssuesWithProvider(t.Context(), "/tmp/repo", provider)
	if !errors.Is(err, wantErr) || !strings.Contains(err.Error(), "unable to find orphaned issues") {
		t.Fatalf("expected wrapped boom error, got %v", err)
	}
}

func TestCloseIssue_UsesRunner(t *testing.T) {
	orig := closeIssueRunner
	defer func() { closeIssueRunner = orig }()

	called := false
	closeIssueRunner = func(issueID string) error {
		called = true
		if issueID != "bd-999" {
			t.Fatalf("unexpected issue id %q", issueID)
		}
		return nil
	}

	if err := closeIssue("bd-999"); err != nil {
		t.Fatalf("closeIssue returned error: %v", err)
	}
	if !called {
		t.Fatal("closeIssueRunner was not invoked")
	}
}

func TestCloseIssue_PropagatesError(t *testing.T) {
	orig := closeIssueRunner
	closeIssueRunner = func(string) error { return errors.New("nope") }
	t.Cleanup(func() { closeIssueRunner = orig })

	err := closeIssue("bd-1")
	if err == nil || !strings.Contains(err.Error(), "nope") {
		t.Fatalf("expected delegated error, got %v", err)
	}
}

func TestOrphansLabelFlagsRegistered(t *testing.T) {
	labelFlag := orphansCmd.Flags().Lookup("label")
	if labelFlag == nil {
		t.Fatal("--label flag not registered on orphansCmd")
	}
	labelAnyFlag := orphansCmd.Flags().Lookup("label-any")
	if labelAnyFlag == nil {
		t.Fatal("--label-any flag not registered on orphansCmd")
	}
}

func TestDoltStoreProvider_LabelFields(t *testing.T) {
	p := &doltStoreProvider{
		labels:    []string{"theme:personal"},
		labelsAny: []string{"theme:ventures", "theme:probono"},
	}
	if len(p.labels) != 1 || p.labels[0] != "theme:personal" {
		t.Fatalf("unexpected labels: %v", p.labels)
	}
	if len(p.labelsAny) != 2 {
		t.Fatalf("unexpected labelsAny: %v", p.labelsAny)
	}
}

// TestFindOrphanedIssues_LabelArgs verifies that label args are passed to the doctor
// function via a provider that was constructed with those labels. We intercept
// doctorFindOrphanedIssues to capture the provider and inspect its fields.
func TestFindOrphanedIssues_LabelArgs(t *testing.T) {
	orig := doctorFindOrphanedIssues
	t.Cleanup(func() { doctorFindOrphanedIssues = orig })

	var capturedProvider types.IssueProvider
	doctorFindOrphanedIssues = func(_ context.Context, _ string, provider types.IssueProvider) ([]doctor.OrphanIssue, error) {
		capturedProvider = provider
		return nil, nil
	}

	// Substitute getIssueProvider so we don't need a real store.
	origProviderFn := getIssueProviderFn
	t.Cleanup(func() { getIssueProviderFn = origProviderFn })
	getIssueProviderFn = func(labels, labelsAny []string) (types.IssueProvider, func(), error) {
		return &doltStoreProvider{labels: labels, labelsAny: labelsAny}, func() {}, nil
	}

	wantLabels := []string{"theme:personal"}
	wantLabelsAny := []string{"theme:ventures"}
	_, err := findOrphanedIssues(t.Context(), ".", wantLabels, wantLabelsAny)
	if err != nil {
		t.Fatalf("findOrphanedIssues returned unexpected error: %v", err)
	}
	p, ok := capturedProvider.(*doltStoreProvider)
	if !ok {
		t.Fatalf("expected *doltStoreProvider, got %T", capturedProvider)
	}
	if len(p.labels) != 1 || p.labels[0] != "theme:personal" {
		t.Fatalf("labels not propagated: got %v", p.labels)
	}
	if len(p.labelsAny) != 1 || p.labelsAny[0] != "theme:ventures" {
		t.Fatalf("labelsAny not propagated: got %v", p.labelsAny)
	}
}

func TestFindOrphanedIssues_NoLabels(t *testing.T) {
	orig := doctorFindOrphanedIssues
	t.Cleanup(func() { doctorFindOrphanedIssues = orig })

	var capturedProvider types.IssueProvider
	doctorFindOrphanedIssues = func(_ context.Context, _ string, provider types.IssueProvider) ([]doctor.OrphanIssue, error) {
		capturedProvider = provider
		return nil, nil
	}

	origProviderFn := getIssueProviderFn
	t.Cleanup(func() { getIssueProviderFn = origProviderFn })
	getIssueProviderFn = func(labels, labelsAny []string) (types.IssueProvider, func(), error) {
		return &doltStoreProvider{labels: labels, labelsAny: labelsAny}, func() {}, nil
	}

	_, err := findOrphanedIssues(t.Context(), ".", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	p, ok := capturedProvider.(*doltStoreProvider)
	if !ok {
		t.Fatalf("expected *doltStoreProvider, got %T", capturedProvider)
	}
	if len(p.labels) != 0 || len(p.labelsAny) != 0 {
		t.Fatalf("expected empty label filters, got labels=%v labelsAny=%v", p.labels, p.labelsAny)
	}
}
