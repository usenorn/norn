package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
)

//go:generate go tool mockgen -source=notifications.go -destination=notification/mock_notifications.go -package=notification -mock_names=NotificationEmitter=MockNotificationEmitter,Notifications=MockNotifications

type NotificationEmitter interface {
	Record(ctx context.Context, event entity.NotificationEvent) error
}

type ListNotificationsInput struct {
	Filter entity.NotificationFilter
	Limit  int
	Cursor string
}

type Inbox struct {
	Notifications []entity.Notification
	Unread        int
	NextCursor    string
}

type NotificationSettingsView struct {
	Global         entity.NotificationPreferences
	Team           entity.NotificationPreferences
	TeamOverridden bool
}

type Notifications interface {
	Inbox(ctx context.Context, workspaceID uuid.UUID, input ListNotificationsInput) (Inbox, error)
	Unread(ctx context.Context, workspaceID uuid.UUID) (int, error)
	MarkRead(ctx context.Context, workspaceID uuid.UUID, subject entity.NotificationSubject) error
	MarkAllRead(ctx context.Context, workspaceID uuid.UUID) error
	Snooze(
		ctx context.Context,
		workspaceID uuid.UUID,
		subject entity.NotificationSubject,
		until time.Time,
	) error
	Wake(ctx context.Context, workspaceID uuid.UUID, subject entity.NotificationSubject) error
	Following(ctx context.Context, workspaceID, issueID uuid.UUID) (entity.IssueFollower, error)
	Followers(ctx context.Context, workspaceID, issueID uuid.UUID) ([]entity.IssueFollower, error)
	SetFollowing(
		ctx context.Context,
		workspaceID, issueID uuid.UUID,
		state entity.FollowState,
	) (entity.IssueFollower, error)
	Settings(ctx context.Context, workspaceID, teamID uuid.UUID) (NotificationSettingsView, error)
	SaveSettings(
		ctx context.Context,
		workspaceID, teamID uuid.UUID,
		preferences entity.NotificationPreferences,
	) (NotificationSettingsView, error)
	ClearSettings(ctx context.Context, workspaceID, teamID uuid.UUID) (NotificationSettingsView, error)
	DecisionChannel(ctx context.Context, workspaceID uuid.UUID) (entity.DecisionChannel, error)
	SetDecisionChannel(
		ctx context.Context, workspaceID uuid.UUID, channel entity.DecisionChannel,
	) (entity.DecisionChannel, error)
	FanOut(ctx context.Context) (int, error)
	Digest(ctx context.Context, now time.Time) error
}
