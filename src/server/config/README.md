# Server Configuration Package (`src/server/config/`)

This package handles environment variable parsing and configuration struct loading (`config.go`).

---

## Configuration Parser (`config.go`)

- **`LoadConfig()`**: Loads configuration parameters from `.env` or system environment variables.
- **Configured Variables**:
  - `DATABASE_HOST` (default: `localhost`)
  - `DATABASE_PORT` (default: `5432`)
  - `DATABASE_NAME` (default: `os_browser`)
  - `DATABASE_USER` (default: `osbrowser1user`)
  - `DATABASE_PASSWORD` (default: `osbrowser1password`)
  - `SERVER_HOST` (default: `127.0.0.1`)
  - `SERVER_PORT` (default: `25001`)
  - `CLIENT_HOST` (default: `127.0.0.1`)
  - `CLIENT_PORT` (default: `25002`)
  - `FILESYSTEM_ROOT` (default: `os.UserHomeDir()`)
