-- yod-auth tables. Names carry a prefix so they sit beside the product's own tables.

CREATE TABLE yodauth_subjects (
    id                text PRIMARY KEY,
    email             text UNIQUE,
    email_verified_at timestamptz,
    created_at        timestamptz NOT NULL,
    disabled_at       timestamptz
);

CREATE TABLE yodauth_external (
    issuer     text NOT NULL,
    sub        text NOT NULL,
    subject_id text NOT NULL REFERENCES yodauth_subjects (id) ON DELETE CASCADE,
    PRIMARY KEY (issuer, sub)
);
CREATE INDEX yodauth_external_subject ON yodauth_external (subject_id);

-- Sessions and passwords reference subjects only by convention: Identities.Delete removes them
-- explicitly, and the store contract allows rows for subjects kept elsewhere.
CREATE TABLE yodauth_sessions (
    hash             bytea PRIMARY KEY,
    id               text NOT NULL UNIQUE,
    subject_id       text NOT NULL,
    method           text NOT NULL,
    transport        text NOT NULL,
    created_at       timestamptz NOT NULL,
    authenticated_at timestamptz,
    last_seen_at     timestamptz NOT NULL,
    user_agent       text NOT NULL DEFAULT ''
);
CREATE INDEX yodauth_sessions_subject ON yodauth_sessions (subject_id);

CREATE TABLE yodauth_passwords (
    subject_id text PRIMARY KEY,
    phc        text NOT NULL
);

-- Correctness never depends on deleting expired rows: every statement checks expires_at.
-- Sweep reclaims the space.
CREATE TABLE yodauth_ephemeral (
    key        text PRIMARY KEY,
    value      bytea NOT NULL DEFAULT '',
    counter    bigint NOT NULL DEFAULT 0,
    expires_at timestamptz NOT NULL
);
CREATE INDEX yodauth_ephemeral_expires ON yodauth_ephemeral (expires_at);

CREATE TABLE yodauth_limits (
    key          text PRIMARY KEY,
    window_start timestamptz NOT NULL,
    window_end   timestamptz NOT NULL,
    count        integer NOT NULL
);
CREATE INDEX yodauth_limits_end ON yodauth_limits (window_end);
