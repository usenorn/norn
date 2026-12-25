package dashboard

import (
	"encoding/json"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/service"
	api "github.com/usenorn/norn/pkg/http/v1/dashboard"
)

func accountDTO(account entity.Account) api.Account {
	dto := api.Account{
		Id:          account.ID,
		Status:      api.AccountStatus(account.Status),
		Email:       account.Email,
		DisplayName: account.DisplayName,
		Timezone:    account.Timezone,
		HasPassword: account.HasPassword(),
		CreatedAt:   account.CreatedAt,
	}

	if account.AvatarObjectKey != "" {
		avatarPath := "/v1/accounts/" + account.ID.String() + "/avatar"
		dto.AvatarUrl = &avatarPath
	}

	return dto
}

func emailChangeDTO(change entity.EmailChange) api.EmailChange {
	return api.EmailChange{
		Id:          change.ID,
		NewEmail:    change.NewEmail,
		RequestedAt: change.RequestedAt,
		ExpiresAt:   change.ExpiresAt,
	}
}

func workspaceDTO(workspace entity.Workspace) api.Workspace {
	dto := api.Workspace{
		Id:                  workspace.ID,
		Slug:                workspace.Slug,
		Name:                workspace.Name,
		Status:              api.WorkspaceStatus(workspace.Status),
		Timezone:            workspace.Timezone,
		WeekStartsOn:        api.WeekDay(workspace.WeekStartsOn),
		DefaultTeamId:       workspace.DefaultTeamID,
		DeletionRequestedAt: workspace.DeletionRequestedAt,
		PurgeAfter:          workspace.PurgeAfter,
		CreatedAt:           workspace.CreatedAt,
	}

	dto.AgentInstructions = nilIfEmpty(workspace.AgentInstructions)

	if workspace.LogoObjectKey != "" {
		version := strings.TrimSuffix(path.Base(workspace.LogoObjectKey), path.Ext(workspace.LogoObjectKey))
		logoPath := "/v1/workspaces/" + workspace.ID.String() + "/logo?v=" + version
		dto.LogoUrl = &logoPath
	}

	return dto
}

func workspaceDTOs(workspaces []entity.Workspace) []api.Workspace {
	dtos := make([]api.Workspace, len(workspaces))
	for i, workspace := range workspaces {
		dtos[i] = workspaceDTO(workspace)
	}

	return dtos
}

func membershipDTO(member entity.WorkspaceMember) api.Membership {
	dto := api.Membership{
		WorkspaceId: member.Membership.WorkspaceID,
		AccountId:   member.Membership.AccountID,
		Role:        api.MembershipRole(member.Membership.Role),
		Source:      api.MembershipSource(member.Membership.Source),
	}

	if member.AccountKind != "" {
		kind := api.AccountKind(member.AccountKind)
		dto.Kind = &kind
	}

	if member.DisplayName != "" {
		dto.DisplayName = &member.DisplayName
	}

	if member.Email != "" {
		dto.Email = &member.Email
	}

	if !member.Membership.CreatedAt.IsZero() {
		joinedAt := member.Membership.CreatedAt
		dto.JoinedAt = &joinedAt
	}

	if member.Membership.LastActiveAt != nil {
		dto.LastActiveAt = member.Membership.LastActiveAt
	}

	if member.Membership.LastAuthMethod != "" {
		method := api.SessionAuthMethod(member.Membership.LastAuthMethod)
		dto.LastAuthMethod = &method
	}

	dto.ReadsAudit = &member.Membership.ReadsAudit
	dto.HasRunner = &member.HasRunner

	if member.OwnerAccountID != uuid.Nil {
		owner := member.OwnerAccountID
		dto.OwnerAccountId = &owner
	}

	dto.DeactivatedAt = member.Membership.DeactivatedAt

	return dto
}

func memberPageDTO(page service.MemberPage) api.MemberPage {
	dto := api.MemberPage{Members: membershipDTOs(page.Members)}

	if page.NextCursor != "" {
		dto.NextCursor = &page.NextCursor
	}

	return dto
}

func memberRemovalPreviewDTO(preview service.MemberRemoval) api.MemberRemovalPreview {
	return api.MemberRemovalPreview{
		Member:           membershipDTO(preview.Member),
		Teams:            teamDTOs(preview.Teams),
		SoleAdmin:        preview.SoleAdmin,
		DirectoryManaged: preview.DirectoryManaged,
	}
}

func teamDTO(team entity.Team) api.Team {
	dto := api.Team{
		Id:          team.ID,
		WorkspaceId: team.WorkspaceID,
		Key:         team.Key,
		Name:        team.Name,
		Description: team.Description,
		Icon:        team.Icon,
		IconColor:   api.TeamColor(team.IconColor),
		Estimation:  api.TeamEstimation(team.Estimation),
		Status:      api.TeamStatus(team.Status),
		Visibility:  api.TeamVisibility(team.Visibility),
		CreatedAt:   team.CreatedAt,
	}

	if team.ArchivedAt != nil {
		dto.ArchivedAt = team.ArchivedAt
	}

	return dto
}

func teamDTOs(teams []entity.Team) []api.Team {
	dtos := make([]api.Team, len(teams))
	for i, team := range teams {
		dtos[i] = teamDTO(team)
	}

	return dtos
}

func teamMemberDTO(member service.TeamMemberView) api.TeamMember {
	dto := api.TeamMember{
		TeamId:      member.Membership.TeamID,
		AccountId:   member.Membership.AccountID,
		DisplayName: member.DisplayName,
		Email:       member.Email,
	}

	if !member.Membership.CreatedAt.IsZero() {
		joinedAt := member.Membership.CreatedAt
		dto.JoinedAt = &joinedAt
	}

	return dto
}

func teamMemberDTOs(members []service.TeamMemberView) []api.TeamMember {
	dtos := make([]api.TeamMember, len(members))
	for i, member := range members {
		dtos[i] = teamMemberDTO(member)
	}

	return dtos
}

func sessionDTO(session entity.Session, currentID uuid.UUID) api.Session {
	client := api.SessionClient{
		UserAgent: &session.Client.UserAgent,
		Location: &api.SessionLocation{
			CountryCode: &session.Client.Location.CountryCode,
			City:        &session.Client.Location.City,
		},
	}

	if session.Client.IP.IsValid() {
		ip := session.Client.IP.String()
		client.Ip = &ip
	}

	return api.Session{
		Id:         session.ID,
		AuthMethod: api.SessionAuthMethod(session.AuthMethod),
		Client:     client,
		IssuedAt:   session.IssuedAt,
		LastUsedAt: session.LastUsedAt,
		ExpiresAt:  session.ExpiresAt(),
		Current:    session.ID == currentID,
	}
}

func sessionDTOs(sessions []entity.Session, currentID uuid.UUID) []api.Session {
	dtos := make([]api.Session, len(sessions))
	for i, session := range sessions {
		dtos[i] = sessionDTO(session, currentID)
	}

	return dtos
}

func workspaceAuthPolicyDTO(policy entity.WorkspaceAuthPolicy) api.WorkspaceAuthPolicy {
	return api.WorkspaceAuthPolicy{
		WorkspaceId: policy.WorkspaceID,
		Enforcement: api.AuthEnforcement(policy.Enforcement),
	}
}

func membershipDTOs(members []entity.WorkspaceMember) []api.Membership {
	dtos := make([]api.Membership, len(members))
	for i, member := range members {
		dtos[i] = membershipDTO(member)
	}

	return dtos
}

func invitationDTO(invitation entity.Invitation) api.Invitation {
	dto := api.Invitation{
		Id:          invitation.ID,
		WorkspaceId: invitation.WorkspaceID,
		Email:       invitation.Email,
		Role:        api.MembershipRole(invitation.Role),
		Status:      api.InvitationStatus(invitation.Status),
		Delivery:    api.InvitationDelivery(invitation.Delivery),
		InvitedAt:   invitation.InvitedAt,
		ExpiresAt:   invitation.ExpiresAt,
	}

	if invitation.AcceptedAt != nil {
		dto.AcceptedAt = invitation.AcceptedAt
	}

	if len(invitation.TeamIDs) > 0 {
		teamIDs := invitation.TeamIDs
		dto.TeamIds = &teamIDs
	}

	return dto
}

func invitationDTOs(invitations []entity.Invitation) []api.Invitation {
	dtos := make([]api.Invitation, len(invitations))
	for i, invitation := range invitations {
		dtos[i] = invitationDTO(invitation)
	}

	return dtos
}

func invitationResultDTO(result service.InvitationResult) api.InvitationResult {
	dto := api.InvitationResult{
		Email:   result.Email,
		Outcome: api.InvitationOutcome(result.Outcome),
	}

	if result.Outcome == entity.InvitationOutcomeCreated {
		invitation := invitationDTO(result.Invitation)
		dto.Invitation = &invitation
	}

	return dto
}

func invitationResultDTOs(results []service.InvitationResult) []api.InvitationResult {
	dtos := make([]api.InvitationResult, len(results))
	for i, result := range results {
		dtos[i] = invitationResultDTO(result)
	}

	return dtos
}

func invitationPreviewDTO(preview service.InvitationPreview) api.InvitationPreview {
	teams := preview.Teams
	if teams == nil {
		teams = []string{}
	}

	dto := api.InvitationPreview{
		Workspace: api.InvitationWorkspace{
			Slug: preview.Workspace.Slug,
			Name: preview.Workspace.Name,
		},
		Email:         preview.Email,
		Role:          api.MembershipRole(preview.Role),
		InvitedAt:     preview.InvitedAt,
		ExpiresAt:     preview.ExpiresAt,
		Teams:         teams,
		AccountExists: preview.AccountExists,
		SsoEnforced:   preview.SSOEnforced,
	}

	if preview.LogoURL != "" {
		logoURL := preview.LogoURL
		dto.Workspace.LogoUrl = &logoURL
	}

	if preview.InvitedBy != nil {
		dto.InvitedBy = &api.InvitationInviter{
			Name:  preview.InvitedBy.DisplayName,
			Email: preview.InvitedBy.Email,
		}
	}

	return dto
}

func signUpRequestedDTO(requested service.RequestedSignUp) api.SignUpRequested {
	return api.SignUpRequested{
		Email:       requested.Email,
		RequestedAt: requested.RequestedAt,
		ExpiresAt:   requested.ExpiresAt,
	}
}

func issueDTO(issue entity.Issue) api.Issue {
	summary := issueSummaryDTO(issue)

	return api.Issue{
		ArchivedAt:               summary.ArchivedAt,
		AssigneeAccountId:        summary.AssigneeAccountId,
		AssigneeName:             summary.AssigneeName,
		AutomationPaused:         summary.AutomationPaused,
		Blocked:                  summary.Blocked,
		ChildProgress:            summary.ChildProgress,
		CompletedAt:              summary.CompletedAt,
		CreatedAt:                summary.CreatedAt,
		CreatedByAccountId:       summary.CreatedByAccountId,
		CycleId:                  summary.CycleId,
		CycleNumber:              summary.CycleNumber,
		Depth:                    summary.Depth,
		Description:              issue.Description,
		DescriptionDoc:           documentDTO(issue.DescriptionDoc),
		DueOn:                    summary.DueOn,
		Estimate:                 summary.Estimate,
		Id:                       summary.Id,
		Labels:                   summary.Labels,
		Number:                   summary.Number,
		ParentId:                 summary.ParentId,
		ParentReference:          summary.ParentReference,
		Priority:                 summary.Priority,
		ProjectId:                summary.ProjectId,
		ProjectName:              summary.ProjectName,
		ProjectSlug:              summary.ProjectSlug,
		Reference:                summary.Reference,
		ReferenceKey:             summary.ReferenceKey,
		State:                    summary.State,
		StateEnteredAt:           summary.StateEnteredAt,
		Status:                   summary.Status,
		TeamId:                   summary.TeamId,
		TeamKey:                  summary.TeamKey,
		Title:                    summary.Title,
		TriageDecidedAt:          summary.TriageDecidedAt,
		TriageDecidedByAccountId: summary.TriageDecidedByAccountId,
		TriageDecidedByName:      summary.TriageDecidedByName,
		TriageSource:             summary.TriageSource,
		TriageState:              summary.TriageState,
		Version:                  summary.Version,
		WorkspaceId:              summary.WorkspaceId,
	}
}

func issueSummaryDTO(issue entity.Issue) api.IssueSummary {
	depth := int32(issue.Depth)
	blocked := issue.Blocked
	children := issueProgressDTO(issue.Children)

	dto := api.IssueSummary{
		State: api.IssueState{
			Id:       issue.State.ID,
			Name:     issue.State.Name,
			Category: api.StateCategory(issue.State.Category),
			Position: int32(issue.State.Position),
		},
		Id:             issue.ID,
		WorkspaceId:    issue.WorkspaceID,
		TeamId:         issue.TeamID,
		TeamKey:        issue.TeamKey,
		ReferenceKey:   issue.ReferenceKey,
		Version:        int32(issue.Version),
		Number:         int32(issue.Number),
		Reference:      issue.Reference(),
		Title:          issue.Title,
		Labels:         issueLabelDTOs(issue.Labels),
		Priority:       api.IssuePriority(issue.Priority),
		Status:         api.IssueStatus(issue.Status),
		Depth:          &depth,
		Blocked:        &blocked,
		ChildProgress:  &children,
		StateEnteredAt: issue.StateEnteredAt,
		CreatedAt:      issue.CreatedAt,
	}

	if issue.ParentIssueID != uuid.Nil {
		parent := issue.ParentIssueID
		dto.ParentId = &parent
	}

	if issue.CycleID != uuid.Nil {
		cycle := issue.CycleID
		number := int32(issue.CycleNumber)
		dto.CycleId = &cycle
		dto.CycleNumber = &number
	}

	if issue.ProjectID != uuid.Nil {
		project := issue.ProjectID
		dto.ProjectId = &project
		dto.ProjectName = nilIfEmpty(issue.ProjectName)
		dto.ProjectSlug = nilIfEmpty(issue.ProjectSlug)
	}

	dto.ParentReference = nilIfEmpty(issue.ParentReference)

	if issue.SCMAutomationSuppressed {
		dto.AutomationPaused = &issue.SCMAutomationSuppressed
	}

	if issue.ArchivedAt != nil {
		shelved := *issue.ArchivedAt
		dto.ArchivedAt = &shelved
	}

	if issue.AssigneeAccountID != uuid.Nil {
		assignee := issue.AssigneeAccountID
		dto.AssigneeAccountId = &assignee
		dto.AssigneeName = nilIfEmpty(issue.AssigneeName)
	}

	if issue.Estimate > 0 {
		estimate := int32(issue.Estimate)
		dto.Estimate = &estimate
	}

	if issue.DueOn != "" {
		due, err := time.Parse(time.DateOnly, issue.DueOn)
		if err == nil {
			day := openapi_types.Date{Time: due}
			dto.DueOn = &day
		}
	}

	dto.CompletedAt = issue.CompletedAt

	if issue.CreatedByAccountID != uuid.Nil {
		author := issue.CreatedByAccountID
		dto.CreatedByAccountId = &author
	}

	if issue.TriageState != "" {
		state := api.TriageState(issue.TriageState)
		dto.TriageState = &state
	}

	if issue.TriageSource != "" {
		source := api.TriageSource(issue.TriageSource)
		dto.TriageSource = &source
	}

	if issue.TriageDecidedBy != uuid.Nil {
		decider := issue.TriageDecidedBy
		dto.TriageDecidedByAccountId = &decider
		dto.TriageDecidedByName = nilIfEmpty(issue.TriageDecidedName)
	}

	dto.TriageDecidedAt = issue.TriageDecidedAt

	return dto
}

