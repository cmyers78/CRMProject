# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

- Run server: `go run ./cmd/crm`. Listens on `127.0.0.1:3000` by default (localhost only); override with `-addr host:port`, e.g. `go run ./cmd/crm -addr 127.0.0.1:8080`. A non-loopback address logs a warning. Creates/uses `crm.db` in the current working directory.
- Test all: `go test ./...`
- Single test: `go test ./internal/handlers -run TestRetrieveAllCustomers -v`
- After adding dependencies: `go mod tidy`

## Architecture

Go REST API for customers (gorilla/mux + SQLite via `mattn/go-sqlite3`, which needs cgo). Module name is `CRMBackendProject`; imports look like `CRMBackendProject/internal/database`.

Layers, top to bottom:
- `cmd/crm/main.go` — `main` → `parseFlags` (the `-addr` flag; `listenAddr` is only its default) → `run` (opens the DB, starts the server; returns errors so deferred cleanup runs, since `log.Fatal` skips defers), `newRouter` (all route registration), `newServer` (`http.Server` with timeouts).
- `internal/handlers` — HTTP handlers. `Handlers` holds the `*sql.DB`, which is injected (no globals). Request/response helpers (`writeResponse`, `extractOne`, `writeStoreError`) live here.
- `internal/database` — `sqlite.go` (open, close, schema creation) and `customer_db.go` (CRUD functions that take `db *sql.DB` as an argument).
- `models` — the `Customer` struct and `Validate()`. Name is required, and at least one of email or phone is required.

Customer IDs are UUID strings generated in `InsertCustomer`, not by the client.

## Gotchas

- `ShowHomePage` resolves `static/static.html` relative to the **executable's directory** (`os.Executable()`), not the working directory. Under `go run` the executable is in a temp dir, so `/` won't find the file. To serve the page, build into the project root and run from there: `go build -o crmServer ./cmd/crm && ./crmServer` (`/crmServer` is git-ignored).
- Handler and database tests use in-memory SQLite (`:memory:`) with the real schema from `database.CreateTables`. An in-memory DB lives inside a single connection, so test helpers call `SetMaxOpenConns(1)` and the tests must not run in parallel.
- Error flow: the database layer returns sentinel errors (`database.ErrNotFound`, `database.ErrDuplicateEmail`); handlers map them in `writeStoreError` (404, 409, otherwise a generic 500 with the detail logged via `slog`). Every error response, from any handler, must be `{"error": "<message>"}` via `writeError`; `TestErrorResponses_ShareOneJSONShape` enforces this, so add a case there for any new error path. Keep new handlers going through it so internal error text never reaches a response body. `UpdateCustomer` and `DeleteCustomer` return `ErrNotFound` when no row matches (SQL itself doesn't treat that as an error), so don't add a separate existence check just to produce a 404 (the DELETE handler's lookup exists only to return the deleted record in the response).

## Working style

The owner is learning Go (and learning how to work with Claude Code) as the project goes. When working in this repo:
- Explain any Go concept the first time it appears (e.g. interfaces, generics, `context`, error wrapping, goroutines), briefly and in plain terms.
- When unsure about a change or which approach to take, ask first instead of deciding. (In a `/batch-work` run, all questions are asked up front in the interview; after the plan is approved, don't ask, take the conservative option and log it. See Batch mode below.)
- Add to this section as the owner finds what works well.
- Work in small steps and verify each one is clean (build, vet, gofmt, full tests) before starting the next. Write tests for each change and report what was added and why.
- After every bug fix, finish with a short summary of: the bug, the fix implemented, the blast radius (what else could be affected), and whether a new test should be added.

## Batch mode

Used with the `/batch-work` skill (interview, then action, then report). The skill defines the process; this section holds this project's authorization and gate.

**Authorization, granted for approved batch runs only** (outside a batch run, still ask before committing or pushing):
- Commit incrementally without asking: one signed commit per concern, dependencies first, each verified on its own staged snapshot.
- Push once at the end, to the current feature branch only. Never push to `main`, never force-push, never rewrite pushed history.
- If GPG signing fails, stop and report. Don't use `--no-gpg-sign` unless told to.

**Quality gate**, all must pass before every commit and before the push:
1. `gofmt -l .` prints nothing
2. `go build ./...`
3. `go vet ./...`
4. `go test -count=1 ./...`
5. Every new or changed behavior has a happy-path and an error-path test, and each new test was shown to fail against the old code.

**Verifying a commit:** export the staged snapshot and run the gate there: `T=$(mktemp -d) && git checkout-index -a --prefix="$T/" && (cd "$T" && <gate>)`. Don't use `git stash` (with staged deletions it deletes ignored files such as `.idea/` from disk).

**Stop and report instead of continuing:** the same gate step fails after two fix attempts; a step needs a destructive or irreversible action not in the approved plan; a task turns out to contradict the plan; signing or auth problems.

**Learning project:** in the final report, explain each new Go concept used (the owner reads the report, not the live run).
