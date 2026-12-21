-- Assistants' grants (mcpoauth) and their tokens. Grants stay after revocation, so the product
-- can show what was connected and when it was cut off; deleting the subject removes them.

CREATE TABLE yodauth_grants (
    id             text PRIMARY KEY,
    subject_id     text NOT NULL REFERENCES yodauth_subjects (id) ON DELETE CASCADE,
    client_id      text NOT NULL,
    resource       text NOT NULL,
    scopes         text[] NOT NULL,
    created_at     timestamptz NOT NULL,
    last_used_at   timestamptz NOT NULL,
    revoked_at     timestamptz,
    revoked_reason text NOT NULL DEFAULT ''
);
CREATE INDEX yodauth_grants_subject ON yodauth_grants (subject_id);

-- Access and refresh tokens. A used refresh token keeps its row until it expires, with the
-- sealed answer for a retry within the grace window and the time that tells a retry from a
-- replay.
CREATE TABLE yodauth_oauth_tokens (
    hash       bytea PRIMARY KEY,
    grant_id   text NOT NULL REFERENCES yodauth_grants (id) ON DELETE CASCADE,
    refresh    boolean NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at    timestamptz,
    sealed     bytea
);
CREATE INDEX yodauth_oauth_tokens_grant ON yodauth_oauth_tokens (grant_id);
CREATE INDEX yodauth_oauth_tokens_expires ON yodauth_oauth_tokens (expires_at);
