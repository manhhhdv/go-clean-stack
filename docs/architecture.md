# Architecture

## Import rules

Backend, enforced by `backend/internal/archtest`:

| Layer | May import | Third-party modules |
| --- | --- | --- |
| `domain` | nothing else | no |
| `usecase` | `domain` | no |
| `adapter` | `domain`, `usecase`, but not another adapter | yes |
| `config` | nothing else | no |
| `cmd/api` | everything | yes |

Only adapters may import `net/http` or `database/sql`. Test files are exempt.

Frontend, enforced by `frontend/eslint.config.js`:

| Layer | May import | React |
| --- | --- | --- |
| `domain` | nothing else | no |
| `application` | `domain` | no |
| `infrastructure` | `domain`, `application` | no |
| `ui` | `domain`, `application` | yes |
| `main.tsx` | everything | yes |

A new backend layer fails the test until it has a rule there.

## Decisions

**The consumer owns the interface.** `usecase/tasks` declares `Repository`, and
`httpapi` declares `TaskService`. Each lists only what that package calls.

**Updates take a function.** `Repository.Update(ctx, id, fn)` loads the task,
runs the domain rule and saves, in one transaction with the row locked. With
separate `Get` and `Save` methods, two simultaneous requests could both pass a
rule that only one of them should.

**The server owns the workflow.** Each task in the API carries `nextStatuses`,
so the frontend shows valid moves without a second copy of the rules.

**Time and IDs are passed in.** `NewService` receives `newID` and `now`, which
makes the use cases deterministic in tests.

**SQL is written by hand, and migrations are a small runner.** Both keep the
dependency list short. The runner is forward-only and runs all pending files in
one transaction, so statements such as `CREATE INDEX CONCURRENTLY` do not work
in it. Switch to a dedicated tool if you need them.

## Add a feature

1. Put the entity and its rules in `internal/domain/<name>`, with tests.
2. Write the use cases in `internal/usecase/<name>s`. Declare the ports there
   and test with an in-memory implementation.
3. Add a numbered file to `internal/adapter/postgres/migrations`, and implement
   the port next to it. Never edit a migration that has been released.
4. Add the routes in `internal/adapter/httpapi`.
5. Wire it in `cmd/api/main.go`.
6. On the frontend, follow the same order: `domain`, `application`,
   `infrastructure`, `ui`, `main.tsx`.
