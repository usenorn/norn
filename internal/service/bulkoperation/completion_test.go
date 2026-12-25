package bulkoperation_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/service"
)

func (h *harness) completingBulk(
	t *testing.T,
	workspaceID uuid.UUID,
	issues []entity.Issue,
	done entity.WorkflowState,
) {
	t.Helper()

	h.actions.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, action entity.BulkAction) (entity.BulkAction, error) {
			action.ID = uuid.New()

			return action, nil
		})

	h.actions.EXPECT().Claim(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	h.actions.EXPECT().Advance(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	h.actions.EXPECT().Settle(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	h.actions.EXPECT().GetByID(gomock.Any(), workspaceID, gomock.Any()).
		Return(entity.BulkAction{WorkspaceID: workspaceID}, nil).AnyTimes()

	h.held = done

	h.lock(issues...)

	h.update()

	h.activity.EXPECT().RecordAll(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
}

func TestABulkCloseIsRefusedPerIssueAndTheRestStillApply(t *testing.T) {
	workspaceID := uuid.New()
	teamID := uuid.New()

	h := newHarness(t, entity.TeamScope{WorkspaceID: workspaceID, AllTeams: true})
	h.actor = entity.Actor{Kind: entity.ActorKindAgent, AccountID: uuid.New()}

	done := entity.WorkflowState{
		ID:       uuid.New(),
		TeamID:   teamID,
		Name:     "Done",
		Category: entity.StateCategoryComplete,
	}

	blocked := entity.Issue{
		ID:          uuid.New(),
		WorkspaceID: workspaceID,
		TeamID:      teamID,
		Version:     1,
		Status:      entity.IssueStatusActive,
		State:       entity.IssueState{ID: uuid.New(), Category: entity.StateCategoryActive},
	}

	clear := entity.Issue{
		ID:          uuid.New(),
		WorkspaceID: workspaceID,
		TeamID:      teamID,
		Version:     1,
		Status:      entity.IssueStatusActive,
		State:       entity.IssueState{ID: uuid.New(), Category: entity.StateCategoryActive},
	}

	h.completingBulk(t, workspaceID, []entity.Issue{blocked, clear}, done)

	h.issues.EXPECT().
		ListChildrenOf(gomock.Any(), workspaceID, gomock.InAnyOrder([]uuid.UUID{blocked.ID, clear.ID}), gomock.Any()).
		Return([]entity.Issue{{
			ID:            uuid.New(),
			WorkspaceID:   workspaceID,
			ParentIssueID: blocked.ID,
			Status:        entity.IssueStatusActive,
			Title:         "the retry path still double-charges",
			State:         entity.IssueState{ID: uuid.New(), Category: entity.StateCategoryActive},
		}}, nil)

	outcomes := map[uuid.UUID]entity.BulkOutcome{}

	h.actions.EXPECT().
		RecordOutcomes(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ uuid.UUID, recorded []entity.BulkActionOutcome) error {
			for _, outcome := range recorded {
				outcomes[outcome.IssueID] = outcome.Outcome
			}

			return nil
		}).
		AnyTimes()

	if _, err := h.service.Apply(context.Background(), workspaceID, service.ApplyBulkInput{
		Set:    entity.BulkSet{IssueIDs: []uuid.UUID{blocked.ID, clear.ID}},
		Change: entity.BulkChange{StateID: &done.ID},
	}); err != nil {
		t.Fatalf("bulk apply returned %v, want it to run and report per issue", err)
	}

	if outcomes[blocked.ID] != entity.BulkOutcomeConflict {
		t.Fatalf(
			"the issue with an open child was recorded as %q, want a conflict",
			outcomes[blocked.ID],
		)
	}

	if outcomes[clear.ID] != entity.BulkOutcomeApplied {
		t.Fatalf(
			"the issue with nothing in the way was recorded as %q; one blocked issue must not "+
				"take the rest of the batch down with it",
			outcomes[clear.ID],
		)
	}
}

func TestABulkCloseTakesAParentWhoseOnlyOpenChildClosesBeforeIt(t *testing.T) {
	for name, asked := range map[string]struct {
		childFirst bool
		parent     entity.BulkOutcome
	}{
		"child first":  {childFirst: true, parent: entity.BulkOutcomeApplied},
		"parent first": {childFirst: false, parent: entity.BulkOutcomeConflict},
	} {
		t.Run(name, func(t *testing.T) {
			workspaceID, teamID := uuid.New(), uuid.New()

			h := newHarness(t, entity.TeamScope{WorkspaceID: workspaceID, AllTeams: true})
			h.actor = entity.Actor{Kind: entity.ActorKindAgent, AccountID: uuid.New()}

			done := entity.WorkflowState{
				ID: uuid.New(), TeamID: teamID, Name: "Done", Category: entity.StateCategoryComplete,
			}
			open := func(parentID uuid.UUID) entity.Issue {
				return entity.Issue{
					ID: uuid.New(), WorkspaceID: workspaceID, TeamID: teamID, ParentIssueID: parentID,
					Version: 1, Status: entity.IssueStatusActive,
					State: entity.IssueState{ID: uuid.New(), Category: entity.StateCategoryActive},
				}
			}

			parent := open(uuid.Nil)
			child := open(parent.ID)

			h.completingBulk(t, workspaceID, []entity.Issue{child, parent}, done)
			h.issues.EXPECT().
				ListChildrenOf(gomock.Any(), workspaceID, gomock.Any(), gomock.Any()).
				Return([]entity.Issue{child}, nil)

			outcomes := map[uuid.UUID]entity.BulkOutcome{}

			h.actions.EXPECT().
				RecordOutcomes(gomock.Any(), gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, _ uuid.UUID, recorded []entity.BulkActionOutcome) error {
					for _, outcome := range recorded {
						outcomes[outcome.IssueID] = outcome.Outcome
					}

					return nil
				})

			ids := []uuid.UUID{parent.ID, child.ID}
			if asked.childFirst {
				ids = []uuid.UUID{child.ID, parent.ID}
			}

			if _, err := h.service.Apply(context.Background(), workspaceID, service.ApplyBulkInput{
				Set:    entity.BulkSet{IssueIDs: ids},
				Change: entity.BulkChange{StateID: &done.ID},
			}); err != nil {
				t.Fatalf("Apply: %v", err)
			}

			if outcomes[child.ID] != entity.BulkOutcomeApplied {
				t.Errorf("the child was recorded as %q, want applied", outcomes[child.ID])
			}

			if outcomes[parent.ID] != asked.parent {
				t.Errorf("the parent was recorded as %q, want %q", outcomes[parent.ID], asked.parent)
			}
		})
	}
}
