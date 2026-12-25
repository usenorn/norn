package internal

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "embed"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/usenorn/norn/internal/config"
	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/handler/http/middleware"
	"github.com/usenorn/norn/internal/pkg/postgres"
	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
	"github.com/usenorn/norn/internal/pkg/valkey"
	sessionrepo "github.com/usenorn/norn/internal/repository/session"
	api "github.com/usenorn/norn/pkg/http/v1/dashboard"
)

const (
	fullScaleIssues = 120_000
	quietRuns       = 5
	bulkIssues      = 50
	spareIssueCount = 1100
	seedTimeout     = 15 * time.Minute
)

//go:embed testdata/scale.sql
var scaleSQL string

type budget struct {
	elapsed    time.Duration
	statements int
	bytes      int
}

var (
	ordinary    = budget{elapsed: 50 * time.Millisecond, statements: 10, bytes: 100 << 10}
	grouped     = budget{elapsed: 120 * time.Millisecond, statements: 10, bytes: 210 << 10}
	changed     = budget{elapsed: 50 * time.Millisecond, statements: 16, bytes: 100 << 10}
	changedMany = budget{elapsed: 120 * time.Millisecond, statements: 30, bytes: 100 << 10}
)

var unmeasured = map[string]string{
	"/workspaces/{workspaceId}/skill-sources":                                                    "calls the provider",
	"/workspaces/{workspaceId}/source-control/application/installations":                         "calls the provider",
	"/auth/sso/oidc/callback":                                                                    "answers a provider's redirect",
	"/workspaces/{workspaceId}/events":                                                           "stays open",
	"/workspaces/{workspaceId}/audit/export":                                                     "streams the whole log",
	"/previews/authorize":                                                                        "needs a preview gateway",
	"/workspaces/{workspaceId}/directory/runs/{runId}/changes":                                   "needs a licence",
	"/workspaces/{workspaceId}/source-control/connections/{connectionId}":                        "needs a source control app",
	"/workspaces/{workspaceId}/source-control/connections/{connectionId}/available-repositories": "calls the provider",
	"/workspaces/{workspaceId}/source-control/repositories/{repositoryId}":                       "needs a source control app",
	"/workspaces/{workspaceId}/source-control/repositories/{repositoryId}/deliveries":            "needs a source control app",
	"/workspaces/{workspaceId}/source-control/repositories/{repositoryId}/routes":                "needs a source control app",
}

var unconfigured = map[string]int{
	"/accounts/me/email-change":                                    http.StatusNotFound,
	"/accounts/{accountId}/avatar":                                 http.StatusNotFound,
	"/instance/audit":                                              http.StatusServiceUnavailable,
	"/public/roadmap":                                              http.StatusNotFound,
	"/public/roadmap/entries/{entryId}":                            http.StatusNotFound,
	"/runners/me":                                                  http.StatusUnauthorized,
	"/runners/me/codebases":                                        http.StatusForbidden,
	"/workspace-addresses/{slug}":                                  http.StatusNotFound,
	"/workspaces/{workspaceId}/agents/{agentId}/telegram":          http.StatusNotFound,
	"/workspaces/{workspaceId}/ai-provider":                        http.StatusNotFound,
	"/workspaces/{workspaceId}/ai-provider/models":                 http.StatusNotFound,
	"/workspaces/{workspaceId}/attachments/{attachmentId}/content": http.StatusNotFound,
	"/workspaces/{workspaceId}/audit":                              http.StatusServiceUnavailable,
	"/workspaces/{workspaceId}/directory/runs":                     http.StatusServiceUnavailable,
	"/workspaces/{workspaceId}/imports/{importRunId}/catalogue":    http.StatusBadGateway,
	"/workspaces/{workspaceId}/logo":                               http.StatusNotFound,
	"/workspaces/{workspaceId}/sso":                                http.StatusNotFound,
	"/workspaces/{workspaceId}/sso/oidc":                           http.StatusNotFound,
	"/workspaces/{workspaceId}/sso/saml":                           http.StatusNotFound,
	"/workspaces/{workspaceId}/teams/{teamId}/cycle-cadence":       http.StatusNotFound,
	"/workspaces/{workspaceId}/teams/{teamId}/intake-address":      http.StatusNotFound,
	"/workspaces/{workspaceId}/teams/{teamId}/triage":              http.StatusNotFound,
}