func issueRelationDTO(relation entity.IssueRelation) api.IssueRelation {
	dto := api.IssueRelation{
		Id:    relation.ID,
		Kind:  api.IssueRelationKind(relation.Kind),
		Issue: issueDTO(relation.Issue),
	}

	if !relation.CreatedAt.IsZero() {
		created := relation.CreatedAt
		dto.CreatedAt = &created
	}

	return dto
}

func issueRelationGroupDTOs(groups []entity.IssueRelationGroup) []api.IssueRelationGroup {
	dtos := make([]api.IssueRelationGroup, 0, len(groups))

	for _, group := range groups {
		relations := make([]api.IssueRelation, 0, len(group.Relations))

		for _, relation := range group.Relations {
			relations = append(relations, issueRelationDTO(relation))
		}

		dtos = append(dtos, api.IssueRelationGroup{
			Kind:      api.IssueRelationKind(group.Kind),
			Relations: relations,
		})
	}

	return dtos
}

func bulkResultDTO(
	action entity.BulkAction,
	outcomes []entity.BulkActionOutcome,
) api.BulkActionResult {
	dtos := make([]api.BulkActionOutcome, 0, len(outcomes))

	for _, outcome := range outcomes {
		dtos = append(dtos, api.BulkActionOutcome{
			IssueId:   outcome.IssueID,
			Reference: outcome.Reference,
			Outcome:   api.BulkOutcome(outcome.Outcome),
		})
	}

	dto := api.BulkActionResult{
		Id:        action.ID,
		Status:    api.BulkActionStatus(action.Status),
		Processed: int32(action.Processed),
		Outcomes:  dtos,
	}

	if action.Expected != nil {
		expected := int32(*action.Expected)
		dto.Expected = &expected
	}

	return dto
}

func projectDTO(view service.ProjectView) api.Project {
	summary := projectSummaryDTO(view)

	return api.Project{
		AgentInstructions: nilIfEmpty(view.Project.AgentInstructions),
		Archived:          summary.Archived,
		ArchivedAt:        summary.ArchivedAt,
		ConcealedWork:     summary.ConcealedWork,
		CreatedAt:         summary.CreatedAt,
		Description:       view.Project.Description,
		Health:            summary.Health,
		Id:                summary.Id,
		LeadAccountId:     summary.LeadAccountId,
		LeadName:          summary.LeadName,
		Name:              summary.Name,
		Slug:              summary.Slug,
		State:             summary.State,
		TargetOn:          summary.TargetOn,
		TeamIds:           summary.TeamIds,
		WorkspaceId:       summary.WorkspaceId,
	}
}

func projectSummaryDTO(view service.ProjectView) api.ProjectSummary {
	project := view.Project

	dto := api.ProjectSummary{
		Id:            project.ID,
		WorkspaceId:   project.WorkspaceID,
		Slug:          project.Slug,
		Name:          project.Name,
		State:         api.ProjectState(project.State),
		Archived:      project.Archived(),
		ConcealedWork: view.ConcealedWork,
		CreatedAt:     project.CreatedAt,
	}

	if len(project.TeamIDs) > 0 {
		teams := project.TeamIDs
		dto.TeamIds = &teams
	}

	if project.LeadAccountID != uuid.Nil {
		lead := project.LeadAccountID
		dto.LeadAccountId = &lead
		dto.LeadName = nilIfEmpty(project.LeadName)
	}

	if project.TargetOn != "" {
		target := calendarDate(project.TargetOn)
		dto.TargetOn = &target
	}

	if project.ArchivedAt != nil {
		shelved := *project.ArchivedAt
		dto.ArchivedAt = &shelved
	}

	if project.Health != "" {
		health := api.ProjectHealth(project.Health)
		dto.Health = &health
	}

	return dto
}

func projectSummaryDTOs(views []service.ProjectView) []api.ProjectSummary {
	dtos := make([]api.ProjectSummary, 0, len(views))

	for _, view := range views {
		dtos = append(dtos, projectSummaryDTO(view))
	}

	return dtos
}

func projectMemberDTO(view service.ProjectMemberView) api.ProjectMember {
	return api.ProjectMember{
		ProjectId:   view.Membership.ProjectID,
		AccountId:   view.Membership.AccountID,
		DisplayName: view.DisplayName,
		Email:       view.Email,
		CreatedAt:   view.Membership.CreatedAt,
	}
}

func projectMemberDTOs(views []service.ProjectMemberView) []api.ProjectMember {
	dtos := make([]api.ProjectMember, 0, len(views))

	for _, view := range views {
		dtos = append(dtos, projectMemberDTO(view))
	}

	return dtos
}

func projectLinkDTO(link entity.ProjectLink) api.ProjectLink {
	return api.ProjectLink{
		Id:        link.ID,
		ProjectId: link.ProjectID,
		Label:     link.Label,
		Url:       link.URL,
		CreatedAt: link.CreatedAt,
	}
}

func projectLinkDTOs(links []entity.ProjectLink) []api.ProjectLink {
	dtos := make([]api.ProjectLink, len(links))
	for i, link := range links {
		dtos[i] = projectLinkDTO(link)
	}

	return dtos
}

func projectStatusDTO(update entity.ProjectStatusUpdate) api.ProjectStatusUpdate {
	dto := api.ProjectStatusUpdate{
		Id:        update.ID,
		ProjectId: update.ProjectID,
		Health:    api.ProjectHealth(update.Health),
		Body:      update.Body,
		CreatedAt: update.CreatedAt,
	}

	if update.AuthorAccountID != uuid.Nil {
		author := update.AuthorAccountID
		dto.AuthorAccountId = &author
		dto.AuthorName = nilIfEmpty(update.AuthorName)
	}

	return dto
}

func projectStatusDTOs(updates []entity.ProjectStatusUpdate) []api.ProjectStatusUpdate {
	dtos := make([]api.ProjectStatusUpdate, 0, len(updates))

	for _, update := range updates {
		dtos = append(dtos, projectStatusDTO(update))
	}

	return dtos
}

func cycleDTO(view service.CycleView) api.Cycle {
	dto := api.Cycle{
		Id:          view.Cycle.ID,
		WorkspaceId: view.Cycle.WorkspaceID,
		TeamId:      view.Cycle.TeamID,
		TeamKey:     view.Cycle.TeamKey,
		Number:      int32(view.Cycle.Number),
		Name:        "Cycle " + strconv.Itoa(view.Cycle.Number),
		StartsOn:    calendarDate(view.Cycle.StartsOn),
		EndsOn:      calendarDate(view.Cycle.EndsOn),
		Phase:       api.CyclePhase(view.Phase),
	}

	if view.Cycle.ClosedAt != nil {
		closed := *view.Cycle.ClosedAt
		dto.ClosedAt = &closed
	}

	if view.Cycle.ClosedByAccountID != uuid.Nil {
		account := view.Cycle.ClosedByAccountID
		dto.ClosedByAccountId = &account
	}

	if view.Cycle.OwnerAccountID != uuid.Nil {
		owner := view.Cycle.OwnerAccountID
		dto.OwnerAccountId = &owner
	}

	if view.Cycle.ResultsRecordedAt != nil {
		recorded := *view.Cycle.ResultsRecordedAt
		dto.ResultsRecordedAt = &recorded
	}

	if view.Cycle.Rollover != entity.CycleRolloverNone {
		rollover := api.CycleRollover(view.Cycle.Rollover)
		dto.Rollover = &rollover
	}

	return dto
}

func calendarDate(date string) openapi_types.Date {
	parsed, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return openapi_types.Date{}
	}

	return openapi_types.Date{Time: parsed}
}

func cycleDTOs(views []service.CycleView) []api.Cycle {
	dtos := make([]api.Cycle, 0, len(views))

	for _, view := range views {
		dtos = append(dtos, cycleDTO(view))
	}

	return dtos
}

func cadenceDTO(view service.CadenceView) api.CycleCadence {
	return api.CycleCadence{
		TeamId:      view.Cadence.TeamID,
		LengthWeeks: int32(view.Cadence.LengthWeeks),
		StartsOn:    int32(view.Cadence.Weekday()),
		Upcoming:    cycleDTOs(view.Upcoming),
	}
}

func cycleScopeDTO(added []uuid.UUID, changes []entity.CycleScopeChange) api.CycleScope {
	dtos := make([]api.CycleScopeChange, 0, len(changes))

	for _, change := range changes {
		dto := api.CycleScopeChange{
			Id:             change.ID,
			IssueId:        change.IssueID,
			IssueReference: change.IssueReference,
			IssueTitle:     change.IssueTitle,
			Change:         api.CycleScopeChangeKind(change.Change),
			ChangedAt:      change.ChangedAt,
		}

		if change.ActorAccountID != uuid.Nil {
			actor := change.ActorAccountID
			dto.ActorAccountId = &actor
		}

		dtos = append(dtos, dto)
	}

	return api.CycleScope{AddedIssueIds: added, Changes: dtos}
}

func cycleOutcomeDTO(outcome entity.CycleOutcome) api.CycleOutcome {
	return api.CycleOutcome{
		Frozen:    outcome.Frozen,
		Complete:  int32(outcome.Complete),
		CarriedOn: int32(outcome.CarriedOn),
	}
}

func issueDTOs(issues []entity.Issue) []api.Issue {
	dtos := make([]api.Issue, 0, len(issues))

	for _, issue := range issues {
		dtos = append(dtos, issueDTO(issue))
	}

	return dtos
}

func issueSummaryDTOs(issues []entity.Issue) []api.IssueSummary {
	dtos := make([]api.IssueSummary, 0, len(issues))

	for _, issue := range issues {
		row := issueSummaryDTO(issue)

		if issue.Children.Total() == 0 {
			row.ChildProgress = nil
		}

		if !issue.Blocked {
			row.Blocked = nil
		}

		if issue.Depth == 0 {
			row.Depth = nil
		}

		dtos = append(dtos, row)
	}

	return dtos
}

func issuePageDTO(page service.IssuePage) api.IssuePage {
	dto := api.IssuePage{Issues: issueSummaryDTOs(page.Issues)}

	if page.NextCursor != "" {
		cursor := page.NextCursor
		dto.NextCursor = &cursor
	}

	return dto
}

func issueQueryResultDTO(result service.IssueQueryResult, grouped bool) api.IssueQueryResult {
	dto := api.IssueQueryResult{Issues: issueSummaryDTOs(result.Issues)}

	if result.NextCursor != "" {
		cursor := result.NextCursor
		dto.NextCursor = &cursor
	}

	if grouped {
		groups := make([]api.IssueGroupTally, len(result.Groups))
		for i, group := range result.Groups {
			groups[i] = issueGroupTallyDTO(group)
		}

		dto.Groups = &groups
	}

	return dto
}

func issueGroupTallyDTO(tally entity.IssueGroupTally) api.IssueGroupTally {
	dto := api.IssueGroupTally{Key: tally.Key, Issues: int32(tally.Issues)}

	if tally.NextCursor != "" {
		cursor := tally.NextCursor
		dto.NextCursor = &cursor
	}

	return dto
}

func triageQueueDTO(queue service.TriageQueue) api.TriageQueue {
	teams := make([]api.IssueGroupTally, 0, len(queue.Teams))
	for _, team := range queue.Teams {
		teams = append(teams, issueGroupTallyDTO(team))
	}

	issues := issueDTOs(queue.Issues)
	for i := range issues {
		issues[i].DescriptionDoc = nil
	}

	dto := api.TriageQueue{Issues: issues, Teams: teams}

	if queue.NextCursor != "" {
		cursor := queue.NextCursor
		dto.NextCursor = &cursor
	}

	return dto
}

func triageSettingsDTO(settings entity.TriageSettings) api.TriageSettings {
	return api.TriageSettings{
		TeamId:            settings.TeamID,
		RouteAgents:       settings.RouteAgents,
		RouteIntegrations: settings.RouteIntegrations,
		RouteNonMembers:   settings.RouteNonMembers,
	}
}

func intakeAddressDTO(address entity.IntakeAddress) api.TeamIntakeAddress {
	dto := api.TeamIntakeAddress{
		TeamId:    address.TeamID,
		Email:     address.Email(),
		LocalPart: address.LocalPart,
		Domain:    address.Domain,
		CreatedAt: address.CreatedAt,
	}

	if address.RotatedAt != nil {
		dto.RotatedAt = address.RotatedAt
	}

	return dto
}

func savedViewDTO(summary service.SavedViewSummary) api.SavedView {
	view := summary.View

	dto := api.SavedView{
		Id:          view.ID,
		WorkspaceId: view.WorkspaceID,
		Name:        view.Name,
		Sharing:     api.SavedViewSharing(view.Sharing),
		Filter:      issueFilterDTO(view.Filter),
		Sort:        issueSortDTOs(view.Sort),
		Editable:    summary.Editable,
		CreatedAt:   view.CreatedAt,
		UpdatedAt:   view.UpdatedAt,
	}

	if view.TeamID != uuid.Nil {
		team := view.TeamID
		dto.TeamId = &team
		dto.TeamName = nilIfEmpty(view.TeamName)
	}

	if view.AuthorID != uuid.Nil {
		author := view.AuthorID
		dto.CreatedByAccountId = &author
		dto.CreatedByName = nilIfEmpty(view.AuthorName)
	}

	if view.GroupBy != "" {
		groupBy := api.IssueGroupBy(view.GroupBy)
		dto.GroupBy = &groupBy
	}

	return dto
}

func savedViewDTOs(summaries []service.SavedViewSummary) []api.SavedView {
	dtos := make([]api.SavedView, 0, len(summaries))
	for _, summary := range summaries {
		dtos = append(dtos, savedViewDTO(summary))
	}

	return dtos
}

func savedViewDetailDTO(detail service.SavedViewDetail) api.SavedViewDetail {
	references := make([]api.IssueFilterReference, 0, len(detail.References))

	for _, reference := range detail.References {
		dto := api.IssueFilterReference{
			Field: api.IssueFilterField(reference.Field),
			Value: reference.Value,
			State: api.IssueFilterReferenceState(reference.State),
		}

		dto.Name = nilIfEmpty(reference.Name)

		references = append(references, dto)
	}

	return api.SavedViewDetail{
		View:       savedViewDTO(detail.Summary),
		References: references,
	}
}

func issueFilterDTO(filter entity.IssueFilter) api.IssueFilter {
	dto := api.IssueFilter{}

	if len(filter.All) > 0 {
		all := issueFilterDTOs(filter.All)
		dto.All = &all
	}

	if len(filter.Any) > 0 {
		any := issueFilterDTOs(filter.Any)
		dto.Any = &any
	}

	if filter.Not != nil {
		negated := issueFilterDTO(*filter.Not)
		dto.Not = &negated
	}

	if filter.Field != "" {
		field := api.IssueFilterField(filter.Field)
		dto.Field = &field
	}

	if filter.Op != "" {
		op := api.IssueFilterOp(filter.Op)
		dto.Op = &op
	}

	if len(filter.Values) > 0 {
		values := filter.Values
		dto.Values = &values
	}

	return dto
}

