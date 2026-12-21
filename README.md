# Midenscan Golang Backend

A Go-based GraphQL API service for Midenscan. It exposes a GraphQL endpoint backed by a PostgreSQL database and includes health checks and a separate metrics server.

## Overview
- Language: Go 1.26
- API: GraphQL (gqlgen)
- Database: PostgreSQL
- Metrics: Separate metrics server (address configurable via `METRICS_ADDRESS`)
- Entrypoint: `cmd/main.go`
- HTTP routes:
  - `GET /health` - basic health check
  - `POST /graphql` - GraphQL endpoint
  - `GET /playground` - GraphQL Playground (enabled by `SERVER_PLAYGROUND_ENABLED=true`)

## Requirements
- Go 1.26+
- PostgreSQL 14+ (Docker Compose provides Postgres 17 image for local dev)
- Make (recommended; used by Dockerfile and CI)
- Docker (optional, for containerized builds)

## Quick Start (Local)
1. Start PostgreSQL locally:
   - Option A (Make):
     ```bash
     make docker-up
     ```
   - Option B (Docker Compose):
     ```bash
     docker compose up -d postgres    # or: docker-compose up -d postgres
     ```
   This starts Postgres on host port `54137` with db/user/password `midenscan`/`midenscan`/`midenscan_password`.

2. Copy and adjust environment variables:
   ```bash
   cp .env.example .env
   # edit .env as needed (at minimum set DB_CONN)
   ```

3. Run the API:
   - With Make (recommended):
     ```bash
     make run             # builds to ./bin/midenscan-backend and runs it
     ```
   - Or with Go directly:
     ```bash
     go run ./cmd
     # Or build and run:
     go build -o midenscan-backend ./cmd && ./midenscan-backend
     ```

4. Access:
   - GraphQL: `http://localhost:${SERVER_PORT:-8080}/graphql`
   - Health: `http://localhost:${SERVER_PORT:-8080}/health`
   - Playground (if enabled): `http://localhost:${SERVER_PORT:-8080}/playground`

## Quick Start (Docker)
The Dockerfile builds the binary using `make build` and then copies `bin/midenscan-backend` into a scratch image.

Build and run:
```bash
docker build -t midenscan-backend .
# If database is on host, adjust connection string host to host.docker.internal
docker run --rm \
  -p 8080:8080 \
  -e DB_CONN="postgres://midenscan:midenscan_password@host.docker.internal:54137/midenscan" \
  --name midenscan-backend midenscan-backend
```

## Environment Variables
The application loads environment variables (via `godotenv/autoload` supports `.env` in dev). Only `DB_CONN` is required; the rest have defaults.

Required:
- `DB_CONN` (string) - PostgreSQL connection string, e.g. `postgres://user:pass@localhost:54137/dbname`.

Server:
- `SERVER_PORT` (int, default: `8080`) - HTTP server port
- `SERVER_PLAYGROUND_ENABLED` (bool, default: `false`) - enable `/playground`
- `SERVER_READ_TIMEOUT` (duration, default: `15s`)
- `SERVER_WRITE_TIMEOUT` (duration, default: `15s`)
- `SERVER_IDLE_TIMEOUT` (duration, default: `60s`)
- `SERVER_GRAPHQL_QUERY_CACHE_SIZE` (int, default: `1000`)

CORS:
- `CORS_ALLOWED_ORIGINS` (comma-separated string, default: `http://localhost:3000`)

Metrics:
- `METRICS_ADDRESS` (string, default: `:8200`) - metrics server listen address
- `METRICS_NAMESPACE` (string, default: `midenscan`)
- `METRICS_SUBSYSTEM` (string, default: `api`)
- `METRICS_SCRAPE_INTERVAL` (duration, default: `15s`)

Logging:
- `LOG_LEVEL` (enum: `debug|info|warn|error`, default: `debug`)
- `LOG_DEST` (enum: `stdout|stderr`, default: `stdout`)
- `LOG_ADD_SOURCE` (bool, default: `false`)

App lifecycle:
- `APP_ENVIRONMENT` (string, default: `local`) - environment name; `IsProd` true when `prod`, `IsStaging` true when `staging`
- `GRACE_TIMEOUT` (duration, default: `15s`) - wait before shutdown after stop accepting connections

