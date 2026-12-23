package dashboard

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/config"
	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/handler/http/middleware"
	"github.com/usenorn/norn/internal/pkg/httpcookie"
	"github.com/usenorn/norn/internal/pkg/identity"
	"github.com/usenorn/norn/internal/service"
	api "github.com/usenorn/norn/pkg/http/v1/dashboard"
)

type handler struct {
	accounts          service.Accounts
	workspaces        service.Workspaces
	teams             service.Teams
	invitations       service.Invitations
	issues            service.Issues
	drafts            service.IssueDrafts
	templates         service.IssueTemplates
	criteria          service.IssueCriteria
	issueRelations    service.IssueRelations
	issueComments     service.IssueComments
	delegations       service.Delegations
	questions         service.IssueQuestions
	runners           service.Runners
	codebases         service.Codebases
	executions        service.Executions
	executionServices service.ExecutionServices
	executionUploads  service.ExecutionUploads
	changesets        service.ChangeSets
	previews          service.Previews
	attachments       service.Attachments
	bulkOperations    service.BulkOperations
	workflowStates    service.WorkflowStates
	labels            service.Labels
	apiTokens         service.APITokens
	webhooks          service.Webhooks
	webhookDeliveries service.WebhookDeliveries
	agents            service.Agents
	sessions          service.Sessions
	ssoConnections    service.SSOConnections
	signInMethods     service.SignInMethods
	workspaceDomains  service.WorkspaceDomains
	cycles            service.Cycles
	projects          service.Projects
	roadmaps          service.Roadmaps
	publicRoadmaps    service.PublicRoadmaps
	docs              service.Docs
	docLinks          service.DocLinks
	memories          service.Memories
	savedViews        service.SavedViews
	triages           service.Triages
	intakes           service.Intakes
	notifications     service.Notifications
	searches          service.Searches
	auditLog          service.AuditLog
	directories       service.Directories
	licensing         service.Licensing
	readiness         service.Readiness
	imports           service.Imports
	sourceControl     service.SourceControl
	sourceControlApps service.SourceControlApps
	aiProviders       service.AIProviders
	agentCapabilities service.AgentCapabilities
	hostedAgents      service.HostedAgents
	telegramBots      service.TelegramBots
	sourceControlCfg  config.SourceControl
	app               config.App
	instance          config.Instance
	password          config.Password
	session           config.Session
	importing         config.Imports
	previewCfg        config.Previews
}