func issueFilterDTOs(filters []entity.IssueFilter) []api.IssueFilter {
	dtos := make([]api.IssueFilter, 0, len(filters))
	for _, filter := range filters {
		dtos = append(dtos, issueFilterDTO(filter))
	}

	return dtos
}

func issueSortDTOs(sort []entity.IssueSort) []api.IssueSort {
	dtos := make([]api.IssueSort, 0, len(sort))

	for _, key := range sort {
		dto := api.IssueSort{Field: api.IssueSortField(key.Field)}

		if key.Descending {
			descending := true
			dto.Descending = &descending
		}

		dtos = append(dtos, dto)
	}

	return dtos
}

func issueFilterFrom(dto *api.IssueFilter) *entity.IssueFilter {
	if dto == nil {
		return nil
	}

	filter := entity.IssueFilter{Not: issueFilterFrom(dto.Not)}

	if dto.All != nil {
		filter.All = issueFiltersFrom(*dto.All)
	}

	if dto.Any != nil {
		filter.Any = issueFiltersFrom(*dto.Any)
	}

	if dto.Field != nil {
		filter.Field = entity.IssueFilterField(*dto.Field)
	}

	if dto.Op != nil {
		filter.Op = entity.IssueFilterOp(*dto.Op)
	}

	if dto.Values != nil {
		filter.Values = *dto.Values
	}

	return &filter
}

func issueFiltersFrom(dtos []api.IssueFilter) []entity.IssueFilter {
	filters := make([]entity.IssueFilter, 0, len(dtos))

	for _, dto := range dtos {
		filters = append(filters, *issueFilterFrom(&dto))
	}

	return filters
}

func issueSortFrom(dtos []api.IssueSort) []entity.IssueSort {
	sort := make([]entity.IssueSort, 0, len(dtos))

	for _, dto := range dtos {
		key := entity.IssueSort{Field: entity.IssueSortField(dto.Field)}

		if dto.Descending != nil {
			key.Descending = *dto.Descending
		}

		sort = append(sort, key)
	}

	return sort
}

func apiTokenDTO(token entity.APIToken) api.APIToken {
	dto := api.APIToken{
		Id:        token.ID,
		Name:      token.Name,
		Scopes:    apiScopeDTOs(token.Scopes),
		Grants:    apiTokenGrantDTOs(token.Grants),
		CreatedAt: token.CreatedAt,
	}

	dto.ExpiresAt = token.ExpiresAt
	dto.LastUsedAt = token.LastUsedAt

	return dto
}

func apiScopeDTOs(scopes entity.APIScopeSet) []api.APIScope {
	values := make([]api.APIScope, 0, len(scopes))

	for _, scope := range scopes {
		values = append(values, api.APIScope(scope))
	}

	return values
}

func apiTokenGrantDTOs(grants entity.APITokenGrants) []api.APITokenGrant {
	dtos := make([]api.APITokenGrant, 0, len(grants))

	for _, grant := range grants {
		dto := api.APITokenGrant{WorkspaceId: grant.WorkspaceID, AllTeams: grant.AllTeams}

		if len(grant.TeamIDs) > 0 {
			teamIDs := make([]uuid.UUID, 0, len(grant.TeamIDs))
			teamIDs = append(teamIDs, grant.TeamIDs...)
			dto.TeamIds = &teamIDs
		}

		dtos = append(dtos, dto)
	}

	return dtos
}

func apiTokenGrants(dtos []api.APITokenGrant) entity.APITokenGrants {
	grants := make(entity.APITokenGrants, 0, len(dtos))

	for _, dto := range dtos {
		grant := entity.APITokenGrant{WorkspaceID: dto.WorkspaceId, AllTeams: dto.AllTeams}

		if dto.TeamIds != nil {
			grant.TeamIDs = append(grant.TeamIDs, *dto.TeamIds...)
		}

		grants = append(grants, grant)
	}

	return grants
}

func workspaceAPITokenDTOs(tokens []service.OwnedAPIToken) []api.WorkspaceAPIToken {
	dtos := make([]api.WorkspaceAPIToken, 0, len(tokens))

	for _, owned := range tokens {
		dtos = append(dtos, api.WorkspaceAPIToken{
			Token:      apiTokenDTO(owned.Token),
			OwnerName:  owned.OwnerName,
			OwnerEmail: owned.OwnerEmail,
		})
	}

	return dtos
}

func apiTokenDTOs(tokens []entity.APIToken) []api.APIToken {
	dtos := make([]api.APIToken, 0, len(tokens))

	for _, token := range tokens {
		dtos = append(dtos, apiTokenDTO(token))
	}

	return dtos
}

func issueLabelDTOs(labels []entity.Label) []api.IssueLabel {
	dtos := make([]api.IssueLabel, 0, len(labels))

	for _, label := range labels {
		dto := api.IssueLabel{Id: label.ID, Name: label.Name, Color: api.LabelColor(label.Color)}

		if label.GroupID != uuid.Nil {
			groupID := label.GroupID
			dto.GroupId = &groupID
		}

		dtos = append(dtos, dto)
	}

	return dtos
}

func labelDTO(label entity.Label) api.Label {
	dto := api.Label{
		Id:          label.ID,
		WorkspaceId: label.WorkspaceID,
		Name:        label.Name,
		Description: label.Description,
		Color:       api.LabelColor(label.Color),
	}

	if label.TeamID != uuid.Nil {
		teamID := label.TeamID
		dto.TeamId = &teamID
	}

	if label.GroupID != uuid.Nil {
		groupID := label.GroupID
		dto.GroupId = &groupID
	}

	return dto
}

func labelDTOs(labels []entity.Label) []api.Label {
	dtos := make([]api.Label, 0, len(labels))

	for _, label := range labels {
		dtos = append(dtos, labelDTO(label))
	}

	return dtos
}

func labelGroupDTO(group entity.LabelGroup) api.LabelGroup {
	return api.LabelGroup{
		Id:          group.ID,
		WorkspaceId: group.WorkspaceID,
		Name:        group.Name,
	}
}

func labelGroupDTOs(groups []entity.LabelGroup) []api.LabelGroup {
	dtos := make([]api.LabelGroup, 0, len(groups))

	for _, group := range groups {
		dtos = append(dtos, labelGroupDTO(group))
	}

	return dtos
}

func labelUsageDTO(usage entity.LabelUsage) api.LabelUsage {
	return api.LabelUsage{Issues: int32(usage.Issues)}
}

func workflowStateDTO(state entity.WorkflowState) api.WorkflowState {
	return api.WorkflowState{
		Id:           state.ID,
		TeamId:       state.TeamID,
		Name:         state.Name,
		Category:     api.StateCategory(state.Category),
		Position:     int32(state.Position),
		IsDefault:    state.IsDefault,
		IsCompletion: state.IsCompletion,
	}
}

func workflowStateDTOs(states []entity.WorkflowState) []api.WorkflowState {
	dtos := make([]api.WorkflowState, 0, len(states))

	for _, state := range states {
		dtos = append(dtos, workflowStateDTO(state))
	}

	return dtos
}

func issueProgressDTO(progress entity.IssueProgress) api.IssueProgress {
	return api.IssueProgress{
		NotStarted: int32(progress.NotStarted),
		Active:     int32(progress.Active),
		Complete:   int32(progress.Complete),
		Abandoned:  int32(progress.Abandoned),
	}
}

func activityEventDTO(event entity.ActivityEvent) api.ActivityEvent {
	dto := api.ActivityEvent{
		Id:          event.ID,
		SubjectKind: api.ActivitySubjectKind(event.Subject.Kind),
		ActorKind:   api.ActivityActorKind(event.Actor.Kind),
		Changes:     activityChangeDTOs(event.Changes),
		CreatedAt:   event.CreatedAt,
	}

	subject := event.Subject.ID

	if event.Subject.Kind == entity.ActivitySubjectProject {
		dto.ProjectId = &subject
	} else {
		dto.IssueId = &subject
	}

	if event.Actor.AccountID != uuid.Nil {
		actor := event.Actor.AccountID
		dto.ActorAccountId = &actor
		dto.ActorName = nilIfEmpty(event.ActorName)
	}

	dto.ActorTokenName = nilIfEmpty(event.Actor.TokenName)
	dto.ActorConnectionName = nilIfEmpty(event.Actor.ConnectionName)

	if event.BulkActionID != uuid.Nil {
		bulk := event.BulkActionID
		dto.BulkActionId = &bulk
	}

	return dto
}

func activityChangeDTOs(changes []entity.Activity) []api.ActivityChange {
	dtos := make([]api.ActivityChange, 0, len(changes))

	for _, change := range changes {
		dto := api.ActivityChange{
			Id:        change.ID,
			Kind:      api.ActivityKind(change.Kind),
			Field:     nilIfEmpty(change.Field),
			FromValue: nilIfEmpty(change.FromValue),
			ToValue:   nilIfEmpty(change.ToValue),
			FromState: nilIfEmpty(change.FromState),
			ToState:   nilIfEmpty(change.ToState),
		}

		if change.FromCategory != "" {
			from := api.StateCategory(change.FromCategory)
			dto.FromCategory = &from
		}

		if change.ToCategory != "" {
			to := api.StateCategory(change.ToCategory)
			dto.ToCategory = &to
		}

		if change.Version > 0 {
			version := int32(change.Version)
			dto.Version = &version
		}

		dtos = append(dtos, dto)
	}

	return dtos
}

func projectProgressDTO(progress entity.ProjectIssueProgress) api.IssueProgress {
	dto := issueProgressDTO(progress.IssueProgress)
	raised := int32(progress.RaisedSinceStart)
	dto.RaisedSinceStart = &raised

	return dto
}

func activityPageDTO(page service.ActivityPage) api.ActivityPage {
	events := make([]api.ActivityEvent, 0, len(page.Events))

	for _, event := range page.Events {
		events = append(events, activityEventDTO(event))
	}

	dto := api.ActivityPage{Events: events}

	if page.NextCursor != "" {
		cursor := page.NextCursor
		dto.NextCursor = &cursor
	}

	return dto
}

