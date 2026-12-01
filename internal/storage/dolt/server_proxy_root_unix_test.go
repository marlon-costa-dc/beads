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

func TestServerProxyRootResolutionFailureHasNoEffects(t *testing.T) {
	t.Setenv("BEADS_TEST_MODE", "")
	cwd := t.TempDir()
	storePath := filepath.Join(t.TempDir(), "store")
	t.Chdir(cwd)
	// Unix permits removing the current directory; filepath.Abs must then
	// report the real getwd error instead of retaining a relative proxy root.
	if err := os.Remove(cwd); err != nil {
		t.Fatal(err)
	}
	var effects []string
	oldClean, oldBreaker := cleanServerCircuitState, newServerCircuitBreaker
	oldDial, oldStart := dialServer, ensureRunningDetailed
	t.Cleanup(func() {
		cleanServerCircuitState, newServerCircuitBreaker = oldClean, oldBreaker
		dialServer, ensureRunningDetailed = oldDial, oldStart
	})
	cleanServerCircuitState = func() { effects = append(effects, "clean circuit state") }
	newServerCircuitBreaker = func(string, int, string) *circuitBreaker {
		effects = append(effects, "circuit breaker")
		return nil
	}
	dialServer = func(string, string, time.Duration) (net.Conn, error) {
		effects = append(effects, "dial")
		return nil, errors.New("unexpected dial")
	}
	ensureRunningDetailed = func(string) (int, bool, error) {
		effects = append(effects, "start server")
		return 0, false, errors.New("unexpected start")
	}
	cfg := &Config{
		Path:            storePath,
		ServerHost:      "127.0.0.1",
		ServerPort:      3999,
		ServerProxyRoot: "proxy",
		Database:        "test_proxy_root_resolution",
		AutoStart:       true,
	}
	store, err := newServerMode(context.Background(), cfg)
	if store != nil || !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), "resolve Dolt server proxy root") {
		t.Fatalf("open from a removed cwd: store=%v error=%v, want wrapped getwd error", store, err)
	}
	if len(effects) != 0 {
		t.Fatalf("root resolution failed after effects: %v", effects)
	}
	if cfg.ServerProxyRoot != "proxy" {
		t.Fatalf("failed resolution changed the proxy root to %q", cfg.ServerProxyRoot)
	}
	if _, err := os.Stat(storePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed resolution created the store path: %v", err)
	}
}
