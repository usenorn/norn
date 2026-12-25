package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
)

//go:generate go tool mockgen -source=issue.go -destination=issue/mock_issue.go -package=issue -mock_names=Issue=MockIssue

type IssueVersion struct {
	IssueID uuid.UUID
	Version int
}

type IssueUpdate struct {
	IssueVersion
	Timestamps *entity.StateTimestamps
}

type IssueSharedChange struct {
	StateID       *uuid.UUID
	Priority      *entity.IssuePriority
	Assignee      *uuid.UUID
	ClearAssignee bool
	CycleID       *uuid.UUID
	ClearCycle    bool
}

type IssueStatusUpdate struct {
	IssueVersion
	Lifecycle entity.IssueLifecycle
}

type Issue interface {
	SetSCMAutomationSuppressed(ctx context.Context, workspaceID, issueID uuid.UUID, suppressed bool) error
	Create(ctx context.Context, issue entity.Issue) (entity.Issue, error)
	GetVisible(ctx context.Context, workspaceID, issueID uuid.UUID, scope entity.TeamScope) (entity.Issue, error)
	GetVisibleBrief(ctx context.Context, workspaceID, issueID uuid.UUID, scope entity.TeamScope) (entity.Issue, error)
	WithSurroundings(ctx context.Context, issue entity.Issue, scope entity.TeamScope) (entity.Issue, error)
	VisibleExists(ctx context.Context, workspaceID, issueID uuid.UUID, scope entity.TeamScope) error
	GetVisibleByReference(ctx context.Context, workspaceID uuid.UUID, reference entity.IssueReference, scope entity.TeamScope) (entity.Issue, error)
	ListVisibleByNumber(ctx context.Context, workspaceID uuid.UUID, number, limit int, scope entity.TeamScope) ([]entity.Issue, error)
	ListVisible(ctx context.Context, scope entity.TeamScope, page entity.IssuePage) ([]entity.Issue, error)
	LockByID(ctx context.Context, workspaceID, issueID uuid.UUID, scope entity.TeamScope) (entity.Issue, error)
	Update(ctx context.Context, issueID uuid.UUID, expectedVersion int, change entity.IssueChange, timestamps *entity.StateTimestamps, changedAt time.Time) (entity.Issue, error)
	UpdateAll(ctx context.Context, updates []IssueUpdate, change IssueSharedChange, changedAt time.Time) ([]uuid.UUID, error)
	MoveToTeam(ctx context.Context, issueID uuid.UUID, expectedVersion int, teamID, stateID uuid.UUID, timestamps entity.StateTimestamps, changedAt time.Time) (entity.Issue, error)
	SetStatus(ctx context.Context, issueID uuid.UUID, expectedVersion int, lifecycle entity.IssueLifecycle, changedAt time.Time) (entity.Issue, error)
	SetStatusAll(ctx context.Context, updates []IssueStatusUpdate, changedAt time.Time) ([]uuid.UUID, error)
	Purge(ctx context.Context, issueID uuid.UUID, due time.Time) error
	PurgeImported(ctx context.Context, workspaceID uuid.UUID, ids []uuid.UUID) (int, error)
	StampLabels(ctx context.Context, issueID uuid.UUID, expectedVersion int, changedAt time.Time) (entity.Issue, error)
	StampLabelsAll(ctx context.Context, versions []IssueVersion, changedAt time.Time) ([]uuid.UUID, error)
	ReassignState(ctx context.Context, fromStateID, toStateID uuid.UUID) error
	ListByStateID(ctx context.Context, stateID uuid.UUID) ([]entity.Issue, error)
	ListVisibleByIDs(ctx context.Context, scope entity.TeamScope, issueIDs []uuid.UUID) ([]entity.Issue, error)
	ListDescribedByIDs(ctx context.Context, scope entity.TeamScope, issueIDs []uuid.UUID) ([]entity.Issue, error)
	LockByCycleID(ctx context.Context, cycleID uuid.UUID) ([]entity.Issue, error)
	LockByIDs(ctx context.Context, workspaceID uuid.UUID, issueIDs []uuid.UUID, scope entity.TeamScope) ([]entity.Issue, error)
	CyclesOf(ctx context.Context, workspaceID uuid.UUID, issueIDs []uuid.UUID, scope entity.TeamScope) (map[uuid.UUID]uuid.UUID, error)
	CycleOf(ctx context.Context, workspaceID, issueID uuid.UUID, scope entity.TeamScope) (uuid.UUID, error)
	Ancestors(ctx context.Context, issueID uuid.UUID) ([]uuid.UUID, error)
	SubtreeHeight(ctx context.Context, issueID uuid.UUID) (int, error)
	SetParent(ctx context.Context, issueID uuid.UUID, expectedVersion int, parentID *uuid.UUID, depth int, changedAt time.Time) (entity.Issue, error)
	ListChildren(ctx context.Context, workspaceID, parentID uuid.UUID, scope entity.TeamScope) ([]entity.Issue, error)
	ListChildrenOf(ctx context.Context, workspaceID uuid.UUID, parentIDs []uuid.UUID, scope entity.TeamScope) ([]entity.Issue, error)
	ProgressByCategory(ctx context.Context, scope entity.TeamScope, teamID *uuid.UUID) (entity.IssueProgress, error)
	ProgressByCycle(ctx context.Context, scope entity.TeamScope, cycleID uuid.UUID) (entity.IssueProgress, error)
	ProgressByProject(ctx context.Context, scope entity.TeamScope, projectID uuid.UUID) (entity.ProjectIssueProgress, error)
	TallyByGroup(ctx context.Context, scope entity.TeamScope, page entity.IssuePage, groupBy entity.IssueGroupBy) ([]entity.IssueGroupTally, error)
	ListVisibleByGroup(
		ctx context.Context,
		scope entity.TeamScope,
		page entity.IssuePage,
		groupBy entity.IssueGroupBy,
		tallies []entity.IssueGroupTally,
	) ([]entity.IssueGroupSlice, error)
	RanksOf(ctx context.Context, workspaceID uuid.UUID, issueIDs []uuid.UUID, scope entity.TeamScope) (map[uuid.UUID]string, error)
	LowestRank(ctx context.Context, workspaceID uuid.UUID) (string, error)
	MoveIssuesToCycle(ctx context.Context, issueIDs []uuid.UUID, from uuid.UUID, cycleID *uuid.UUID, changedAt time.Time) (int, error)
}
