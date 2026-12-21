-- Providers' tokens the library must keep (Apple's refresh token), sealed by the product's key.
CREATE TABLE yodauth_external_tokens (
    subject_id text NOT NULL REFERENCES yodauth_subjects (id) ON DELETE CASCADE,
    issuer     text NOT NULL,
    sealed     bytea NOT NULL,
    PRIMARY KEY (subject_id, issuer)
);
