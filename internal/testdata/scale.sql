BEGIN;

CREATE TEMP TABLE scale AS
SELECT
    current_setting('norn.issues')::int AS issues,
    current_setting('norn.workspace')::uuid AS ws,
    current_setting('norn.account')::uuid AS me,
    current_setting('norn.team')::uuid AS team,
    current_setting('norn.agent')::uuid AS agent;

INSERT INTO accounts (status, email, display_name, timezone, kind)
SELECT 'active', 'person' || g || '@scale.test', 'Person ' || g, 'Europe/Lisbon', 'person'
FROM generate_series(1, 400) g;

INSERT INTO workspace_memberships (workspace_id, account_id, role, source)
SELECT ws, a.id, 'member', 'manual' FROM scale, accounts a WHERE a.email LIKE 'person%@scale.test';

INSERT INTO workspace_teams (workspace_id, key, name)
SELECT ws, 'PT' || chr(64 + g), 'Team ' || g FROM scale, generate_series(1, 14) g;

INSERT INTO workspace_workflow_states (workspace_id, team_id, name, category, position, is_default, is_completion)
SELECT ws, t.id, s.name, s.category, s.position, s.is_default, s.is_completion
FROM scale
JOIN workspace_teams t ON t.workspace_id = ws AND t.id <> team
JOIN workspace_workflow_states s ON s.team_id = team;

INSERT INTO workspace_issue_numbers (team_id, next_number)
SELECT t.id, 1 FROM scale JOIN workspace_teams t ON t.workspace_id = ws ON CONFLICT DO NOTHING;

INSERT INTO workspace_team_members (workspace_id, team_id, account_id)
SELECT ws, t.id, m.account_id
FROM scale
JOIN workspace_teams t ON t.workspace_id = ws
JOIN workspace_memberships m ON m.workspace_id = ws
WHERE m.account_id = me OR hashtext(t.id::text || m.account_id::text) % 3 = 0
ON CONFLICT DO NOTHING;

INSERT INTO workspace_labels (workspace_id, name, color)
SELECT ws, 'label-' || g, 'blue' FROM scale, generate_series(1, 80) g;

INSERT INTO workspace_projects (workspace_id, slug, name, lead_account_id, description)
SELECT ws, 'project-' || g, 'Project ' || g, me, repeat('What the project is for and how it ends. ', 20)
FROM scale, generate_series(1, 120) g;

INSERT INTO workspace_cycles (workspace_id, team_id, number, starts_on, ends_on)
SELECT ws, t.id, 1000 + g, current_date - g * 14, current_date - g * 14 + 13
FROM scale JOIN workspace_teams t ON t.workspace_id = ws CROSS JOIN generate_series(0, 25) g;

CREATE TEMP TABLE people AS
SELECT row_number() OVER (ORDER BY account_id) AS n, account_id
FROM scale JOIN workspace_memberships ON workspace_id = ws
JOIN accounts a ON a.id = account_id AND a.kind = 'person';
CREATE TEMP TABLE teams AS
SELECT row_number() OVER (ORDER BY key) AS n, id, key FROM scale JOIN workspace_teams ON workspace_id = ws;
CREATE TEMP TABLE states AS
SELECT team_id, row_number() OVER (PARTITION BY team_id ORDER BY position) - 1 AS n,
    count(*) OVER (PARTITION BY team_id) AS total, id, category
FROM scale JOIN workspace_workflow_states ON workspace_id = ws;
CREATE TEMP TABLE projects AS
SELECT row_number() OVER (ORDER BY slug) AS n, id FROM scale JOIN workspace_projects ON workspace_id = ws;
CREATE TEMP TABLE cycles AS
SELECT team_id, row_number() OVER (PARTITION BY team_id ORDER BY number) AS n, id
FROM scale JOIN workspace_cycles ON workspace_id = ws;
CREATE TEMP TABLE labels AS
SELECT row_number() OVER (ORDER BY name) AS n, id FROM scale JOIN workspace_labels ON workspace_id = ws;

