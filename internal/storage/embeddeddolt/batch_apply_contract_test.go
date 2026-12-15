//go:build cgo

package embeddeddolt_test

import (
	"context"
	"testing"

	"github.com/steveyegge/beads/backend/conformance"
)

// TestBatchApplyContract runs the BatchApplier contract against the embedded
// store, which hands back the SAME body the server-backed store does
// (internal/storage/issueops.ApplyBatchInTx) and differs only in how it reaches
// a transaction and in that its version commit is published after that
// transaction rather than inside it. That is what this wiring catches; it is
// not an independent vote on the body — the unit-of-work leg is the second
// vote. See the contract file's header.
//
// One environment for the whole suite: booting an embedded engine per case
// would dominate the runtime, every case namespaces its ids, and the history
// deltas need the subtests sequential anyway.
func TestBatchApplyContract(t *testing.T) {
	skipUnlessEmbeddedDolt(t)
	te := newTestEnv(t, "bapply")
	ctx := t.Context()
	fixture := newEmbeddedBatchApplyFixture(t, te, "bapply")

	// Under -race this backend measured 903-945s in BoundsTheItemCount
	// alone; 150 items still proves its own write body does not drop,
	// double or truncate a big accepted batch. The true boundary is
	// pinned by the shared storage.PlanApplyBatch tests.
	atBoundItems := 0
	if raceEnabled {
		atBoundItems = 150
	}
	conformance.RunBatchApplyContract(t, ctx, fixture, atBoundItems)
}

// newEmbeddedBatchApplyFixture composes the frozen role kit with this backend's
// accessor. Nothing adapts between the two.
func newEmbeddedBatchApplyFixture(t *testing.T, te *testEnv, prefix string) conformance.BatchApplyFixture {
	t.Helper()
	applier, err := te.store.BatchApplier()
	if err != nil {
		t.Fatalf("BatchApplier(): %v", err)
	}
	kit := newEmbeddedRoleFixtureKit(te, prefix)
	return conformance.BatchApplyFixture{
		IssuePrefix:          kit.IssuePrefix,
		BatchApplier:         applier,
		CreateIssue:          kit.CreateIssue,
		CreateWisp:           kit.CreateWisp,
		QueryScalar:          kit.QueryScalar,
		CountHistory:         kit.CountHistory,
		CountHistoryMatching: kit.CountHistoryMatching,
		// OUT OF BAND: the frozen kit reaches the issues and config planes only
		// and publishes no commit hook, so the history cases get theirs from the
		// store's own batch-commit seam. It is a no-op when the working set is
		// clean, which is what "settle whatever is pending" has to mean.
		CommitPending: func(ctx context.Context) error {
			_, err := te.store.CommitPending(ctx, "batch-apply-contract")
			return err
		},
	}
}
