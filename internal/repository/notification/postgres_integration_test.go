package notification_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres"
	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
	"github.com/usenorn/norn/internal/repository"
	"github.com/usenorn/norn/internal/repository/notification"
)

type inboxFixture struct {
	client      *postgres.Client
	repository  repository.Notification
	workspaceID uuid.UUID
	readerID    uuid.UUID
	actorID     uuid.UUID
	started     time.Time
}

func newInboxFixture(t *testing.T) *inboxFixture {
	t.Helper()

	client := postgrestest.Scratch(t, "norn_inbox")

	f := &inboxFixture{
		client:      client,
		repository:  notification.New(client),
		workspaceID: uuid.New(),
		readerID:    uuid.New(),
		actorID:     uuid.New(),
		started:     time.Now().UTC().Add(-time.Hour).Truncate(time.Second),
	}

	f.exec(t, "INSERT INTO workspaces (id, slug, name) VALUES ($1, $2, 'Northwind')",
		f.workspaceID, "northwind-"+f.workspaceID.String()[:8])

	for _, accountID := range []uuid.UUID{f.readerID, f.actorID} {
		f.exec(t, `INSERT INTO accounts (id, status, email, display_name, timezone)
                   VALUES ($1, 'active', $2, 'Rae', 'UTC')`,
			accountID, accountID.String()+"@northwind.example")
		f.exec(t, `INSERT INTO workspace_memberships (workspace_id, account_id, role)
                   VALUES ($1, $2, 'member')`, f.workspaceID, accountID)
	}

	return f
}

func (f *inboxFixture) exec(t *testing.T, query string, args ...any) {
	t.Helper()

	if _, err := f.client.ExecContext(context.Background(), query, args...); err != nil {
		t.Fatalf("write the fixture: %v", err)
	}
}

func (f *inboxFixture) team(t *testing.T, key string) uuid.UUID {
	t.Helper()

	teamID := uuid.New()

	f.exec(t, "INSERT INTO workspace_teams (id, workspace_id, key, name) VALUES ($1, $2, $3, $3)",
		teamID, f.workspaceID, key)

	return teamID
}

func (f *inboxFixture) deliver(t *testing.T, teamID uuid.UUID, minute int, channels entity.NotificationChannels) {
	t.Helper()

	eventID := uuid.New()

	f.exec(t, `INSERT INTO workspace_notification_events (
                   id, workspace_id, subject_kind, subject_id, team_id, kind,
                   actor_account_id, actor_kind, target_account_id, created_at
               ) VALUES ($1, $2, 'team', $3, $3, 'membership', $4, 'user', $5, $6)`,
		eventID, f.workspaceID, teamID, f.actorID, f.readerID,
		f.started.Add(time.Duration(minute)*time.Minute))

	if err := f.repository.Deliver(context.Background(), f.workspaceID, []repository.NotificationDelivery{{
		EventID:   eventID,
		AccountID: f.readerID,
		Reason:    entity.NotificationReasonMembership,
		Channels:  channels,
	}}); err != nil {
		t.Fatalf("deliver: %v", err)
	}
}

func (f *inboxFixture) inbox(t *testing.T, page entity.NotificationPage) []entity.Notification {
	t.Helper()

	listed, err := f.repository.ListInbox(context.Background(), f.workspaceID, f.readerID, page)
	if err != nil {
		t.Fatalf("list the inbox: %v", err)
	}

	return listed
}

func (f *inboxFixture) unread(t *testing.T) int {
	t.Helper()

	unread, err := f.repository.Unread(context.Background(), f.workspaceID, f.readerID)
	if err != nil {
		t.Fatalf("count unread: %v", err)
	}

	return unread
}

var (
	inboxOnly = entity.NotificationChannels{Inbox: true}
	emailOnly = entity.NotificationChannels{Email: true}
)

func TestTheInboxFoldsDeliveriesIntoOneEntryPerSubjectNewestFirst(t *testing.T) {
	f := newInboxFixture(t)

	older := f.team(t, "OLD")
	newer := f.team(t, "NEW")
	mailed := f.team(t, "MAIL")

	f.deliver(t, older, 1, inboxOnly)
	f.deliver(t, newer, 2, inboxOnly)
	f.deliver(t, older, 3, inboxOnly)
	f.deliver(t, newer, 4, inboxOnly)
	f.deliver(t, mailed, 5, emailOnly)

	all := entity.NotificationPage{Filter: entity.NotificationFilterAll, Limit: 10}

	listed := f.inbox(t, all)
	if len(listed) != 2 || listed[0].Subject.ID != newer || listed[1].Subject.ID != older {
		t.Fatalf("listed %+v, want the newer team then the older one and nothing mailed-only", listed)
	}

	if listed[0].UnreadCount != 2 || !listed[0].LastEventAt.Equal(f.started.Add(4*time.Minute)) {
		t.Fatalf("the newer entry reads %+v, want two unread ending at minute four", listed[0])
	}

	if unread := f.unread(t); unread != 2 {
		t.Fatalf("counted %d unread, want 2", unread)
	}

	first := f.inbox(t, entity.NotificationPage{Filter: entity.NotificationFilterAll, Limit: 1})
	cursor := first[0].Cursor()

	second := f.inbox(t, entity.NotificationPage{Filter: entity.NotificationFilterAll, Limit: 1, Cursor: &cursor})
	if len(second) != 1 || second[0].Subject.ID != older {
		t.Fatalf("the page after the newer entry holds %+v, want the older one", second)
	}
}

