package eventstream

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/valkey"
	"github.com/usenorn/norn/internal/repository"
)

const (
	keyPrefix     = "norn:events:"
	wakeKeyPrefix = "norn:events:wake:"
)

const (
	fieldKind    = "kind"
	fieldTeam    = "team"
	fieldSubject = "subject"
	fieldIssue   = "issue"
	fieldAccount = "account"
	fieldActor   = "actor"
	fieldPayload = "payload"
)

type eventStream struct {
	writer *valkey.Client
	reader *valkey.Client
}

func New(writer *valkey.Client, reader *ReadClient) repository.EventStream {
	return &eventStream{writer: writer, reader: reader.Client}
}

func key(workspaceID uuid.UUID) string {
	return keyPrefix + workspaceID.String()
}

func identifier(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}

	return id.String()
}

func (s *eventStream) Publish(ctx context.Context, event entity.Event) error {
	if err := s.writer.XAdd(ctx, &redis.XAddArgs{
		Stream: key(event.WorkspaceID),
		MaxLen: entity.EventStreamWindow,
		Approx: true,
		Values: map[string]any{
			fieldKind:    string(event.Kind),
			fieldTeam:    identifier(event.TeamID),
			fieldSubject: identifier(event.SubjectID),
			fieldIssue:   identifier(event.IssueID),
			fieldAccount: identifier(event.AccountID),
			fieldActor:   identifier(event.ActorID),
			fieldPayload: string(event.Payload),
		},
	}).Err(); err != nil {
		return fmt.Errorf("publish event: %w", err)
	}

	return nil
}

func (s *eventStream) Since(
	ctx context.Context,
	workspaceID uuid.UUID,
	cursor string,
) ([]entity.Event, error) {
	oldest, err := s.writer.XRangeN(ctx, key(workspaceID), "-", "+", 1).Result()
	if err != nil {
		return nil, fmt.Errorf("read oldest event: %w", err)
	}

	if len(oldest) > 0 && entity.EventPosition(oldest[0].ID).Follows(entity.EventPosition(cursor)) {
		return nil, entity.ErrEventStreamLapsed
	}

	messages, err := s.writer.XRangeN(
		ctx, key(workspaceID), "("+cursor, "+", entity.EventStreamWindow,
	).Result()
	if err != nil {
		return nil, fmt.Errorf("read missed events: %w", err)
	}

	return decode(workspaceID, messages), nil
}

func (s *eventStream) Read(
	ctx context.Context,
	readerID uuid.UUID,
	cursors map[uuid.UUID]string,
) ([]entity.Event, error) {
	names := make([]string, 0, len(cursors)+1)
	after := make([]string, 0, len(cursors)+1)
	workspaces := make(map[string]uuid.UUID, len(cursors))

	for workspaceID, cursor := range cursors {
		name := key(workspaceID)
		names = append(names, name)
		after = append(after, cursor)
		workspaces[name] = workspaceID
	}

	wake := wakeKeyPrefix + readerID.String()
	names = append(names, wake)
	after = append(after, "0-0")

	streams, err := s.reader.XRead(ctx, &redis.XReadArgs{
		Streams: append(names, after...),
		Block:   entity.EventBlockSeconds * time.Second,
	}).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}

		return nil, fmt.Errorf("read events: %w", err)
	}

	events := make([]entity.Event, 0)

	for _, stream := range streams {
		if stream.Stream == wake {
			if err := s.writer.Del(ctx, wake).Err(); err != nil {
				return nil, fmt.Errorf("settle event reader wake: %w", err)
			}

			continue
		}

		events = append(events, decode(workspaces[stream.Stream], stream.Messages)...)
	}

	return events, nil
}

func (s *eventStream) Wake(ctx context.Context, readerID uuid.UUID) error {
	wake := wakeKeyPrefix + readerID.String()
	pipe := s.writer.TxPipeline()
	pipe.XAdd(ctx, &redis.XAddArgs{Stream: wake, MaxLen: 1, Values: map[string]any{fieldKind: "wake"}})
	pipe.Expire(ctx, wake, entity.EventWakeLifetime)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("wake event reader: %w", err)
	}

	return nil
}

func (s *eventStream) Latest(ctx context.Context, workspaceID uuid.UUID) (string, error) {
	messages, err := s.writer.XRevRangeN(ctx, key(workspaceID), "+", "-", 1).Result()
	if err != nil {
		return "", fmt.Errorf("read latest event: %w", err)
	}

	if len(messages) == 0 {
		return "0-0", nil
	}

	return messages[0].ID, nil
}

func decode(workspaceID uuid.UUID, messages []redis.XMessage) []entity.Event {
	events := make([]entity.Event, 0, len(messages))

	for _, message := range messages {
		events = append(events, entity.Event{
			ID:          message.ID,
			WorkspaceID: workspaceID,
			Kind:        entity.EventKind(text(message.Values[fieldKind])),
			TeamID:      parse(message.Values[fieldTeam]),
			SubjectID:   parse(message.Values[fieldSubject]),
			IssueID:     parse(message.Values[fieldIssue]),
			AccountID:   parse(message.Values[fieldAccount]),
			ActorID:     parse(message.Values[fieldActor]),
			Payload:     []byte(text(message.Values[fieldPayload])),
		})
	}

	return events
}

func text(value any) string {
	found, ok := value.(string)
	if !ok {
		return ""
	}

	return found
}

func parse(value any) uuid.UUID {
	parsed, err := uuid.Parse(text(value))
	if err != nil {
		return uuid.Nil
	}

	return parsed
}
