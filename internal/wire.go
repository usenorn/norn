//go:build wireinject

package internal

import (
	"github.com/goforj/wire"

	"github.com/usenorn/norn/internal/config"
	auditexportedge "github.com/usenorn/norn/internal/handler/http/auditexport"
	blobedge "github.com/usenorn/norn/internal/handler/http/blob"
	eventsedge "github.com/usenorn/norn/internal/handler/http/events"
	gatewayrouteredge "github.com/usenorn/norn/internal/handler/http/gatewayrouter"
	inboundmailedge "github.com/usenorn/norn/internal/handler/http/inboundmail"
	mcpoauthedge "github.com/usenorn/norn/internal/handler/http/mcpoauth"
	previewbrowseredge "github.com/usenorn/norn/internal/handler/http/preview"
	previewedge "github.com/usenorn/norn/internal/handler/http/previewgateway"
	previewtunneledge "github.com/usenorn/norn/internal/handler/http/previewtunnel"
	"github.com/usenorn/norn/internal/handler/http/router"
	runnerchanneledge "github.com/usenorn/norn/internal/handler/http/runnerchannel"
	scimedge "github.com/usenorn/norn/internal/handler/http/scim"
	sourcecontroledge "github.com/usenorn/norn/internal/handler/http/sourcecontrol"
	ssohandler "github.com/usenorn/norn/internal/handler/http/sso"
	telegramedge "github.com/usenorn/norn/internal/handler/http/telegram"
	dashboardhandler "github.com/usenorn/norn/internal/handler/http/v1/dashboard"
	"github.com/usenorn/norn/internal/handler/job"
	mcpserveredge "github.com/usenorn/norn/internal/handler/mcpserver"
	"github.com/usenorn/norn/internal/observability/logging"
	"github.com/usenorn/norn/internal/observability/metrics"
	"github.com/usenorn/norn/internal/observability/tracing"
	"github.com/usenorn/norn/internal/pkg/authz"
	"github.com/usenorn/norn/internal/pkg/crypter"
	"github.com/usenorn/norn/internal/pkg/forge"
	"github.com/usenorn/norn/internal/pkg/geoip"
	licencepkg "github.com/usenorn/norn/internal/pkg/licence"
	"github.com/usenorn/norn/internal/pkg/lineargraph"
	oidcproviderpkg "github.com/usenorn/norn/internal/pkg/oidcprovider"
	"github.com/usenorn/norn/internal/pkg/openai"
	"github.com/usenorn/norn/internal/pkg/outbound"
	"github.com/usenorn/norn/internal/pkg/postgres"
	"github.com/usenorn/norn/internal/pkg/pwned"
	samlproviderpkg "github.com/usenorn/norn/internal/pkg/samlprovider"
	"github.com/usenorn/norn/internal/pkg/smtp"
	"github.com/usenorn/norn/internal/pkg/taskqueue"
	"github.com/usenorn/norn/internal/pkg/telegram"
	"github.com/usenorn/norn/internal/pkg/toolingclient"
	"github.com/usenorn/norn/internal/pkg/valkey"
	"github.com/usenorn/norn/internal/repository"
	accountrepo "github.com/usenorn/norn/internal/repository/account"
	activityrepo "github.com/usenorn/norn/internal/repository/activity"
	agentrepo "github.com/usenorn/norn/internal/repository/agent"
	agentmcpconnectionrepo "github.com/usenorn/norn/internal/repository/agentmcpconnection"
	agentmcpoauthstaterepo "github.com/usenorn/norn/internal/repository/agentmcpoauthstate"
	agentmcpserverrepo "github.com/usenorn/norn/internal/repository/agentmcpserver"
	agentproposalrepo "github.com/usenorn/norn/internal/repository/agentproposal"
	agentsettingrepo "github.com/usenorn/norn/internal/repository/agentsetting"
	agentskillrepo "github.com/usenorn/norn/internal/repository/agentskill"
	agentthrottlerepo "github.com/usenorn/norn/internal/repository/agentthrottle"
	aimodelrepo "github.com/usenorn/norn/internal/repository/aimodel"
	aiproviderrepo "github.com/usenorn/norn/internal/repository/aiprovider"
	apitokenrepo "github.com/usenorn/norn/internal/repository/apitoken"
	attachmentrepo "github.com/usenorn/norn/internal/repository/attachment"
	auditrepo "github.com/usenorn/norn/internal/repository/audit"
	blobrepo "github.com/usenorn/norn/internal/repository/blob"
	blobgrantrepo "github.com/usenorn/norn/internal/repository/blobgrant"
	breachcheckrepo "github.com/usenorn/norn/internal/repository/breachcheck"
	breakglassrepo "github.com/usenorn/norn/internal/repository/breakglass"
	bulkactionrepo "github.com/usenorn/norn/internal/repository/bulkaction"
	changesetrepo "github.com/usenorn/norn/internal/repository/changeset"
	codebaserepo "github.com/usenorn/norn/internal/repository/codebase"
	cyclerepo "github.com/usenorn/norn/internal/repository/cycle"
	dependencyrepo "github.com/usenorn/norn/internal/repository/dependency"
	directoryrepo "github.com/usenorn/norn/internal/repository/directory"
	docrepo "github.com/usenorn/norn/internal/repository/doc"
	doclinkrepo "github.com/usenorn/norn/internal/repository/doclink"
	docpassagerepo "github.com/usenorn/norn/internal/repository/docpassage"
	docrevisionrepo "github.com/usenorn/norn/internal/repository/docrevision"
	domainownershiprepo "github.com/usenorn/norn/internal/repository/domainownership"
	emailchangerepo "github.com/usenorn/norn/internal/repository/emailchange"
	eventstreamrepo "github.com/usenorn/norn/internal/repository/eventstream"
	executionrepo "github.com/usenorn/norn/internal/repository/execution"
	executionplanrepo "github.com/usenorn/norn/internal/repository/executionplan"
	executionreviewrepo "github.com/usenorn/norn/internal/repository/executionreview"
	executionservicerepo "github.com/usenorn/norn/internal/repository/executionservice"
	executionsnapshotrepo "github.com/usenorn/norn/internal/repository/executionsnapshot"
	executionuploadrepo "github.com/usenorn/norn/internal/repository/executionupload"
	geolocationrepo "github.com/usenorn/norn/internal/repository/geolocation"
	importsrepo "github.com/usenorn/norn/internal/repository/imports"
	inboundmailrepo "github.com/usenorn/norn/internal/repository/inboundmail"
	intakerepo "github.com/usenorn/norn/internal/repository/intake"
	invitationrepo "github.com/usenorn/norn/internal/repository/invitation"
	issuerepo "github.com/usenorn/norn/internal/repository/issue"
	issuecommentrepo "github.com/usenorn/norn/internal/repository/issuecomment"
	issuecriterionrepo "github.com/usenorn/norn/internal/repository/issuecriterion"
	issuedelegationrepo "github.com/usenorn/norn/internal/repository/issuedelegation"
	issuedraftrepo "github.com/usenorn/norn/internal/repository/issuedraft"
	issuefilterreferencerepo "github.com/usenorn/norn/internal/repository/issuefilterreference"
	issuefollowerrepo "github.com/usenorn/norn/internal/repository/issuefollower"
	issuequestionrepo "github.com/usenorn/norn/internal/repository/issuequestion"
	issuerelationrepo "github.com/usenorn/norn/internal/repository/issuerelation"
	issuerevisionrepo "github.com/usenorn/norn/internal/repository/issuerevision"
	issuetemplaterepo "github.com/usenorn/norn/internal/repository/issuetemplate"
	jobqueuerepo "github.com/usenorn/norn/internal/repository/jobqueue"
	knowledgerepo "github.com/usenorn/norn/internal/repository/knowledge"
	labelrepo "github.com/usenorn/norn/internal/repository/label"
	labelgrouprepo "github.com/usenorn/norn/internal/repository/labelgroup"
	mailerrepo "github.com/usenorn/norn/internal/repository/mailer"
	mcpauthorizerrepo "github.com/usenorn/norn/internal/repository/mcpauthorizer"
	mcpregistryrepo "github.com/usenorn/norn/internal/repository/mcpregistry"
	mcpthrottlerepo "github.com/usenorn/norn/internal/repository/mcpthrottle"
	membershiprepo "github.com/usenorn/norn/internal/repository/membership"
	memoryrepo "github.com/usenorn/norn/internal/repository/memory"
	memoryrevisionrepo "github.com/usenorn/norn/internal/repository/memoryrevision"
	nornapirepo "github.com/usenorn/norn/internal/repository/nornapi"
	notificationrepo "github.com/usenorn/norn/internal/repository/notification"
	notificationeventrepo "github.com/usenorn/norn/internal/repository/notificationevent"
	notificationsettingrepo "github.com/usenorn/norn/internal/repository/notificationsetting"
	oidcproviderrepo "github.com/usenorn/norn/internal/repository/oidcprovider"
	oidcstaterepo "github.com/usenorn/norn/internal/repository/oidcstate"
	passwordhistoryrepo "github.com/usenorn/norn/internal/repository/passwordhistory"
	passwordresetrepo "github.com/usenorn/norn/internal/repository/passwordreset"
	previewrepo "github.com/usenorn/norn/internal/repository/preview"
	previewgatewayrepo "github.com/usenorn/norn/internal/repository/previewgateway"
	previewgrantrepo "github.com/usenorn/norn/internal/repository/previewgrant"
	previewsharerepo "github.com/usenorn/norn/internal/repository/previewshare"
	projectrepo "github.com/usenorn/norn/internal/repository/project"
	requestkeyrepo "github.com/usenorn/norn/internal/repository/requestkey"
	roadmaprepo "github.com/usenorn/norn/internal/repository/roadmap"
	runnerrepo "github.com/usenorn/norn/internal/repository/runner"
	runnerchannelrepo "github.com/usenorn/norn/internal/repository/runnerchannel"
	runnersessionrepo "github.com/usenorn/norn/internal/repository/runnersession"
	samlreplayrepo "github.com/usenorn/norn/internal/repository/samlreplay"
	samlrequestrepo "github.com/usenorn/norn/internal/repository/samlrequest"
	savedviewrepo "github.com/usenorn/norn/internal/repository/savedview"
	scmrepo "github.com/usenorn/norn/internal/repository/scm"
	scmappstaterepo "github.com/usenorn/norn/internal/repository/scmappstate"
	searchrepo "github.com/usenorn/norn/internal/repository/search"
	sessionrepo "github.com/usenorn/norn/internal/repository/session"
	signinchallengerepo "github.com/usenorn/norn/internal/repository/signinchallenge"
	signinthrottlerepo "github.com/usenorn/norn/internal/repository/signinthrottle"
	signuprepo "github.com/usenorn/norn/internal/repository/signup"
	skillsourcerepo "github.com/usenorn/norn/internal/repository/skillsource"
	ssoconnectionrepo "github.com/usenorn/norn/internal/repository/ssoconnection"
	ssoidentityrepo "github.com/usenorn/norn/internal/repository/ssoidentity"
	teamrepo "github.com/usenorn/norn/internal/repository/team"
	teammemberrepo "github.com/usenorn/norn/internal/repository/teammember"
	telegramaudiencerepo "github.com/usenorn/norn/internal/repository/telegramaudience"
	telegrambotrepo "github.com/usenorn/norn/internal/repository/telegrambot"
	telegramconversationrepo "github.com/usenorn/norn/internal/repository/telegramconversation"
	telegrammessengerrepo "github.com/usenorn/norn/internal/repository/telegrammessenger"
	telegramupdaterepo "github.com/usenorn/norn/internal/repository/telegramupdate"
	triagerepo "github.com/usenorn/norn/internal/repository/triage"
	tunnelrepo "github.com/usenorn/norn/internal/repository/tunnel"
	webhookrepo "github.com/usenorn/norn/internal/repository/webhook"
	webhooksenderrepo "github.com/usenorn/norn/internal/repository/webhooksender"
	workflowstaterepo "github.com/usenorn/norn/internal/repository/workflowstate"
	workspacerepo "github.com/usenorn/norn/internal/repository/workspace"
	workspaceagentsettingrepo "github.com/usenorn/norn/internal/repository/workspaceagentsetting"
	workspaceauthpolicyrepo "github.com/usenorn/norn/internal/repository/workspaceauthpolicy"
	workspacedomainrepo "github.com/usenorn/norn/internal/repository/workspacedomain"
	accountsvc "github.com/usenorn/norn/internal/service/account"
	agentsvc "github.com/usenorn/norn/internal/service/agent"
	agentcapabilitysvc "github.com/usenorn/norn/internal/service/agentcapability"
	agentholdsvc "github.com/usenorn/norn/internal/service/agenthold"
	aiprovidersvc "github.com/usenorn/norn/internal/service/aiprovider"
	apitokensvc "github.com/usenorn/norn/internal/service/apitoken"
	attachmentsvc "github.com/usenorn/norn/internal/service/attachment"
	auditsvc "github.com/usenorn/norn/internal/service/audit"
	authorizersvc "github.com/usenorn/norn/internal/service/authorizer"
	bulkoperationsvc "github.com/usenorn/norn/internal/service/bulkoperation"
	changesetsvc "github.com/usenorn/norn/internal/service/changeset"
	codebasesvc "github.com/usenorn/norn/internal/service/codebase"
	cyclesvc "github.com/usenorn/norn/internal/service/cycle"
	delegationsvc "github.com/usenorn/norn/internal/service/delegation"
	directorysvc "github.com/usenorn/norn/internal/service/directory"
	docsvc "github.com/usenorn/norn/internal/service/doc"
	doclinksvc "github.com/usenorn/norn/internal/service/doclink"
	eventsvc "github.com/usenorn/norn/internal/service/event"
	executionsvc "github.com/usenorn/norn/internal/service/execution"
	executionservicesvc "github.com/usenorn/norn/internal/service/executionservice"
	executionuploadsvc "github.com/usenorn/norn/internal/service/executionupload"
	hostedagentsvc "github.com/usenorn/norn/internal/service/hostedagent"
	importssvc "github.com/usenorn/norn/internal/service/imports"
	csvfilesvc "github.com/usenorn/norn/internal/service/imports/csvfile"
	linearsvc "github.com/usenorn/norn/internal/service/imports/linear"
	intakesvc "github.com/usenorn/norn/internal/service/intake"
	invitationsvc "github.com/usenorn/norn/internal/service/invitation"
	issuesvc "github.com/usenorn/norn/internal/service/issue"
	issuecommentsvc "github.com/usenorn/norn/internal/service/issuecomment"
	issuecriterionsvc "github.com/usenorn/norn/internal/service/issuecriterion"
	issuedraftsvc "github.com/usenorn/norn/internal/service/issuedraft"
	issuequestionsvc "github.com/usenorn/norn/internal/service/issuequestion"
	issuerelationsvc "github.com/usenorn/norn/internal/service/issuerelation"
	issuetemplatesvc "github.com/usenorn/norn/internal/service/issuetemplate"
	jobssvc "github.com/usenorn/norn/internal/service/jobs"
	knowledgeauthorizersvc "github.com/usenorn/norn/internal/service/knowledgeauthorizer"
	knowledgeembeddingsvc "github.com/usenorn/norn/internal/service/knowledgeembedding"
	knowledgeindexsvc "github.com/usenorn/norn/internal/service/knowledgeindex"
	labelsvc "github.com/usenorn/norn/internal/service/label"
	licensingsvc "github.com/usenorn/norn/internal/service/licensing"
	memorysvc "github.com/usenorn/norn/internal/service/memory"
	memoryevidencesvc "github.com/usenorn/norn/internal/service/memoryevidence"
	notificationsvc "github.com/usenorn/norn/internal/service/notification"
	previewsvc "github.com/usenorn/norn/internal/service/preview"
	previewgatewaysvc "github.com/usenorn/norn/internal/service/previewgateway"
	previewproxysvc "github.com/usenorn/norn/internal/service/previewproxy"
	projectsvc "github.com/usenorn/norn/internal/service/project"
	readinesssvc "github.com/usenorn/norn/internal/service/readiness"
	retrievalsvc "github.com/usenorn/norn/internal/service/retrieval"
	roadmapsvc "github.com/usenorn/norn/internal/service/roadmap"
	runnersvc "github.com/usenorn/norn/internal/service/runner"
	runnerchannelsvc "github.com/usenorn/norn/internal/service/runnerchannel"
	savedviewsvc "github.com/usenorn/norn/internal/service/savedview"
	scmsvc "github.com/usenorn/norn/internal/service/scm"
	giteasvc "github.com/usenorn/norn/internal/service/scm/gitea"
	githubsvc "github.com/usenorn/norn/internal/service/scm/github"
	gitlabsvc "github.com/usenorn/norn/internal/service/scm/gitlab"
	searchsvc "github.com/usenorn/norn/internal/service/search"
	sessionsvc "github.com/usenorn/norn/internal/service/session"
	signinmethodsvc "github.com/usenorn/norn/internal/service/signinmethod"
	ssoconnectionsvc "github.com/usenorn/norn/internal/service/ssoconnection"
	teamsvc "github.com/usenorn/norn/internal/service/team"
	telegrambotsvc "github.com/usenorn/norn/internal/service/telegrambot"
	triagesvc "github.com/usenorn/norn/internal/service/triage"
	webhooksvc "github.com/usenorn/norn/internal/service/webhook"
	workflowstatesvc "github.com/usenorn/norn/internal/service/workflowstate"
	workspacesvc "github.com/usenorn/norn/internal/service/workspace"
	workspacedomainsvc "github.com/usenorn/norn/internal/service/workspacedomain"
)