type bench struct {
	origin   string
	cookie   *http.Cookie
	fixtures map[string]string
}

type measurement struct {
	status     int
	elapsed    time.Duration
	statements int
	bytes      int
	body       []byte
}

var timing = regexp.MustCompile(`app;dur=([\d.]+), db;dur=[\d.]+, statements;desc="(\d+)"`)

func (b *bench) send(t *testing.T, method, path string, body any) measurement {
	t.Helper()

	var payload io.Reader

	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("encoding the body failed: %v", err)
		}

		payload = bytes.NewReader(encoded)
	}

	request, err := http.NewRequestWithContext(t.Context(), method, b.origin+"/v1"+path, payload)
	if err != nil {
		t.Fatalf("building the request failed: %v", err)
	}

	request.AddCookie(b.cookie)
	request.Header.Set("Origin", b.origin)
	request.Header.Set("Content-Type", "application/json")

	client := http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	answer, err := client.Do(request)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, path, err)
	}

	defer func() { _ = answer.Body.Close() }()

	read, err := io.ReadAll(answer.Body)
	if err != nil {
		t.Fatalf("reading %s %s failed: %v", method, path, err)
	}

	measured := measurement{status: answer.StatusCode, bytes: len(read), body: read}

	if found := timing.FindStringSubmatch(answer.Header.Get("Server-Timing")); found != nil {
		milliseconds, _ := strconv.ParseFloat(found[1], 64)
		measured.elapsed = time.Duration(milliseconds * float64(time.Millisecond))
		measured.statements, _ = strconv.Atoi(found[2])
	}

	return measured
}

func (b *bench) create(t *testing.T, path string, body any) map[string]any {
	t.Helper()

	answer := b.send(t, http.MethodPost, path, body)
	if answer.status >= http.StatusMultipleChoices {
		t.Fatalf("POST %s answered %d: %s", path, answer.status, answer.body)
	}

	created := map[string]any{}
	if err := json.Unmarshal(answer.body, &created); err != nil {
		t.Fatalf("reading POST %s failed: %v", path, err)
	}

	return created
}

func (b *bench) hold(t *testing.T, method, path string, body any, allowed budget, timed bool, refusal int) {
	t.Helper()

	b.judge(t, func(int) measurement { return b.send(t, method, path, body) }, allowed, timed, refusal)
}

func (b *bench) judge(t *testing.T, ask func(run int) measurement, allowed budget, timed bool, refusal int) {
	t.Helper()

	runs := make([]measurement, 0, quietRuns)

	for run := range quietRuns {
		runs = append(runs, ask(run))
	}

	slices.SortFunc(runs, func(one, other measurement) int { return int(one.elapsed - other.elapsed) })

	typical := runs[len(runs)/2]

	t.Logf(
		"%d %7.1fms %3d statements %8d bytes", typical.status,
		float64(typical.elapsed)/float64(time.Millisecond), typical.statements, typical.bytes,
	)

	if typical.status >= http.StatusBadRequest && typical.status != refusal {
		t.Errorf("answered %d: %.300s", typical.status, typical.body)
	}

	if typical.statements > allowed.statements {
		t.Errorf("ran %d statements, allowed %d", typical.statements, allowed.statements)
	}

	if typical.bytes > allowed.bytes {
		t.Errorf("sent %d bytes, allowed %d", typical.bytes, allowed.bytes)
	}

	if timed && typical.elapsed > allowed.elapsed {
		t.Errorf("took %s, allowed %s", typical.elapsed, allowed.elapsed)
	}
}

func readRoutes(t *testing.T) []string {
	t.Helper()

	router := chi.NewRouter()
	api.HandlerFromMux(nil, router)

	routes := []string{}

	if err := chi.Walk(router, func(
		method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler,
	) error {
		if method == http.MethodGet {
			routes = append(routes, route)
		}

		return nil
	}); err != nil {
		t.Fatalf("walking the routes failed: %v", err)
	}

	return routes
}

func scaleIssues(t *testing.T) int {
	t.Helper()

	asked := os.Getenv("NORN_BENCH_ISSUES")
	if asked == "" {
		t.Skip("set NORN_BENCH_ISSUES to measure the dashboard against its budgets")
	}

	issues, err := strconv.Atoi(asked)
	if err != nil || issues < 1000 {
		t.Fatalf("NORN_BENCH_ISSUES is %q, want a count of at least 1000", asked)
	}

	return issues
}

