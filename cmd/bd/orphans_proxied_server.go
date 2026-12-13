package main

import (
	"context"

	"github.com/steveyegge/beads/internal/config"
	"github.com/steveyegge/beads/internal/storage/uow"
	"github.com/steveyegge/beads/internal/types"
)

func runOrphansProxiedServer(ctx context.Context, labels, labelsAny []string, fix, details bool) error {
	uw, err := openProxiedListUOW(ctx)
	if err != nil {
		return HandleError("%v", err)
	}
	defer uw.Close(ctx)

	provider := &uowIssueProvider{uw: uw, labels: labels, labelsAny: labelsAny}
	orphans, err := findOrphanedIssuesWithProvider(ctx, ".", provider)
	if err != nil {
		return HandleErrorRespectJSON("%v", err)
	}

	return reportOrphans(orphans, fix, details)
}

type uowIssueProvider struct {
	uw        uow.UnitOfWork
	labels    []string
	labelsAny []string
}

func (p *uowIssueProvider) GetOpenIssues(ctx context.Context) ([]*types.Issue, error) {
	page, err := p.uw.IssueUseCase().SearchIssues(ctx, "", types.IssueFilter{
		Statuses:  []types.Status{types.StatusOpen, types.StatusInProgress},
		Labels:    p.labels,
		LabelsAny: p.labelsAny,
	})
	if err != nil {
		return nil, err
	}
	return page.Items, nil
}

// GetParentedOpenIssueIDs returns the supplied candidate IDs that carry a
// parent-child dependency, without repeating the candidate search.
func (p *uowIssueProvider) GetParentedOpenIssueIDs(ctx context.Context, issues []*types.Issue) (map[string]bool, error) {
	if len(issues) == 0 {
		return map[string]bool{}, nil
	}
	ids := make([]string, 0, len(issues))
	for _, issue := range issues {
		ids = append(ids, issue.ID)
	}
	deps, err := p.uw.DependencyUseCase().GetForIssueIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	parented := make(map[string]bool)
	for id, issueDeps := range deps {
		for _, dep := range issueDeps {
			if dep.Type == types.DepParentChild {
				parented[id] = true
				break
			}
		}
	}
	return parented, nil
}

func (p *uowIssueProvider) GetIssuePrefix(ctx context.Context) (string, error) {
	if yamlPrefix := config.GetString("issue-prefix"); yamlPrefix != "" {
		return yamlPrefix, nil
	}
	prefix, err := p.uw.ConfigUseCase().GetConfig(ctx, "issue_prefix")
	if err != nil {
		return "", err
	}
	if prefix == "" {
		return "bd", nil
	}
	return prefix, nil
}
