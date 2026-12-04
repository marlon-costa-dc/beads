//go:build unix

// Copyright 2026 Datacosmos.
// SPDX-License-Identifier: MIT

package dolt

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestServerProxyRootFromRemovedCWD(t *testing.T) {
	t.Setenv("BEADS_TEST_MODE", "")
	cwd := t.TempDir()
	storePath := filepath.Join(t.TempDir(), "store")
	t.Chdir(cwd)
	if err := os.Remove(cwd); err != nil {
		t.Fatal(err)
	}
	// Getwd can still return a path after removal on some Unix systems.
	// Preserve the native result: failure must stop before effects; success
	// must fix the root before any effect can change the working directory.
	cwdPath, getwdErr := os.Getwd()
	if getwdErr != nil && !errors.Is(getwdErr, os.ErrNotExist) {
		t.Fatal(getwdErr)
	}
	if getwdErr == nil && !filepath.IsAbs(cwdPath) {
		t.Fatalf("Getwd returned a relative path: %q", cwdPath)
	}
	cfg := &Config{
		Path:            storePath,
		ServerHost:      "127.0.0.1",
		ServerPort:      3999,
		ServerProxyRoot: "proxy",
		Database:        "test_proxy_root_resolution",
		AutoStart:       true,
	}
	wantRoot := filepath.Join(cwdPath, "proxy")
	var effects []string
	recordEffect := func(effect string) {
		t.Helper()
		effects = append(effects, effect)
		if getwdErr == nil && cfg.ServerProxyRoot != wantRoot {
			t.Errorf("%s observed proxy root %q, want %q", effect, cfg.ServerProxyRoot, wantRoot)
		}
	}
	oldClean, oldBreaker := cleanServerCircuitState, newServerCircuitBreaker
	oldDial, oldStart := dialServer, ensureRunningDetailed
	t.Cleanup(func() {
		cleanServerCircuitState, newServerCircuitBreaker = oldClean, oldBreaker
		dialServer, ensureRunningDetailed = oldDial, oldStart
	})
	cleanServerCircuitState = func() { recordEffect("clean circuit state") }
	newServerCircuitBreaker = func(string, int, string) *circuitBreaker {
		recordEffect("circuit breaker")
		return nil
	}
	dialFailure := errors.New("test dial failure")
	dialServer = func(string, string, time.Duration) (net.Conn, error) {
		recordEffect("dial")
		return nil, dialFailure
	}
	ensureRunningDetailed = func(string) (int, bool, error) {
		recordEffect("start server")
		return 0, false, errors.New("unexpected start")
	}
	store, err := newServerMode(context.Background(), cfg)
	if getwdErr != nil {
		if store != nil || !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), "resolve Dolt server proxy root") {
			t.Fatalf("open from a removed cwd: store=%v error=%v, want wrapped getwd error", store, err)
		}
		if len(effects) != 0 {
			t.Fatalf("root resolution failed after effects: %v", effects)
		}
		if cfg.ServerProxyRoot != "proxy" {
			t.Fatalf("failed resolution changed the proxy root to %q", cfg.ServerProxyRoot)
		}
	} else {
		if store != nil || !errors.Is(err, dialFailure) {
			t.Fatalf("open from a resolved cwd: store=%v error=%v, want the dial failure", store, err)
		}
		if got := strings.Join(effects, ","); got != "clean circuit state,circuit breaker,dial" {
			t.Fatalf("resolved root effects = %v, want circuit setup and one dial without auto-start", effects)
		}
	}
	if _, err := os.Stat(storePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed open created the store path: %v", err)
	}
}
