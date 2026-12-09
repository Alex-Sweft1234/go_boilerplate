CREATE TABLE revoked_tokens (
    signature VARCHAR PRIMARY KEY,
    expires_at TIMESTAMPTZ NOT NULL
);