var baseSet = wire.NewSet(
	config.Set,
	logging.Set,
	metrics.Set,
	tracing.Set,

	postgres.Set,
	valkey.Set,
	taskqueue.Set,
	smtp.Set,
	authz.Set,
	geoip.Set,
	pwned.Set,
	crypter.Set,
	licencepkg.Set,
	lineargraph.Set,
	openai.Set,
	telegram.Set,
	toolingclient.Set,
	forge.Set,
	outbound.Set,
	oidcproviderpkg.Set,
	samlproviderpkg.Set,

	wire.Bind(new(repository.Transactor), new(*postgres.Client)),
	wire.Bind(new(metrics.Pool), new(*postgres.Client)),

	accountrepo.Set,
	emailchangerepo.Set,
	workspacerepo.Set,
	membershiprepo.Set,
	sessionrepo.Set,
	blobrepo.Set,
	mailerrepo.Set,
	jobqueuerepo.Set,
	geolocationrepo.Set,
	workspaceauthpolicyrepo.Set,
	passwordresetrepo.Set,
	signuprepo.Set,
	issuerepo.Set,
	issuedraftrepo.Set,
	issuecriterionrepo.Set,
	issuerevisionrepo.Set,
	issuetemplaterepo.Set,
	requestkeyrepo.Set,
	activityrepo.Set,
	issuedelegationrepo.Set,
	issuequestionrepo.Set,
	runnerrepo.Set,
	codebaserepo.Set,
	executionrepo.Set,
	executionplanrepo.Set,
	executionreviewrepo.Set,
	executionsnapshotrepo.Set,
	executionservicerepo.Set,
	executionuploadrepo.Set,
	changesetrepo.Set,
	previewrepo.Set,
	previewsharerepo.Set,
	previewgrantrepo.Set,
	previewgatewayrepo.Set,
	runnerchannelrepo.Set,
	runnersessionrepo.Set,
	issuerelationrepo.Set,
	bulkactionrepo.Set,
	cyclerepo.Set,
	projectrepo.Set,
	roadmaprepo.Set,
	docrepo.Set,
	doclinkrepo.Set,
	docrevisionrepo.Set,
	memoryrepo.Set,
	memoryrevisionrepo.Set,
	docpassagerepo.Set,
	knowledgerepo.Set,
	attachmentrepo.Set,
	blobgrantrepo.Set,
	issuecommentrepo.Set,
	issuefollowerrepo.Set,
	notificationrepo.Set,
	notificationeventrepo.Set,
	notificationsettingrepo.Set,
	savedviewrepo.Set,
	eventstreamrepo.Set,
	searchrepo.Set,
	triagerepo.Set,
	intakerepo.Set,
	inboundmailrepo.Set,
	issuefilterreferencerepo.Set,
	labelrepo.Set,
	labelgrouprepo.Set,
	workflowstaterepo.Set,
	agentrepo.Set,
	agentproposalrepo.Set,
	agentsettingrepo.Set,
	workspaceagentsettingrepo.Set,
	agentthrottlerepo.Set,
	apitokenrepo.Set,
	auditrepo.Set,
	dependencyrepo.Set,
	directoryrepo.Set,
	passwordhistoryrepo.Set,
	signinthrottlerepo.Set,
	breachcheckrepo.Set,
	invitationrepo.Set,
	teamrepo.Set,
	teammemberrepo.Set,
	ssoconnectionrepo.Set,
	ssoidentityrepo.Set,
	breakglassrepo.Set,
	samlrequestrepo.Set,
	samlreplayrepo.Set,
	oidcstaterepo.Set,
	signinchallengerepo.Set,
	scmappstaterepo.Set,
	oidcproviderrepo.Set,
	aimodelrepo.Set,
	aiproviderrepo.Set,
	workspacedomainrepo.Set,
	domainownershiprepo.Set,
	telegrambotrepo.Set,
	telegramaudiencerepo.Set,
	telegramconversationrepo.Set,
	telegramupdaterepo.Set,
	telegrammessengerrepo.Set,
	agentskillrepo.Set,
	agentmcpserverrepo.Set,
	agentmcpconnectionrepo.Set,
	agentmcpoauthstaterepo.Set,
	skillsourcerepo.Set,
	mcpregistryrepo.Set,
	mcpauthorizerrepo.Set,
	mcpthrottlerepo.Set,
	webhookrepo.Set,
	webhooksenderrepo.Set,
	importsrepo.Set,
	scmrepo.Set,

	accountsvc.Set,
	workspacesvc.Set,
	invitationsvc.Set,
	teamsvc.Set,
	issuesvc.Set,
	delegationsvc.Set,
	issuerelationsvc.Set,
	bulkoperationsvc.Set,
	cyclesvc.Set,
	projectsvc.Set,
	readinesssvc.Set,
	roadmapsvc.Set,
	docsvc.Set,
	doclinksvc.Set,
	memorysvc.Set,
	attachmentsvc.Set,
	issuecommentsvc.Set,
	issuedraftsvc.Set,
	issuecriterionsvc.Set,
	issuetemplatesvc.Set,
	issuequestionsvc.Set,
	runnersvc.Set,
	codebasesvc.Set,
	executionsvc.Set,
	executionservicesvc.Set,
	executionuploadsvc.Set,
	changesetsvc.Set,
	previewsvc.Set,
	previewgatewaysvc.Set,
	previewedge.Set,
	runnerchannelsvc.Set,
	notificationsvc.Set,
	savedviewsvc.Set,
	knowledgeauthorizersvc.Set,
	knowledgeembeddingsvc.Set,
	knowledgeindexsvc.Set,
	memoryevidencesvc.Set,
	retrievalsvc.Set,
	eventsvc.Set,
	searchsvc.Set,
	triagesvc.Set,
	intakesvc.Set,
	labelsvc.Set,
	workflowstatesvc.Set,
	agentsvc.Set,
	agentholdsvc.Set,
	apitokensvc.Set,
	webhooksvc.Set,
	sessionsvc.Set,
	authorizersvc.Set,
	jobssvc.Set,
	ssoconnectionsvc.Set,
	signinmethodsvc.Set,
	workspacedomainsvc.Set,
	aiprovidersvc.Set,
	hostedagentsvc.Set,
	telegrambotsvc.Set,
	agentcapabilitysvc.Set,
	auditsvc.Set,
	licensingsvc.Set,
	directorysvc.Set,
	importssvc.Set,
	linearsvc.Set,
	csvfilesvc.Set,
	scmsvc.Set,
	githubsvc.Set,
	giteasvc.Set,
	gitlabsvc.Set,

	dashboardhandler.Set,
	ssohandler.Set,
	mcpoauthedge.Set,
	blobedge.Set,
	eventsedge.Set,
	runnerchanneledge.Set,
	auditexportedge.Set,
	scimedge.Set,
	sourcecontroledge.Set,
	inboundmailedge.Set,
	telegramedge.Set,
	mcpserveredge.Set,
	router.Set,
	job.Set,

	NewApp,
	NewServeMux,
	NewWorker,
	NewMigrator,
	NewSeeder,
	NewJobsAdmin,
	NewGatewaysAdmin,
)

