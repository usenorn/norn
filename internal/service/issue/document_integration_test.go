package issue_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/usenorn/norn/internal"
	"github.com/usenorn/norn/internal/config"
	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres"
	"github.com/usenorn/norn/internal/repository"
	accountrepo "github.com/usenorn/norn/internal/repository/account"
	activityrepo "github.com/usenorn/norn/internal/repository/activity"
	agentrepo "github.com/usenorn/norn/internal/repository/agent"
	agentproposalrepo "github.com/usenorn/norn/internal/repository/agentproposal"
	agentsettingrepo "github.com/usenorn/norn/internal/repository/agentsetting"
	cyclerepo "github.com/usenorn/norn/internal/repository/cycle"
	issuerepo "github.com/usenorn/norn/internal/repository/issue"
	issuecriterionrepo "github.com/usenorn/norn/internal/repository/issuecriterion"
	issuedelegationrepo "github.com/usenorn/norn/internal/repository/issuedelegation"
	issuefollowerrepo "github.com/usenorn/norn/internal/repository/issuefollower"
	issuequestionrepo "github.com/usenorn/norn/internal/repository/issuequestion"
	issuerelationrepo "github.com/usenorn/norn/internal/repository/issuerelation"
	issuerevisionrepo "github.com/usenorn/norn/internal/repository/issuerevision"
	issuetemplaterepo "github.com/usenorn/norn/internal/repository/issuetemplate"
	jobqueuerepo "github.com/usenorn/norn/internal/repository/jobqueue"
	labelrepo "github.com/usenorn/norn/internal/repository/label"
	membershiprepo "github.com/usenorn/norn/internal/repository/membership"
	notificationeventrepo "github.com/usenorn/norn/internal/repository/notificationevent"
	projectrepo "github.com/usenorn/norn/internal/repository/project"
	requestkeyrepo "github.com/usenorn/norn/internal/repository/requestkey"
	teamrepo "github.com/usenorn/norn/internal/repository/team"
	triagerepo "github.com/usenorn/norn/internal/repository/triage"
	workflowstaterepo "github.com/usenorn/norn/internal/repository/workflowstate"
	workspacerepo "github.com/usenorn/norn/internal/repository/workspace"
	workspaceagentsettingrepo "github.com/usenorn/norn/internal/repository/workspaceagentsetting"
	"github.com/usenorn/norn/internal/service"
	"github.com/usenorn/norn/internal/service/agenthold"
	authorizersvc "github.com/usenorn/norn/internal/service/authorizer"
	eventsvc "github.com/usenorn/norn/internal/service/event"
	issuesvc "github.com/usenorn/norn/internal/service/issue"
	issuecriterionsvc "github.com/usenorn/norn/internal/service/issuecriterion"
	relationsvc "github.com/usenorn/norn/internal/service/issuerelation"
	webhooksvc "github.com/usenorn/norn/internal/service/webhook"
)

type world struct {
	client     *postgres.Client
	workspace  entity.Workspace
	team       entity.Team
	state      entity.WorkflowState
	account    uuid.UUID
	other      uuid.UUID
	asOther    service.Issues
	authorizer service.Authorizer
}

func documentDatabase(t *testing.T) *postgres.Client {
	t.Helper()

	dsn := os.Getenv("NORN_TEST_POSTGRES_DSN")
	if os.Getenv("NORN_TEST_INTEGRATION") != "true" || dsn == "" {
		t.Skip("set NORN_TEST_INTEGRATION=true and NORN_TEST_POSTGRES_DSN to run this")
	}

	name := fmt.Sprintf("norn_documents_%d", time.Now().UnixNano())

	scratch, err := documentDSN(dsn, name)
	if err != nil {
		t.Fatalf("%v", err)
	}

	admin, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open the server: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if _, err := admin.ExecContext(ctx, "CREATE DATABASE "+name); err != nil {
		_ = admin.Close()

		t.Fatalf("create the scratch database: %v", err)
	}

	t.Cleanup(func() {
		done, stop := context.WithTimeout(context.Background(), 30*time.Second)
		defer stop()

		if _, err := admin.ExecContext(done, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("the scratch database %s was left behind: %v", name, err)
		}

		if err := admin.Close(); err != nil {
			t.Errorf("close the server connection: %v", err)
		}
	})

	client, cleanup, err := postgres.New(config.Postgres{
		DSN:             scratch,
		MaxConns:        8,
		MinConns:        1,
		MaxConnLifetime: time.Hour,
		MaxConnIdleTime: 30 * time.Minute,
		ConnectTimeout:  10 * time.Second,
	})
	if err != nil {
		t.Fatalf("connect to the scratch database: %v", err)
	}

	t.Cleanup(cleanup)

	var reached string

	if err := client.DB.QueryRowContext(ctx, "SELECT current_database()").Scan(&reached); err != nil {
		t.Fatalf("read which database the connection reached: %v", err)
	}

	if reached != name {
		t.Fatalf(
			"the connection reached %q, want the scratch database %q. Migrating anything other than "+
				"the database this test created would write fixtures into somebody's data.",
			reached, name,
		)
	}

	migrator, err := internal.NewMigrator(&postgres.UnboundedClient{Client: client}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("build the migrator: %v", err)
	}

	if err := migrator.Run(ctx); err != nil {
		t.Fatalf("migrate the scratch database: %v", err)
	}

	return client
}

