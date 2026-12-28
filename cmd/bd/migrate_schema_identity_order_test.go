//go:build cgo

package main

import (
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/steveyegge/beads/internal/storage/schema"
)

func TestEmbeddedSchemaPreflightDoesNotApplyPendingMigration(t *testing.T) {
	if os.Getenv("BEADS_TEST_EMBEDDED_DOLT") != "1" {
		t.Skip("set BEADS_TEST_EMBEDDED_DOLT=1 to run embedded dolt integration tests")
	}
	bd := buildEmbeddedBD(t)
	dir, beadsDir, _ := bdInit(t, bd, "--prefix", "pfv")
	run := func() (string, error) {
		t.Helper()
		cmd := exec.Command(bd, "migrate", "schema", "--dry-run", "--json")
		cmd.Dir, cmd.Env = dir, bdEnv(dir)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if out, err := run(); err != nil || !strings.Contains(out, `"status": "current"`) {
		t.Fatalf("current schema preflight: %v\n%s", err, out)
	}
	metadata := filepath.Join(beadsDir, "metadata.json")
	legacy := filepath.Join(beadsDir, "config.json")
	if err := os.Rename(metadata, legacy); err != nil {
		t.Fatal(err)
	}
	if out, err := run(); err == nil || !strings.Contains(out, "requires existing workspace metadata") {
		t.Fatalf("legacy workspace preflight: %v\n%s", err, out)
	}
	if _, err := os.Stat(metadata); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("preflight created legacy workspace metadata: %v", err)
	}
	if err := os.Rename(legacy, metadata); err != nil {
		t.Fatal(err)
	}
	var originalID string
	withEmbeddedMigrateSQL(t, beadsDir, "pfv", func(db *sql.DB) error {
		if err := db.QueryRowContext(t.Context(), "SELECT value FROM metadata WHERE `key` = '_project_id'").Scan(&originalID); err != nil {
			return err
		}
		_, err := db.ExecContext(t.Context(), "UPDATE metadata SET value = ? WHERE `key` = '_project_id'", "wrong-preflight-store")
		return err
	})
	if out, err := run(); err == nil || !strings.Contains(out, "workspace identity mismatch") {
		t.Fatalf("wrong store preflight: %v\n%s", err, out)
	}
	latest := schema.LatestVersion()
	withEmbeddedMigrateSQL(t, beadsDir, "pfv", func(db *sql.DB) error {
		if _, err := db.ExecContext(t.Context(), "UPDATE metadata SET value = ? WHERE `key` = '_project_id'", originalID); err != nil {
			return err
		}
		_, err := db.ExecContext(t.Context(), "DELETE FROM schema_migrations WHERE version = ?", latest)
		return err
	})
	if out, err := run(); err == nil || !strings.Contains(out, "schema preflight refused") {
		t.Fatalf("pending schema preflight did not refuse: %v\n%s", err, out)
	}
	withEmbeddedMigrateSQL(t, beadsDir, "pfv", func(db *sql.DB) error {
		var recorded int
		if err := db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM schema_migrations WHERE version = ?", latest).Scan(&recorded); err != nil {
			return err
		}
		if recorded != 0 {
			t.Error("preflight applied a pending migration")
		}
		return nil
	})
}

// TestEmbeddedMigrateSchema_IdentityMismatchRefusesBeforeApplying reproduces be-0gfcs:
// bd migrate schema's workspace-identity guard (validateWorkspaceIdentity)
// runs AFTER the shared pre-run has already opened the store and let the
// smart gate auto-apply a pending schema migration as a side effect. The
// refusal itself is correct -- exit 1, the mismatch message -- but it
// arrives after a real, permanent Dolt commit has already advanced
// schema_migrations. The fix must make the identity check run before (or
// otherwise gate) that auto-apply, so a refused migrate leaves the schema
// cursor untouched.
func TestEmbeddedMigrateSchema_IdentityMismatchRefusesBeforeApplying(t *testing.T) {
	if os.Getenv("BEADS_TEST_EMBEDDED_DOLT") != "1" {
		t.Skip("set BEADS_TEST_EMBEDDED_DOLT=1 to run embedded dolt integration tests")
	}
	t.Parallel()

	bd := buildEmbeddedBD(t)
	dir, beadsDir, _ := bdInit(t, bd, "--prefix", "idm")

	latest := schema.LatestVersion()
	behind := latest - 1

	// Put the workspace one migration behind -- so opening the store has a
	// pending migration for the smart gate to auto-apply -- and give the
	// database a _project_id that no longer matches this workspace's
	// config.yaml. Both conditions together are what the real incident
	// needs: a decoy/mismatched database that is also behind on schema.
	withEmbeddedMigrateSQL(t, beadsDir, "idm", func(db *sql.DB) error {
		if _, err := db.ExecContext(t.Context(),
			"DELETE FROM schema_migrations WHERE version = ?", latest); err != nil {
			return err
		}
		_, err := db.ExecContext(t.Context(),
			"UPDATE metadata SET value = ? WHERE `key` = ?", "corrupted-project-id-be-0gfcs", "_project_id")
		return err
	})

	cursor := func() int {
		t.Helper()
		var v int
		withEmbeddedMigrateSQL(t, beadsDir, "idm", func(db *sql.DB) error {
			return db.QueryRowContext(t.Context(),
				"SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&v)
		})
		return v
	}
	if got := cursor(); got != behind {
		t.Fatalf("precondition failed: schema cursor = %d, want %d", got, behind)
	}

	cmd := exec.Command(bd, "migrate", "schema")
	cmd.Dir = dir
	cmd.Env = bdEnv(dir)
	stdout, stderr, err := runCommandBuffers(t, cmd)

	code := 0
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("running bd migrate schema: %v", err)
		}
		code = exitErr.ExitCode()
	}

	if code != 1 {
		t.Errorf("bd migrate schema exit = %d, want 1\nstdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), "workspace identity mismatch detected") {
		t.Errorf("bd migrate schema stderr missing identity mismatch message:\n%s", stderr.String())
	}

	if got := cursor(); got != behind {
		t.Fatalf("bd migrate schema refused the workspace but still advanced schema_migrations from %d to %d -- "+
			"the smart-gate auto-migration on store-open ran before the identity check (be-0gfcs)", behind, got)
	}
}
