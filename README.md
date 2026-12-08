# CRM Backend Project - Go - Udacity

## Overview
A small REST API for managing customers, built with Go, [gorilla/mux](https://github.com/gorilla/mux) and SQLite. Use Postman, RapidAPI, `curl`, or a similar tool to list, add, update, delete, and look up customers.

## How to run
From the project root:

```
go run ./cmd/crm
```

The server listens on `http://127.0.0.1:3000` (this machine only) and stores data in `crm.db` in the directory you run it from. To use another address:

```
go run ./cmd/crm -addr 127.0.0.1:8080
```

Passing an address that isn't localhost (e.g. `0.0.0.0:3000`) makes the API reachable from other machines and logs a warning.

To run the tests: `go test ./...`

## Endpoints
| Method | Path | Description |
|---|---|---|
| GET | `/customers` | List all customers |
| GET | `/customers/{id}` | Get one customer |
| POST | `/customers` | Create a customer from a JSON body |
| PUT | `/customers/{id}` | Replace a customer (the `{id}` in the URL decides which one) |
| DELETE | `/customers/{id}` | Delete a customer and return it |
| GET | `/` | Static info page (needs the `static/` folder next to the built binary, so it isn't served by `go run`; build with `go build -o crmServer ./cmd/crm` in the project root) |

Example body for `POST` / `PUT`:

```json
{"name":"Hank Hill","role":"Assistant Manager - Propane & Propane accessories","email":"hank.hill@nosuchco.com","phone":"765-678-2342","contacted":true}
```

`PUT` replaces the whole record, so fields you leave out are cleared; send every field you want to keep.

Rules: `name` is required, and at least one of `email` or `phone` is required. Emails must be unique.

## Responses
| Status | Meaning |
|---|---|
| 200 | OK (GET, PUT, DELETE) |
| 201 | Customer created (POST) |
| 400 | Failed validation |
| 404 | No customer with that ID |
| 409 | A customer with that email already exists |
| 422 | Body wasn't valid JSON |
| 500 | Unexpected server error |

Every error response has the same JSON body, e.g. `{"error": "customer not found"}` or `{"error": "name is required and cannot be empty"}`.
