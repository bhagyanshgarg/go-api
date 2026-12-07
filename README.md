# go-api

A small standard-library HTTP server.

## Setup

```bash
git clone https://github.com/bhagyanshgarg/go-api.git && cd go-api
go vet ./...
go test ./...
go run .          # listens on :8080
```

## Endpoints

| Request | Response |
|---|---|
| `GET /ping` | `200 {"message":"pong"}` |
| `POST /echo` | Echoes the JSON object sent; `400` for invalid JSON; `413` over 1 MB |
| other methods on these paths | `405` |

```bash
curl localhost:8080/ping
curl -X POST -d '{"hello":"world"}' localhost:8080/echo
curl -X POST -d 'oops' localhost:8080/echo   # 400
curl localhost:8080/echo                      # 405
```

Every request is logged as `METHOD /path duration`.
