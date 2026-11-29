package dolt

import (
	"database/sql/driver"
	"errors"
	"testing"
)

// TestPinStoreBranch_ReproducesStoreActiveBranch is the be-b0am regression
// test: pinStoreBranch is the single implementation withReadTxLongTimeout,
// recomputeAllBlocked, and recomputeBlockedTx all depend on to avoid running
// on a fresh connection's default branch instead of the store's real branch.
// Branch checkout is connection-scoped session state in Dolt, so a fresh
// *sql.DB from openLongTimeoutConn defaults away from whatever the pooled
// store connection (s.db) is actually checked out to — this is exactly the
// production bug reported against recomputeAllBlocked/recomputeBlockedTx.
//
// This asserts the invariant directly on the connection's active_branch(),
// not on a downstream symptom (row counts, commit contents). A symptom-only
// test would pass again the moment someone reintroduces the split with
// different pool timing — see federation.go's SetMaxIdleConns(0)+Conn(ctx)
// pattern for why that hazard is not hypothetical.
func TestPinStoreBranch_ReproducesStoreActiveBranch(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()
	ctx, cancel := testContext(t)
	defer cancel()

	var storeBranch string
	if err := store.db.QueryRowContext(ctx, "SELECT active_branch()").Scan(&storeBranch); err != nil {
		t.Fatalf("query store active_branch: %v", err)
	}
	if storeBranch == "" || storeBranch == "main" {
		t.Fatalf("precondition: setupTestStore must isolate the pooled connection onto a non-default branch, got %q", storeBranch)
	}

	db, err := store.openLongTimeoutConn()
	if err != nil {
		t.Fatalf("openLongTimeoutConn: %v", err)
	}
	defer db.Close()

	var freshBranch string
	if err := db.QueryRowContext(ctx, "SELECT active_branch()").Scan(&freshBranch); err != nil {
		t.Fatalf("query fresh connection active_branch: %v", err)
	}
	if freshBranch == storeBranch {
		t.Fatalf("precondition: a brand-new connection must NOT already report the store's branch (got %q) — otherwise this test cannot distinguish a pinned connection from an accidentally-matching default", storeBranch)
	}

	if err := store.pinStoreBranch(ctx, db); err != nil {
		t.Fatalf("pinStoreBranch: %v", err)
	}

	var pinnedBranch string
	if err := db.QueryRowContext(ctx, "SELECT active_branch()").Scan(&pinnedBranch); err != nil {
		t.Fatalf("query pinned connection active_branch: %v", err)
	}
	if pinnedBranch != storeBranch {
		t.Fatalf("connection must report the store's active branch %q after pinStoreBranch, got %q", storeBranch, pinnedBranch)
	}

	t.Run("replacement_connection_keeps_fixture_branch", func(t *testing.T) {
		const issueID = "pin-replacement"
		createPerm(t, ctx, store, issueID)

		conn, err := store.db.Conn(ctx)
		if err != nil {
			t.Fatalf("acquire fixture connection: %v", err)
		}
		defer conn.Close()
		var originalID uint64
		if err := conn.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&originalID); err != nil {
			t.Fatalf("query original connection ID: %v", err)
		}
		if err := conn.Raw(func(any) error { return driver.ErrBadConn }); !errors.Is(err, driver.ErrBadConn) {
			t.Fatalf("discard fixture connection: got %v, want driver.ErrBadConn", err)
		}

		var replacementID uint64
		var replacementBranch, database string
		if err := store.db.QueryRowContext(ctx, "SELECT CONNECTION_ID(), active_branch(), DATABASE()").Scan(&replacementID, &replacementBranch, &database); err != nil {
			t.Fatalf("query replacement connection: %v", err)
		}
		if replacementID == originalID {
			t.Fatalf("connection was not replaced: ID is still %d", originalID)
		}
		if replacementBranch != storeBranch {
			t.Fatalf("replacement connection must retain fixture branch %q, got %q", storeBranch, replacementBranch)
		}
		if database != testSharedDB {
			t.Fatalf("replacement connection must retain database identity %q, got %q", testSharedDB, database)
		}
		issue, err := store.GetIssue(ctx, issueID)
		if err != nil {
			t.Fatalf("read fixture issue after reconnect: %v", err)
		}
		if issue == nil || issue.ID != issueID || issue.Title != "perm "+issueID {
			t.Fatalf("fixture issue changed after reconnect: %+v", issue)
		}
	})
}