func textOf(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func nilIfEmpty(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

func commentDTO(comment entity.IssueComment) api.IssueComment {
	dto := api.IssueComment{
		Id:         comment.ID,
		IssueId:    comment.IssueID,
		AuthorKind: api.CommentAuthorKind(comment.AuthorKind),
		Body:       comment.Body,
		BodyDoc:    documentDTO(comment.BodyDoc),
		Edited:     comment.Edited(),
		Deleted:    comment.Deleted(),
		EditedAt:   comment.EditedAt,
		DeletedAt:  comment.DeletedAt,
		Mentions:   commentMentionDTOs(comment.Mentions),
		Reactions:  commentReactionDTOs(comment.Reactions),
		Replies:    commentDTOs(comment.Replies),
		CreatedAt:  comment.CreatedAt,
	}

	if comment.ParentCommentID != uuid.Nil {
		parent := comment.ParentCommentID
		dto.ParentCommentId = &parent
	}

	if comment.AuthorAccountID != uuid.Nil {
		author := comment.AuthorAccountID
		dto.AuthorAccountId = &author
		dto.AuthorName = nilIfEmpty(comment.AuthorName)
	}

	return dto
}

func commentDTOs(comments []entity.IssueComment) []api.IssueComment {
	dtos := make([]api.IssueComment, 0, len(comments))
	for _, comment := range comments {
		dtos = append(dtos, commentDTO(comment))
	}

	return dtos
}

func commentPageDTO(thread service.CommentThread) api.IssueCommentPage {
	return api.IssueCommentPage{
		Comments:   commentDTOs(thread.Comments),
		NextCursor: nilIfEmpty(thread.NextCursor),
	}
}

func postedCommentDTO(posted service.CommentPosted) api.PostedComment {
	return api.PostedComment{
		Comment:     commentDTO(posted.Comment),
		Unreachable: commentMentionDTOs(posted.Unreachable),
	}
}

func commentMentionDTOs(mentions []entity.CommentMention) []api.CommentMention {
	dtos := make([]api.CommentMention, 0, len(mentions))

	for _, mention := range mentions {
		dto := api.CommentMention{
			Kind:     api.CommentMentionKind(mention.Kind),
			Name:     mention.Name,
			Notified: mention.Visible,
		}

		if mention.AccountID != uuid.Nil {
			account := mention.AccountID
			dto.AccountId = &account
		}

		if mention.TeamID != uuid.Nil {
			team := mention.TeamID
			dto.TeamId = &team
		}

		dtos = append(dtos, dto)
	}

	return dtos
}

func commentReactionDTOs(tallies []entity.CommentReactionTally) []api.CommentReactionTally {
	dtos := make([]api.CommentReactionTally, 0, len(tallies))

	for _, tally := range tallies {
		dtos = append(dtos, api.CommentReactionTally{
			Reaction:   api.CommentReaction(tally.Reaction),
			AccountIds: tally.Accounts,
		})
	}

	return dtos
}

func mentionInputs(targets []api.MentionTarget) []service.CommentMentionInput {
	inputs := make([]service.CommentMentionInput, 0, len(targets))

	for _, target := range targets {
		input := service.CommentMentionInput{Kind: entity.MentionKind(target.Kind)}

		if target.AccountId != nil {
			input.AccountID = *target.AccountId
		}

		if target.TeamId != nil {
			input.TeamID = *target.TeamId
		}

		inputs = append(inputs, input)
	}

	return inputs
}

func attachmentDTO(attachment entity.Attachment) api.Attachment {
	dto := api.Attachment{
		Id:          attachment.ID,
		WorkspaceId: attachment.WorkspaceID,
		IssueId:     attachment.IssueID,
		FileName:    attachment.FileName,
		ContentType: attachment.ContentType,
		ByteSize:    attachment.SizeBytes,
		Status:      api.AttachmentStatus(attachment.Status),
		Inline:      attachment.Inline(),
		ContentPath: attachmentContentPath(attachment),
		CreatedAt:   attachment.CreatedAt,
	}

	if attachment.CommentID != uuid.Nil {
		comment := attachment.CommentID
		dto.CommentId = &comment
	}

	if attachment.UploaderID != uuid.Nil {
		uploader := attachment.UploaderID
		dto.UploadedByAccountId = &uploader
		dto.UploadedByName = nilIfEmpty(attachment.UploaderName)
	}

	return dto
}

func attachmentContentPath(attachment entity.Attachment) string {
	return entity.AttachmentContentPath(attachment.WorkspaceID, attachment.ID)
}

func attachmentDTOs(attachments []entity.Attachment) []api.Attachment {
	dtos := make([]api.Attachment, 0, len(attachments))
	for _, attachment := range attachments {
		dtos = append(dtos, attachmentDTO(attachment))
	}

	return dtos
}

func attachmentReservationDTO(reservation service.AttachmentReservation) api.AttachmentReservation {
	return api.AttachmentReservation{
		Attachment: attachmentDTO(reservation.Attachment),
		Transfer: api.AttachmentTransfer{
			Url:       reservation.Transfer.URL,
			Method:    reservation.Transfer.Method,
			Headers:   reservation.Transfer.Headers,
			ExpiresAt: reservation.Transfer.ExpiresAt,
		},
	}
}

func workspaceStorageDTO(ledger entity.WorkspaceStorage) api.WorkspaceStorage {
	dto := api.WorkspaceStorage{
		StoredBytes: ledger.StoredBytes,
		Unlimited:   ledger.Unlimited(),
		UpdatedAt:   &ledger.UpdatedAt,
	}

	if !ledger.Unlimited() {
		maxBytes := ledger.MaxBytes
		dto.MaxBytes = &maxBytes
	}

	return dto
}

func notificationPageDTO(inbox service.Inbox) api.NotificationPage {
	notifications := make([]api.Notification, 0, len(inbox.Notifications))
	for _, notification := range inbox.Notifications {
		notifications = append(notifications, notificationDTO(notification))
	}

	return api.NotificationPage{
		Notifications: notifications,
		Unread:        int32(inbox.Unread),
		NextCursor:    nilIfEmpty(inbox.NextCursor),
	}
}

func notificationDTO(notification entity.Notification) api.Notification {
	dto := api.Notification{
		SubjectKind: api.NotificationSubjectKind(notification.Subject.Kind),
		SubjectId:   notification.Subject.ID,
		Kind:        api.NotificationKind(notification.Kind),
		Reason:      api.NotificationReason(notification.Reason),
		ActorKind:   api.NotificationActorKind(notification.ActorKind),
		Title:       notification.Title,
		Reference:   nilIfEmpty(notification.Reference),
		TeamKey:     nilIfEmpty(notification.TeamKey),
		ProjectSlug: nilIfEmpty(notification.ProjectSlug),
		UnreadCount: int32(notification.UnreadCount),
		LastEventAt: notification.LastEventAt,
	}

	if notification.Actor != uuid.Nil {
		actor := notification.Actor
		dto.ActorAccountId = &actor
		dto.ActorName = nilIfEmpty(notification.ActorName)
	}

	if !notification.SnoozedUntil.IsZero() {
		snoozed := notification.SnoozedUntil
		dto.SnoozedUntil = &snoozed
	}

	return dto
}

func issueFollowDTO(follower entity.IssueFollower) api.IssueFollow {
	state := follower.State
	if state == "" {
		state = entity.FollowStateMuted
	}

	return api.IssueFollow{State: api.FollowState(state)}
}

func notificationSettingsDTO(view service.NotificationSettingsView) api.NotificationSettings {
	return api.NotificationSettings{
		Preferences: notificationPreferencesDTO(view.Team),
		Workspace:   notificationPreferencesDTO(view.Global),
		Overridden:  view.TeamOverridden,
	}
}

func notificationPreferencesDTO(preferences entity.NotificationPreferences) api.NotificationPreferences {
	return api.NotificationPreferences{
		Assigned:     notificationChannelsDTO(preferences.Assigned),
		Mentioned:    notificationChannelsDTO(preferences.Mentioned),
		Commented:    notificationChannelsDTO(preferences.Commented),
		StateChanged: notificationChannelsDTO(preferences.StateChanged),
		Membership:   notificationChannelsDTO(preferences.Membership),
		Approvals:    notificationChannelsDTO(preferences.Approvals),
		Agents:       notificationChannelsDTO(preferences.Agents),
	}
}

func notificationChannelsDTO(channels entity.NotificationChannels) api.NotificationChannels {
	return api.NotificationChannels{Inbox: channels.Inbox, Email: channels.Email}
}

func notificationPreferences(dto api.NotificationPreferences) entity.NotificationPreferences {
	return entity.NotificationPreferences{
		Assigned:     notificationChannels(dto.Assigned),
		Mentioned:    notificationChannels(dto.Mentioned),
		Commented:    notificationChannels(dto.Commented),
		StateChanged: notificationChannels(dto.StateChanged),
		Membership:   notificationChannels(dto.Membership),
		Approvals:    notificationChannels(dto.Approvals),
		Agents:       notificationChannels(dto.Agents),
	}
}

func notificationChannels(dto api.NotificationChannels) entity.NotificationChannels {
	return entity.NotificationChannels{Inbox: dto.Inbox, Email: dto.Email}
}

func searchResultsDTO(results entity.SearchResults) api.SearchResults {
	groups := make([]api.SearchGroup, 0, len(results.Groups))
	for _, group := range results.Groups {
		groups = append(groups, searchGroupDTO(group))
	}

	return api.SearchResults{Query: results.Query.Raw, Fuzzy: results.Fuzzy, Groups: groups}
}

func searchGroupDTO(group entity.SearchGroup) api.SearchGroup {
	results := make([]api.SearchResult, 0, len(group.Results))
	for _, result := range group.Results {
		results = append(results, searchResultDTO(result))
	}

	return api.SearchGroup{
		Kind:    api.SearchKind(group.Kind),
		More:    group.More,
		Results: results,
	}
}

func searchResultDTO(result entity.SearchResult) api.SearchResult {
	dto := api.SearchResult{
		Kind:      api.SearchKind(result.Kind),
		Id:        result.ID,
		Title:     result.Title,
		Excerpt:   nilIfEmpty(result.Excerpt),
		Reference: nilIfEmpty(result.Reference),
		TeamKey:   nilIfEmpty(result.TeamKey),
		Slug:      nilIfEmpty(result.Slug),
		Status:    nilIfEmpty(result.Status),
		TitleHit:  result.TitleHit,
		UpdatedAt: result.UpdatedAt,
	}

	if result.IssueID != uuid.Nil {
		issueID := result.IssueID
		dto.IssueId = &issueID
	}

	return dto
}

func IssueEvent(issue entity.Issue) api.Issue {
	return issueDTO(issue)
}

func CommentEvent(comment entity.IssueComment) api.IssueComment {
	return commentDTO(comment)
}

func ExecutionEventDTO(execution entity.Execution) api.Execution {
	return executionDTO(execution)
}

func QuestionEvent(question entity.IssueQuestion) api.IssueQuestion {
	return issueQuestionDTO(question)
}

func ExecutionTimelineEvent(event entity.ExecutionEvent) api.ExecutionEvent {
	return executionEventDTO(event)
}

func ChangeSetEvent(changeset entity.ExecutionChangeSet) api.ExecutionChangeSet {
	return changeSetDTO(changeset.ExecutionID, changeset)
}

func agentDTO(agent entity.Agent) api.Agent {
	dto := api.Agent{
		Id:             agent.ID,
		WorkspaceId:    agent.WorkspaceID,
		AccountId:      agent.AccountID,
		OwnerAccountId: agent.OwnerAccountID,
		Name:           agent.Name,
		Icon:           api.AgentIcon(agent.Icon.Normalized()),
		Status:         api.AgentStatus(agent.Status),
		Scope:          api.AgentScope(agent.Scope.Normalized()),
		Execution:      api.AgentExecution(agent.Execution.Normalized()),
		ActionLimit:    int32(agent.Allowance()),
		CreatedAt:      agent.CreatedAt,
	}

	dto.ProjectId = agent.ProjectID
	dto.DisabledAt = agent.DisabledAt
	dto.AgentInstructions = nilIfEmpty(agent.AgentInstructions)

	return dto
}

func agentDTOs(agents []entity.Agent) []api.Agent {
	dtos := make([]api.Agent, 0, len(agents))

	for _, agent := range agents {
		dtos = append(dtos, agentDTO(agent))
	}

	return dtos
}

func workspaceAgentDTO(owned service.OwnedAgent) api.WorkspaceAgent {
	teamIDs := make([]uuid.UUID, 0, len(owned.Authority.TeamIDs))
	teamIDs = append(teamIDs, owned.Authority.TeamIDs...)

	return api.WorkspaceAgent{
		Agent:      agentDTO(owned.Agent),
		OwnerName:  owned.OwnerName,
		OwnerEmail: owned.OwnerEmail,
		Authority: api.AgentAuthority{
			Scopes:   apiScopeDTOs(owned.Authority.Scopes),
			AllTeams: owned.Authority.AllTeams,
			TeamIds:  teamIDs,
		},
		AuthorityMissing: owned.AuthorityMissing,
	}
}

func workspaceAgentDTOs(agents []service.OwnedAgent) []api.WorkspaceAgent {
	dtos := make([]api.WorkspaceAgent, 0, len(agents))

	for _, owned := range agents {
		dtos = append(dtos, workspaceAgentDTO(owned))
	}

	return dtos
}

func agentSettingsDTO(settings entity.AgentSettings) api.AgentSettings {
	return api.AgentSettings{
		HoldComments:      api.AgentHold(settings.HoldComments),
		HoldStateChanges:  api.AgentHold(settings.HoldStateChanges),
		HoldIssueEdits:    api.AgentHold(settings.HoldIssueEdits),
		HoldIssueCreation: api.AgentHold(settings.HoldIssueCreation),
	}
}

func workspaceAgentSettingsDTO(settings entity.WorkspaceAgentSettings) api.WorkspaceAgentSettings {
	return api.WorkspaceAgentSettings{HoldDocWrites: api.AgentHold(settings.HoldDocWrites)}
}

func issueDelegationDTO(delegation entity.IssueDelegation) api.IssueDelegation {
	dto := api.IssueDelegation{
		Id:             delegation.ID,
		IssueId:        delegation.IssueID,
		AgentId:        delegation.AgentID,
		AgentName:      delegation.AgentName,
		AgentAccountId: delegation.AgentAccountID,
		Brief:          nilIfEmpty(delegation.Brief),
		Params:         delegationParamsDTO(delegation.Params),
		DelegatedAt:    delegation.DelegatedAt,
		RecalledAt:     delegation.RecalledAt,
	}

	if delegation.DelegatedByAccountID != uuid.Nil {
		author := delegation.DelegatedByAccountID
		dto.DelegatedByAccountId = &author
	}

	if delegation.RecalledByAccountID != uuid.Nil {
		recaller := delegation.RecalledByAccountID
		dto.RecalledByAccountId = &recaller
	}

	return dto
}

func issueDelegationDTOs(delegations []entity.IssueDelegation) []api.IssueDelegation {
	dtos := make([]api.IssueDelegation, 0, len(delegations))

	for _, delegation := range delegations {
		dtos = append(dtos, issueDelegationDTO(delegation))
	}

	return dtos
}

func agentProposalDTO(proposal entity.AgentProposal) api.AgentProposal {
	dto := api.AgentProposal{
		Id:        proposal.ID,
		AgentId:   proposal.AgentID,
		AgentName: proposal.AgentName,
		TeamId:    optionalUUIDDTO(proposal.TeamID),
		DocId:     optionalUUIDDTO(proposal.DocID),
		Action:    api.AgentAction(proposal.Action),
		Status:    api.AgentProposalStatus(proposal.Status),
		CreatedAt: proposal.CreatedAt,
	}

	if proposal.IssueID != uuid.Nil {
		issueID := proposal.IssueID
		dto.IssueId = &issueID
	}

	dto.Body = nilIfEmpty(proposal.Change.Body)
	dto.StateId = proposal.Change.StateID
	dto.Title = proposal.Change.Title
	dto.Description = proposal.Change.Description

	if held := proposal.Change.Doc; held != nil {
		dto.Title = &held.Title
		dto.Markdown = &held.Markdown

		if proposal.Action == entity.AgentActionDocCreate {
			audience := docAudienceDTO(held.Audience())
			dto.DocAudience = &audience
		}
	}

	if proposal.Change.Priority != nil {
		priority := api.IssuePriority(*proposal.Change.Priority)
		dto.Priority = &priority
	}

	if proposal.Change.Estimate != nil {
		estimate := int32(*proposal.Change.Estimate)
		dto.Estimate = &estimate
	}

	if proposal.Change.DueOn != nil {
		if due, err := time.Parse(time.DateOnly, *proposal.Change.DueOn); err == nil {
			on := openapi_types.Date{Time: due}
			dto.DueOn = &on
		}
	}

	if len(proposal.Change.Clear) > 0 {
		cleared := make([]api.ChangePart, 0, len(proposal.Change.Clear))
		for _, part := range proposal.Change.Clear {
			cleared = append(cleared, api.ChangePart(part))
		}

		dto.Cleared = &cleared
	}

	if asked := proposal.Change.Parts(); len(asked) > 0 {
		parts := make([]api.ChangePart, 0, len(asked))
		for _, part := range asked {
			parts = append(parts, api.ChangePart(part))
		}

		dto.Parts = &parts
	}

	dto.Failure = nilIfEmpty(proposal.Failure)
	dto.Reasoning = agentReasoningDTO(proposal.Reasoning)
	dto.DecidedAt = proposal.DecidedAt

	if proposal.DecidedBy != uuid.Nil {
		decider := proposal.DecidedBy
		dto.DecidedByAccountId = &decider
	}

	return dto
}

func agentReasoningDTO(reasoning entity.AgentReasoning) *api.AgentReasoning {
	if reasoning.Empty() {
		return nil
	}

	dto := api.AgentReasoning{
		Observed:  nilIfEmpty(reasoning.Observed),
		Uncertain: nilIfEmpty(reasoning.Uncertain),
	}

	if len(reasoning.Consulted) > 0 {
		sources := make([]api.AgentSource, 0, len(reasoning.Consulted))

		for _, source := range reasoning.Consulted {
			sources = append(sources, api.AgentSource{
				Label: source.Label,
				Url:   nilIfEmpty(source.URL),
			})
		}

		dto.Consulted = &sources
	}

	return &dto
}

func waitingProposalDTO(waiting service.WaitingProposal) api.AgentProposal {
	dto := agentProposalDTO(waiting.Proposal)
	dto.Reasoning = agentReasoningDTO(waiting.Proposal.Reasoning)

	if waiting.Team.Key != "" {
		dto.TeamKey = &waiting.Team.Key
	}

	if waiting.Issue.ID != uuid.Nil {
		reference := waiting.Issue.Reference()
		dto.IssueReference = &reference
		dto.IssueTitle = &waiting.Issue.Title

		priority := api.IssuePriority(waiting.Issue.Priority)

		held := api.AgentProposalHeld{
			Title:       nilIfEmpty(waiting.Issue.Title),
			Description: nilIfEmpty(waiting.Issue.Description),
			Priority:    &priority,
		}

		if waiting.Issue.State.Name != "" {
			held.StateName = &waiting.Issue.State.Name
		}

		dto.Held = &held
	}

	if waiting.Doc.ID != uuid.Nil {
		dto.Held = &api.AgentProposalHeld{
			Title:    nilIfEmpty(waiting.Doc.Title),
			Markdown: &waiting.Doc.Markdown,
		}
	}

	if len(waiting.Questions) > 0 {
		questions := issueQuestionDTOs(waiting.Questions)
		dto.Questions = &questions
	}

	if waiting.State.Name != "" {
		dto.StateName = &waiting.State.Name
	}

	return dto
}

func issueQuestionDTO(question entity.IssueQuestion) api.IssueQuestion {
	dto := api.IssueQuestion{
		Id:             question.ID,
		IssueId:        question.IssueID,
		IssueReference: question.IssueReference,
		IssueTitle:     question.IssueTitle,
		Kind:           api.IssueQuestionKind(question.Kind),
		State:          api.IssueQuestionState(question.State),
		Blocking:       question.Blocking,
		AllowFreeText:  question.AllowFreeText,
		Question:       question.Question,
		Default:        question.DefaultAnswer,
		Deadline:       question.Deadline,
		Answered:       question.Answered(),
		Expired:        question.Expired(time.Now().UTC()),
		Standing:       question.Standing(),
		ActorKind:      api.NotificationActorKind(question.ActorKind),
		CreatedAt:      question.CreatedAt,
	}

	dto.Answer = nilIfEmpty(question.Answer)
	dto.AskedByName = nilIfEmpty(question.AskedByName)
	dto.AnsweredByName = nilIfEmpty(question.AnsweredByName)
	dto.AnsweredAt = question.AnsweredAt
	dto.SettledByName = nilIfEmpty(question.SettledByName)
	dto.SettledAt = question.SettledAt
	dto.ExecutionId = nilIfEmpty(question.ExecutionID)

	if question.Stage != "" {
		stage := api.IssueQuestionStage(question.Stage)
		dto.Stage = &stage
	}

	if len(question.Options) > 0 {
		options := question.Options
		dto.Options = &options
	}

	dto.Context = questionContextDTO(question.Context)

	return dto
}

func questionContextDTO(held entity.QuestionContext) *api.IssueQuestionContext {
	if held.Preview == "" && len(held.Files) == 0 && len(held.Artifacts) == 0 {
		return nil
	}

	dto := api.IssueQuestionContext{Preview: nilIfEmpty(held.Preview)}

	if len(held.Files) > 0 {
		files := held.Files
		dto.Files = &files
	}

	if len(held.Artifacts) > 0 {
		artifacts := make([]uuid.UUID, 0, len(held.Artifacts))

		for _, reference := range held.Artifacts {
			parsed, err := uuid.Parse(reference)
			if err != nil {
				continue
			}

			artifacts = append(artifacts, parsed)
		}

		dto.Artifacts = &artifacts
	}

	return &dto
}

func issueQuestionDTOs(questions []entity.IssueQuestion) []api.IssueQuestion {
	dtos := make([]api.IssueQuestion, 0, len(questions))

	for _, question := range questions {
		dtos = append(dtos, issueQuestionDTO(question))
	}

	return dtos
}

func waitingProposalDTOs(waiting []service.WaitingProposal) []api.AgentProposal {
	dtos := make([]api.AgentProposal, 0, len(waiting))

	for _, held := range waiting {
		dtos = append(dtos, waitingProposalDTO(held))
	}

	return dtos
}

func agentReasoningFrom(body *api.AgentReasoning) entity.AgentReasoning {
	if body == nil {
		return entity.AgentReasoning{}
	}

	reasoning := entity.AgentReasoning{}

	if body.Observed != nil {
		reasoning.Observed = *body.Observed
	}

	if body.Uncertain != nil {
		reasoning.Uncertain = *body.Uncertain
	}

	if body.Consulted != nil {
		for _, source := range *body.Consulted {
			consulted := entity.AgentSource{Label: source.Label}

			if source.Url != nil {
				consulted.URL = *source.Url
			}

			reasoning.Consulted = append(reasoning.Consulted, consulted)
		}
	}

	return reasoning
}

func runnerHostOf(host api.RunnerHost) entity.RunnerHost {
	return entity.RunnerHost{
		Hostname: host.Hostname,
		OS:       host.Os,
		Arch:     host.Arch,
		Version:  host.Version,
	}
}

func runnerDTO(runner entity.Runner) api.Runner {
	return api.Runner{
		Id:          runner.ID,
		WorkspaceId: runner.WorkspaceID,
		AgentId:     runner.AgentID,
		AgentName:   runner.AgentName,
		Name:        runner.Name,
		Host: api.RunnerHost{
			Hostname: runner.Host.Hostname,
			Os:       runner.Host.OS,
			Arch:     runner.Host.Arch,
			Version:  runner.Host.Version,
		},
		Status:     api.RunnerStatus(runner.Status),
		EnrolledAt: runner.EnrolledAt,
		LastSeenAt: runner.LastSeenAt,
		PausedAt:   runner.PausedAt,
		RevokedAt:  runner.RevokedAt,
	}
}

func runnerStateDTO(state service.RunnerState) api.Runner {
	dto := runnerDTO(state.Runner)
	load := runnerLoadDTO(state.Load)
	dto.Load = &load

	return dto
}

func runnerStateDTOs(states []service.RunnerState) []api.Runner {
	dtos := make([]api.Runner, 0, len(states))

	for _, state := range states {
		dtos = append(dtos, runnerStateDTO(state))
	}

	return dtos
}

func runnerLoadDTO(load service.RunnerLoad) api.RunnerLoad {
	return api.RunnerLoad{
		Connected:    load.Connected,
		Capacity:     int32(load.Capacity),
		Used:         int32(load.Used),
		Free:         int32(load.Free),
		DiskPressure: load.DiskPressure,
	}
}

func executionRunnerDTO(state *service.RunnerState) *api.ExecutionRunner {
	if state == nil {
		return nil
	}

	return &api.ExecutionRunner{
		Id:       state.Runner.ID,
		Name:     state.Runner.Name,
		PausedAt: state.Runner.PausedAt,
		Load:     runnerLoadDTO(state.Load),
	}
}

func executionServiceDTO(running entity.ExecutionService) api.ExecutionService {
	return api.ExecutionService{
		Id:          running.ID,
		ExecutionId: running.ExecutionID,
		Name:        running.Name,
		State:       api.ExecutionServiceState(running.State),
		Probe:       api.ExecutionServiceProbe(running.Probe),
		Port:        int32(running.Port),
		Reason:      nilIfEmpty(running.Reason),
		ReportedAt:  running.ReportedAt,
	}
}

func executionServiceDTOs(services []entity.ExecutionService) []api.ExecutionService {
	dtos := make([]api.ExecutionService, 0, len(services))

	for _, running := range services {
		dtos = append(dtos, executionServiceDTO(running))
	}

	return dtos
}

func codebaseRepositoriesOf(repositories *[]api.CodebaseRepository) []entity.CodebaseRepository {
	if repositories == nil {
		return nil
	}

	held := make([]entity.CodebaseRepository, 0, len(*repositories))

	for _, repository := range *repositories {
		mapped := entity.CodebaseRepository{Name: repository.Name, RelPath: repository.RelPath}

		if repository.DefaultBranch != nil {
			mapped.DefaultBranch = *repository.DefaultBranch
		}

		if repository.Remote != nil {
			mapped.Remote = entity.RemoteFingerprint{
				Hash:     textOf(repository.Remote.Hash),
				Host:     textOf(repository.Remote.Host),
				PathTail: textOf(repository.Remote.PathTail),
			}
		}

		held = append(held, mapped)
	}

	return held
}

func sharedFilesOf(files *[]string) []string {
	if files == nil {
		return nil
	}

	return *files
}

func codebaseRuntimesOf(runtimes *[]api.CodebaseRuntime) []entity.CodebaseRuntime {
	if runtimes == nil {
		return nil
	}

	held := make([]entity.CodebaseRuntime, 0, len(*runtimes))
	for _, runtime := range *runtimes {
		held = append(held, entity.CodebaseRuntime(runtime))
	}

	return held
}

func codingToolsOf(tools *[]api.CodingTool) []entity.CodingTool {
	if tools == nil {
		return nil
	}

	held := make([]entity.CodingTool, 0, len(*tools))
	for _, tool := range *tools {
		held = append(held, entity.CodingTool{Name: tool.Name, Version: textOf(tool.Version)})
	}

	return held
}

func codebaseDTO(codebase entity.Codebase) api.Codebase {
	repositories := make([]api.CodebaseRepository, 0, len(codebase.Repositories))

	for _, repository := range codebase.Repositories {
		mapped := api.CodebaseRepository{
			Name:          repository.Name,
			RelPath:       repository.RelPath,
			DefaultBranch: nilIfEmpty(repository.DefaultBranch),
		}

		if repository.Remote != (entity.RemoteFingerprint{}) {
			mapped.Remote = &api.RemoteFingerprint{
				Hash:     nilIfEmpty(repository.Remote.Hash),
				Host:     nilIfEmpty(repository.Remote.Host),
				PathTail: nilIfEmpty(repository.Remote.PathTail),
			}
		}

		repositories = append(repositories, mapped)
	}

	runtimes := make([]api.CodebaseRuntime, 0, len(codebase.Runtimes))
	for _, runtime := range codebase.Runtimes {
		runtimes = append(runtimes, api.CodebaseRuntime(runtime))
	}

	tools := make([]api.CodingTool, 0, len(codebase.Tools))
	for _, tool := range codebase.Tools {
		tools = append(tools, api.CodingTool{Name: tool.Name, Version: nilIfEmpty(tool.Version)})
	}

	shared := codebase.SharedFiles
	if shared == nil {
		shared = []string{}
	}

	return api.Codebase{
		Id:             codebase.ID,
		RunnerId:       codebase.RunnerID,
		WorkspaceId:    codebase.WorkspaceID,
		AgentId:        codebase.AgentID,
		Name:           codebase.Name,
		RootPath:       codebase.RootPath,
		State:          api.CodebaseState(codebase.State),
		Repositories:   repositories,
		SharedFiles:    shared,
		Runtimes:       runtimes,
		Tools:          tools,
		PreviewGateway: previewGatewayOf(codebase.PreviewGateway),
		ConnectedAt:    codebase.ConnectedAt,
		LastSeenAt:     codebase.LastSeenAt,
		DisconnectedAt: codebase.DisconnectedAt,
	}
}

func previewGatewayOf(reach entity.GatewayReach) *api.GatewayReach {
	if !reach.Valid() {
		return nil
	}

	answered := api.GatewayReach(reach)

	return &answered
}

func codebaseDTOs(codebases []entity.Codebase) []api.Codebase {
	dtos := make([]api.Codebase, 0, len(codebases))

	for _, codebase := range codebases {
		dtos = append(dtos, codebaseDTO(codebase))
	}

	return dtos
}

func nilIfNilID(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}

	return &id
}

func executionDTO(execution entity.Execution) api.Execution {
	restartable := execution.Restartable()
	moved := execution.RequirementsMoved

	return api.Execution{
		Id:             execution.ID,
		Reference:      execution.Reference(),
		WorkspaceId:    execution.WorkspaceID,
		IssueId:        execution.IssueID,
		IssueReference: execution.IssueReference,
		IssueTitle:     nilIfEmpty(execution.IssueTitle),
		TeamId:         nilIfNilID(execution.TeamID),
		DelegationId:   nilIfNilID(execution.DelegationID),
		AgentId:        nilIfNilID(execution.AgentID),
		AgentName:      nilIfEmpty(execution.AgentName),
		RunnerId:       nilIfNilID(execution.RunnerID),
		RunnerName:     nilIfEmpty(execution.RunnerName),
		CodebaseId:     nilIfNilID(execution.CodebaseID),
		CodebaseName:   nilIfEmpty(execution.CodebaseName),

		DescriptionRevisionId: nilIfNilID(execution.DescriptionRevisionID),
		RequirementsMoved:     &moved,

		Attempt:        execution.Attempt,
		State:          api.ExecutionState(execution.State),
		Stage:          api.ExecutionStage(execution.Stage),
		Reason:         nilIfEmpty(execution.Reason),
		QueuedReason:   executionQueuedReasonDTO(execution.QueuedReason),
		Params:         executionParamsDTO(execution.Params),
		Restartable:    &restartable,
		LeaseExpiresAt: execution.LeaseExpiresAt,
		KeepUntil:      execution.KeepUntil,
		QueuedAt:       execution.QueuedAt,
		StartedAt:      execution.StartedAt,
		FinishedAt:     execution.FinishedAt,
	}
}

func executionDTOs(executions []entity.Execution) []api.Execution {
	dtos := make([]api.Execution, 0, len(executions))

	for _, execution := range executions {
		dtos = append(dtos, executionDTO(execution))
	}

	return dtos
}

func executionQueuedReasonDTO(
	waiting entity.ExecutionQueuedReason,
) *api.ExecutionQueuedReason {
	if waiting == "" {
		return nil
	}

	reason := api.ExecutionQueuedReason(waiting)

	return &reason
}

func executionParamsDTO(params entity.ExecutionParams) api.ExecutionParams {
	dto := api.ExecutionParams{
		Tool:         nilIfEmpty(params.Tool),
		Model:        nilIfEmpty(params.Model),
		Brief:        nilIfEmpty(params.Brief),
		IncludeDirty: nilIfFalse(params.IncludeDirty),
	}

	if params.Runtime != "" {
		runtime := api.CodebaseRuntime(params.Runtime)
		dto.Runtime = &runtime
	}

	if params.BaseRef != "" {
		baseRef := api.BaseRefPolicy(params.BaseRef)
		dto.BaseRef = &baseRef
	}

	if params.Profile != "" {
		profile := api.PermissionProfile(params.Profile)
		dto.PermissionProfile = &profile
	}

	return dto
}

func nilIfFalse(value bool) *bool {
	if !value {
		return nil
	}

	return &value
}

func delegationParamsDTO(params entity.DelegationParams) *api.DelegationParams {
	dto := api.DelegationParams{
		Tool:         nilIfEmpty(params.Tool),
		Model:        nilIfEmpty(params.Model),
		IncludeDirty: nilIfFalse(params.IncludeDirty),
	}

	if params.Runtime != "" {
		runtime := api.RuntimeChoice(params.Runtime)
		dto.Runtime = &runtime
	}

	if params.BaseRef != "" {
		baseRef := api.BaseRefPolicy(params.BaseRef)
		dto.BaseRef = &baseRef
	}

	if params.Profile != "" {
		profile := api.PermissionProfile(params.Profile)
		dto.PermissionProfile = &profile
	}

	if dto == (api.DelegationParams{}) {
		return nil
	}

	return &dto
}

func delegationParamsOf(params *api.DelegationParams) entity.DelegationParams {
	if params == nil {
		return entity.DelegationParams{}
	}

	asked := entity.DelegationParams{}

	if params.Tool != nil {
		asked.Tool = *params.Tool
	}

	if params.Model != nil {
		asked.Model = *params.Model
	}

	if params.Runtime != nil {
		asked.Runtime = entity.RuntimeChoice(*params.Runtime)
	}

	if params.BaseRef != nil {
		asked.BaseRef = entity.BaseRefPolicy(*params.BaseRef)
	}

	if params.IncludeDirty != nil {
		asked.IncludeDirty = *params.IncludeDirty
	}

	if params.PermissionProfile != nil {
		asked.Profile = entity.PermissionProfile(*params.PermissionProfile)
	}

	return asked
}

func delegationTargetsDTO(targets service.DelegationTargets) api.DelegationTargets {
	dto := api.DelegationTargets{
		AgentId:        targets.Agent.ID,
		AgentAccountId: targets.Agent.AccountID,
		AgentName:      targets.Agent.Name,
		Runners:        make([]api.RunnerReadiness, 0, len(targets.Placement.Runners)),
		RunnerId:       nilIfNilID(targets.Placement.RunnerID),
		Warnings:       make([]api.SharedRepositoryWarning, 0, len(targets.Placement.Sharing)),
	}

	if targets.Placement.Waiting != "" {
		waiting := api.ExecutionQueuedReason(targets.Placement.Waiting)
		dto.Waiting = &waiting
	}

	for _, readiness := range targets.Placement.Runners {
		dto.Runners = append(dto.Runners, api.RunnerReadiness{
			RunnerId:     readiness.Runner.ID,
			Name:         readiness.Runner.Name,
			Connected:    readiness.Connected,
			Reaches:      readiness.Reaches,
			Paused:       readiness.Runner.Paused(),
			Capacity:     int32(readiness.Capacity),
			Used:         int32(readiness.Used),
			Free:         int32(readiness.Free),
			DiskPressure: readiness.DiskPressure,
		})
	}

	for _, sharing := range targets.Placement.Sharing {
		dto.Warnings = append(dto.Warnings, api.SharedRepositoryWarning{
			ExecutionId: sharing.ID,
			Reference:   sharing.Reference(),
			State:       api.ExecutionState(sharing.State),
		})
	}

	return dto
}

func executionActorDTO(actor entity.ExecutionActor) api.ExecutionActor {
	return api.ExecutionActor{
		Kind:      api.ActivityActorKind(actor.Kind),
		AccountId: nilIfNilID(actor.AccountID),
		AgentId:   nilIfNilID(actor.AgentID),
		RunnerId:  nilIfNilID(actor.RunnerID),
	}
}

func previewDTO(preview entity.PreviewSession, scheme string) api.ExecutionPreview {
	return api.ExecutionPreview{
		Id:          preview.ID,
		ExecutionId: preview.ExecutionID,
		Name:        preview.Name,
		Service:     preview.Service,
		Path:        nilIfEmpty(preview.Path),
		Mode:        api.ExecutionPreviewMode(preview.Mode),
		Host:        nilIfEmpty(preview.Host),
		Url:         preview.URL(scheme),
		State:       api.ExecutionPreviewState(preview.State),
		OpenedAt:    preview.OpenedAt,
		ClosedAt:    nilIfZeroTime(preview.ClosedAt),
	}
}

func previewDTOs(previews []entity.PreviewSession, scheme string) []api.ExecutionPreview {
	dtos := make([]api.ExecutionPreview, 0, len(previews))

	for _, preview := range previews {
		dtos = append(dtos, previewDTO(preview, scheme))
	}

	return dtos
}

func previewShareLinkDTO(link entity.PreviewShareLink) api.PreviewShareLink {
	return api.PreviewShareLink{
		Id:            link.ID,
		PreviewId:     link.PreviewID,
		CreatedBy:     nilIfNilID(link.CreatedBy),
		ExpiresAt:     link.ExpiresAt,
		RevokedAt:     nilIfZeroTime(link.RevokedAt),
		LastUsedAt:    nilIfZeroTime(link.LastUsedAt),
		NeedsPasscode: link.NeedsPasscode(),
		Uses:          link.Uses,
		CreatedAt:     link.CreatedAt,
	}
}

func previewShareLinkDTOs(links []entity.PreviewShareLink) []api.PreviewShareLink {
	dtos := make([]api.PreviewShareLink, 0, len(links))

	for _, link := range links {
		dtos = append(dtos, previewShareLinkDTO(link))
	}

	return dtos
}

func nilIfZeroTime(at time.Time) *time.Time {
	if at.IsZero() {
		return nil
	}

	return &at
}

func executionEventDTO(event entity.ExecutionEvent) api.ExecutionEvent {
	dto := api.ExecutionEvent{
		Id:          event.ID,
		ExecutionId: event.ExecutionID,
		Sequence:    event.Sequence,
		Kind:        api.ExecutionEventKind(event.Kind),
		Actor:       executionActorDTO(event.Actor),
		Reason:      nilIfEmpty(event.Reason),
		Detail:      executionDetailDTO(event.Detail),
		OccurredAt:  event.OccurredAt,
		RecordedAt:  &event.RecordedAt,
	}

	if event.FromState != "" {
		from := api.ExecutionState(event.FromState)
		dto.FromState = &from
	}

	if event.ToState != "" {
		to := api.ExecutionState(event.ToState)
		dto.ToState = &to
	}

	return dto
}

func executionDetailDTO(detail []byte) *map[string]any {
	if len(detail) == 0 {
		return nil
	}

	var decoded map[string]any
	if err := json.Unmarshal(detail, &decoded); err != nil || decoded == nil {
		return nil
	}

	return &decoded
}

func executionEventDTOs(events []entity.ExecutionEvent) []api.ExecutionEvent {
	dtos := make([]api.ExecutionEvent, 0, len(events))

	for _, event := range events {
		dtos = append(dtos, executionEventDTO(event))
	}

	return dtos
}

func artifactDTO(artifact entity.ExecutionArtifact) api.ExecutionArtifact {
	return api.ExecutionArtifact{
		Id:          artifact.ID,
		ExecutionId: artifact.ExecutionID,
		Name:        artifact.Name,
		ContentType: artifact.ContentType,
		Bytes:       artifact.Bytes,
		Digest:      artifact.Digest,
		CreatedAt:   artifact.CreatedAt,
	}
}

func artifactDTOs(artifacts []entity.ExecutionArtifact) []api.ExecutionArtifact {
	dtos := make([]api.ExecutionArtifact, 0, len(artifacts))

	for _, artifact := range artifacts {
		dtos = append(dtos, artifactDTO(artifact))
	}

	return dtos
}

func artifactReceiptDTO(receipt service.ArtifactReceipt) api.ExecutionArtifactReceipt {
	return api.ExecutionArtifactReceipt{
		Id:          receipt.Artifact.ID,
		ExecutionId: receipt.Artifact.ExecutionID,
		Name:        receipt.Artifact.Name,
		ContentType: receipt.Artifact.ContentType,
		Bytes:       receipt.Artifact.Bytes,
		Digest:      receipt.Artifact.Digest,
		CreatedAt:   receipt.Artifact.CreatedAt,
		Duplicate:   receipt.Duplicate,
	}
}

func executionSummaryDTOs(listings []entity.ExecutionListing) []api.ExecutionSummary {
	summaries := make([]api.ExecutionSummary, 0, len(listings))

	for _, listing := range listings {
		summaries = append(summaries, executionSummaryDTO(listing))
	}

	return summaries
}

func executionSummaryDTO(listing entity.ExecutionListing) api.ExecutionSummary {
	return api.ExecutionSummary{
		Execution: executionDTO(listing.Execution),
		Change:    changeSummaryDTO(listing.Change),
	}
}

func changeSummaryDTO(summary entity.ExecutionChangeSummary) api.ExecutionChangeSummary {
	return api.ExecutionChangeSummary{
		Repositories: summary.Repositories,
		Commits:      summary.Commits,
		Additions:    summary.Additions,
		Deletions:    summary.Deletions,
		FilesChanged: summary.FilesChanged,
		PullRequests: summary.PullRequests,
	}
}

func changeSetDTO(executionID string, changeset entity.ExecutionChangeSet) api.ExecutionChangeSet {
	dto := api.ExecutionChangeSet{
		ExecutionId:  executionID,
		Repositories: repositoryChangeDTOs(changeset.Changes),
		Validation:   validationDTOs(changeset.Validations),
	}

	if changeset.Result.ExecutionID != "" {
		dto.Summary = nilIfEmpty(changeset.Result.Summary)
		dto.ReportedAt = &changeset.Result.ReportedAt
	}

	return dto
}

func repositoryChangeDTO(change entity.ExecutionChange) api.ExecutionRepositoryChange {
	return api.ExecutionRepositoryChange{
		Repository:     change.Repository,
		Branch:         nilIfEmpty(change.Branch),
		BaseSha:        nilIfEmpty(change.BaseSHA),
		HeadSha:        nilIfEmpty(change.HeadSHA),
		Commits:        change.Commits,
		Additions:      change.Additions,
		Deletions:      change.Deletions,
		FilesChanged:   change.FilesChanged,
		DiffArtifactId: nilIfNoID(change.DiffArtifactID),
		PullRequestUrl: nilIfEmpty(change.PullRequestURL),
		CodeLinkId:     nilIfNoID(change.CodeLinkID),
		Publication:    publicationDTO(change.Publication),
		ReportedAt:     change.ReportedAt,
	}
}

func publicationDTO(publication entity.ExecutionPublication) *api.RepositoryPublication {
	if publication.State == entity.PublicationNone {
		return nil
	}

	dto := &api.RepositoryPublication{
		State:       api.PublicationState(publication.State),
		Error:       nilIfEmpty(publication.Error),
		Sha:         publication.SHA,
		Revision:    publication.Revision,
		PublishedAt: publication.PublishedAt,
	}

	if publication.Step != entity.PublicationStepNone {
		step := api.PublicationStep(publication.Step)
		dto.Step = &step
	}

	return dto
}

func repositoryChangeDTOs(changes []entity.ExecutionChange) []api.ExecutionRepositoryChange {
	dtos := make([]api.ExecutionRepositoryChange, 0, len(changes))

	for _, change := range changes {
		dtos = append(dtos, repositoryChangeDTO(change))
	}

	return dtos
}

func validationDTO(validation entity.ExecutionValidation) api.ExecutionValidation {
	return api.ExecutionValidation{
		Check:      validation.Check,
		Status:     api.ValidationStatus(validation.Status),
		Detail:     nilIfEmpty(validation.Detail),
		ArtifactId: nilIfNoID(validation.ArtifactID),
		ReportedAt: validation.ReportedAt,
	}
}

func validationDTOs(validations []entity.ExecutionValidation) []api.ExecutionValidation {
	dtos := make([]api.ExecutionValidation, 0, len(validations))

	for _, validation := range validations {
		dtos = append(dtos, validationDTO(validation))
	}

	return dtos
}

func issueChangeSetDTO(changeset entity.IssueChangeSet) api.IssueChangeSet {
	repositories := make([]api.IssueRepositoryChange, 0, len(changeset.Changes))

	for _, change := range changeset.Changes {
		one := repositoryChangeDTO(change.ExecutionChange)

		repositories = append(repositories, api.IssueRepositoryChange{
			Repository:     one.Repository,
			Branch:         one.Branch,
			BaseSha:        one.BaseSha,
			HeadSha:        one.HeadSha,
			Commits:        one.Commits,
			Additions:      one.Additions,
			Deletions:      one.Deletions,
			FilesChanged:   one.FilesChanged,
			DiffArtifactId: one.DiffArtifactId,
			PullRequestUrl: one.PullRequestUrl,
			CodeLinkId:     one.CodeLinkId,
			ReportedAt:     one.ReportedAt,
			ExecutionId:    change.ExecutionID,
			Attempt:        change.Attempt,
		})
	}

	return api.IssueChangeSet{IssueId: changeset.IssueID, Repositories: repositories}
}

func nilIfNoID(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}

	return &id
}