INSERT INTO workspace_issues (
    workspace_id, team_id, number, title, description, created_by_account_id, created_at, updated_at,
    state_id, reference_key, priority, assignee_account_id, estimate, due_on, completed_at, cycle_id,
    project_id, rank
)
SELECT ws, t.id, 100000 + g,
    (ARRAY['Fix', 'Add', 'Investigate', 'Refactor', 'Improve', 'Remove', 'Document', 'Ship'])[1 + g % 8] || ' '
        || (ARRAY['login flow', 'billing sync', 'export job', 'search ranking', 'webhook retries', 'sidebar layout',
            'editor paste', 'cycle rollover', 'label picker', 'audit trail'])[1 + (g / 8) % 10] || ' #' || g,
    repeat('Details about the work to be done, with enough words to look like a real description. ', 1 + g % 12),
    author.account_id, now() - g * interval '1 minute', now() - g * interval '20 seconds',
    s.id, t.key,
    (ARRAY['none', 'low', 'medium', 'high', 'urgent'])[1 + g % 5],
    CASE WHEN g % 7 = 0 THEN NULL WHEN g % 5 = 0 THEN me ELSE assignee.account_id END,
    CASE WHEN g % 3 = 0 THEN 1 + g % 8 END,
    CASE WHEN g % 4 = 0 THEN current_date + (g % 90 - 30) END,
    CASE WHEN s.category IN ('complete', 'abandoned') THEN now() - g * interval '20 seconds' END,
    CASE WHEN g % 3 = 0 AND g <= 3 * 26 * 100 THEN c.id END,
    CASE WHEN g % 2 = 0 THEN p.id END,
    'p' || lpad(to_hex(g), 8, '0')
FROM scale
CROSS JOIN generate_series(1, issues) g
JOIN teams t ON CASE WHEN g % 3 = 0 THEN t.id = team ELSE t.n = 1 + g % 15 END
JOIN states s ON s.team_id = t.id AND s.n = (g % 17) % s.total
JOIN people author ON author.n = 1 + g % 400
JOIN people assignee ON assignee.n = 1 + (g * 7) % 400
JOIN cycles c ON c.team_id = t.id AND c.n = 1 + g % 26
JOIN projects p ON p.n = 1 + g % 120;

UPDATE workspace_issue_numbers SET next_number = 900000 WHERE team_id IN (SELECT id FROM teams);

CREATE TEMP TABLE issues AS
SELECT row_number() OVER (ORDER BY number) AS n, id, team_id, created_at, created_by_account_id
FROM scale JOIN workspace_issues ON workspace_id = ws AND number > 100000;
CREATE INDEX ON issues (n);
ANALYZE issues;

INSERT INTO workspace_issue_labels (workspace_id, issue_id, label_id)
SELECT ws, i.id, l.id FROM scale, issues i JOIN labels l ON l.n = 1 + i.n % 80 WHERE i.n % 2 = 0
UNION
SELECT ws, i.id, l.id FROM scale, issues i JOIN labels l ON l.n = 1 + (i.n + 17) % 80 WHERE i.n % 5 = 0;

INSERT INTO workspace_issue_followers (issue_id, workspace_id, account_id)
SELECT i.id, ws, p.account_id FROM scale, issues i JOIN people p ON p.n = 1 + i.n % 400
UNION
SELECT i.id, ws, me FROM scale, issues i WHERE i.n % 4 = 0;

INSERT INTO workspace_activity (id, workspace_id, issue_id, actor_account_id, kind, created_at, operation_id, actor_kind)
SELECT x.id, ws, x.issue_id, x.author, 'created', x.created_at, x.id, 'user'
FROM scale, (
    SELECT gen_random_uuid() AS id, id AS issue_id, created_by_account_id AS author, created_at FROM issues OFFSET 0
) x;

INSERT INTO workspace_activity (
    id, workspace_id, issue_id, actor_account_id, kind, field, from_value, to_value, created_at, operation_id, actor_kind
)
SELECT x.id, ws, x.issue_id, x.author, 'property_changed', 'priority', 'none', 'high', x.at, x.id, 'user'
FROM scale, (
    SELECT gen_random_uuid() AS id, i.id AS issue_id, p.account_id AS author, i.created_at + k * interval '1 hour' AS at
    FROM issues i CROSS JOIN generate_series(1, 4) k JOIN people p ON p.n = 1 + (i.n + k) % 400 OFFSET 0
) x;

