-- +goose Up
CREATE TYPE user_role AS ENUM ('USER', 'ADMIN');

CREATE TABLE IF NOT EXISTS users (
    id uuid DEFAULT uuidv4() PRIMARY KEY,
    role user_role NOT NULL,
    full_name TEXT,
    email TEXT NOT NULL UNIQUE,
    phone TEXT NOT NULL,
    password_hash TEXT NOT NULL,

    is_active BOOLEAN DEFAULT TRUE,
    last_online_at TIMESTAMPTZ DEFAULT now(),

    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at     TIMESTAMPTZ
);

SELECT manage_updated_at('users');

-- +goose Down
DROP TRIGGER IF EXISTS set_updated_at ON users;
DROP TABLE IF EXISTS users;
