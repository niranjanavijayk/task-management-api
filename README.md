# Task Management REST API

A Task Management REST API built with **Go** and **Gin**, using a layered architecture (Handler → Service → Repository, with a shared Model).

## Features

- CRUD for tasks: create, list, get by ID, update, delete
- Layered architecture with interfaces between layers
- JSON requests and responses, with input validation
- Correct status codes (`200`, `201`, `204`, `400`, `404`, `409`) and one consistent error format
- In-memory storage (data resets when the server restarts)

## Architecture

```
Client → Handler → Service → Repository → In-memory store
                (Model is shared by all layers)
```

| Layer | Folder | Responsibility |
|---|---|---|
| Handler | `internal/handler` | HTTP only: binds JSON, calls the service, returns status codes |
| Service | `internal/service` | Business logic and validation (default status, unique titles) |
| Repository | `internal/repository` | Stores and retrieves tasks |
| Model | `internal/model` | `Task` struct and `Status` type |

## Project Structure

```
task-management-api/
├── cmd/server/main.go          # Entry point
├── internal/
│   ├── apperr/                 # Shared domain errors
│   ├── model/                  # Task model
│   ├── repository/             # Interface + in-memory implementation
│   ├── service/                # Business logic (+ tests)
│   └── handler/                # Routes, handlers, error mapping (+ tests)
├── postman/                    # Postman collection
├── screenshots/                # Screenshots used below
├── go.mod
└── README.md
```

## Setup

**Prerequisite:** [Go](https://go.dev/dl/) 1.21+

```bash
git clone https://github.com/niranjanavijayk/task-management-api.git
cd task-management-api
go mod tidy
go run ./cmd/server
```

The API runs at `http://localhost:8080`. Run the tests with `go test ./... -v`.

## API Reference

Base URL: `http://localhost:8080/api/v1`

| Method | Endpoint | Description | Success |
|---|---|---|---|
| POST | `/tasks` | Create a task | 201 |
| GET | `/tasks` | Get all tasks | 200 |
| GET | `/tasks/:id` | Get a task by ID | 200 |
| PUT | `/tasks/:id` | Update a task | 200 |
| DELETE | `/tasks/:id` | Delete a task | 204 |

**Task fields:** `id`, `title` (required, unique, max 100), `description` (optional, max 500), `status` (`pending` or `completed`, default `pending`), `created_at` (UTC).

### Examples

**Create a task**

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"title": "Learn Gin", "description": "Finish the assessment"}'
```

```json
{
  "id": 1,
  "title": "Learn Gin",
  "description": "Finish the assessment",
  "status": "pending",
  "created_at": "2026-12-08T05:44:00Z"
}
```

**Update a task** (`title` and `status` are required)

```bash
curl -X PUT http://localhost:8080/api/v1/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"title": "Learn Gin", "description": "Finish the assessment", "status": "completed"}'
```

**Get all / get one / delete**

```bash
curl http://localhost:8080/api/v1/tasks
curl http://localhost:8080/api/v1/tasks/1
curl -X DELETE http://localhost:8080/api/v1/tasks/1
```

### Errors

All errors use the same format:

```json
{ "error": { "code": "TASK_NOT_FOUND", "message": "task not found" } }
```

| Status | Code | When |
|---|---|---|
| 400 | `VALIDATION_FAILED` / `INVALID_INPUT` / `INVALID_JSON` | Missing or invalid fields, bad ID, malformed JSON |
| 404 | `TASK_NOT_FOUND` | Task does not exist |
| 409 | `DUPLICATE_TITLE` | Title already used by another task |
| 500 | `INTERNAL_ERROR` | Unexpected error (details are only logged) |

## Testing

- **Automated:** `go test ./... -v` (service rules and every endpoint)
- **Postman:** import `postman/Task_Management_API.postman_collection.json` and run the requests. Restart the server before running the whole collection again.

## Screenshots

### Create task: 201 Created
![Create task](screenshots/02-create-task-201.png)

### Get all tasks: 200 OK
![Get all tasks](screenshots/03-get-all-tasks-200.png)

### Get task by ID: 200 OK
![Get task by ID](screenshots/04-get-task-by-id-200.png)

### Update task: 200 OK
![Update task](screenshots/05-update-task-200.png)

### Delete task: 204 No Content
![Delete task](screenshots/06-delete-task-204.png)

### Task not found: 404
![Task not found](screenshots/07-get-task-not-found-404.png)

### Invalid input: 400
![Validation error](screenshots/08-create-task-validation-400.png)

### Duplicate title: 409
![Duplicate title](screenshots/09-create-task-duplicate-409.png)

### Tests passing
![go test output](screenshots/10-go-test-pass.png)