func cycleBurndownDTO(burndown entity.CycleBurndown) api.CycleBurndown {
	points := make([]api.CycleBurndownPoint, 0, len(burndown.Points))

	for _, point := range burndown.Points {
		points = append(points, api.CycleBurndownPoint{
			On:         calendarDate(point.On),
			Scope:      int32(point.Scope),
			Remaining:  int32(point.Remaining),
			Unknown:    int32(point.Unknown),
			Unrecorded: point.Unrecorded,
		})
	}

	return api.CycleBurndown{Points: points, Whole: burndown.Whole()}
}

func cycleResultDTOs(results []entity.CycleResult) []api.CycleResult {
	dtos := make([]api.CycleResult, 0, len(results))

	for _, result := range results {
		dto := api.CycleResult{
			IssueId:   result.IssueID,
			TeamId:    result.TeamID,
			Category:  api.StateCategory(result.Category),
			StateName: result.StateName,
		}

		if result.Decision != entity.CycleRolloverNone {
			decision := api.CycleRollover(result.Decision)
			dto.Decision = &decision
		}

		dtos = append(dtos, dto)
	}

	return dtos
}

func cycleStaleDTOs(stale []entity.CycleStaleIssue) []api.CycleStale {
	dtos := make([]api.CycleStale, 0, len(stale))

	for _, held := range stale {
		dtos = append(dtos, api.CycleStale{IssueId: held.IssueID, Days: held.Days})
	}

	return dtos
}