Source-code verification registry (custom account components and note scripts; standard ones are seeded by the indexer):
- `VERIFICATION_REGISTRY_URL` (string, default: `https://miden-source-code-verification-api-registry.walnut.dev`) - registry API base URL
- `VERIFICATION_NETWORK_ID` (string, default: `mtst`) - registry network id of the indexed network (`mtst` testnet, `mdev` devnet)
- `VERIFICATION_TIMEOUT` (duration, default: `10s`) - per-request timeout
- `VERIFICATION_MISS_TTL` (duration, default: `5m`) - how long a "not verified" answer is remembered before asking the registry again

## Makefile targets
These targets are available (see `Makefile`):

- `make build` — Build the application binary to `./bin/midenscan-backend`.
- `make run` — Build then run the binary.
- `make dev` — Run with `go run` (no build artifact).
- `make test` — Run tests with `-race` and coverage (`coverage.out`).
- `make test-coverage` — Open coverage report in browser.
- `make clean` — Remove build artifacts and coverage.
- `make generate` — Generate GraphQL code via gqlgen.
- `make migrate-up` — Apply SQL migrations using `psql` and `DB_CONN`.
- `make migrate-down` — Reset DB schema using `psql`.
- `make docker-up` / `make docker-down` — Start/stop services via Docker Compose.
- `make docker-logs` — Tail compose logs.
- `make lint` — Run `golangci-lint`.
- `make fmt` — `go fmt ./...`.
- `make vet` — `go vet ./...`.
- `make tidy` — `go mod tidy`.
- `make deps` — `go mod download`.
- `make tools` — Install gqlgen and golangci-lint to `./bin`.
- `make all` — Clean, download deps, generate, fmt, vet, test, build.

## Scripts and Code Generation
GraphQL code generation is configured via `gqlgen.yml`. You can use Make or run gqlgen directly:
```bash
# Using Make (recommended)
make generate

# Or directly via go run
go run github.com/99designs/gqlgen generate
```

## Running Tests
Run tests locally:
```bash
make test
```
CI also calls `make test` (see `.github/workflows/lint-and-test.yml`).

## E2E Testing
End-to-end tests validate GraphQL API responses against live environments.

### Running E2E Tests
```bash
make e2e
```

You'll be prompted to select:
1. Network: `devnet`, `testnet`, or `mainnet`
2. Endpoint URL: The GraphQL endpoint to test against

### Test Structure
```
tests/e2e/
├── devnet/
│   ├── devnet_test.go
│   └── testdata/
│       ├── note_by_id/
│       │   ├── query.graphql
│       │   ├── query_vars.json
│       │   └── response_expected.json
│       ├── overview_stats/
│       │   ├── query.graphql
│       │   ├── query_vars.json
│       │   └── schema_expected.json
│       └── .../
├── testnet/
└── mainnet/
```

### Test Types
- **Exact Response Tests** (`response_expected.json`): Validate responses match exactly
- **Schema Tests** (`schema_expected.json`): Validate response structure using JSON Schema

### Adding New Tests
1. Create a folder under `testdata/` with your test name
2. Add `query.graphql` with your GraphQL query
3. Add `query_vars.json` with query variables
4. Add either:
- `response_expected.json` for exact matching (add test name to `TestExactResponses`)
- `schema_expected.json` for schema validation (add test name to `TestResponseSchemas`)

## Project Structure
- `cmd/` - application entrypoint (`main.go`)
- `internal/` - internal packages
  - `api/handlers/` - GraphQL and health handlers, middlewares
  - `config/` - configuration and env parsing
  - `di/` - dependency injection container and service management
  - `repository/` - DB access layer
  - `server/` - HTTP server wrapper
  - `usecase/` - application use cases
- `graph/` - gqlgen generated code and resolvers
- `api/schema.graphql` - GraphQL schema
- `db/migrations/` - SQL migrations (001, 002 present)
- `pkg/clients/postgres/` - PostgreSQL client
- `compose.yml` - local Postgres service
- `Dockerfile` - container build (invokes `make build`)
- `gqlgen.yml` - gqlgen configuration

## Database Migrations
SQL migrations live under `db/migrations/`. The repository does not include an automatic migrations tool; the `Makefile` provides simple `psql`-based helpers. Use your preferred tool if needed.

## CI/CD
- GitHub Actions workflows present:
  - `.github/workflows/lint-and-test.yml` — golangci-lint, `make test`
  - `.github/workflows/build-and-release.yml` — release workflow, started manually (Actions → Run workflow) with the ref to build and an optional exact version

## Contributing
Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md); commits must be signed off (DCO).

## Security
Please report vulnerabilities privately as described in [SECURITY.md](SECURITY.md).

## License
[MIT](LICENSE).