func startBench(t *testing.T, client *postgres.Client) *bench {
	t.Helper()

	var name string
	if err := client.QueryRowContext(t.Context(), "SELECT current_database()").Scan(&name); err != nil {
		t.Fatalf("reading the scratch database failed: %v", err)
	}

	dsn, err := url.Parse(os.Getenv("NORN_TEST_POSTGRES_DSN"))
	if err != nil {
		t.Fatalf("reading the scratch address failed: %v", err)
	}

	dsn.Path = "/" + name
	address := freeAddress(t)
	origin := "http://" + address

	t.Setenv("NORN_POSTGRES_DSN", dsn.String())
	t.Setenv("NORN_HTTP_ADDR", address)
	t.Setenv("NORN_HTTP_SERVER_TIMING", "true")
	t.Setenv("NORN_OBSERVABILITY_ADDR", "")
	t.Setenv("NORN_APP_BASE_URL", origin)
	t.Setenv("NORN_APP_LOG_LEVEL", "error")

	seeder, closeSeeder, err := InitSeeder("")
	if err != nil {
		t.Fatalf("building the seeder failed: %v", err)
	}

	if err := seeder.Run(t.Context()); err != nil {
		t.Fatalf("seeding the policy failed: %v", err)
	}

	closeSeeder()

	app, closeApp, err := InitApp("")
	if err != nil {
		t.Fatalf("building the app failed: %v", err)
	}

	ctx, stop := context.WithCancel(context.Background())
	stopped := make(chan error, 1)

	go func() { stopped <- app.Run(ctx) }()

	t.Cleanup(func() {
		stop()

		if err := <-stopped; err != nil {
			t.Errorf("the app stopped badly: %v", err)
		}

		closeApp()
	})

	cfg, err := config.New("")
	if err != nil {
		t.Fatalf("loading configuration failed: %v", err)
	}

	b := &bench{origin: origin, fixtures: map[string]string{}}
	b.signIn(t, client, cfg)

	for range 200 {
		if answer, err := http.Get(origin + "/v1/ready"); err == nil {
			_ = answer.Body.Close()

			if answer.StatusCode == http.StatusOK {
				return b
			}
		}

		time.Sleep(25 * time.Millisecond)
	}

	t.Fatal("the app never became ready")

	return nil
}

func (b *bench) signIn(t *testing.T, client *postgres.Client, cfg config.Config) {
	t.Helper()

	var account uuid.UUID
	if err := client.QueryRowContext(t.Context(), `
INSERT INTO accounts (status, email, display_name, timezone, kind)
VALUES ('active', 'scale@scale.test', 'Scale', 'Europe/Lisbon', 'person') RETURNING id`).Scan(&account); err != nil {
		t.Fatalf("creating the account failed: %v", err)
	}

	token, hash, err := entity.NewSessionToken()
	if err != nil {
		t.Fatalf("creating the token failed: %v", err)
	}

	slot, err := entity.NewSessionSlot()
	if err != nil {
		t.Fatalf("creating the slot failed: %v", err)
	}

	store, closeStore, err := valkey.New(cfg.Valkey)
	if err != nil {
		t.Fatalf("connecting to valkey failed: %v", err)
	}

	defer closeStore()

	now := time.Now().UTC()
	session := entity.Session{
		ID: uuid.New(), Slot: slot, TokenHash: hash, AccountID: account,
		AuthMethod: entity.SessionAuthMethodPassword, IssuedAt: now, LastUsedAt: now,
		IdleExpiresAt: now.Add(time.Hour), AbsoluteExpiresAt: now.Add(time.Hour),
	}

	if err := sessionrepo.New(store, cfg.Session).Create(t.Context(), session); err != nil {
		t.Fatalf("creating the session failed: %v", err)
	}

	b.cookie = middleware.IssuedSessionCookie(cfg.Session, session, token)
	b.fixtures["accountId"] = account.String()
}