func cycleReportDTO(report service.CycleReport) api.CycleReport {
	return api.CycleReport{
		Cycle:    cycleDTO(report.View),
		Phase:    api.CyclePhase(report.View.Phase),
		Issues:   issueSummaryDTOs(report.Issues),
		Scope:    cycleScopeDTO(report.Added, report.Changes),
		Results:  cycleResultDTOs(report.Results),
		Burndown: cycleBurndownDTO(report.Burndown),
		Stale:    cycleStaleDTOs(report.Stale),
		Frozen:   report.Frozen,
	}
}

func documentDTO(document entity.Document) *api.Document {
	if document.Type == "" {
		return nil
	}

	return &api.Document{
		Type:    api.DocumentType(document.Type),
		Content: documentNodeDTOs(document.Content),
	}
}

func documentNodeDTOs(nodes []entity.Node) *[]api.DocumentNode {
	if len(nodes) == 0 {
		return nil
	}

	converted := make([]api.DocumentNode, 0, len(nodes))

	for _, node := range nodes {
		converted = append(converted, api.DocumentNode{
			Type:    api.DocumentNodeType(node.Type),
			Attrs:   attrsDTO(node.Attrs),
			Content: documentNodeDTOs(node.Content),
			Marks:   documentMarkDTOs(node.Marks),
			Text:    nilIfEmpty(node.Text),
		})
	}

	return &converted
}

func documentMarkDTOs(marks []entity.Mark) *[]api.DocumentMark {
	if len(marks) == 0 {
		return nil
	}

	converted := make([]api.DocumentMark, 0, len(marks))

	for _, mark := range marks {
		converted = append(converted, api.DocumentMark{
			Type:  api.DocumentMarkType(mark.Type),
			Attrs: attrsDTO(mark.Attrs),
		})
	}

	return &converted
}

func attrsDTO(attrs map[string]any) *map[string]any {
	if len(attrs) == 0 {
		return nil
	}

	return &attrs
}

func documentOf(document *api.Document) *entity.Document {
	if document == nil {
		return nil
	}

	return &entity.Document{
		Type:    string(document.Type),
		Content: documentNodesOf(document.Content),
	}
}

func documentNodesOf(nodes *[]api.DocumentNode) []entity.Node {
	if nodes == nil || len(*nodes) == 0 {
		return nil
	}

	converted := make([]entity.Node, 0, len(*nodes))

	for _, node := range *nodes {
		converted = append(converted, entity.Node{
			Type:    string(node.Type),
			Attrs:   attrsOf(node.Attrs),
			Content: documentNodesOf(node.Content),
			Marks:   documentMarksOf(node.Marks),
			Text:    textOf(node.Text),
		})
	}

	return converted
}

func documentMarksOf(marks *[]api.DocumentMark) []entity.Mark {
	if marks == nil || len(*marks) == 0 {
		return nil
	}

	converted := make([]entity.Mark, 0, len(*marks))

	for _, mark := range *marks {
		converted = append(converted, entity.Mark{
			Type:  string(mark.Type),
			Attrs: attrsOf(mark.Attrs),
		})
	}

	return converted
}

func attrsOf(attrs *map[string]any) map[string]any {
	if attrs == nil || len(*attrs) == 0 {
		return nil
	}

	return *attrs
}

