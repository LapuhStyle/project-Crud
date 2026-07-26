CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(20) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE task_type (
    task_type_id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE status_type (
    status_type_id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE tasks (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGSERIAL NOT NULL REFERENCES users(id),
    type_id BIGINT NOT NULL REFERENCES task_type(task_type_id),
    payload JSONB,
    status_id BIGINT NOT NULL REFERENCES status_type(status_type_id),
    result TEXT,
    errorTask TEXT,
    attempts INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP
);

CREATE INDEX idx_tasks_user_id ON tasks(user_id);

CREATE INDEX idx_tasks_type ON tasks(type_id);

CREATE INDEX idx_tasks_created_at ON tasks(created_at);


INSERT INTO task_type (name)
VALUES
    ('uppercase'),
    ('reverse_text'),
    ('count_words')
ON CONFLICT (name) DO NOTHING;

INSERT INTO status_type (name)
VALUES
    ('pending'),
    ('processing'),
    ('done'),
    ('failed')
ON CONFLICT (name) DO NOTHING;