func TestReadingSettlesAnEntryUntilSomethingNewArrives(t *testing.T) {
	f := newInboxFixture(t)

	quiet := f.team(t, "QUIET")
	busy := f.team(t, "BUSY")

	f.deliver(t, quiet, 1, inboxOnly)
	f.deliver(t, busy, 2, inboxOnly)

	ctx := context.Background()
	unreadOnly := entity.NotificationPage{Filter: entity.NotificationFilterUnread, Limit: 10}

	if err := f.repository.MarkRead(
		ctx, f.workspaceID, f.readerID,
		entity.NotificationSubject{Kind: entity.NotificationSubjectTeam, ID: busy},
		f.started.Add(10*time.Minute),
	); err != nil {
		t.Fatalf("mark read: %v", err)
	}

	if listed := f.inbox(t, unreadOnly); len(listed) != 1 || listed[0].Subject.ID != quiet {
		t.Fatalf("unread holds %+v, want only the team nobody opened", listed)
	}

	f.deliver(t, busy, 20, inboxOnly)

	if unread := f.unread(t); unread != 2 {
		t.Fatalf("counted %d unread after a new event on a read entry, want 2", unread)
	}

	if err := f.repository.MarkAllRead(ctx, f.workspaceID, f.readerID, f.started.Add(30*time.Minute)); err != nil {
		t.Fatalf("mark all read: %v", err)
	}

	if unread := f.unread(t); unread != 0 {
		t.Fatalf("counted %d unread after reading everything, want 0", unread)
	}

	if listed := f.inbox(t, entity.NotificationPage{Filter: entity.NotificationFilterAll, Limit: 10}); len(listed) != 2 {
		t.Fatalf("the full inbox holds %d entries after reading everything, want both kept", len(listed))
	}
}

func TestWakingASnoozedEntryBringsItBackUnread(t *testing.T) {
	f := newInboxFixture(t)

	team := f.team(t, "LATER")
	subject := entity.NotificationSubject{Kind: entity.NotificationSubjectTeam, ID: team}
	page := entity.NotificationPage{Filter: entity.NotificationFilterUnread, Limit: 10}
	ctx := context.Background()

	f.deliver(t, team, 1, inboxOnly)

	if err := f.repository.Snooze(
		ctx, f.workspaceID, f.readerID, subject, time.Now().Add(time.Hour),
	); err != nil {
		t.Fatalf("snooze: %v", err)
	}

	if listed := f.inbox(t, page); len(listed) != 0 {
		t.Fatalf("a snoozed entry is still listed: %+v", listed)
	}

	if err := f.repository.Wake(ctx, f.workspaceID, f.readerID, subject); err != nil {
		t.Fatalf("wake: %v", err)
	}

	if listed := f.inbox(t, page); len(listed) != 1 || listed[0].Subject.ID != team {
		t.Fatalf("unread holds %+v after waking, want the entry back", listed)
	}

	if unread := f.unread(t); unread != 1 {
		t.Fatalf("counted %d unread after waking, want 1", unread)
	}
}

func TestAnEntryDisappearsTheMomentItsSubjectIsNoLongerVisible(t *testing.T) {
	f := newInboxFixture(t)

	open := f.team(t, "OPEN")
	closed := f.team(t, "SHUT")

	f.deliver(t, open, 1, inboxOnly)
	f.deliver(t, closed, 2, inboxOnly)

	f.exec(t, "UPDATE workspace_teams SET visibility = 'private' WHERE id = $1", closed)

	all := entity.NotificationPage{Filter: entity.NotificationFilterAll, Limit: 10}

	if listed := f.inbox(t, all); len(listed) != 1 || listed[0].Subject.ID != open {
		t.Fatalf("listed %+v, want the private team's entry gone for a non-member", listed)
	}

	if unread := f.unread(t); unread != 1 {
		t.Fatalf("the badge counts %d, want 1: a number that includes a hidden team discloses it", unread)
	}

	f.exec(t, "INSERT INTO workspace_team_members (workspace_id, team_id, account_id) VALUES ($1, $2, $3)",
		f.workspaceID, closed, f.readerID)

	if listed := f.inbox(t, all); len(listed) != 2 {
		t.Fatalf("listed %d entries once the reader joined the private team, want it back", len(listed))
	}
}
