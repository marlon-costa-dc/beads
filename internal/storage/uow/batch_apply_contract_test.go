package uow

import (
	"context"
	"testing"

	"github.com/steveyegge/beads/backend/conformance"
)

// TestBatchApplyContract runs the BatchApplier contract against the
// unit-of-work provider, and this is the leg that makes the contract a TWO-VOTE
// one. It is a genuinely independent body: the shared store body composes
// issueops.ExecuteCreate, ExecuteUpdate and ExecuteClose, all of which take a
// *sql.Tx, and a unit of work's runner is a *sql.Conn — so this leg re-derives
// every rule the role promises through the domain use cases, reaching only the
// SHARED pieces it can (storage.PlanApplyBatch for the request rules,
// issueops.ApplyBatchCommitMessage for the entry).
//
// It is therefore the leg where a disagreement about what a batch MEANS shows
// up, not just a wrapper losing a field: the as-modified guards, the end gate
// and the plane routing are written twice.
//
// One provider for the whole suite (each newUOWRoleFixtureProvider boots a real
// Dolt sql-server) and NO t.Parallel: this backend has no per-test
// copy-on-write branch, so dolt_log and the issues table are database-global and
// the history deltas are only meaningful while the subtests run sequentially.
func TestBatchApplyContract(t *testing.T) {
	ctx := context.Background()
	fixture := newUOWBatchApplyFixture(t, ctx, "bapply")

	conformance.RunBatchApplyContract(t, ctx, fixture, 0)
}

func newUOWBatchApplyFixture(t *testing.T, ctx context.Context, prefix string) conformance.BatchApplyFixture {
	t.Helper()
	provider := newUOWRoleFixtureProvider(t, ctx, prefix)
	// Through the capability accessor, not NewBatchApplier: a provider that
	// stopped offering the role is the regression a constructor call would hide.
	source, ok := provider.(BatchApplierSource)
	if !ok {
		t.Fatalf("provider %T does not offer the BatchApplier accessor", provider)
	}
	applier, err := source.BatchApplier()
	if err != nil {
		t.Fatalf("BatchApplier(): %v", err)
	}
	kit := newUOWRoleFixtureKit(provider, prefix)
	return conformance.BatchApplyFixture{
		IssuePrefix:          kit.IssuePrefix,
		BatchApplier:         applier,
		CreateIssue:          kit.CreateIssue,
		CreateWisp:           kit.CreateWisp,
		QueryScalar:          kit.QueryScalar,
		CountHistory:         kit.CountHistory,
		CountHistoryMatching: kit.CountHistoryMatching,
		// OUT OF BAND: the frozen kit publishes no commit hook, and this backend
		// has no ambient connection to commit on, so settling is one empty unit
		// of work carrying a message. RunTx demotes it to a plain SQL commit when
		// nothing is pending, so it records no entry of its own on a clean
		// working set — which is what a settle hook has to promise.
		CommitPending: func(ctx context.Context) error {
			return RunTx(ctx, provider, func(ctx context.Context, uw UnitOfWork) (string, error) {
				return "bd: settle the batch-apply contract's seeds", nil
			})
		},
	}
}
