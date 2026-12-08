# todo-api-go

A small REST API for a to-do list, written in Go with only the standard library. You can create, read, update, filter and delete tasks over HTTP. Data is kept in memory and saved to a JSON file when the server stops.

## What it does

| Request | What it does |
| --- | --- |
| `POST /todos` with `{"title":"..."}` | create a task (201) |
| `GET /todos` | list tasks, or `?done=true` / `?done=false` to filter |
| `GET /todos/{id}` | get one task |
| `PATCH /todos/{id}` with `{"title":"...","done":true}` | change the title and/or done flag (both optional) |
| `DELETE /todos/{id}` | delete a task (204) |

Bad input gets a clear status: 400 for an empty or too long title, bad JSON or unknown fields, 404 for a missing task, 405 for a wrong method.

## How it works

- `store` holds the tasks in a map protected by a read/write lock, so many requests can run at once. IDs are never reused.
- `Save` writes a temporary file and renames it, so a crash cannot leave a half written file. `Load` reads it back on start.
- `server` maps URLs and methods to store calls and turns store errors into HTTP status codes. Request bodies are size limited and unknown JSON fields are rejected.
- `cmd/todoapi` starts the server and, on Ctrl+C, shuts it down cleanly and saves the data.

## Key files

| File | Purpose |
| --- | --- |
| `store/store.go` | tasks, validation, save and load |
| `server/server.go` | HTTP handlers |
| `cmd/todoapi/main.go` | start up and graceful shutdown |
| `store/store_test.go`, `server/server_test.go` | tests (run with the race detector) |

## How to run

```bash
go test -race ./...
go run ./cmd/todoapi -addr :8080 -data todos.json

curl -XPOST localhost:8080/todos -d '{"title":"learn go"}'
curl -XPATCH localhost:8080/todos/1 -d '{"done":true}'
curl "localhost:8080/todos?done=true"
```

## What I learned

- A `sync.RWMutex` is enough to make a shared map safe, and `go test -race` proves it.
- Pointers (`*bool`, `*string`) let a PATCH tell "not sent" from "set to false".
- `httptest` lets you test handlers without opening a network port.
- Write to a temp file then rename for safe saves.

## AI assistance

This project was planned, written and tested with an AI assistant working on behalf of the repository owner. The code was checked with `go vet` and `go test -race`, and run live with curl before upload.
