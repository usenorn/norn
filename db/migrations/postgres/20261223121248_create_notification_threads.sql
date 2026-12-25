-- +goose Up
CREATE TABLE workspace_notification_threads (
    workspace_id  uuid        NOT NULL,
    account_id    uuid        NOT NULL,
    subject_kind  text        NOT NULL,
    subject_id    uuid        NOT NULL,
    last_event_at timestamptz NOT NULL,
    unread        boolean     NOT NULL DEFAULT true,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT workspace_notification_threads_pkey
        PRIMARY KEY (workspace_id, account_id, subject_kind, subject_id),
    CONSTRAINT workspace_notification_threads_subject_kind_check
        CHECK (subject_kind IN ('issue', 'project', 'team', 'memory')),
    CONSTRAINT workspace_notification_threads_membership_fkey
        FOREIGN KEY (workspace_id, account_id)
        REFERENCES workspace_memberships (workspace_id, account_id) ON DELETE CASCADE
);

CREATE INDEX workspace_notification_threads_recent_idx
    ON workspace_notification_threads (workspace_id, account_id, last_event_at DESC, subject_id DESC);

CREATE INDEX workspace_notification_threads_unread_idx
    ON workspace_notification_threads (workspace_id, account_id, last_event_at DESC, subject_id DESC)
    WHERE unread;

INSERT INTO workspace_notification_threads (
    workspace_id, account_id, subject_kind, subject_id, last_event_at, unread
)
SELECT d.workspace_id, d.account_id, e.subject_kind, e.subject_id, max(e.created_at),
       max(r.read_through) IS NULL OR max(e.created_at) > max(r.read_through)
FROM workspace_notification_deliveries d
JOIN workspace_notification_events e ON e.id = d.event_id
LEFT JOIN workspace_notification_reads r
    ON r.workspace_id = d.workspace_id
   AND r.account_id = d.account_id
   AND r.subject_kind = e.subject_kind
   AND r.subject_id = e.subject_id
WHERE d.inbox
GROUP BY d.workspace_id, d.account_id, e.subject_kind, e.subject_id;

-- +goose Down
DROP TABLE workspace_notification_threads;
