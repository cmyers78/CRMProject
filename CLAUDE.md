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

- `ShowHomePage` resolves `static/static.html` relative to the **executable's directory** (`os.Executable()`), not the working directory. Under `go run` the executable is in a temp dir, so `/` won't find the file. Build the binary into the project root (as the checked-in `crmServer` binary is) to serve the page.
- Handler and database tests use in-memory SQLite (`:memory:`) with the real schema from `database.CreateTables`. An in-memory DB lives inside a single connection, so test helpers call `SetMaxOpenConns(1)` and the tests must not run in parallel.
- Error flow: the database layer returns sentinel errors (`database.ErrNotFound`, `database.ErrDuplicateEmail`); handlers map them in `writeStoreError` (404, 409, otherwise a generic 500 with the detail logged via `slog`). Every error response, from any handler, must be `{"error": "<message>"}` via `writeError`; `TestErrorResponses_ShareOneJSONShape` enforces this, so add a case there for any new error path. Keep new handlers going through it so internal error text never reaches a response body. `UpdateCustomer` and `DeleteCustomer` return `ErrNotFound` when no row matches (SQL itself doesn't treat that as an error), so don't add a separate existence check just to produce a 404 (the DELETE handler's lookup exists only to return the deleted record in the response).
- The `crmServer` binary is tracked in git and there is no `.gitignore` (`crm.db` and `.idea/` aren't ignored either).

## Working style

The owner is learning Go (and learning how to work with Claude Code) as the project goes. When working in this repo:
- Explain any Go concept the first time it appears (e.g. interfaces, generics, `context`, error wrapping, goroutines), briefly and in plain terms.
- When unsure about a change or which approach to take, ask first instead of deciding.
- Add to this section as the owner finds what works well.
- Work in small steps and verify each one is clean (build, vet, gofmt, full tests) before starting the next. Write tests for each change and report what was added and why.
- After every bug fix, finish with a short summary of: the bug, the fix implemented, the blast radius (what else could be affected), and whether a new test should be added.
