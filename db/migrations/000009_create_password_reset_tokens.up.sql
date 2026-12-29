CREATE TABLE password_reset_tokens (
    admin_id   bigint      PRIMARY KEY REFERENCES admin_users (id) ON DELETE CASCADE,
    token_hash text        NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL
);

ALTER TABLE admin_users ADD COLUMN password_changed_at timestamptz;