func (b *bench) furnish(t *testing.T, client *postgres.Client, issues int) {
	t.Helper()

	workspace := b.create(t, "/workspaces", map[string]any{
		"slug": "scale", "name": "Northwind", "team": map[string]any{"key": "ENG", "name": "Engineering"},
	})
	b.fixtures["workspaceId"] = workspace["id"].(string)
	b.fixtures["slug"] = "scale"

	within := "/workspaces/" + b.fixtures["workspaceId"]

	b.look(t, client, "teamId", "SELECT id::text FROM workspace_teams WHERE workspace_id = $1")
	for _, name := range []string{"Coder", "Reviewer", "Triager", "Writer", "Tester", "Planner"} {
		b.create(t, within+"/agents", map[string]any{"name": name, "scopes": []string{"issue:read"}, "allTeams": true})
	}
	b.look(t, client, "agentId", "SELECT id::text FROM workspace_agents WHERE workspace_id = $1")

	b.look(t, client, "agentAccountId", "SELECT account_id::text FROM workspace_agents WHERE workspace_id = $1")

	b.scale(t, client, issues)

	b.look(t, client, "issueId", `
SELECT id::text FROM workspace_issues WHERE workspace_id = $1 AND number = 100001`)
	b.look(t, client, "reference", `
SELECT reference_key || '-' || number FROM workspace_issues WHERE workspace_id = $1 AND number = 100001`)
	b.look(t, client, "cycleId", `
SELECT cycle_id::text FROM workspace_issues WHERE workspace_id = $1 AND cycle_id IS NOT NULL
GROUP BY 1 ORDER BY count(*) DESC LIMIT 1`)
	b.look(t, client, "projectId", `
SELECT project_id::text FROM workspace_issues WHERE workspace_id = $1 AND project_id IS NOT NULL
GROUP BY 1 ORDER BY count(*) DESC LIMIT 1`)
	b.look(t, client, "projectSlug", "SELECT slug FROM workspace_projects WHERE workspace_id = $1 LIMIT 1")
	b.look(t, client, "stateId", `
SELECT id::text FROM workspace_workflow_states
WHERE workspace_id = $1 AND team_id = (SELECT id FROM workspace_teams WHERE workspace_id = $1 AND key = 'ENG')
  AND category = 'complete' LIMIT 1`)
	b.look(t, client, "labelId", "SELECT id::text FROM workspace_labels WHERE workspace_id = $1 AND name = 'label-3'")
	b.look(t, client, "executionId", "SELECT id FROM workspace_executions WHERE workspace_id = $1 LIMIT 1")
	b.look(t, client, "artifactId", `
SELECT a.id::text FROM workspace_execution_artifacts a JOIN workspace_executions e ON e.id = a.execution_id
WHERE a.workspace_id = $1 ORDER BY e.id = (
    SELECT id FROM workspace_executions WHERE workspace_id = $1 LIMIT 1
) DESC LIMIT 1`)
	b.look(t, client, "attachmentId", "SELECT id::text FROM workspace_issue_attachments WHERE workspace_id = $1 LIMIT 1")

	workspaceAudience := map[string]any{"visibility": "workspace"}

	doc := b.create(t, within+"/docs", map[string]any{
		"title": "Handbook", "markdown": "# Handbook\n\nHow we work.", "audience": workspaceAudience,
	})
	b.fixtures["docId"] = doc["id"].(string)

	revised := b.send(t, http.MethodPatch, within+"/docs/"+b.fixtures["docId"], map[string]any{
		"expectedVersion": 1, "markdown": "# Handbook\n\nHow we work now.",
	})
	if revised.status != http.StatusOK {
		t.Fatalf("revising the doc answered %d: %s", revised.status, revised.body)
	}

	b.create(t, within+"/memories", map[string]any{
		"kind": "decision", "statement": "We ship on green.", "audience": workspaceAudience,
	})
	b.look(t, client, "memoryId", "SELECT id::text FROM workspace_memories WHERE workspace_id = $1 LIMIT 1")

	b.create(t, within+"/saved-views", map[string]any{"name": "Mine"})
	b.look(t, client, "memoryRevisionId", "SELECT id::text FROM workspace_memory_revisions WHERE workspace_id = $1 LIMIT 1")
	b.look(t, client, "docRevisionId", "SELECT id::text FROM workspace_doc_revisions WHERE workspace_id = $1 LIMIT 1")
	b.look(t, client, "savedViewId", "SELECT id::text FROM workspace_saved_views WHERE workspace_id = $1 LIMIT 1")

	b.look(t, client, "webhookId", `
INSERT INTO workspace_webhooks (workspace_id, owner_account_id, name, url, events, secret_sealed)
SELECT workspace_id, account_id, 'Hook', 'https://hooks.example.com/norn', ARRAY['issue.created'], '\x00'
FROM workspace_memberships WHERE workspace_id = $1 AND role <> 'member' RETURNING id::text`)
	b.look(t, client, "deliveryId", `
INSERT INTO webhook_deliveries (webhook_id, workspace_id, event, body)
SELECT id, workspace_id, 'issue.created', '{}' FROM workspace_webhooks WHERE workspace_id = $1 RETURNING id::text`)

	b.create(t, within+"/imports", map[string]any{"sourceKind": "csv"})
	b.look(t, client, "importRunId", "SELECT id::text FROM workspace_import_runs WHERE workspace_id = $1 LIMIT 1")

	b.create(t, within+"/issues/bulk", map[string]any{
		"change": map[string]any{"priority": "high"}, "issueIds": []string{b.fixtures["issueId"]},
	})
	b.look(t, client, "bulkActionId", "SELECT id::text FROM workspace_bulk_actions WHERE workspace_id = $1 LIMIT 1")

	roadmap := b.send(t, http.MethodGet, within+"/roadmap", nil)

	var held struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(roadmap.body, &held); err != nil {
		t.Fatalf("reading the roadmap failed: %v", err)
	}

	b.create(t, within+"/roadmap/entries", map[string]any{
		"expectedVersion": held.Version, "kind": "project", "sourceId": b.fixtures["projectId"],
		"content": map[string]any{
			"publicTitle": "Faster", "progressMode": "hidden", "status": "planned",
			"visibility": map[string]any{
				"issueLists": true, "projectDescriptions": true, "issueDescriptions": true,
				"status": true, "timeline": true, "progress": true,
			},
		},
	})
	b.look(t, client, "entryId", "SELECT public_id FROM workspace_roadmap_entries WHERE workspace_id = $1")
}