func documentDSN(dsn, name string) (string, error) {
	parsed, err := url.Parse(dsn)
	if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") {
		return "", errors.New(
			"NORN_TEST_POSTGRES_DSN must be a postgres:// URL so the database name can be replaced " +
				"safely; the value given cannot be redirected to a scratch database, and running " +
				"against the original would write fixtures into it",
		)
	}

	parsed.Path = "/" + name

	return parsed.String(), nil
}

func writingIssues(t *testing.T, client *postgres.Client) (service.Issues, repository.IssueRevision, *world) {
	t.Helper()

	ctrl := gomock.NewController(t)

	place := &world{client: client}

	ctx := context.Background()

	accounts := accountrepo.New(client)

	for _, target := range []*uuid.UUID{&place.account, &place.other} {
		account, err := accounts.Create(ctx, entity.Account{
			ID: uuid.New(), Status: entity.AccountStatusActive, Kind: entity.AccountKindPerson,
			Email: "writer-" + uuid.NewString()[:8] + "@northwind.co", DisplayName: "Writer",
			Timezone: "UTC",
		})
		if err != nil {
			t.Fatalf("create the account: %v", err)
		}

		*target = account.ID
	}

	workspace, err := workspacerepo.New(client).Create(ctx, entity.Workspace{
		ID: uuid.New(), Slug: "docs-" + uuid.NewString()[:8], Name: "Writing",
		Status: entity.WorkspaceStatusActive, Timezone: "UTC",
	})
	if err != nil {
		t.Fatalf("create the workspace: %v", err)
	}

	team, err := teamrepo.New(client).Create(ctx, entity.Team{
		ID: uuid.New(), WorkspaceID: workspace.ID, Key: "WRT", Name: "Writing",
		IconColor: entity.DefaultTeamColor, Estimation: entity.TeamEstimationPoints,
		Status: entity.TeamStatusActive, Visibility: entity.DefaultTeamVisibility,
	})
	if err != nil {
		t.Fatalf("create the team: %v", err)
	}

	state, err := workflowstaterepo.New(client).Create(ctx, entity.WorkflowState{
		ID: uuid.New(), WorkspaceID: workspace.ID, TeamID: team.ID, Name: "Todo",
		Category: entity.StateCategoryNotStarted, Position: 1, IsDefault: true,
	})
	if err != nil {
		t.Fatalf("create the state: %v", err)
	}

	for _, accountID := range []uuid.UUID{place.account, place.other} {
		if _, err := membershiprepo.New(client).Create(ctx, entity.Membership{
			WorkspaceID: workspace.ID, AccountID: accountID,
			Role: entity.MembershipRoleAdmin, Source: entity.DefaultMembershipSource,
		}); err != nil {
			t.Fatalf("join the workspace: %v", err)
		}
	}

	place.workspace, place.team, place.state = workspace, team, state

	deciding := func(accountID uuid.UUID) service.Authorizer {
		authorizer := authorizersvc.NewMockAuthorizer(ctrl)

		authorizer.EXPECT().
			Decide(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, _ entity.AccessRequest) (entity.Decision, error) {
				return entity.Decision{
					Actor:     entity.Actor{Kind: entity.ActorKindUser, AccountID: accountID},
					Workspace: workspace,
					Scope:     entity.TeamScope{WorkspaceID: workspace.ID, AllTeams: true},
				}, nil
			}).
			AnyTimes()

		return authorizer
	}

	events := eventsvc.NewMockEvents(ctrl)
	events.EXPECT().Publish(gomock.Any(), gomock.Any()).AnyTimes()

	emitter := webhooksvc.NewMockWebhookEmitter(ctrl)
	emitter.EXPECT().Emit(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()

	jobs := jobqueuerepo.NewMockJobProducer(ctrl)
	jobs.EXPECT().EnqueueBulkApply(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()

	revisions := issuerevisionrepo.New(client)

	built := func(authorizer service.Authorizer) service.Issues {
		return issuesvc.New(
			issuerepo.New(client),
			revisions,
			issuetemplaterepo.New(client),
			requestkeyrepo.New(client),
			workflowstaterepo.New(client),
			activityrepo.New(client),
			labelrepo.New(client),
			accountrepo.New(client),
			membershiprepo.New(client),
			cyclerepo.New(client),
			cyclerepo.NewScopeChange(client),
			projectrepo.New(client),
			teamrepo.New(client),
			triagerepo.New(client),
			notificationeventrepo.New(client),
			events,
			emitter,
			uncheckedEvidence(ctrl),
			relationsvc.New(
				issuerelationrepo.New(client),
				issuerepo.New(client),
				workflowstaterepo.New(client),
				activityrepo.New(client),
				authorizer,
				client,
			),
			issuefollowerrepo.New(client),
			jobs,
			agenthold.New(
				agentsettingrepo.New(client),
				workspaceagentsettingrepo.New(client),
				agentproposalrepo.New(client),
				agentrepo.New(client),
				workflowstaterepo.New(client),
				issuedelegationrepo.New(client),
				issuequestionrepo.New(client),
				notificationeventrepo.New(client),
			),
			authorizer,
			client,
		)
	}

	place.authorizer = deciding(place.account)
	place.asOther = built(deciding(place.other))

	return built(deciding(place.account)), revisions, place
}

const writtenDescription = `## What is wrong

The importer drops **inline** images when the message is ` + "`multipart/related`" + `.

- [x] reproduce it
- [ ] fix it

> reported by a customer

| field | value |
| --- | --- |
| messages | 3 |
`

func TestADescriptionWrittenAsMarkdownIsStoredAndReadBackAsADocument(t *testing.T) {
	client := documentDatabase(t)
	issues, _, place := writingIssues(t, client)

	ctx := context.Background()

	created, err := issues.Create(ctx, service.CreateIssueInput{
		WorkspaceID: place.workspace.ID,
		TeamID:      place.team.ID,
		Title:       "Inline images are dropped",
		Description: writtenDescription,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	read, err := issues.Get(ctx, place.workspace.ID, created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}

	if read.DescriptionDoc.Type != entity.DocumentType {
		t.Fatalf("the description came back as %q, want a document", read.DescriptionDoc.Type)
	}

	if got := read.DescriptionDoc.Markdown(); got != read.Description {
		t.Fatalf("the stored document renders to\n%q\nbut the description reads\n%q", got, read.Description)
	}

	if read.Description != strings.TrimRight(writtenDescription, "\n") {
		t.Fatalf("the description came back as\n%q\nwant\n%q", read.Description, writtenDescription)
	}
}

func TestADescriptionWrittenBeforeDocumentsIsReadAsOne(t *testing.T) {
	client := documentDatabase(t)
	issues, _, place := writingIssues(t, client)

	ctx := context.Background()

	created, err := issues.Create(ctx, service.CreateIssueInput{
		WorkspaceID: place.workspace.ID,
		TeamID:      place.team.ID,
		Title:       "Written before documents",
		Description: "A plain **line**.",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if _, err := client.ExecContext(
		ctx, "UPDATE workspace_issues SET description_doc = NULL WHERE id = $1", created.ID,
	); err != nil {
		t.Fatalf("empty the document column: %v", err)
	}

	read, err := issues.Get(ctx, place.workspace.ID, created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}

	if read.DescriptionDoc.Type != entity.DocumentType {
		t.Fatalf("a row without a document came back as %q", read.DescriptionDoc.Type)
	}

	if got := read.DescriptionDoc.Markdown(); got != "A plain **line**." {
		t.Fatalf("the row was read as %q", got)
	}
}

func TestEditingADescriptionKeepsWhatItReplaced(t *testing.T) {
	client := documentDatabase(t)
	issues, revisions, place := writingIssues(t, client)

	ctx := context.Background()

	created, err := issues.Create(ctx, service.CreateIssueInput{
		WorkspaceID: place.workspace.ID,
		TeamID:      place.team.ID,
		Title:       "Requirements move",
		Description: "Ship the importer.",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	second := "Ship the importer **and** the attachments."

	edited, err := place.asOther.Update(ctx, place.workspace.ID, created.ID, service.UpdateIssueInput{
		ExpectedVersion: created.Version,
		Description:     &second,
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	kept, err := revisions.List(ctx, place.workspace.ID, created.ID, 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(kept) != 2 {
		t.Fatalf("kept %d revisions, want the one it was created with and the one it was edited to", len(kept))
	}

	if kept[0].Markdown != second || kept[0].IssueVersion != edited.Version {
		t.Fatalf(
			"the newest revision reads %q at version %d, want %q at version %d",
			kept[0].Markdown, kept[0].IssueVersion, second, edited.Version,
		)
	}

	if kept[1].Markdown != "Ship the importer." {
		t.Fatalf("the replaced text reads %q", kept[1].Markdown)
	}

	if kept[0].AuthorAccountID != place.other || kept[0].Source != entity.RevisionSourcePerson {
		t.Fatalf("the revision was filed under %s as %q", kept[0].AuthorAccountID, kept[0].Source)
	}

	if kept[0].Doc.Markdown() != second {
		t.Fatalf("the stored revision document renders to %q", kept[0].Doc.Markdown())
	}
}

func TestASecondWriterOnTheSameVersionIsToldRatherThanOverwriting(t *testing.T) {
	client := documentDatabase(t)
	issues, revisions, place := writingIssues(t, client)

	ctx := context.Background()

	created, err := issues.Create(ctx, service.CreateIssueInput{
		WorkspaceID: place.workspace.ID,
		TeamID:      place.team.ID,
		Title:       "Two writers",
		Description: "The first sentence.",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	mine, theirs := "Mine.", "Theirs."

	if _, err := issues.Update(ctx, place.workspace.ID, created.ID, service.UpdateIssueInput{
		ExpectedVersion: created.Version,
		Description:     &mine,
	}); err != nil {
		t.Fatalf("the first write: %v", err)
	}

	_, err = issues.Update(ctx, place.workspace.ID, created.ID, service.UpdateIssueInput{
		ExpectedVersion: created.Version,
		Description:     &theirs,
	})

	var stale entity.IssueStaleError
	if !errors.As(err, &stale) {
		t.Fatalf("the second write returned %v, want the reader to be told the issue moved on", err)
	}

	read, err := issues.Get(ctx, place.workspace.ID, created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}

	if read.Description != mine {
		t.Fatalf("the stored description reads %q, want the first write to have stood", read.Description)
	}

	kept, err := revisions.List(ctx, place.workspace.ID, created.ID, 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(kept) != 1 {
		t.Fatalf(
			"kept %d entries, want the one this writer's sitting left: the refused write must "+
				"leave nothing behind",
			len(kept),
		)
	}

	if kept[0].Markdown != mine {
		t.Fatalf("the entry reads %q, want the write that stood", kept[0].Markdown)
	}
}

func TestRestoringADescriptionWritesTheOldTextForwardRatherThanRewinding(t *testing.T) {
	client := documentDatabase(t)
	issues, revisions, place := writingIssues(t, client)

	ctx := context.Background()

	created, err := issues.Create(ctx, service.CreateIssueInput{
		WorkspaceID: place.workspace.ID,
		TeamID:      place.team.ID,
		Title:       "Requirements move back",
		Description: "The first sentence.",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	second := "A worse second sentence."

	edited, err := place.asOther.Update(ctx, place.workspace.ID, created.ID, service.UpdateIssueInput{
		ExpectedVersion: created.Version,
		Description:     &second,
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	kept, err := revisions.List(ctx, place.workspace.ID, created.ID, 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	restored, err := issues.RestoreDescription(
		ctx, place.workspace.ID, created.ID, kept[1].ID, edited.Version,
	)
	if err != nil {
		t.Fatalf("RestoreDescription: %v", err)
	}

	if restored.Description != "The first sentence." {
		t.Fatalf("the restored description reads %q", restored.Description)
	}

	if restored.Version <= edited.Version {
		t.Fatalf(
			"restoring left the issue at version %d, want a version past %d: putting text back is "+
				"a write like any other, not a rewind",
			restored.Version, edited.Version,
		)
	}

	after, err := revisions.List(ctx, place.workspace.ID, created.ID, 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(after) != 3 {
		t.Fatalf("kept %d revisions after the restore, want the replaced text kept as well", len(after))
	}

	if after[0].Source != entity.RevisionSourceRestore {
		t.Fatalf("the restore was filed as %q", after[0].Source)
	}

	if after[1].Markdown != second {
		t.Fatalf("the text the restore replaced reads %q, want %q", after[1].Markdown, second)
	}
}

func TestRestoringARevisionFromAnotherIssueIsRefused(t *testing.T) {
	client := documentDatabase(t)
	issues, revisions, place := writingIssues(t, client)

	ctx := context.Background()

	mine, err := issues.Create(ctx, service.CreateIssueInput{
		WorkspaceID: place.workspace.ID, TeamID: place.team.ID,
		Title: "Mine", Description: "Mine.",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	theirs, err := issues.Create(ctx, service.CreateIssueInput{
		WorkspaceID: place.workspace.ID, TeamID: place.team.ID,
		Title: "Theirs", Description: "Theirs.",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	kept, err := revisions.List(ctx, place.workspace.ID, theirs.ID, 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	_, err = issues.RestoreDescription(ctx, place.workspace.ID, mine.ID, kept[0].ID, mine.Version)
	if !errors.Is(err, entity.ErrIssueRevisionNotFound) {
		t.Fatalf(
			"restoring another issue's revision returned %v, want a refusal: it would copy text "+
				"across issues through a path nobody can see",
			err,
		)
	}
}

func TestAskingTwiceWithOneKeyRaisesOneIssue(t *testing.T) {
	client := documentDatabase(t)
	issues, _, place := writingIssues(t, client)

	ctx := context.Background()

	asked := service.CreateIssueInput{
		WorkspaceID: place.workspace.ID,
		TeamID:      place.team.ID,
		Title:       "The answer went missing",
		Description: "Sent once, answered never.",
		RequestKey:  "a-key-the-caller-invented",
	}

	first, err := issues.Create(ctx, asked)
	if err != nil {
		t.Fatalf("the first ask: %v", err)
	}

	second, err := issues.Create(ctx, asked)
	if err != nil {
		t.Fatalf("the second ask: %v", err)
	}

	if second.ID != first.ID {
		t.Fatalf(
			"asking twice with one key raised %s and %s. A dropped answer looks exactly like a "+
				"dropped question, so a retry has to reach the issue already raised.",
			first.ID, second.ID,
		)
	}

	page, err := issues.List(ctx, place.workspace.ID, service.ListIssuesInput{Limit: 50})
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(page.Issues) != 1 {
		t.Fatalf("the workspace holds %d issues, want the one", len(page.Issues))
	}
}

func TestTwoDifferentKeysRaiseTwoIssues(t *testing.T) {
	client := documentDatabase(t)
	issues, _, place := writingIssues(t, client)

	ctx := context.Background()

	asked := service.CreateIssueInput{
		WorkspaceID: place.workspace.ID,
		TeamID:      place.team.ID,
		Title:       "Same words, meant twice",
		RequestKey:  "first",
	}

	first, err := issues.Create(ctx, asked)
	if err != nil {
		t.Fatalf("the first ask: %v", err)
	}

	asked.RequestKey = "second"

	second, err := issues.Create(ctx, asked)
	if err != nil {
		t.Fatalf("the second ask: %v", err)
	}

	if second.ID == first.ID {
		t.Fatalf("two asks meant as two issues raised one")
	}
}

func TestARefusedCreationLeavesItsKeyFreeToAskAgain(t *testing.T) {
	client := documentDatabase(t)
	issues, _, place := writingIssues(t, client)

	ctx := context.Background()

	asked := service.CreateIssueInput{
		WorkspaceID: place.workspace.ID,
		TeamID:      place.team.ID,
		Title:       "Refused first",
		StateID:     uuid.New(),
		RequestKey:  "one-key",
	}

	if _, err := issues.Create(ctx, asked); err == nil {
		t.Fatalf("creating into a state that does not exist was allowed")
	}

	asked.StateID = uuid.Nil

	raised, err := issues.Create(ctx, asked)
	if err != nil {
		t.Fatalf(
			"asking again after a refusal: %v. The refused attempt wrote nothing, so its key has "+
				"to be free or the caller can never succeed.",
			err,
		)
	}

	if raised.ID == uuid.Nil {
		t.Fatalf("nothing was raised")
	}
}

func TestTwoAsksWithOneKeyArrivingAtOnceRaiseOneIssue(t *testing.T) {
	client := documentDatabase(t)
	issues, _, place := writingIssues(t, client)

	ctx := context.Background()

	asked := service.CreateIssueInput{
		WorkspaceID: place.workspace.ID,
		TeamID:      place.team.ID,
		Title:       "Sent twice at once",
		RequestKey:  "one-key-two-asks",
	}

	type outcome struct {
		issue entity.Issue
		err   error
	}

	answers := make(chan outcome, 2)

	var ready sync.WaitGroup

	ready.Add(2)

	for range 2 {
		go func() {
			ready.Done()
			ready.Wait()

			raised, err := issues.Create(ctx, asked)
			answers <- outcome{issue: raised, err: err}
		}()
	}

	first, second := <-answers, <-answers

	if first.err != nil || second.err != nil {
		t.Fatalf("the asks returned %v and %v", first.err, second.err)
	}

	if first.issue.ID != second.issue.ID {
		t.Fatalf(
			"two asks arriving together raised %s and %s. The second has to wait for the first "+
				"rather than racing past the key.",
			first.issue.ID, second.issue.ID,
		)
	}

	page, err := issues.List(ctx, place.workspace.ID, service.ListIssuesInput{Limit: 50})
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(page.Issues) != 1 {
		t.Fatalf("the workspace holds %d issues, want the one", len(page.Issues))
	}
}

func TestRaisingFromATemplateFillsInWhatTheAskDidNotSend(t *testing.T) {
	client := documentDatabase(t)
	issues, _, place := writingIssues(t, client)

	ctx := context.Background()

	kept, err := issuetemplaterepo.New(client).Create(ctx, entity.IssueTemplate{
		WorkspaceID:    place.workspace.ID,
		TeamID:         place.team.ID,
		Name:           "Bug report",
		Title:          "Something is broken",
		Body:           "## What happened\n\n## What should have happened",
		BodyDoc:        entity.DocumentFromMarkdown("## What happened\n\n## What should have happened"),
		Priority:       entity.IssuePriorityHigh,
		Estimate:       2,
		RequiredFields: []entity.TemplateField{entity.TemplateFieldEstimate},
		UpdatedAt:      time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("keep the template: %v", err)
	}

	raised, err := issues.Create(ctx, service.CreateIssueInput{
		WorkspaceID: place.workspace.ID,
		TeamID:      place.team.ID,
		Title:       "The export button does nothing",
		TemplateID:  kept.ID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	switch {
	case raised.Title != "The export button does nothing":
		t.Fatalf("the template overwrote the title with %q", raised.Title)
	case raised.Description != "## What happened\n\n## What should have happened":
		t.Fatalf("the description came back as %q", raised.Description)
	case raised.Priority != entity.IssuePriorityHigh:
		t.Fatalf("the priority came back as %q", raised.Priority)
	case raised.Estimate != 2:
		t.Fatalf("the estimate came back as %d", raised.Estimate)
	}
}

func TestATemplateThatInsistsOnAnEstimateRefusesAnAskWithout(t *testing.T) {
	client := documentDatabase(t)
	issues, _, place := writingIssues(t, client)

	ctx := context.Background()

	kept, err := issuetemplaterepo.New(client).Create(ctx, entity.IssueTemplate{
		WorkspaceID:    place.workspace.ID,
		TeamID:         place.team.ID,
		Name:           "Sized work",
		RequiredFields: []entity.TemplateField{entity.TemplateFieldEstimate},
		UpdatedAt:      time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("keep the template: %v", err)
	}

	_, err = issues.Create(ctx, service.CreateIssueInput{
		WorkspaceID: place.workspace.ID,
		TeamID:      place.team.ID,
		Title:       "Unsized",
		TemplateID:  kept.ID,
	})

	var missing entity.TemplateFieldsMissingError
	if !errors.As(err, &missing) {
		t.Fatalf("raising without the estimate the template insists on returned %v", err)
	}

	if len(missing.Fields) != 1 || missing.Fields[0] != entity.TemplateFieldEstimate {
		t.Fatalf("the refusal named %v", missing.Fields)
	}
}

func TestOneSittingLeavesOneEntryInTheHistory(t *testing.T) {
	client := documentDatabase(t)
	issues, revisions, place := writingIssues(t, client)

	ctx := context.Background()

	created, err := issues.Create(ctx, service.CreateIssueInput{
		WorkspaceID: place.workspace.ID,
		TeamID:      place.team.ID,
		Title:       "Written in one go",
		Description: "The",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	version := created.Version

	for _, written := range []string{"The export", "The export button", "The export button does nothing"} {
		text := written

		edited, err := issues.Update(ctx, place.workspace.ID, created.ID, service.UpdateIssueInput{
			ExpectedVersion: version,
			Description:     &text,
		})
		if err != nil {
			t.Fatalf("Update to %q: %v", text, err)
		}

		version = edited.Version
	}

	kept, err := revisions.List(ctx, place.workspace.ID, created.ID, 20)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(kept) != 1 {
		t.Fatalf(
			"a description saved four times while one person wrote it left %d entries. The "+
				"history is read to see what a requirement said, and one entry per pause makes "+
				"that unreadable.",
			len(kept),
		)
	}

	if kept[0].Markdown != "The export button does nothing" {
		t.Fatalf("the entry reads %q, want what the sitting ended on", kept[0].Markdown)
	}

	if kept[0].IssueVersion != version {
		t.Fatalf("the entry is filed at version %d, want %d", kept[0].IssueVersion, version)
	}
}

func TestEvidenceIsFiledAgainstTheWordsTheCriterionSaid(t *testing.T) {
	client := documentDatabase(t)
	issues, _, place := writingIssues(t, client)

	ctx := context.Background()

	written := entity.NewDocument(entity.Node{
		Type: entity.NodeTaskList,
		Content: []entity.Node{{
			Type:  entity.NodeTaskItem,
			Attrs: map[string]any{"id": "criterion-one", "checked": false},
			Content: []entity.Node{{
				Type:    entity.NodeParagraph,
				Content: []entity.Node{{Type: entity.NodeText, Text: "The export writes a file"}},
			}},
		}},
	})

	created, err := issues.Create(ctx, service.CreateIssueInput{
		WorkspaceID:    place.workspace.ID,
		TeamID:         place.team.ID,
		Title:          "Export",
		DescriptionDoc: &written,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	criteria := issuecriterionsvc.New(
		issuecriterionrepo.New(client),
		issuerepo.New(client),
		issuerevisionrepo.New(client),
		place.authorizer,
	)

	if _, err := criteria.Record(ctx, place.workspace.ID, created.ID, service.RecordEvidenceInput{
		CriterionID: "criterion-one",
		Kind:        entity.EvidenceTest,
		Label:       "TestExportWritesAFile",
		URL:         "https://ci.northwind.co/runs/9",
	}); err != nil {
		t.Fatalf("Record: %v", err)
	}

	held, err := criteria.List(ctx, place.workspace.ID, created.ID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(held) != 1 || len(held[0].Evidence) != 1 {
		t.Fatalf("read %+v, want one criterion carrying one piece of evidence", held)
	}

	if !held[0].Proven() {
		t.Fatalf("evidence answering the criterion as it reads did not count as proof")
	}

	rewritten := entity.NewDocument(entity.Node{
		Type: entity.NodeTaskList,
		Content: []entity.Node{{
			Type:  entity.NodeTaskItem,
			Attrs: map[string]any{"id": "criterion-one", "checked": false},
			Content: []entity.Node{{
				Type:    entity.NodeParagraph,
				Content: []entity.Node{{Type: entity.NodeText, Text: "The export writes a valid file"}},
			}},
		}},
	})

	if _, err := issues.Update(ctx, place.workspace.ID, created.ID, service.UpdateIssueInput{
		ExpectedVersion: created.Version,
		DescriptionDoc:  &rewritten,
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}

	after, err := criteria.List(ctx, place.workspace.ID, created.ID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(after) != 1 || len(after[0].Evidence) != 1 {
		t.Fatalf("rewriting the criterion lost its evidence: %+v", after)
	}

	if !after[0].Evidence[0].Stale(after[0].Text) {
		t.Fatalf(
			"evidence filed against the older wording still reads as current. What it proves is " +
				"the sentence it answered, not the one that replaced it.",
		)
	}

	if after[0].Proven() {
		t.Fatalf("a rewritten criterion counted as proven by evidence for what it used to say")
	}
}

func TestEvidenceForACriterionTheIssueDoesNotCarryIsRefused(t *testing.T) {
	client := documentDatabase(t)
	issues, _, place := writingIssues(t, client)

	ctx := context.Background()

	created, err := issues.Create(ctx, service.CreateIssueInput{
		WorkspaceID: place.workspace.ID,
		TeamID:      place.team.ID,
		Title:       "No criteria here",
		Description: "Just prose.",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	criteria := issuecriterionsvc.New(
		issuecriterionrepo.New(client),
		issuerepo.New(client),
		issuerevisionrepo.New(client),
		place.authorizer,
	)

	_, err = criteria.Record(ctx, place.workspace.ID, created.ID, service.RecordEvidenceInput{
		CriterionID: "invented",
		Kind:        entity.EvidencePerson,
		Label:       "Somebody said so",
	})

	if !errors.Is(err, entity.ErrCriterionNotFound) {
		t.Fatalf("filing evidence against a criterion nobody wrote returned %v, want a refusal", err)
	}
}

func TestMentioningAnIssueInADescriptionStoresOneRelationBetweenThem(t *testing.T) {
	client := documentDatabase(t)
	issues, _, place := writingIssues(t, client)

	ctx := context.Background()

	cause, err := issues.Create(ctx, service.CreateIssueInput{
		WorkspaceID: place.workspace.ID,
		TeamID:      place.team.ID,
		Title:       "Webhooks time out",
	})
	if err != nil {
		t.Fatalf("Create the cause: %v", err)
	}

	symptom, err := issues.Create(ctx, service.CreateIssueInput{
		WorkspaceID: place.workspace.ID,
		TeamID:      place.team.ID,
		Title:       "Retries pile up",
		Description: "Same cause as " + cause.Reference() + ", and nothing like WRT-9999.",
	})
	if err != nil {
		t.Fatalf("Create the symptom: %v", err)
	}

	rewritten := "Same cause as " + strings.ToLower(cause.Reference()) + ", filed as " + symptom.Reference() + "."

	if _, err := issues.Update(ctx, place.workspace.ID, symptom.ID, service.UpdateIssueInput{
		ExpectedVersion: symptom.Version,
		Description:     &rewritten,
	}); err != nil {
		t.Fatalf("Update the symptom: %v", err)
	}

	answering := "Explains " + symptom.Reference() + "."

	if _, err := issues.Update(ctx, place.workspace.ID, cause.ID, service.UpdateIssueInput{
		ExpectedVersion: cause.Version,
		Description:     &answering,
	}); err != nil {
		t.Fatalf("Update the cause: %v", err)
	}

	scope := entity.TeamScope{WorkspaceID: place.workspace.ID, AllTeams: true}

	held, err := issuerelationrepo.New(client).ListForIssue(ctx, place.workspace.ID, symptom.ID, scope)
	if err != nil {
		t.Fatalf("ListForIssue: %v", err)
	}

	if len(held) != 1 || held[0].Kind != entity.IssueRelationViewRelatesTo || held[0].Issue.ID != cause.ID {
		t.Fatalf("the symptom holds %+v, want one relates_to with the cause", held)
	}
}

func TestAnUndatedImportLeavesItsMentionsForTheImportedRelationToRecord(t *testing.T) {
	client := documentDatabase(t)
	issues, _, place := writingIssues(t, client)

	ctx := context.Background()

	cause, err := issues.Create(ctx, service.CreateIssueInput{
		WorkspaceID: place.workspace.ID,
		TeamID:      place.team.ID,
		Title:       "Webhooks time out",
	})
	if err != nil {
		t.Fatalf("Create the cause: %v", err)
	}

	undated := entity.NewImportOrigin(time.Time{}, time.Time{}, uuid.Nil)

	imported, err := issues.Create(ctx, service.CreateIssueInput{
		WorkspaceID: place.workspace.ID,
		TeamID:      place.team.ID,
		Title:       "Retries pile up",
		Description: "Blocked by " + cause.Reference() + ".",
		Origin:      &undated,
		Imported:    true,
	})
	if err != nil {
		t.Fatalf("Create the imported issue: %v", err)
	}

	scope := entity.TeamScope{WorkspaceID: place.workspace.ID, AllTeams: true}
	stored := issuerelationrepo.New(client)

	held, err := stored.ListForIssue(ctx, place.workspace.ID, imported.ID, scope)
	if err != nil {
		t.Fatalf("ListForIssue: %v", err)
	}

	if len(held) != 0 {
		t.Fatalf("the import related its mention on arrival: %+v", held)
	}

	authorizer := authorizersvc.NewMockAuthorizer(gomock.NewController(t))
	authorizer.EXPECT().
		Decide(gomock.Any(), gomock.Any()).
		Return(entity.Decision{
			Actor:     entity.Actor{Kind: entity.ActorKindUser, AccountID: place.account},
			Workspace: place.workspace,
			Scope:     scope,
		}, nil).
		AnyTimes()

	relations := relationsvc.New(
		stored, issuerepo.New(client), workflowstaterepo.New(client), activityrepo.New(client),
		authorizer, client,
	)

	if _, err := relations.Add(ctx, place.workspace.ID, imported.ID, service.AddIssueRelationInput{
		Kind:          entity.IssueRelationViewBlockedBy,
		CounterpartID: cause.ID,
	}); err != nil {
		t.Fatalf("the imported relation was refused: %v", err)
	}

	held, err = stored.ListForIssue(ctx, place.workspace.ID, imported.ID, scope)
	if err != nil {
		t.Fatalf("ListForIssue: %v", err)
	}

	if len(held) != 1 || held[0].Kind != entity.IssueRelationViewBlockedBy || held[0].Issue.ID != cause.ID {
		t.Fatalf("the imported issue holds %+v, want only blocked_by the cause", held)
	}
}
