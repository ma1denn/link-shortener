# Link Shortener

A small URL shortening service written in Go using only the standard library.

## Features

- HTTP API for creating and resolving short links.
- Random, URL-safe 8-character codes with collision retries.
- Concurrent-safe in-memory storage with `sync.RWMutex`.
- Handler → Service → Repository architecture.

## Quick start

Requires Go 1.27 or newer.

```sh
go run ./cmd/server
```

Create a short link:

```sh
curl -X POST http://127.0.0.1:8080/api/links \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://example.com"}'
```

Open `http://127.0.0.1:8080/YOUR_CODE` with the returned code to redirect to the original URL. Unknown codes return HTTP 404. `GET /health` checks server availability.

Run tests with `go test ./...`.

Currently a local learning project: links are lost on restart. PostgreSQL, URL validation, and Docker are planned.
