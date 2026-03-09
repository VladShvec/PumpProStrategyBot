CREATE TABLE IF NOT EXISTS users (
                                     id BIGSERIAL PRIMARY KEY,
                                     telegram_id BIGINT NOT NULL UNIQUE,
                                     username TEXT NOT NULL DEFAULT '',
                                     provider TEXT NULL,
                                     selected_pair TEXT NULL,
                                     created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );

CREATE INDEX IF NOT EXISTS idx_users_telegram_id ON users (telegram_id);