func InitApp(cfgFile string) (*App, func(), error) {
	wire.Build(baseSet)

	return nil, nil, nil
}

func InitWorker(cfgFile string) (*Worker, func(), error) {
	wire.Build(baseSet)

	return nil, nil, nil
}

func InitMigrator(cfgFile string) (*Migrator, func(), error) {
	wire.Build(baseSet)

	return nil, nil, nil
}

func InitSeeder(cfgFile string) (*Seeder, func(), error) {
	wire.Build(baseSet)

	return nil, nil, nil
}

func InitJobsAdmin(cfgFile string) (*JobsAdmin, func(), error) {
	wire.Build(baseSet)

	return nil, nil, nil
}

func InitGatewaysAdmin(cfgFile string) (*GatewaysAdmin, func(), error) {
	wire.Build(baseSet)

	return nil, nil, nil
}

var gatewaySet = wire.NewSet(
	config.Set,
	logging.Set,
	tracing.Set,

	nornapirepo.Set,
	tunnelrepo.Set,
	previewproxysvc.Set,

	previewbrowseredge.Set,
	previewtunneledge.Set,
	gatewayrouteredge.Set,

	NewGateway,
)

func InitGateway(cfgFile string) (*Gateway, func(), error) {
	wire.Build(gatewaySet)

	return nil, nil, nil
}
