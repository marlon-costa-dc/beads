package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/steveyegge/beads/internal/types"
)

func TestConventionsLint_NoStore(t *testing.T) {
	// Save and restore global store
	origStore := store
	store = nil
	defer func() { store = origStore }()

	checks, err := runConventionsLint()
	if err != nil {
		t.Fatalf("runConventionsLint: unexpected error: %v", err)
	}
	if len(checks) != 1 {
		t.Fatalf("expected 1 check, got %d", len(checks))
	}
	if checks[0].Status != statusWarning {
		t.Errorf("expected warning status, got %s", checks[0].Status)
	}
	if checks[0].Name != "conventions.lint" {
		t.Errorf("expected name conventions.lint, got %s", checks[0].Name)
	}
}

func TestConventionsStale_NoStore(t *testing.T) {
	origStore := store
	store = nil
	defer func() { store = origStore }()

	checks := runConventionsStale()
	if len(checks) != 1 {
		t.Fatalf("expected 1 check, got %d", len(checks))
	}
	if checks[0].Status != statusWarning {
		t.Errorf("expected warning status, got %s", checks[0].Status)
	}
	if checks[0].Name != "conventions.stale" {
		t.Errorf("expected name conventions.stale, got %s", checks[0].Name)
	}
}

func TestConventionsOrphans_NoGit(t *testing.T) {
	origProvider := getIssueProviderFn
	origContext := rootCtx
	t.Cleanup(func() {
		getIssueProviderFn = origProvider
		rootCtx = origContext
	})
	getIssueProviderFn = func([]string, []string) (types.IssueProvider, func(), error) {
		return &mockProvider{}, func() {}, nil
	}
	rootCtx = t.Context()

	checks := runConventionsOrphans(t.TempDir())
	if len(checks) != 1 {
		t.Fatalf("expected 1 check, got %d", len(checks))
	}
	if checks[0].Status != statusOK {
		t.Errorf("expected OK for a non-Git directory, got %+v", checks[0])
	}
	if checks[0].Name != "conventions.orphans" {
		t.Errorf("expected name conventions.orphans, got %s", checks[0].Name)
	}
}

func TestConventionsOrphans_ReportsFailures(t *testing.T) {
	for _, tc := range []struct {
		name     string
		canceled bool
		err      error
	}{
		{name: "command_canceled", canceled: true, err: context.Canceled},
		{name: "prefix_query_failed", err: errors.New("prefix query failed")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			initGitRepoAt(t, dir)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tc.canceled {
				cancel()
			}
			origProvider := getIssueProviderFn
			origContext := rootCtx
			t.Cleanup(func() {
				getIssueProviderFn = origProvider
				rootCtx = origContext
			})
			getIssueProviderFn = func([]string, []string) (types.IssueProvider, func(), error) {
				return &mockProvider{prefixErr: tc.err}, func() {}, nil
			}
			rootCtx = ctx

			checks := runConventionsOrphans(dir)
			if len(checks) != 1 || checks[0].Name != "conventions.orphans" || checks[0].Status != statusWarning {
				t.Fatalf("failed orphan check = %+v, want one warning", checks)
			}
			if !strings.Contains(checks[0].Message, tc.err.Error()) || strings.Contains(checks[0].Message, "skipped") {
				t.Fatalf("failed orphan check lost its cause: %q", checks[0].Message)
			}
		})
	}
}
