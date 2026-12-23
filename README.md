# go-clean-stack

A full-stack starter in Go, React and PostgreSQL where clean architecture is
checked by the tests, not only described in a document. If the domain imports
the database driver, or the UI calls `fetch` through the infrastructure layer,
the build fails.

It ships with one small feature, a task board, implemented through every layer
so there is a working example to copy.

## Run it

With Docker:

```bash
make up
```

Then open <http://localhost:3000>.

To develop with hot reload you need Go 1.27+, Node 24+ and Docker for the
database. Run `make db`, then `make api` and `make web` in separate terminals,
and open <http://localhost:5173>.

## Structure

```
backend/
  cmd/api/                 composition root: wires every layer
  internal/domain/         entities and business rules, standard library only
  internal/usecase/        application actions, and the ports they need
  internal/adapter/        httpapi (in) and postgres (out)
  internal/archtest/       the test that enforces the import rules
frontend/src/
  main.tsx                 composition root
  domain/                  types
  application/             board state and actions, no React
  infrastructure/          HTTP client
  ui/                      React components
```

Dependencies point inwards only. [docs/architecture.md](docs/architecture.md)
has the exact rules, the reasons for them, and the steps to add a feature.

## API

| Request | Body | Result |
| --- | --- | --- |
| `GET /api/tasks` | | The 100 newest tasks |
| `POST /api/tasks` | `{"title": "Write docs"}` | `201` and the task |
| `PATCH /api/tasks/{id}` | `{"status": "doing"}` | The task, or `409` if the workflow forbids the move |
| `GET /healthz` | | `200`, or `503` if the database is unreachable |

Errors look like `{"error": "task not found"}`.

## Configuration

| Variable | Default | |
| --- | --- | --- |
| `DATABASE_URL` | required | PostgreSQL connection string |
| `ADDR` | `:8080` | Address the API listens on |

The API applies pending migrations when it starts.

## Use it for your project

```bash
make rename MODULE=github.com/you/app/backend
```

Then replace the task feature with your own. There is no authentication: add it
before exposing the API to a network you do not trust.

## Test

`make check` runs formatting, vet, lint, the architecture rules, unit tests and
the frontend build. `make test-db` runs the PostgreSQL tests against `make db`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Report vulnerabilities as described in
[SECURITY.md](SECURITY.md). Licensed under [MIT](LICENSE).
