CREATE TABLE tasks (
    id         uuid PRIMARY KEY,
    title      text NOT NULL CHECK (char_length(title) BETWEEN 1 AND 200),
    status     text NOT NULL CHECK (status IN ('todo', 'doing', 'done')),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE INDEX tasks_newest_first ON tasks (created_at DESC, id);
