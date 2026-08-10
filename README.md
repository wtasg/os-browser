# os-browser

A Linux/Ubuntu desktop-style web application: a **read-only browser** for the current user's filesystem, with a Go backend and SolidJS frontend.

## Status

Repository scaffold in progress. See `plans/` for the step-by-step build plan.

## Prerequisites

- Go 1.26+
- Node.js (npm)
- PostgreSQL running with database `os_browser` and user `osbrowser1user` already created

## Setup

```bash
cp .env.example .env
npm install
```

## Development

```bash
# Backend
go run ./src/server/cmd/server   # http://localhost:25001

# Frontend
npm run dev                        # http://localhost:25002
```

## Testing

```bash
go test ./src/server/...
```