INSERT INTO workspace_issue_comments (workspace_id, issue_id, author_account_id, body, created_at)
SELECT ws, i.id, p.account_id, 'Comment ' || k || ' with a realistic amount of text. ' || repeat('More context. ', k % 6),
    i.created_at + k * interval '1 hour'
FROM scale, issues i CROSS JOIN generate_series(1, 3) k JOIN people p ON p.n = 1 + (i.n + k) % 400
WHERE i.n % 2 = 0;

INSERT INTO workspace_issue_comments (workspace_id, issue_id, author_account_id, body, created_at)
SELECT ws, i.id, p.account_id, 'Busy thread comment ' || k || '. ' || repeat('Long discussion text. ', 10),
    now() - k * interval '1 minute'
FROM scale, issues i CROSS JOIN generate_series(1, 2000) k JOIN people p ON p.n = 1 + k % 400
WHERE i.n = 1;

WITH happened AS (
    INSERT INTO workspace_notification_events (
        workspace_id, subject_kind, subject_id, issue_id, kind, actor_kind, target_account_id, fanned_out_at, created_at
    )
    SELECT ws, 'issue', i.id, i.id, CASE WHEN i.n % 2 = 0 THEN 'assigned' ELSE 'state_changed' END, 'user', me,
        now(), now() - i.n * interval '1 minute'
    FROM scale, issues i WHERE i.n <= issues / 3
    RETURNING id, subject_id, created_at, kind
), delivered AS (
    INSERT INTO workspace_notification_deliveries (event_id, account_id, workspace_id, reason, inbox, email, created_at)
    SELECT id, me, ws, CASE WHEN kind = 'assigned' THEN 'assigned' ELSE 'following' END, true, false, created_at
    FROM scale, happened
)
INSERT INTO workspace_notification_threads (workspace_id, account_id, subject_kind, subject_id, last_event_at, unread)
SELECT ws, me, 'issue', subject_id, created_at, true FROM scale, happened;

INSERT INTO audit_events (
    occurred_at, workspace_id, workspace_name, action, outcome, actor_account_id, actor_kind, actor_name, auth_method,
    source_ip, user_agent, resource_kind, resource_id, resource_name, detail
)
SELECT now() - g * interval '1 second', ws, 'Northwind',
    (ARRAY['session.signed_in', 'issue.updated', 'issue.created', 'member.invited', 'token.created'])[1 + g % 5],
    CASE WHEN g % 20 = 0 THEN 'failed' ELSE 'succeeded' END, me, 'user', 'Scale', 'password', '192.0.2.10', 'scale',
    (ARRAY['session', 'issue', 'issue', 'membership', 'api_token'])[1 + g % 5], gen_random_uuid(), 'resource ' || g, '{}'
FROM scale, generate_series(1, issues * 2) g;

INSERT INTO workspace_docs (workspace_id, title, content, markdown, visibility, author_account_id)
SELECT ws, 'Doc ' || g,
    '{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Body"}]}]}',
    repeat('A paragraph of documentation text about how the system works. ', 40), 'workspace', me
FROM scale, generate_series(1, issues / 40) g;

WITH delegated AS (
    INSERT INTO workspace_issue_delegations (workspace_id, issue_id, agent_id)
    SELECT ws, i.id, agent FROM scale, issues i WHERE i.n <= 500 RETURNING id, issue_id
)
INSERT INTO workspace_executions (id, workspace_id, issue_id, delegation_id, agent_id, attempt, state, finished_at)
SELECT 'exec-' || upper(replace(d.id::text, '-', '')), ws, d.issue_id, d.id, agent, 1, 'completed', now()
FROM scale, delegated d;

INSERT INTO workspace_execution_artifacts (execution_id, workspace_id, name, content_type, bytes, digest, object_key)
SELECT e.id, ws, 'log-' || g || '.txt', 'text/plain', 10, md5(e.id || g), 'scale/' || e.id || '/' || g
FROM scale JOIN workspace_executions e ON e.workspace_id = ws CROSS JOIN generate_series(1, 3) g;

INSERT INTO workspace_issue_attachments (workspace_id, issue_id, object_key, file_name, content_type, size_bytes)
SELECT ws, i.id, 'scale/' || i.id, 'shot.png', 'image/png', 10 FROM scale, issues i WHERE i.n <= 100;

COMMIT;

VACUUM ANALYZE;
