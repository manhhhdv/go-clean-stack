# go-clean-stack

Go API in `backend/`, React app in `frontend/`, PostgreSQL. Read
`docs/architecture.md` before adding a feature or moving code between layers.

- `make check` must pass before a change is done.
- After changing `internal/adapter/postgres`, also run `make db && make test-db`.
  Without `TEST_DATABASE_URL` those tests are skipped, not passed.
- If an import rule fails, move the code to the right layer. Do not loosen the
  rule in `archtest` or `eslint.config.js`.
- Business rules live in `internal/domain` only. The frontend gets valid moves
  from `nextStatuses`.
- Add a new migration file instead of editing an existing one.
- Ask before adding a dependency.
