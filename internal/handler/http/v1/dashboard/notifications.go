package dashboard

import (
	"context"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/service"
	api "github.com/usenorn/norn/pkg/http/v1/dashboard"
)

func (h *handler) CountUnreadWorkspaceNotifications(
	ctx context.Context,
	request api.CountUnreadWorkspaceNotificationsRequestObject,
) (api.CountUnreadWorkspaceNotificationsResponseObject, error) {
	unread, err := h.notifications.Unread(ctx, request.WorkspaceId)
	if err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.CountUnreadWorkspaceNotifications200JSONResponse{Unread: int32(unread)}, nil
}

func (h *handler) ListWorkspaceNotifications(
	ctx context.Context,
	request api.ListWorkspaceNotificationsRequestObject,
) (api.ListWorkspaceNotificationsResponseObject, error) {
	input := service.ListNotificationsInput{}

	if request.Params.Filter != nil {
		input.Filter = entity.NotificationFilter(*request.Params.Filter)
	}

	if request.Params.Limit != nil {
		input.Limit = int(*request.Params.Limit)
	}

	if request.Params.Cursor != nil {
		input.Cursor = *request.Params.Cursor
	}

	inbox, err := h.notifications.Inbox(ctx, request.WorkspaceId, input)
	if err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.ListWorkspaceNotifications200JSONResponse(notificationPageDTO(inbox)), nil
}

func (h *handler) ReadAllWorkspaceNotifications(
	ctx context.Context,
	request api.ReadAllWorkspaceNotificationsRequestObject,
) (api.ReadAllWorkspaceNotificationsResponseObject, error) {
	if err := h.notifications.MarkAllRead(ctx, request.WorkspaceId); err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.ReadAllWorkspaceNotifications204Response{}, nil
}

func (h *handler) ReadWorkspaceNotification(
	ctx context.Context,
	request api.ReadWorkspaceNotificationRequestObject,
) (api.ReadWorkspaceNotificationResponseObject, error) {
	subject := entity.NotificationSubject{
		Kind: entity.NotificationSubjectKind(request.SubjectKind),
		ID:   request.SubjectId,
	}

	if err := h.notifications.MarkRead(ctx, request.WorkspaceId, subject); err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.ReadWorkspaceNotification204Response{}, nil
}

func (h *handler) SnoozeWorkspaceNotification(
	ctx context.Context,
	request api.SnoozeWorkspaceNotificationRequestObject,
) (api.SnoozeWorkspaceNotificationResponseObject, error) {
	subject := entity.NotificationSubject{
		Kind: entity.NotificationSubjectKind(request.SubjectKind),
		ID:   request.SubjectId,
	}

	if err := h.notifications.Snooze(
		ctx, request.WorkspaceId, subject, request.Body.Until,
	); err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.SnoozeWorkspaceNotification204Response{}, nil
}

func (h *handler) WakeWorkspaceNotification(
	ctx context.Context,
	request api.WakeWorkspaceNotificationRequestObject,
) (api.WakeWorkspaceNotificationResponseObject, error) {
	subject := entity.NotificationSubject{
		Kind: entity.NotificationSubjectKind(request.SubjectKind),
		ID:   request.SubjectId,
	}

	if err := h.notifications.Wake(ctx, request.WorkspaceId, subject); err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.WakeWorkspaceNotification204Response{}, nil
}

func (h *handler) GetWorkspaceIssueFollow(
	ctx context.Context,
	request api.GetWorkspaceIssueFollowRequestObject,
) (api.GetWorkspaceIssueFollowResponseObject, error) {
	follower, err := h.notifications.Following(ctx, request.WorkspaceId, request.IssueId)
	if err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.GetWorkspaceIssueFollow200JSONResponse(issueFollowDTO(follower)), nil
}

func (h *handler) ListWorkspaceIssueFollowers(
	ctx context.Context,
	request api.ListWorkspaceIssueFollowersRequestObject,
) (api.ListWorkspaceIssueFollowersResponseObject, error) {
	followers, err := h.notifications.Followers(ctx, request.WorkspaceId, request.IssueId)
	if err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	watching := make([]api.IssueFollower, len(followers))
	for i, follower := range followers {
		watching[i] = api.IssueFollower{AccountId: follower.AccountID}
	}

	return api.ListWorkspaceIssueFollowers200JSONResponse{Followers: watching}, nil
}