func New(
	accounts service.Accounts,
	workspaces service.Workspaces,
	teams service.Teams,
	invitations service.Invitations,
	issues service.Issues,
	drafts service.IssueDrafts,
	templates service.IssueTemplates,
	criteria service.IssueCriteria,
	issueRelations service.IssueRelations,
	issueComments service.IssueComments,
	delegations service.Delegations,
	questions service.IssueQuestions,
	runners service.Runners,
	codebases service.Codebases,
	executions service.Executions,
	executionServices service.ExecutionServices,
	executionUploads service.ExecutionUploads,
	changesets service.ChangeSets,
	previews service.Previews,
	attachments service.Attachments,
	bulkOperations service.BulkOperations,
	workflowStates service.WorkflowStates,
	labels service.Labels,
	apiTokens service.APITokens,
	webhooks service.Webhooks,
	webhookDeliveries service.WebhookDeliveries,
	agents service.Agents,
	sessions service.Sessions,
	ssoConnections service.SSOConnections,
	signInMethods service.SignInMethods,
	workspaceDomains service.WorkspaceDomains,
	cycles service.Cycles,
	projects service.Projects,
	roadmaps service.Roadmaps,
	publicRoadmaps service.PublicRoadmaps,
	docs service.Docs,
	docLinks service.DocLinks,
	memories service.Memories,
	savedViews service.SavedViews,
	triages service.Triages,
	intakes service.Intakes,
	notifications service.Notifications,
	searches service.Searches,
	auditLog service.AuditLog,
	directories service.Directories,
	licensing service.Licensing,
	readiness service.Readiness,
	imports service.Imports,
	sourceControl service.SourceControl,
	sourceControlApps service.SourceControlApps,
	aiProviders service.AIProviders,
	agentCapabilities service.AgentCapabilities,
	hostedAgents service.HostedAgents,
	telegramBots service.TelegramBots,
	sourceControlCfg config.SourceControl,
	app config.App,
	instance config.Instance,
	password config.Password,
	session config.Session,
	importing config.Imports,
	previewCfg config.Previews,
) api.StrictServerInterface {
	return &handler{
		accounts:          accounts,
		workspaces:        workspaces,
		teams:             teams,
		invitations:       invitations,
		issues:            issues,
		drafts:            drafts,
		templates:         templates,
		criteria:          criteria,
		issueRelations:    issueRelations,
		issueComments:     issueComments,
		delegations:       delegations,
		questions:         questions,
		runners:           runners,
		codebases:         codebases,
		executions:        executions,
		executionServices: executionServices,
		executionUploads:  executionUploads,
		changesets:        changesets,
		previews:          previews,
		attachments:       attachments,
		bulkOperations:    bulkOperations,
		workflowStates:    workflowStates,
		labels:            labels,
		apiTokens:         apiTokens,
		webhooks:          webhooks,
		webhookDeliveries: webhookDeliveries,
		agents:            agents,
		sessions:          sessions,
		ssoConnections:    ssoConnections,
		signInMethods:     signInMethods,
		workspaceDomains:  workspaceDomains,
		cycles:            cycles,
		projects:          projects,
		roadmaps:          roadmaps,
		publicRoadmaps:    publicRoadmaps,
		docs:              docs,
		docLinks:          docLinks,
		memories:          memories,
		savedViews:        savedViews,
		triages:           triages,
		intakes:           intakes,
		notifications:     notifications,
		searches:          searches,
		auditLog:          auditLog,
		directories:       directories,
		licensing:         licensing,
		readiness:         readiness,
		imports:           imports,
		sourceControl:     sourceControl,
		sourceControlApps: sourceControlApps,
		aiProviders:       aiProviders,
		agentCapabilities: agentCapabilities,
		hostedAgents:      hostedAgents,
		telegramBots:      telegramBots,
		sourceControlCfg:  sourceControlCfg,
		app:               app,
		instance:          instance,
		password:          password,
		session:           session,
		importing:         importing,
		previewCfg:        previewCfg,
	}
}

func (h *handler) GetHealth(_ context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	return api.GetHealth200JSONResponse{Status: api.Ok, Version: h.app.Version}, nil
}

func (h *handler) GetInstance(_ context.Context, _ api.GetInstanceRequestObject) (api.GetInstanceResponseObject, error) {
	return api.GetInstance200JSONResponse{
		SignupsOpen: h.instance.SignupsOpen,
		Password:    h.instance.PasswordAuth,
		BreachCheck: h.password.BreachCheckEnabled,
		SelfHosted:  h.instance.SelfHosted,
		Host:        h.app.Host(),
		Version:     h.app.Version,
	}, nil
}

func (h *handler) SignIn(ctx context.Context, request api.SignInRequestObject) (api.SignInResponseObject, error) {
	if len(identity.SignedIn(ctx)) >= entity.MaxSignedInAccounts {
		return newProblem(http.StatusConflict, entity.ErrTooManySignedInAccounts.Error()), nil
	}

	issued, err := h.sessions.SignIn(ctx, service.SignInInput{
		Email:    request.Body.Email,
		Password: request.Body.Password,
		Client:   middleware.ClientFrom(ctx),
	})
	if err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.SignIn202JSONResponse(signInChallengeDTO(issued)), nil
}

func (h *handler) ResendSignInCode(
	ctx context.Context,
	request api.ResendSignInCodeRequestObject,
) (api.ResendSignInCodeResponseObject, error) {
	issued, err := h.sessions.ResendSignInCode(ctx, service.ResendSignInCodeInput{
		ChallengeID: request.Body.ChallengeId,
		Client:      middleware.ClientFrom(ctx),
	})
	if err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.ResendSignInCode202JSONResponse(signInChallengeDTO(issued)), nil
}