func (b *bench) look(t *testing.T, client *postgres.Client, name, query string) {
	t.Helper()

	var found string
	if err := client.QueryRowContext(t.Context(), query, b.fixtures["workspaceId"]).Scan(&found); err != nil {
		t.Fatalf("finding %s failed: %v", name, err)
	}

	b.fixtures[name] = found
}

func (b *bench) scale(t *testing.T, client *postgres.Client, issues int) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), seedTimeout)
	defer cancel()

	conn, err := client.Conn(ctx)
	if err != nil {
		t.Fatalf("taking a connection failed: %v", err)
	}

	defer func() { _ = conn.Close() }()

	for setting, value := range map[string]string{
		"norn.issues":    strconv.Itoa(issues),
		"norn.workspace": b.fixtures["workspaceId"],
		"norn.account":   b.fixtures["accountId"],
		"norn.team":      b.fixtures["teamId"],
		"norn.agent":     b.fixtures["agentId"],
	} {
		if _, err := conn.ExecContext(ctx, "SELECT set_config($1, $2, false)", setting, value); err != nil {
			t.Fatalf("setting %s failed: %v", setting, err)
		}
	}

	started := time.Now()

	if err := conn.Raw(func(driver any) error {
		raw := driver.(*stdlib.Conn).Conn().PgConn()

		for statement := range strings.SplitSeq(scaleSQL, ";\n") {
			if strings.TrimSpace(statement) == "" {
				continue
			}

			if _, err := raw.Exec(ctx, statement).ReadAll(); err != nil {
				return fmt.Errorf("%.120s: %w", strings.TrimSpace(statement), err)
			}
		}

		return nil
	}); err != nil {
		t.Fatalf("filling the database failed: %v", err)
	}

	t.Logf("filled %d issues in %s", issues, time.Since(started).Round(time.Second))
}

var placeholder = regexp.MustCompile(`\{(\w+)\}`)

func (b *bench) fill(route string) (string, []string) {
	missing := []string{}

	for name, revision := range map[string]string{"/docs/": "docRevisionId", "/memories/": "memoryRevisionId"} {
		if strings.Contains(route, name) {
			route = strings.Replace(route, "{revisionId}", "{"+revision+"}", 1)
		}
	}

	return placeholder.ReplaceAllStringFunc(route, func(found string) string {
		value := b.fixtures[strings.Trim(found, "{}")]
		if value == "" {
			missing = append(missing, found)
		}

		return value
	}), missing
}

