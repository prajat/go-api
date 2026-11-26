````markdown
# GO API Service

A simple Go-based HTTP API server using `chi` for routing and `logrus` for logging.

## Overview

This project starts an HTTP server on `localhost:8080` and delegates route registration to `internal/handlers`.

## Features

- Lightweight HTTP server built with Go
- Uses `chi` for routing
- Centralised route setup via `internal/handlers`
- Structured error logging with `logrus`

## Requirements

- Go 1.x
- Dependencies:
  - `github.com/go-chi/chi`
  - `github.com/sirupsen/logrus`

## Installation

```bash
git clone <repo-url>
cd <repo-name>
go mod tidy
```
````

## Running the server

```bash
go run main.go
```

The server starts at:

```text
http://localhost:8080
```

## How it works

- `main()` enables caller reporting in `logrus`
- `chi.NewRouter()` creates the router
- `handlers.Handler(r)` registers routes
- `http.ListenAndServe("localhost:8080", r)` starts the server
- Any startup error is logged with `log.Error(...)`

## Project structure

```text
.
├── main.go
└── internal
    └── handlers
```

## Notes

- The server currently binds only to `localhost`
- To expose it externally, change the listen address to `:8080`
- The actual endpoints depend on the implementation inside `internal/handlers`

```

```