func signInChallengeDTO(issued service.IssuedChallenge) api.SignInChallenge {
	return api.SignInChallenge{
		ChallengeId:  issued.ID,
		Email:        issued.Email,
		ExpiresAt:    issued.ExpiresAt,
		ResendableAt: issued.ResendableAt,
	}
}

func (h *handler) VerifySignInCode(
	ctx context.Context,
	request api.VerifySignInCodeRequestObject,
) (api.VerifySignInCodeResponseObject, error) {
	if len(identity.SignedIn(ctx)) >= entity.MaxSignedInAccounts {
		return newProblem(http.StatusConflict, entity.ErrTooManySignedInAccounts.Error()), nil
	}

	issued, err := h.sessions.VerifySignInCode(ctx, service.VerifySignInCodeInput{
		ChallengeID: request.Body.ChallengeId,
		Code:        request.Body.Code,
		Client:      middleware.ClientFrom(ctx),
	})
	if err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	httpcookie.Pending(ctx).Add(middleware.IssuedSessionCookie(h.session, issued.Session, issued.Token))

	return api.VerifySignInCode200JSONResponse{Slot: issued.Session.Slot}, nil
}

func (h *handler) RequestPasswordReset(ctx context.Context, request api.RequestPasswordResetRequestObject) (api.RequestPasswordResetResponseObject, error) {
	expiresAt, err := h.accounts.RequestPasswordReset(ctx, service.RequestPasswordResetInput{
		Email:  request.Body.Email,
		Client: middleware.ClientFrom(ctx),
	})
	if err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	return api.RequestPasswordReset202JSONResponse{ExpiresAt: expiresAt}, nil
}

func (h *handler) ConfirmPasswordReset(ctx context.Context, request api.ConfirmPasswordResetRequestObject) (api.ConfirmPasswordResetResponseObject, error) {
	accountID, err := h.accounts.ConfirmPasswordReset(ctx, request.Body.Token, request.Body.Password)
	if err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	h.expireSessionsOf(ctx, accountID)

	return api.ConfirmPasswordReset204Response{}, nil
}

func (h *handler) SignOut(ctx context.Context, _ api.SignOutRequestObject) (api.SignOutResponseObject, error) {
	session, ok := identity.CurrentSession(ctx)
	if !ok {
		return unauthorized(), nil
	}

	if err := h.sessions.SignOut(ctx, session.ID); err != nil {
		if problem, ok := problemFor(err); ok {
			return problem, nil
		}

		return nil, err
	}

	httpcookie.Pending(ctx).Add(middleware.ExpiredSessionCookie(h.session, session.Slot))

	return api.SignOut204Response{}, nil
}

// A password reset is unauthenticated, so the account whose sessions just ended is the only way
// to know which of the browser's cookies are now dead.
func (h *handler) expireSessionsOf(ctx context.Context, accountID uuid.UUID) {
	for _, session := range identity.SignedIn(ctx) {
		if session.AccountID == accountID {
			h.expireSession(ctx, session.Slot)
		}
	}
}

func (h *handler) expireSession(ctx context.Context, slot string) {
	httpcookie.Pending(ctx).Add(middleware.ExpiredSessionCookie(h.session, slot))
}

func (h *handler) currentAccountID(ctx context.Context) (uuid.UUID, bool) {
	return identity.From(ctx)
}

func (h *handler) oidcRedirectBase() string {
	return strings.TrimRight(h.app.BaseURL, "/")
}

func (h *handler) oidcRedirectURI() string {
	return h.oidcRedirectBase() + oidcCallbackPath
}

func (h *handler) workspaceSlug(ctx context.Context, workspaceID uuid.UUID) string {
	workspace, err := h.workspaces.Get(ctx, workspaceID)
	if err != nil {
		return workspaceID.String()
	}

	return workspace.Slug
}