func TestTheDashboardStaysWithinItsBudgets(t *testing.T) {
	issues := scaleIssues(t)
	timed := issues >= fullScaleIssues && os.Getenv("NORN_BENCH_UNTIMED") != "true"

	client := postgrestest.Scratch(t, "norn_bench")
	b := startBench(t, client)
	b.furnish(t, client, issues)

	for _, route := range readRoutes(t) {
		t.Run("GET "+route, func(t *testing.T) {
			if reason, skipped := unmeasured[route]; skipped {
				t.Skip(reason)
			}

			path, missing := b.fill(route + queries[route])
			if len(missing) > 0 {
				t.Fatalf("no fixture for %v", missing)
			}

			allowed, known := larger[route]
			if !known {
				allowed = ordinary
			}

			b.hold(t, http.MethodGet, path, nil, allowed, timed, unconfigured[route])
		})
	}

	within := "/workspaces/" + b.fixtures["workspaceId"]
	mine := map[string]any{"field": "assignee", "op": "is", "values": []string{b.fixtures["accountId"]}}
	team := map[string]any{"field": "team", "op": "is", "values": []string{b.fixtures["teamId"]}}
	sorted := func(field string) map[string]any {
		return map[string]any{"limit": 50, "sort": []map[string]any{{"field": field}}}
	}

	newest := map[string]any{"field": "createdAt", "descending": true}
	manual := []map[string]any{{"field": "rank"}}
	byPriority := []map[string]any{{"field": "priority"}, newest}
	byDue := []map[string]any{{"field": "dueOn"}, newest}
	board := func(groupBy string, sort []map[string]any) map[string]any {
		return map[string]any{"groupBy": groupBy, "perGroup": 25, "sort": sort}
	}
	with := func(asked, filter map[string]any) map[string]any {
		asked["filter"] = filter

		return asked
	}

	for name, asked := range map[string]struct {
		body    map[string]any
		allowed budget
	}{
		"list":                {map[string]any{"limit": 50}, ordinary},
		"by update":           {sorted("updatedAt"), ordinary},
		"by priority":         {sorted("priority"), ordinary},
		"by due date":         {sorted("dueOn"), ordinary},
		"by state":            {sorted("state"), ordinary},
		"by rank":             {sorted("rank"), ordinary},
		"mine":                {map[string]any{"filter": mine, "limit": 50}, ordinary},
		"text":                {map[string]any{"text": "billing", "limit": 50}, ordinary},
		"board":               {board("state", manual), grouped},
		"board by priority":   {board("state", byPriority), grouped},
		"board by due date":   {board("state", byDue), grouped},
		"team board":          {with(board("state", manual), team), grouped},
		"team by priority":    {with(board("state", byPriority), team), grouped},
		"mine by state":       {with(board("state", manual), mine), grouped},
		"by person":           {board("assignee", manual), grouped},
		"by person, priority": {board("assignee", byPriority), grouped},
		"by person, due":      {board("assignee", byDue), grouped},
		"by project":          {board("project", manual), grouped},
	} {
		t.Run("issues "+name, func(t *testing.T) {
			b.hold(t, http.MethodPost, within+"/issues/query", asked.body, asked.allowed, timed, 0)
		})
	}

	b.change(t, client, timed)
}

type change struct {
	method string
	path   string
	body   map[string]any
}

