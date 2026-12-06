package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/steveyegge/beads/internal/remedy"
	"github.com/steveyegge/beads/internal/storage"
	"github.com/steveyegge/beads/internal/storage/uow"
	"github.com/steveyegge/beads/internal/types"
	"github.com/steveyegge/beads/internal/ui"
	"github.com/steveyegge/beads/internal/workapi"
	"github.com/steveyegge/beads/issueops"
)

type unclaimProxiedResult struct {
	unclaimed []*types.Issue
	ids       []string
	errs      []string
}

// runUnclaimProxiedServer resolves IDs through the proxied-server unit of work
// and releases each claim through the Releaser role. expectedAssignee carries `--if-assignee`: a non-empty value selects the
// compare-and-swap release, and empty means an unconditional one. There is no
// third case — `--if-assignee ""` is rejected in unclaim.go before any issue is
// touched, precisely so an unset shell variable can never downgrade a CAS to an
// unconditional release.
//
// Conditional and unconditional releases apply the same transition through the
// Releaser role, so both record an "unclaimed" event and drop the lease row.
//
// EXIT CONTRACT (unchanged by the port, and deliberately identical to the
// embedded path): a mismatched holder prints the storage.ErrAssigneeMismatch
// error naming the current holder, writes NOTHING, and exits 1 via SilentExit.
// `bd unclaim` has never had `bd update`'s ExitGuardMismatch(13) verdict —
// see the "Exit status" paragraph of the command's help — and this port does
// not invent one, because a proxied exit code that differs from the embedded
// one for the same refusal is exactly the divergence this lane exists to
// prevent.
func runUnclaimProxiedServer(ctx context.Context, args []string, reason string, force bool, expectedAssignee string, metadataKeys []string) error {
	if uowProvider == nil {
		return HandleError("proxied-server UOW provider not initialized")
	}
	var r unclaimProxiedResult
	source, ok := uowProvider.(uow.ReleaserSource)
	if !ok {
		return HandleError("proxied-server UOW provider does not expose a releaser")
	}
	releaser, err := source.Releaser()
	if err != nil {
		return HandleErrorRespectJSON("%v", err)
	}
	for _, id := range args {
		var issue *types.Issue
		_, err := uow.RunTxResult(ctx, uowProvider, func(ctx context.Context, uw uow.UnitOfWork) (struct{}, string, error) {
			var rerr error
			issue, _, rerr = workapi.GetIssueOrWisp(ctx, workapi.NewUOWDetailSource(uw), id)
			return struct{}{}, "", rerr
		})
		if errors.Is(err, storage.ErrNotFound) {
			r.errs = append(r.errs, fmt.Sprintf("Error resolving %s: not found", id))
			continue
		}
		if err != nil {
			r.errs = append(r.errs, fmt.Sprintf("Error resolving %s: %s", id, remedy.PrintedMessage(err)))
			continue
		}
		fullID := issue.ID
		req := issueops.ReleaseRequest{Actor: currentActor(), IssueID: fullID, Force: force, MetadataKeysToDelete: metadataKeys}
		if expectedAssignee != "" {
			req.ExpectedAssignee = &expectedAssignee
		}
		released, rerr := releaser.Release(ctx, req)
		if rerr != nil {
			r.errs = append(r.errs, fmt.Sprintf("Error unclaiming %s: %s", fullID, remedy.PrintedMessage(rerr)))
			continue
		}
		if reason != "" {
			_, cerr := uow.RunTxResult(ctx, uowProvider, func(ctx context.Context, uw uow.UnitOfWork) (struct{}, string, error) {
				_, cerr := uw.CommentUseCase().AddCommentToIssue(ctx, fullID, currentActor(), reason)
				if cerr != nil {
					return struct{}{}, "", cerr
				}
				return struct{}{}, "bd: unclaim reason " + fullID, nil
			})
			if cerr != nil {
				r.errs = append(r.errs, fmt.Sprintf("Warning: failed to add reason comment on %s: %v", fullID, cerr))
			}
		}
		if jsonOutput && released.Issue != nil {
			r.unclaimed = append(r.unclaimed, released.Issue)
		}
		r.ids = append(r.ids, fullID)
	}

	for _, e := range r.errs {
		fmt.Fprintln(os.Stderr, e)
	}

	if len(r.ids) > 0 {
		commandDidWrite.Store(true)
	}

	if jsonOutput {
		if len(r.unclaimed) > 0 {
			if e := outputJSON(r.unclaimed); e != nil {
				return HandleError("%v", e)
			}
		}
	} else {
		reasonMsg := ""
		if reason != "" {
			reasonMsg = ": " + reason
		}
		for _, id := range r.ids {
			fmt.Printf("%s Unclaimed %s%s\n", ui.RenderPass("✓"), id, reasonMsg)
		}
	}

	if len(r.errs) > 0 {
		return SilentExit()
	}
	return nil
}