func (h *handler) SetWorkspaceIssueFollow(
	ctx context.Context,
	request api.SetWorkspaceIssueFollowRequestObject,
) (api.SetWorkspaceIssueFollowResponseObject, error) {
	follower, err := h.notifications.SetFollowing(
		ctx, request.WorkspaceId, request.IssueId, entity.FollowState(request.Body.State),
	)
	if err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.SetWorkspaceIssueFollow200JSONResponse(issueFollowDTO(follower)), nil
}

func (h *handler) GetWorkspaceNotificationSettings(
	ctx context.Context,
	request api.GetWorkspaceNotificationSettingsRequestObject,
) (api.GetWorkspaceNotificationSettingsResponseObject, error) {
	view, err := h.notifications.Settings(ctx, request.WorkspaceId, uuid.Nil)
	if err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.GetWorkspaceNotificationSettings200JSONResponse(notificationSettingsDTO(view)), nil
}

func (h *handler) SetWorkspaceNotificationSettings(
	ctx context.Context,
	request api.SetWorkspaceNotificationSettingsRequestObject,
) (api.SetWorkspaceNotificationSettingsResponseObject, error) {
	view, err := h.notifications.SaveSettings(
		ctx, request.WorkspaceId, uuid.Nil, notificationPreferences(*request.Body),
	)
	if err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.SetWorkspaceNotificationSettings200JSONResponse(notificationSettingsDTO(view)), nil
}

func (h *handler) GetWorkspaceTeamNotificationSettings(
	ctx context.Context,
	request api.GetWorkspaceTeamNotificationSettingsRequestObject,
) (api.GetWorkspaceTeamNotificationSettingsResponseObject, error) {
	view, err := h.notifications.Settings(ctx, request.WorkspaceId, request.TeamId)
	if err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.GetWorkspaceTeamNotificationSettings200JSONResponse(notificationSettingsDTO(view)), nil
}

func (h *handler) SetWorkspaceTeamNotificationSettings(
	ctx context.Context,
	request api.SetWorkspaceTeamNotificationSettingsRequestObject,
) (api.SetWorkspaceTeamNotificationSettingsResponseObject, error) {
	view, err := h.notifications.SaveSettings(
		ctx, request.WorkspaceId, request.TeamId, notificationPreferences(*request.Body),
	)
	if err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.SetWorkspaceTeamNotificationSettings200JSONResponse(notificationSettingsDTO(view)), nil
}

func (h *handler) ClearWorkspaceTeamNotificationSettings(
	ctx context.Context,
	request api.ClearWorkspaceTeamNotificationSettingsRequestObject,
) (api.ClearWorkspaceTeamNotificationSettingsResponseObject, error) {
	view, err := h.notifications.ClearSettings(ctx, request.WorkspaceId, request.TeamId)
	if err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.ClearWorkspaceTeamNotificationSettings200JSONResponse(notificationSettingsDTO(view)), nil
}

func (h *handler) GetWorkspaceDecisionChannel(
	ctx context.Context,
	request api.GetWorkspaceDecisionChannelRequestObject,
) (api.GetWorkspaceDecisionChannelResponseObject, error) {
	channel, err := h.notifications.DecisionChannel(ctx, request.WorkspaceId)
	if err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.GetWorkspaceDecisionChannel200JSONResponse{Channel: api.DecisionChannel(channel)}, nil
}

func (h *handler) SetWorkspaceDecisionChannel(
	ctx context.Context,
	request api.SetWorkspaceDecisionChannelRequestObject,
) (api.SetWorkspaceDecisionChannelResponseObject, error) {
	channel, err := h.notifications.SetDecisionChannel(
		ctx, request.WorkspaceId, entity.DecisionChannel(request.Body.Channel),
	)
	if err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.SetWorkspaceDecisionChannel200JSONResponse{Channel: api.DecisionChannel(channel)}, nil
}
