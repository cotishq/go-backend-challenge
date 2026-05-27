# Engineering Assessment (Go)

Welcome! This is a small full-stack project that shows a catalog of items stored in a JSON file.

The frontend is fully built and functional, and does not require any changes. Your task is to complete the Go backend so that it works seamlessly with the frontend.

The backend codebase has **intentional bugs** and **missing features** for you to work through.
You have **~1 hour**. Aim for clean, idiomatic Go — correctness and clarity matter more than covering everything.

---

## Project Structure

```
backend-go/
├── main.go                    # Server bootstrap, routing, graceful shutdown
├── go.mod / go.sum
├── Makefile
└── internal/
    ├── items/
    │   └── handler.go         # CRUD handlers for /api/items
    └── stats/
        └── handler.go         # GET /api/stats
frontend/
├── ...                        # Fully functional, unchanged
```

The shared data file lives at `./data/items.json` (relative to this directory).

---

## Quick Start

### Go backend

```bash
# Requires Go 1.22+
cd backend-go
go mod tidy
go run ./main.go          # starts on :4001

# or
make run
```

### Frontend (unchanged dev workflow)

```bash
cd frontend
npm install
npm start            # starts on :3000, proxies /api → :4001
```

---

## API Reference

| Method | Path            | Description                                                   |
| ------ | --------------- | ------------------------------------------------------------- |
| GET    | /api/items      | Paginated list. Supports `q`, `page`, `pageSize` query params |
| GET    | /api/items/{id} | Single item by ID                                             |
| POST   | /api/items      | Create a new item                                             |
| PUT    | /api/items/{id} | **Not implemented** — see Task 2                              |
| DELETE | /api/items/{id} | **Not implemented** — see Task 2                              |
| GET    | /api/stats      | `{ total, averagePrice }`                                     |

### Example item shape

```json
{ "id": 1, "name": "Laptop Pro", "category": "Electronics", "price": 2499 }
```

### GET /api/items — query parameters

| Param      | Default | Description                          |
| ---------- | ------- | ------------------------------------ |
| `q`        | `""`    | Case-insensitive substring on `name` |
| `page`     | `1`     | 1-based page number                  |
| `pageSize` | `50`    | Items per page (max 200)             |

---

## Your Tasks

### 🐛 Task 1 — Find & Fix 3 Bugs

The bugs are marked with `// BUG:` comments in the source. Read the comments carefully.

**Bug 1 — Race condition (`internal/items/handler.go` · `readData`)**

The cache read-check and cache write are not properly synchronised.
Under concurrent load (e.g. `go test -race`) this causes a data race.

- Find the exact lines where the lock is dropped too early / never held.
- Fix it so the cache is safe for concurrent reads and writes.

**Bug 2 — No input validation (`internal/items/handler.go` · `Create`)**

`POST /api/items` accepts any payload without checking it.
A blank `name` or a negative `price` silently persists to disk.

- Add validation and return `400 Bad Request` with a JSON error body when:
  - `name` is missing or blank (whitespace only counts as blank)
  - `price` is negative

**Bug 3 — Stats recomputed on every request (`internal/stats/handler.go` · `Get`)**

`GET /api/stats` reads and parses the entire JSON file on every call.
For a large dataset this is wasteful.

- Introduce an in-memory cache.
- Recompute only when `items.json` has been modified since the last computation.
- Hint: `os.Stat()` returns `FileInfo` which has a `ModTime()`.
- The cache must be safe for concurrent access.

---

### ✨ Task 2 — Implement 2 New Endpoints

Both handlers already exist in `internal/items/handler.go` and are registered in `main.go`.
They currently return `501 Not Implemented`. Replace the stub body with a real implementation.

**`PUT /api/items/{id}`**

- Decode the JSON request body into an `Item`.
- Apply the same validation rules as `POST`.
- Find the item by ID. Return `404` if not found.
- Update `name`, `category`, and `price`. The `id` must not change.
- Persist and return the updated item with `200 OK`.

**`DELETE /api/items/{id}`**

- Parse `{id}` from the path.
- Find the item. Return `404` if not found.
- Remove it, persist the updated list.
- Return `204 No Content` (no response body).

---

## Evaluation Criteria

| Area               | What we look for                                        |
| ------------------ | ------------------------------------------------------- |
| **Correctness**    | Bugs genuinely fixed; new endpoints behave as specified |
| **Concurrency**    | Proper mutex usage; no data races (`go test -race`)     |
| **Error handling** | Errors surfaced with appropriate HTTP status codes      |
| **Code clarity**   | Idiomatic Go; no unnecessary complexity                 |
| **Edge cases**     | Invalid IDs, empty body, boundary page values           |
| **Frontend Integration** | Frontend works correctly with the implemented backend APIs |
---

## Submission

Once completed, submit one of the following:

- **short video** recording your work.
- **Github Link** where your assessment result were pushed.

---
