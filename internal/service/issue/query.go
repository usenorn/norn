package issue

import (
	"context"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/service"
)

func (s *issuesService) Query(
	ctx context.Context,
	workspaceID uuid.UUID,
	input service.QueryIssuesInput,
) (service.IssueQueryResult, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionRead,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return service.IssueQueryResult{}, err
	}

	page, err := queryPage(input)
	if err != nil {
		return service.IssueQueryResult{}, err
	}

	if page.PerGroup > 0 {
		return s.groupedQuery(ctx, decision.Scope, page, input.GroupBy)
	}

	issues, err := s.issues.ListVisible(ctx, decision.Scope, page.Lookahead())
	if err != nil {
		return service.IssueQueryResult{}, err
	}

	result := service.IssueQueryResult{Issues: issues}

	if len(issues) > page.Limit {
		result.Issues = issues[:page.Limit]

		last := result.Issues[len(result.Issues)-1]
		result.NextCursor = entity.IssueQueryCursor{
			Keys:    entity.IssueSortKeys(last, page.Sort),
			IssueID: last.ID,
		}.Encode()
	}

	if input.GroupBy == "" {
		return result, nil
	}

	groups, err := s.issues.TallyByGroup(ctx, decision.Scope, page, input.GroupBy)
	if err != nil {
		return service.IssueQueryResult{}, err
	}

	result.Groups = groups

	return result, nil
}

func (s *issuesService) groupedQuery(
	ctx context.Context,
	scope entity.TeamScope,
	page entity.IssuePage,
	groupBy entity.IssueGroupBy,
) (service.IssueQueryResult, error) {
	tallies, err := s.issues.TallyByGroup(ctx, scope, page, groupBy)
	if err != nil {
		return service.IssueQueryResult{}, err
	}

	grouped, err := s.issues.ListVisibleByGroup(ctx, scope, page, groupBy, tallies)
	if err != nil {
		return service.IssueQueryResult{}, err
	}

	return service.IssueQueryResult{
		Issues: flattened(grouped),
		Groups: continued(tallies, grouped, page.Sort),
	}, nil
}

func flattened(grouped []entity.IssueGroupSlice) []entity.Issue {
	issues := make([]entity.Issue, 0, len(grouped))
	listed := make(map[uuid.UUID]bool)

	for _, slice := range grouped {
		for _, issue := range slice.Issues {
			if listed[issue.ID] {
				continue
			}

			listed[issue.ID] = true

			issues = append(issues, issue)
		}
	}

	return issues
}

func continued(
	tallies []entity.IssueGroupTally,
	grouped []entity.IssueGroupSlice,
	sort []entity.IssueSort,
) []entity.IssueGroupTally {
	held := make(map[string][]entity.Issue, len(grouped))

	for _, slice := range grouped {
		held[slice.Key] = slice.Issues
	}

	continuing := make([]entity.IssueGroupTally, 0, len(tallies))

	for _, tally := range tallies {
		issues := held[tally.Key]

		if len(issues) > 0 && len(issues) < tally.Issues {
			last := issues[len(issues)-1]
			tally.NextCursor = entity.IssueQueryCursor{
				Keys:    entity.IssueSortKeys(last, sort),
				IssueID: last.ID,
			}.Encode()
		}

		continuing = append(continuing, tally)
	}

	return continuing
}

func queryPage(input service.QueryIssuesInput) (entity.IssuePage, error) {
	if input.Filter != nil {
		if err := input.Filter.Validate(); err != nil {
			return entity.IssuePage{}, err
		}
	}

	if input.GroupBy != "" && !input.GroupBy.Valid() {
		return entity.IssuePage{}, entity.NewValidationError(entity.FieldError{
			Field: "groupBy",
			Code:  entity.ValidationCodeUnsupportedValue,
		})
	}

	if input.PerGroup > 0 && input.GroupBy == "" {
		return entity.IssuePage{}, entity.NewValidationError(entity.FieldError{
			Field: "perGroup",
			Code:  entity.ValidationCodeUnsupportedValue,
		})
	}

	if input.PerGroup > 0 && input.Cursor != "" {
		return entity.IssuePage{}, entity.NewValidationError(entity.FieldError{
			Field: "cursor",
			Code:  entity.ValidationCodeUnsupportedValue,
		})
	}

	sort, err := entity.NormalizedIssueSort(input.Sort)
	if err != nil {
		return entity.IssuePage{}, err
	}

	page := entity.IssuePage{
		Limit:    input.Limit,
		Text:     entity.ParseSearchQuery(input.Text),
		Filter:   input.Filter,
		Sort:     sort,
		PerGroup: input.PerGroup,
		Statuses: entity.RequestedIssueStatuses(nil),
		Brief:    input.Brief,
	}.Normalized()

	if statusFiltered(input.Filter) {
		page.Statuses = nil
	}

	if input.Cursor == "" {
		return page, nil
	}

	cursor, err := entity.DecodeIssueQueryCursor(input.Cursor)
	if err != nil {
		return entity.IssuePage{}, entity.NewValidationError(entity.FieldError{
			Field: "cursor",
			Code:  entity.ValidationCodeUnsupportedValue,
		})
	}

	page.QueryCursor = &cursor

	return page, nil
}

func statusFiltered(filter *entity.IssueFilter) bool {
	if filter == nil {
		return false
	}

	if filter.Field == entity.IssueFilterFieldStatus {
		return true
	}

	if filter.Not != nil && statusFiltered(filter.Not) {
		return true
	}

	for _, branch := range append(append([]entity.IssueFilter{}, filter.All...), filter.Any...) {
		if statusFiltered(&branch) {
			return true
		}
	}

	return false
}