func descriptionRevisionDTOs(revisions []entity.IssueDescriptionRevision) []api.DescriptionRevision {
	converted := make([]api.DescriptionRevision, 0, len(revisions))

	for _, revision := range revisions {
		dto := api.DescriptionRevision{
			Id:           revision.ID,
			IssueId:      revision.IssueID,
			IssueVersion: int32(revision.IssueVersion),
			Markdown:     revision.Markdown,
			Doc:          documentDTO(revision.Doc),
			AuthorName:   nilIfEmpty(revision.AuthorName),
			Source:       api.DescriptionRevisionSource(revision.Source),
			CreatedAt:    revision.CreatedAt,
		}

		if revision.AuthorAccountID != uuid.Nil {
			author := revision.AuthorAccountID
			dto.AuthorAccountId = &author
		}

		converted = append(converted, dto)
	}

	return converted
}

func issueDraftDTOs(drafts []entity.IssueDraft) []api.IssueDraft {
	converted := make([]api.IssueDraft, 0, len(drafts))

	for _, draft := range drafts {
		converted = append(converted, issueDraftDTO(draft))
	}

	return converted
}

func issueDraftDTO(draft entity.IssueDraft) api.IssueDraft {
	dto := api.IssueDraft{
		Id:             draft.ID,
		WorkspaceId:    draft.WorkspaceID,
		Title:          draft.Title,
		Description:    draft.Description,
		DescriptionDoc: documentDTO(draft.DescriptionDoc),
		LabelIds:       identifierDTOs(draft.LabelIDs),
		AttachmentIds:  identifierDTOs(draft.AttachmentIDs),
		Priority:       api.IssuePriority(draft.Priority),
		CreatedAt:      draft.CreatedAt,
		UpdatedAt:      draft.UpdatedAt,
	}

	for target, held := range map[**uuid.UUID]uuid.UUID{
		&dto.TeamId:        draft.TeamID,
		&dto.StateId:       draft.StateID,
		&dto.ProjectId:     draft.ProjectID,
		&dto.CycleId:       draft.CycleID,
		&dto.AssigneeId:    draft.AssigneeAccountID,
		&dto.ParentIssueId: draft.ParentIssueID,
	} {
		if held != uuid.Nil {
			named := held
			*target = &named
		}
	}

	if draft.Estimate > 0 {
		estimate := int32(draft.Estimate)
		dto.Estimate = &estimate
	}

	if due, err := time.Parse(time.DateOnly, draft.DueOn); err == nil {
		on := openapi_types.Date{Time: due}
		dto.DueOn = &on
	}

	return dto
}

func identifierDTOs(ids []uuid.UUID) *[]uuid.UUID {
	if len(ids) == 0 {
		return nil
	}

	return &ids
}

func identifiersOf(ids *[]uuid.UUID) []uuid.UUID {
	if ids == nil {
		return nil
	}

	return *ids
}

func issueTemplateDTOs(templates []entity.IssueTemplate) []api.IssueTemplate {
	converted := make([]api.IssueTemplate, 0, len(templates))

	for _, template := range templates {
		converted = append(converted, issueTemplateDTO(template))
	}

	return converted
}

func issueTemplateDTO(template entity.IssueTemplate) api.IssueTemplate {
	required := make([]api.TemplateField, 0, len(template.RequiredFields))
	for _, field := range template.RequiredFields {
		required = append(required, api.TemplateField(field))
	}

	dto := api.IssueTemplate{
		Id:             template.ID,
		WorkspaceId:    template.WorkspaceID,
		Name:           template.Name,
		Description:    nilIfEmpty(template.Description),
		Title:          template.Title,
		Body:           template.Body,
		BodyDoc:        documentDTO(template.BodyDoc),
		RequiredFields: required,
		LabelIds:       identifierDTOs(template.LabelIDs),
		Priority:       api.IssuePriority(template.Priority),
		Position:       int32(template.Position),
		CreatedAt:      template.CreatedAt,
		UpdatedAt:      template.UpdatedAt,
	}

	for target, held := range map[**uuid.UUID]uuid.UUID{
		&dto.TeamId:             template.TeamID,
		&dto.StateId:            template.StateID,
		&dto.ProjectId:          template.ProjectID,
		&dto.AssigneeId:         template.AssigneeAccountID,
		&dto.CreatedByAccountId: template.CreatedByAccountID,
	} {
		if held != uuid.Nil {
			named := held
			*target = &named
		}
	}

	if template.Estimate > 0 {
		estimate := int32(template.Estimate)
		dto.Estimate = &estimate
	}

	return dto
}

func acceptanceCriterionDTOs(criteria []entity.AcceptanceCriterion) []api.AcceptanceCriterion {
	converted := make([]api.AcceptanceCriterion, 0, len(criteria))

	for _, criterion := range criteria {
		evidence := make([]api.CriterionEvidence, 0, len(criterion.Evidence))

		for _, held := range criterion.Evidence {
			evidence = append(evidence, criterionEvidenceDTO(held, criterion.Text))
		}

		converted = append(converted, api.AcceptanceCriterion{
			Id:       criterion.ID,
			Text:     criterion.Text,
			Checked:  criterion.Checked,
			Proven:   criterion.Proven(),
			Evidence: evidence,
		})
	}

	return converted
}

func criterionEvidenceDTO(
	evidence entity.CriterionEvidence,
	criterion string,
) api.CriterionEvidence {
	dto := api.CriterionEvidence{
		Id:             evidence.ID,
		CriterionId:    evidence.CriterionID,
		Kind:           api.EvidenceKind(evidence.Kind),
		Label:          evidence.Label,
		Url:            nilIfEmpty(evidence.URL),
		Stale:          evidence.Stale(criterion),
		CriterionText:  nilIfEmpty(evidence.CriterionText),
		RecordedByName: nilIfEmpty(evidence.RecordedByName),
		RecordedAt:     evidence.RecordedAt,
	}

	if evidence.AttachmentID != uuid.Nil {
		attachment := evidence.AttachmentID
		dto.AttachmentId = &attachment
	}

	if evidence.RecordedByAccountID != uuid.Nil {
		recorder := evidence.RecordedByAccountID
		dto.RecordedByAccountId = &recorder
	}

	return dto
}

func roadmapVisibility(visibility api.RoadmapVisibility) entity.RoadmapVisibility {
	return entity.RoadmapVisibility{
		IssueLists:          visibility.IssueLists,
		ProjectDescriptions: visibility.ProjectDescriptions,
		IssueDescriptions:   visibility.IssueDescriptions,
		Status:              visibility.Status,
		Timeline:            visibility.Timeline,
		Progress:            visibility.Progress,
	}
}

func roadmapVisibilityDTO(visibility entity.RoadmapVisibility) api.RoadmapVisibility {
	return api.RoadmapVisibility{
		IssueLists:          visibility.IssueLists,
		ProjectDescriptions: visibility.ProjectDescriptions,
		IssueDescriptions:   visibility.IssueDescriptions,
		Status:              visibility.Status,
		Timeline:            visibility.Timeline,
		Progress:            visibility.Progress,
	}
}

func roadmapTimeline(timeline api.RoadmapTimeline) entity.RoadmapTimeline {
	var converted entity.RoadmapTimeline

	if timeline.StartOn != nil {
		converted.StartOn = timeline.StartOn.Format(time.DateOnly)
	}

	if timeline.EndOn != nil {
		converted.EndOn = timeline.EndOn.Format(time.DateOnly)
	}

	return converted
}

func roadmapTimelineDTO(timeline entity.RoadmapTimeline) api.RoadmapTimeline {
	var dto api.RoadmapTimeline

	if timeline.StartOn != "" {
		start := calendarDate(timeline.StartOn)
		dto.StartOn = &start
	}

	if timeline.EndOn != "" {
		end := calendarDate(timeline.EndOn)
		dto.EndOn = &end
	}

	return dto
}

func roadmapEntryKind(kind api.RoadmapEntryKind) entity.RoadmapEntryKind {
	return entity.RoadmapEntryKind(kind)
}

func roadmapEntryContent(body api.RoadmapEntryContent) service.RoadmapEntryContent {
	content := service.RoadmapEntryContent{
		PublicTitle:  body.PublicTitle,
		ProgressMode: entity.RoadmapProgressMode(body.ProgressMode),
		Visibility:   roadmapVisibility(body.Visibility),
	}

	if body.PublicDescription != nil {
		content.PublicDescription = *body.PublicDescription
	}

	if body.Status != nil {
		content.Status = entity.PublicStatus(*body.Status)
	}

	if body.Timeline != nil {
		content.Timeline = roadmapTimeline(*body.Timeline)
	}

	if body.ProgressPercent != nil {
		content.ProgressPercent = int(*body.ProgressPercent)
	}

	if body.Position != nil {
		content.Position = int(*body.Position)
	}

	return content
}

func optionalUUIDDTO(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}

	return &id
}

func roadmapEntryDTO(view service.RoadmapEntryView) api.RoadmapEntry {
	entry := view.Entry
	createdAt, updatedAt := entry.CreatedAt, entry.UpdatedAt

	return api.RoadmapEntry{
		Id:                entry.ID,
		PublicId:          entry.PublicID,
		Kind:              api.RoadmapEntryKind(entry.Kind),
		ProjectId:         optionalUUIDDTO(entry.SourceProjectID),
		IssueId:           optionalUUIDDTO(entry.SourceIssueID),
		ParentEntryId:     optionalUUIDDTO(entry.ParentEntryID),
		PublicTitle:       entry.PublicTitle,
		PublicDescription: entry.PublicDescription,
		Status:            api.RoadmapPublicStatus(entry.Status),
		Timeline:          roadmapTimelineDTO(entry.Timeline),
		ProgressMode:      api.RoadmapProgressMode(entry.ProgressMode),
		ProgressPercent:   int32(entry.ProgressPercent),
		Visibility:        roadmapVisibilityDTO(entry.Visibility),
		Position:          int32(entry.Position),
		Reachable:         view.Reachable,
		Published:         view.Published,
		Withheld:          view.Withheld,
		Source:            roadmapEntrySourceDTO(view),
		ProgressCoverage:  int32(view.ProgressCoverage),
		CreatedAt:         &createdAt,
		UpdatedAt:         &updatedAt,
	}
}

func roadmapEntrySourceDTO(view service.RoadmapEntryView) *api.RoadmapEntrySource {
	if view.SourceLabel == "" {
		return nil
	}

	return &api.RoadmapEntrySource{Label: view.SourceLabel, Reference: nilIfEmpty(view.SourceReference)}
}

func roadmapBlockersDTO(blockers []entity.RoadmapBlocker) []api.RoadmapBlocker {
	dto := make([]api.RoadmapBlocker, 0, len(blockers))
	for _, blocker := range blockers {
		dto = append(dto, api.RoadmapBlocker{
			Code:    api.RoadmapBlockerCode(blocker.Code),
			EntryId: optionalUUIDDTO(blocker.EntryID),
		})
	}

	return dto
}

func roadmapFieldChangesDTO(changes []entity.RoadmapFieldChange) []api.RoadmapFieldChange {
	dto := make([]api.RoadmapFieldChange, 0, len(changes))
	for _, change := range changes {
		dto = append(dto, api.RoadmapFieldChange{
			Field:  api.RoadmapFieldChangeField(change.Field),
			Kind:   api.RoadmapFieldChangeKind(change.Kind),
			Before: nilIfEmpty(change.Before),
			After:  nilIfEmpty(change.After),
		})
	}

	return dto
}

func roadmapReviewDTO(review entity.RoadmapReview) api.RoadmapReview {
	dto := api.RoadmapReview{
		HasUnpublishedChanges: review.HasUnpublishedChanges,
		Digest:                review.Digest,
		Roadmap:               roadmapFieldChangesDTO(review.Roadmap),
		Entries:               make([]api.RoadmapEntryReview, 0, len(review.Entries)),
		Blockers:              roadmapBlockersDTO(review.Blockers),
	}

	for _, entry := range review.Entries {
		dto.Entries = append(dto.Entries, api.RoadmapEntryReview{
			EntryId:  optionalUUIDDTO(entry.EntryID),
			PublicId: entry.PublicID,
			Kind:     api.RoadmapEntryKind(entry.Kind),
			Title:    entry.Title,
			Change:   api.RoadmapEntryReviewChange(entry.Change),
			Fields:   roadmapFieldChangesDTO(entry.Fields),
		})
	}

	return dto
}

func roadmapDTO(view service.RoadmapDraftView) api.Roadmap {
	roadmap := view.Roadmap
	dto := api.Roadmap{
		Id:          roadmap.ID,
		Title:       roadmap.Title,
		Description: roadmap.Description,
		Visibility:  roadmapVisibilityDTO(roadmap.Visibility),
		Version:     int32(roadmap.Version),
		Entries:     make([]api.RoadmapEntry, 0, len(view.Entries)),
		Review:      roadmapReviewDTO(view.Review),
		PublicUrl:   nilIfEmpty(view.PublicURL),
	}

	if publication := roadmap.Publication; publication != nil {
		dto.Publication = &api.RoadmapPublication{
			Title:                publication.Title,
			Description:          publication.Description,
			Visibility:           roadmapVisibilityDTO(publication.Visibility),
			Version:              int32(publication.Version),
			PublishedAt:          publication.PublishedAt,
			PublishedByAccountId: optionalUUIDDTO(publication.PublishedBy),
		}
	}

	for _, entry := range view.Entries {
		dto.Entries = append(dto.Entries, roadmapEntryDTO(entry))
	}

	return dto
}

func publicRoadmapEntryDTO(entry entity.PublicRoadmapEntry) api.PublicRoadmapEntry {
	return api.PublicRoadmapEntry{RoadmapTitle: entry.RoadmapTitle, Item: publicRoadmapItemDTO(entry.Item)}
}

func publicRoadmapItemDTO(item entity.PublicRoadmapItem) api.PublicRoadmapItem {
	dto := api.PublicRoadmapItem{
		Id:    item.PublicID,
		Kind:  api.RoadmapEntryKind(item.Kind),
		Title: item.Title,
	}

	if item.Description != "" {
		description := item.Description
		dto.Description = &description
	}

	if item.Status != "" {
		status := api.RoadmapPublicStatus(item.Status)
		dto.Status = &status
	}

	if item.Timeline != nil {
		timeline := roadmapTimelineDTO(*item.Timeline)
		dto.Timeline = &timeline
	}

	if item.Progress != nil {
		progress := int32(*item.Progress)
		dto.Progress = &progress
	}

	if item.Issues != nil {
		issues := make([]api.PublicRoadmapItem, 0, len(item.Issues))
		for _, issue := range item.Issues {
			issues = append(issues, publicRoadmapItemDTO(issue))
		}

		dto.Issues = &issues
	}

	return dto
}

func publicRoadmapDTO(roadmap entity.PublicRoadmap) api.PublicRoadmap {
	dto := api.PublicRoadmap{
		Title:       roadmap.Title,
		PublishedAt: roadmap.PublishedAt,
		Projects:    make([]api.PublicRoadmapItem, 0, len(roadmap.Projects)),
		Issues:      make([]api.PublicRoadmapItem, 0, len(roadmap.Issues)),
	}

	if roadmap.Description != "" {
		description := roadmap.Description
		dto.Description = &description
	}

	for _, project := range roadmap.Projects {
		dto.Projects = append(dto.Projects, publicRoadmapItemDTO(project))
	}

	for _, issue := range roadmap.Issues {
		dto.Issues = append(dto.Issues, publicRoadmapItemDTO(issue))
	}

	return dto
}