func (b *bench) change(t *testing.T, client *postgres.Client, timed bool) {
	t.Helper()

	within := "/workspaces/" + b.fixtures["workspaceId"]
	spare := b.spareIssues(t, client)
	next := func() string {
		id := spare[0]
		spare = spare[1:]

		return id
	}
	several := func(count int) []string {
		ids := spare[:count]
		spare = spare[count:]

		return ids
	}
	edit := func(fields map[string]any) func(int) change {
		return func(int) change {
			body := map[string]any{"expectedVersion": 1}
			for name, value := range fields {
				body[name] = value
			}

			return change{http.MethodPatch, within + "/issues/" + next(), body}
		}
	}
	bulk := func(fields map[string]any) func(int) change {
		return func(int) change {
			return change{http.MethodPost, within + "/issues/bulk", map[string]any{
				"change": fields, "issueIds": several(bulkIssues),
			}}
		}
	}

	for _, entry := range []struct {
		name    string
		allowed budget
		make    func(run int) change
	}{
		{"create an issue", changed, func(run int) change {
			return change{http.MethodPost, within + "/issues", map[string]any{
				"teamId": b.fixtures["teamId"], "title": "Measured " + strconv.Itoa(run),
			}}
		}},
		{"set a priority", changed, edit(map[string]any{"priority": "urgent"})},
		{"assign", changed, edit(map[string]any{"assigneeId": b.fixtures["accountId"]})},
		{"move to a state", changed, edit(map[string]any{"stateId": b.fixtures["stateId"]})},
		{"rename", changed, edit(map[string]any{"title": "Renamed while measuring"})},
		{"describe", changed, edit(map[string]any{"description": "Written while measuring."})},
		{"set a due date", changed, edit(map[string]any{"dueOn": "2030-01-01"})},
		{"reorder", changed, func(int) change {
			return change{http.MethodPatch, within + "/issues/" + next(), map[string]any{
				"expectedVersion": 1, "afterIssueId": next(),
			}}
		}},
		{"comment", changed, func(run int) change {
			return change{http.MethodPost, within + "/issues/" + next() + "/comments", map[string]any{
				"body": "Measured " + strconv.Itoa(run),
			}}
		}},
		{"follow", changed, func(int) change {
			return change{http.MethodPut, within + "/issues/" + next() + "/follow", map[string]any{"state": "following"}}
		}},
		{"label", changed, func(int) change {
			return change{http.MethodPut, within + "/issues/" + next() + "/labels", map[string]any{
				"expectedVersion": 1, "labelIds": []string{b.fixtures["labelId"]},
			}}
		}},
		{"archive", changed, func(int) change {
			return change{http.MethodPost, within + "/issues/" + next() + "/status", map[string]any{
				"expectedVersion": 1, "status": "archived",
			}}
		}},
		{"set many priorities", changedMany, bulk(map[string]any{"priority": "low"})},
		{"move many to a state", changedMany, bulk(map[string]any{"stateId": b.fixtures["stateId"]})},
		{"label many", changedMany, bulk(map[string]any{"addLabelId": b.fixtures["labelId"]})},
		{"archive many", changedMany, bulk(map[string]any{"status": "archived"})},
		{"read everything", changed, func(int) change {
			return change{http.MethodPost, within + "/notifications/read", nil}
		}},
	} {
		t.Run(entry.name, func(t *testing.T) {
			b.judge(t, func(run int) measurement {
				asked := entry.make(run)

				if asked.body == nil {
					return b.send(t, asked.method, asked.path, nil)
				}

				return b.send(t, asked.method, asked.path, asked.body)
			}, entry.allowed, timed, 0)
		})
	}
}

func (b *bench) spareIssues(t *testing.T, client *postgres.Client) []string {
	t.Helper()

	rows, err := client.QueryContext(t.Context(), `
SELECT id::text FROM workspace_issues
WHERE workspace_id = $1 AND team_id = $2 AND version = 1 AND parent_issue_id IS NULL
  AND status = 'active' AND triage_state IS NULL AND id <> $3
ORDER BY number DESC LIMIT $4`,
		b.fixtures["workspaceId"], b.fixtures["teamId"], b.fixtures["issueId"], spareIssueCount)
	if err != nil {
		t.Fatalf("finding issues to change failed: %v", err)
	}

	defer func() { _ = rows.Close() }()

	ids := make([]string, 0, spareIssueCount)

	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatalf("reading an issue to change failed: %v", err)
		}

		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil || len(ids) < spareIssueCount {
		t.Fatalf("found %d issues to change, want %d: %v", len(ids), spareIssueCount, err)
	}

	return ids
}

var larger = map[string]budget{
	"/workspaces/{workspaceId}/docs/outline": {elapsed: 50 * time.Millisecond, statements: 10, bytes: 320 << 10},
}

var queries = map[string]string{
	"/workspaces/{workspaceId}/search":                              "?q=billing",
	"/workspaces/{workspaceId}/issues/{issueId}/delegation/targets": "?agentAccountId={agentAccountId}",
	"/sso/sign-in": "?workspace={slug}",
}