func docAudienceDTO(audience entity.KnowledgeAudience) api.DocAudience {
	return api.DocAudience{
		Visibility: api.DocVisibility(audience.Visibility),
		ProjectId:  optionalUUIDDTO(audience.ProjectID),
	}
}

func docAudienceOf(audience api.DocAudience) entity.KnowledgeAudience {
	converted := entity.KnowledgeAudience{Visibility: entity.KnowledgeVisibility(audience.Visibility)}

	if audience.ProjectId != nil {
		converted.ProjectID = *audience.ProjectId
	}

	return converted
}

func docSummaryDTO(summary entity.DocSummary) api.DocSummary {
	return api.DocSummary{
		Id:              summary.ID,
		ParentId:        summary.ParentID,
		Title:           summary.Title,
		Audience:        docAudienceDTO(summary.Audience),
		AuthorAccountId: optionalUUIDDTO(summary.AuthorID),
		AuthorName:      nilIfEmpty(summary.AuthorName),
		Status:          api.DocStatus(summary.Status),
		ArchivedAt:      summary.ArchivedAt,
		Version:         int32(summary.Version),
		CreatedAt:       summary.CreatedAt,
		UpdatedAt:       summary.UpdatedAt,
	}
}

func docDTO(doc entity.Doc) api.Doc {
	summary := docSummaryDTO(doc.DocSummary)
	contributors := make([]uuid.UUID, 0, len(doc.ContributorIDs))
	contributors = append(contributors, doc.ContributorIDs...)

	return api.Doc{
		Id:              summary.Id,
		ParentId:        summary.ParentId,
		Title:           summary.Title,
		Audience:        summary.Audience,
		AuthorAccountId: summary.AuthorAccountId,
		AuthorName:      summary.AuthorName,
		Status:          summary.Status,
		ArchivedAt:      summary.ArchivedAt,
		Version:         summary.Version,
		CreatedAt:       summary.CreatedAt,
		UpdatedAt:       summary.UpdatedAt,
		Markdown:        doc.Markdown,
		Content:         docContentDTO(doc.Content),
		ContributorIds:  contributors,
		Viewer:          api.DocViewer{CanEdit: doc.Viewer.Edits, CanShare: doc.Viewer.Reshares},
	}
}

func docContentDTO(content entity.Document) api.Document {
	if document := documentDTO(content); document != nil {
		return *document
	}

	return api.Document{Type: api.DocumentType(entity.DocumentType)}
}

func docPageDTO(list service.DocList) api.DocPage {
	docs := make([]api.DocSummary, 0, len(list.Docs))
	for _, summary := range list.Docs {
		docs = append(docs, docSummaryDTO(summary))
	}

	return api.DocPage{Docs: docs, NextCursor: nilIfEmpty(list.NextCursor)}
}

func docOutlineDTO(outline service.DocOutline) api.DocOutline {
	docs := make([]api.DocOutlineItem, 0, len(outline.Docs))
	for _, summary := range outline.Docs {
		docs = append(docs, api.DocOutlineItem{
			Id:       summary.ID,
			ParentId: summary.ParentID,
			Title:    summary.Title,
			Audience: docAudienceDTO(summary.Audience),
		})
	}

	return api.DocOutline{Docs: docs, Partial: outline.Partial}
}

func docRevisionSummaryDTO(summary entity.DocRevisionSummary) api.DocRevisionSummary {
	return api.DocRevisionSummary{
		Id:           summary.ID,
		DocId:        summary.DocID,
		Version:      int32(summary.Version),
		Action:       api.DocRevisionAction(summary.Action),
		Title:        summary.Title,
		ParentId:     summary.ParentID,
		Audience:     docAudienceDTO(summary.Audience),
		AccountId:    optionalUUIDDTO(summary.By.AccountID),
		AccountName:  nilIfEmpty(summary.AccountName),
		AgentId:      summary.By.AgentID,
		ConnectionId: summary.By.ConnectionID,
		Source:       api.DocRevisionSource(summary.By.Source),
		CreatedAt:    summary.CreatedAt,
	}
}

func docRevisionDTO(revision entity.DocRevision) api.DocRevision {
	summary := docRevisionSummaryDTO(revision.DocRevisionSummary)

	return api.DocRevision{
		Id:           summary.Id,
		DocId:        summary.DocId,
		Version:      summary.Version,
		Action:       summary.Action,
		Title:        summary.Title,
		ParentId:     summary.ParentId,
		Audience:     summary.Audience,
		AccountId:    summary.AccountId,
		AccountName:  summary.AccountName,
		AgentId:      summary.AgentId,
		ConnectionId: summary.ConnectionId,
		Source:       summary.Source,
		CreatedAt:    summary.CreatedAt,
		Markdown:     revision.Markdown,
		Content:      docContentDTO(revision.Content),
	}
}

func docHistoryDTO(history service.DocHistory) api.DocRevisionPage {
	revisions := make([]api.DocRevisionSummary, 0, len(history.Revisions))
	for _, summary := range history.Revisions {
		revisions = append(revisions, docRevisionSummaryDTO(summary))
	}

	return api.DocRevisionPage{Revisions: revisions, NextCursor: nilIfEmpty(history.NextCursor)}
}

func createMemoryInputOf(body api.CreateMemoryRequest) service.CreateMemoryInput {
	return service.CreateMemoryInput{
		MemoryContent: memoryContentOf(api.MemoryContent{
			Kind:           body.Kind,
			Statement:      body.Statement,
			Rationale:      body.Rationale,
			Conditions:     body.Conditions,
			AppliesTo:      body.AppliesTo,
			Basis:          body.Basis,
			Evidence:       body.Evidence,
			EffectiveFrom:  body.EffectiveFrom,
			EffectiveUntil: body.EffectiveUntil,
		}),
		Audience: docAudienceOf(body.Audience),
		Redacted: body.Redacted != nil && *body.Redacted,
	}
}

func memoryContentOf(body api.MemoryContent) service.MemoryContent {
	content := service.MemoryContent{
		Kind:      entity.MemoryKind(body.Kind),
		Statement: body.Statement,
	}

	if body.Rationale != nil {
		content.Rationale = *body.Rationale
	}

	if body.Conditions != nil {
		content.Conditions = *body.Conditions
	}

	if body.AppliesTo != nil {
		content.Applicability.ProjectID = body.AppliesTo.ProjectId

		if body.AppliesTo.Component != nil {
			content.Applicability.Component = *body.AppliesTo.Component
		}
	}

	if body.Basis != nil {
		content.Basis = entity.MemoryBasis(*body.Basis)
	}

	if body.Evidence != nil {
		for _, evidence := range *body.Evidence {
			cited := entity.MemoryEvidence{
				Kind:          entity.MemoryEvidenceKind(evidence.Kind),
				IssueID:       evidence.IssueId,
				CommentID:     evidence.CommentId,
				DocID:         evidence.DocId,
				DocRevisionID: evidence.DocRevisionId,
			}

			if evidence.Excerpt != nil {
				cited.Excerpt = *evidence.Excerpt
			}

			content.Evidence = append(content.Evidence, cited)
		}
	}

	if body.EffectiveFrom != nil {
		content.EffectiveFrom = &body.EffectiveFrom.Time
	}

	if body.EffectiveUntil != nil {
		content.EffectiveUntil = &body.EffectiveUntil.Time
	}

	return content
}

func memoryApplicabilityDTO(applicability entity.KnowledgeApplicability) api.MemoryApplicability {
	return api.MemoryApplicability{
		ProjectId: applicability.ProjectID,
		Component: nilIfEmpty(applicability.Component),
	}
}

func memoryEvidenceDTOs(cited []entity.MemoryEvidence) []api.MemoryEvidence {
	evidence := make([]api.MemoryEvidence, 0, len(cited))
	for _, source := range cited {
		state := api.MemoryEvidenceState(source.State)

		evidence = append(evidence, api.MemoryEvidence{
			Kind:           api.MemoryEvidenceKind(source.Kind),
			IssueId:        source.IssueID,
			CommentId:      source.CommentID,
			DocId:          source.DocID,
			DocRevisionId:  source.DocRevisionID,
			IssueVersion:   pinnedVersionDTO(source.IssueVersion),
			CommentVersion: pinnedVersionDTO(source.CommentVersion),
			State:          &state,
			Excerpt:        nilIfEmpty(source.Excerpt),
			IssueReference: nilIfEmpty(source.IssueReference),
			IssueTitle:     nilIfEmpty(source.IssueTitle),
			DocTitle:       nilIfEmpty(source.DocTitle),
		})
	}

	return evidence
}

func pinnedVersionDTO(version *int) *int32 {
	if version == nil {
		return nil
	}

	pinned := int32(*version)

	return &pinned
}

func memoryDayDTO(day *time.Time) *openapi_types.Date {
	if day == nil {
		return nil
	}

	return &openapi_types.Date{Time: *day}
}

func memoryDTO(memory entity.Memory) api.Memory {
	contributors := memory.ContributorIDs
	if contributors == nil {
		contributors = []uuid.UUID{}
	}

	return api.Memory{
		Id:              memory.ID,
		Kind:            api.MemoryKind(memory.Kind),
		Statement:       memory.Statement,
		Rationale:       memory.Rationale,
		Conditions:      memory.Conditions,
		Audience:        docAudienceDTO(memory.Audience),
		Redacted:        memory.Redacted,
		AppliesTo:       memoryApplicabilityDTO(memory.Applicability),
		Status:          api.MemoryStatus(memory.Status),
		Basis:           api.MemoryBasis(memory.Basis),
		Evidence:        memoryEvidenceDTOs(memory.Evidence),
		AuthorAccountId: optionalUUIDDTO(memory.AuthorID),
		AuthorName:      nilIfEmpty(memory.AuthorName),
		AgentId:         memory.By.AgentID,
		AgentName:       nilIfEmpty(memory.AgentName),
		ConnectionId:    memory.By.ConnectionID,
		Source:          api.DocRevisionSource(memory.By.Source),
		EffectiveFrom:   openapi_types.Date{Time: memory.EffectiveFrom},
		EffectiveUntil:  memoryDayDTO(memory.EffectiveUntil),
		SupersedesId:    memory.SupersedesID,
		SupersededById:  memory.SupersededByID,
		Version:         int32(memory.Version),
		ContributorIds:  contributors,
		Viewer: api.MemoryViewer{
			CanEdit:   memory.Viewer.Edits,
			CanShare:  memory.Viewer.Reshares,
			CanReview: memory.Viewer.Reviews,
		},
		CreatedAt: memory.CreatedAt,
		UpdatedAt: memory.UpdatedAt,
	}
}

func memoryPageDTO(list service.MemoryList) api.MemoryPage {
	memories := make([]api.Memory, 0, len(list.Memories))
	for _, memory := range list.Memories {
		memories = append(memories, memoryDTO(memory))
	}

	return api.MemoryPage{Memories: memories, NextCursor: nilIfEmpty(list.NextCursor)}
}

func memoryWriteDTO(written service.MemoryWrite) api.MemoryWrite {
	related := make([]api.RelatedMemory, 0, len(written.Related))
	for _, candidate := range written.Related {
		related = append(related, api.RelatedMemory{
			Memory:   memoryDTO(candidate.Memory),
			Relation: api.MemoryRelation(candidate.Relation),
		})
	}

	choices := make([]api.MemoryChoice, 0, len(written.Choices))
	for _, choice := range written.Choices {
		choices = append(choices, api.MemoryChoice{
			Resolution: api.MemoryResolution(choice.Resolution),
			TargetId:   choice.TargetID,
		})
	}

	return api.MemoryWrite{Memory: memoryDTO(written.Memory), Related: related, Choices: choices}
}

func reconcileMemoryInputOf(body api.ReconcileMemoryRequest) service.ReconcileMemoryInput {
	input := service.ReconcileMemoryInput{
		Resolution:      entity.MemoryResolution(body.Resolution),
		ExpectedVersion: int(body.ExpectedVersion),
	}

	if body.Target != nil {
		input.Target = &service.MemoryTarget{ID: body.Target.MemoryId, ExpectedVersion: int(body.Target.ExpectedVersion)}
	}

	return input
}

func memoryReconciliationDTO(reconciled service.MemoryReconciliation) api.MemoryReconciliation {
	dto := api.MemoryReconciliation{Memory: memoryDTO(reconciled.Memory)}

	if reconciled.Target != nil {
		target := memoryDTO(*reconciled.Target)
		dto.Target = &target
	}

	return dto
}

func memoryRevisionSummaryDTO(summary entity.MemoryRevisionSummary) api.MemoryRevisionSummary {
	return api.MemoryRevisionSummary{
		Id:           summary.ID,
		MemoryId:     summary.MemoryID,
		Version:      int32(summary.Version),
		Action:       api.MemoryRevisionAction(summary.Action),
		Status:       api.MemoryStatus(summary.Status),
		Statement:    summary.Statement,
		Reason:       nilIfEmpty(summary.Reason),
		AccountId:    optionalUUIDDTO(summary.By.AccountID),
		AccountName:  nilIfEmpty(summary.AccountName),
		AgentId:      summary.By.AgentID,
		AgentName:    nilIfEmpty(summary.AgentName),
		ConnectionId: summary.By.ConnectionID,
		Source:       api.DocRevisionSource(summary.By.Source),
		CreatedAt:    summary.CreatedAt,
	}
}

func memoryRevisionDTO(revision entity.MemoryRevision) api.MemoryRevision {
	summary := memoryRevisionSummaryDTO(revision.MemoryRevisionSummary)

	return api.MemoryRevision{
		Id:             summary.Id,
		MemoryId:       summary.MemoryId,
		Version:        summary.Version,
		Action:         summary.Action,
		Status:         summary.Status,
		Statement:      summary.Statement,
		Reason:         summary.Reason,
		AccountId:      summary.AccountId,
		AccountName:    summary.AccountName,
		AgentId:        summary.AgentId,
		AgentName:      summary.AgentName,
		ConnectionId:   summary.ConnectionId,
		Source:         summary.Source,
		CreatedAt:      summary.CreatedAt,
		Kind:           api.MemoryKind(revision.Kind),
		Rationale:      revision.Rationale,
		Conditions:     revision.Conditions,
		Audience:       docAudienceDTO(revision.Audience),
		Redacted:       &revision.Redacted,
		AppliesTo:      memoryApplicabilityDTO(revision.Applicability),
		Basis:          api.MemoryBasis(revision.Basis),
		Evidence:       memoryEvidenceDTOs(revision.Evidence),
		EffectiveFrom:  openapi_types.Date{Time: revision.EffectiveFrom},
		EffectiveUntil: memoryDayDTO(revision.EffectiveUntil),
	}
}

func memoryHistoryDTO(history service.MemoryHistory) api.MemoryRevisionPage {
	revisions := make([]api.MemoryRevisionSummary, 0, len(history.Revisions))
	for _, summary := range history.Revisions {
		revisions = append(revisions, memoryRevisionSummaryDTO(summary))
	}

	return api.MemoryRevisionPage{Revisions: revisions, NextCursor: nilIfEmpty(history.NextCursor)}
}
