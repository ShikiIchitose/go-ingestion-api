# go-ingestion-api

[![CI](https://github.com/ShikiIchitose/go-ingestion-api/actions/workflows/ci.yml/badge.svg)](https://github.com/ShikiIchitose/go-ingestion-api/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/ShikiIchitose/go-ingestion-api?sort=semver&display_name=tag)](https://github.com/ShikiIchitose/go-ingestion-api/releases/latest)
[![License](https://img.shields.io/github/license/ShikiIchitose/go-ingestion-api)](LICENSE)

> 日本語版: [README.ja.md](README.ja.md)

Minimal Go HTTP ingestion API for AI tool usage events.

`go-ingestion-api` receives one JSON event per HTTP request, validates the HTTP and event contract, validates compact user/tool references, and writes accepted events to append-only JSONL raw storage.

This repository is intentionally small. It is not a full data platform, not a warehouse project, and not a dashboard project. It focuses on the ingestion boundary that can sit upstream of an analytics engineering layer.

```text
event-producing system
  -> go-ingestion-api
  -> append-only raw JSONL
  -> future warehouse raw source
  -> dbt models
  -> marts / BI
```

## Fast review path

If you want to review the repository quickly, start with these commands.

```bash
go test ./...
```

```bash
go run ./cmd/server
```

In another terminal:

```bash
curl -i http://localhost:8080/healthz
```

```bash
curl -i -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  --data @testdata/payloads/valid_tool_usage_event.json
```

For the containerized path:

```bash
docker build -t go-ingestion-api .
docker run --rm -p 8080:8080 go-ingestion-api
```

The container runs the server in the foreground. Use another terminal for the same `curl` commands shown above.

This verifies the core v0.1.0 path:

```text
valid JSON event
  -> strict request validation
  -> reference validation
  -> append-only JSONL output
```

## Why Go

This project uses Go instead of Python because the target problem is a small HTTP ingestion boundary rather than data analysis or transformation.

Python is a strong default choice for analytics, data engineering scripts, and warehouse-adjacent tooling. In this repository, however, the goal is to demonstrate a compact service that accepts HTTP requests, enforces a strict ingestion contract, writes append-only raw events, and can be packaged as a small containerized runtime.

In production projects, web frameworks and routers such as Gin, Echo, and chi can be strong choices. They make it possible to delegate routing, middleware, request parsing, and response handling to framework-level abstractions.

In this project, the service intentionally uses Go's standard library so that the HTTP ingestion boundary remains visible in the code: method checks, Content-Type validation, body-size limiting, strict JSON decoding, validation calls, storage writes, and response handling.

Go is a good fit for this scope because it provides:

- a statically typed compiled service implementation
- a mature standard library HTTP server
- explicit error handling
- straightforward concurrency support for HTTP request handling
- simple deployment as a compiled server binary
- a clean multi-stage Docker build path where the Go toolchain stays in the builder stage and the runtime image keeps only the compiled binary and required fixtures

The intention is not to replace Python in the broader portfolio. Instead, this repository uses Go to show a different layer of the data platform: an ingestion service boundary that accepts and validates events before downstream Python tooling, dbt models, warehouse tables, and BI workflows.

## What this project demonstrates

- Go standard library HTTP server design
- Strict HTTP request contract for ingestion
- Strict JSON decoding with unknown field rejection
- Required-field and value validation
- Reference-aware validation for `user_id` and `tool_code`
- Append-only JSONL raw event persistence
- Small, testable package boundaries
- Local Docker containerization with a multi-stage Dockerfile and build/runtime separation
- Runtime configuration through environment variables

## Design decisions

| Decision | Rationale |
|---|---|
| Go standard library HTTP server | Keeps the service small and makes the HTTP boundary explicit |
| No web framework | Avoids hiding request handling behind framework conventions in v0.1.0 |
| One event per request | Defines the smallest practical ingestion unit |
| Strict `Content-Type` check | Prevents ambiguous request interpretation |
| Unknown JSON fields rejected | Makes producer-side schema drift visible early |
| Required numeric fields | Distinguishes missing values from explicit zero values |
| Reference validation for users and tools | Ensures accepted events are aligned with compact reference data |
| Append-only JSONL output | Preserves raw accepted events without rewriting previous records |
| Multi-stage Docker build | Separates build-time dependencies from the runtime image |

## Architecture

```text
cmd/server
  -> loads configuration
  -> loads reference data
  -> initializes JSONL writer
  -> registers HTTP handlers

internal/handler
  -> validates HTTP method
  -> checks Content-Type
  -> limits request body size
  -> decodes JSON strictly
  -> calls validation
  -> writes accepted events
  -> returns JSON responses

internal/validation
  -> validates required fields
  -> validates RFC 3339 timestamps
  -> validates allowed event types
  -> validates numeric counts
  -> validates user/tool references

internal/storage
  -> creates RAW_EVENTS_PATH parent directory
  -> opens JSONL file in append mode
  -> serializes writes with a process-local mutex
```

## Project structure

```text
go-ingestion-api/
├── cmd/
│   └── server/
│       ├── main.go
│       └── main_test.go
├── internal/
│   ├── config/
│   ├── handler/
│   ├── model/
│   ├── reference/
│   ├── storage/
│   └── validation/
├── testdata/
│   ├── reference/
│   ├── payloads/
│   └── sample_events.jsonl
├── data/
│   └── raw/
│       └── .gitkeep
├── .github/
│   └── workflows/
│       └── ci.yml
├── .dockerignore
├── .gitignore
├── Dockerfile
├── Makefile
├── go.mod
└── README.md
```

Runtime output is written to:

```text
data/raw/events.jsonl
```

The runtime JSONL file is intentionally gitignored. Fixture files under `testdata/` are committed.

## API endpoints

### `GET /healthz`

Health check endpoint.

```bash
curl -i http://localhost:8080/healthz
```

Expected response:

```http
HTTP/1.1 200 OK
Content-Type: application/json
```

```json
{"status":"ok"}
```

### `POST /events`

Ingests one event per request.

```bash
curl -i -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  --data @testdata/payloads/valid_tool_usage_event.json
```

Expected response:

```http
HTTP/1.1 201 Created
Content-Type: application/json
```

```json
{"status":"accepted","event_id":"evt_000001"}
```

## Request contract

`POST /events` enforces a strict ingestion contract.

| Rule | Behavior |
|---|---|
| HTTP method | Only `POST` is allowed |
| Content-Type | Must be `application/json` |
| Charset | `application/json; charset=utf-8` is accepted |
| Body size | Maximum 1 MiB |
| JSON fields | Unknown fields are rejected |
| Request shape | One JSON object per request |
| Accepted output | One JSON object line appended to JSONL |

Unsupported methods return `405 Method Not Allowed`.

## Event schema

Example request body:

```json
{
  "event_id": "evt_000001",
  "occurred_at": "2025-12-01T09:15:20Z",
  "user_id": "usr_0001",
  "tool_code": "chatgpt_enterprise",
  "event_type": "prompt_submitted",
  "session_id": "ses_000001",
  "prompt_count": 1,
  "input_tokens": 842,
  "output_tokens": 319
}
```

| Field | Type | Required | Rule |
|---|---:|---:|---|
| `event_id` | string | yes | Must be non-empty |
| `occurred_at` | string | yes | Must be a valid RFC 3339 timestamp |
| `user_id` | string | yes | Must exist in the users reference file |
| `tool_code` | string | yes | Must exist in the tools reference file |
| `event_type` | string | yes | Must be an allowed event type |
| `session_id` | string | yes | Must be non-empty |
| `prompt_count` | integer | yes | Must be greater than or equal to 0 |
| `input_tokens` | integer | yes | Must be greater than or equal to 0 |
| `output_tokens` | integer | yes | Must be greater than or equal to 0 |

Supported event types:

```text
tool_session_started
prompt_submitted
```

For `tool_session_started`, the numeric fields should be sent explicitly as zero.

```json
{
  "event_id": "evt_000002",
  "occurred_at": "2025-12-01T09:17:42Z",
  "user_id": "usr_0002",
  "tool_code": "github_copilot_enterprise",
  "event_type": "tool_session_started",
  "session_id": "ses_000002",
  "prompt_count": 0,
  "input_tokens": 0,
  "output_tokens": 0
}
```

## Validation rules

The service validates:

- required string fields
- required numeric count fields
- RFC 3339 timestamp format
- allowed `event_type`
- non-negative numeric counts
- known `user_id`
- known `tool_code`
- strict JSON field set

The service does not validate these business-level conditions in v0.1.0:

- duplicate `event_id`
- event ordering
- session lifecycle consistency
- whether `prompt_submitted` follows `tool_session_started`
- whether a user is approved to use a tool
- monthly usage consistency
- spend reconciliation

Those checks belong downstream in a warehouse or analytical modeling layer.

## Error responses

Rejected requests use a fixed JSON response shape.

```json
{
  "status": "rejected",
  "error": "unknown tool_code"
}
```

Representative errors:

| Error | HTTP status |
|---|---:|
| `invalid JSON` | 400 |
| `unknown field` | 400 |
| `missing event_id` | 400 |
| `missing prompt_count` | 400 |
| `invalid occurred_at` | 400 |
| `invalid event_type` | 400 |
| `unknown user_id` | 400 |
| `unknown tool_code` | 400 |
| `negative prompt_count` | 400 |
| `request body too large` | 413 |
| `unsupported content type` | 415 |
| `storage error` | 500 |

## JSON and JSONL usage

This project uses both JSON and JSONL.

JSON is used for single request payloads and small reference datasets:

```text
testdata/reference/users.json
testdata/reference/tools.json
testdata/payloads/*.json
```

JSONL is used for append-only event logs:

```text
testdata/sample_events.jsonl
data/raw/events.jsonl
```

JSONL stores one JSON object per line. This makes it suitable for append-only raw event storage because new events can be added without rewriting the whole file.

## Configuration

The service is configured through environment variables.

| Variable | Default | Purpose |
|---|---|---|
| `PORT` | `8080` | HTTP server port |
| `RAW_EVENTS_PATH` | `data/raw/events.jsonl` | Output path for accepted events |
| `USERS_PATH` | `testdata/reference/users.json` | User reference file |
| `TOOLS_PATH` | `testdata/reference/tools.json` | Tool reference file |

All values have defaults, so a minimal local run does not require explicit environment variables.

## Test coverage summary

The test suite covers the main v0.1.0 ingestion boundary behavior:

```text
config
  -> default environment values
  -> explicit environment overrides

reference
  -> user reference loading
  -> tool reference loading
  -> lookup construction

validation
  -> required fields
  -> RFC 3339 timestamp validation
  -> allowed event types
  -> required numeric fields
  -> non-negative numeric values
  -> user/tool reference checks

storage
  -> parent directory creation
  -> append-only JSONL writes
  -> multiple event appends
  -> valid JSON per output line

handler
  -> health check
  -> valid event acceptance
  -> malformed JSON rejection
  -> unknown field rejection
  -> unsupported Content-Type rejection
  -> request body size limit
  -> unsupported method handling
```

## Local development

Run tests:

```bash
go test ./...
```

or:

```bash
make test
```

GitHub Actions CI verifies the main review path by running the Go test suite and building the Docker image on pushes and pull requests.

Start the server locally:

```bash
go run ./cmd/server
```

or:

```bash
make run
```

In another terminal, check the service:

```bash
curl -i http://localhost:8080/healthz
```

Send a valid event:

```bash
curl -i -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  --data @testdata/payloads/valid_tool_usage_event.json
```

Check the appended raw output:

```bash
cat data/raw/events.jsonl
wc -l data/raw/events.jsonl
```

## Dockerfile design

The Dockerfile is included to make the service runnable in a reproducible local container environment.

Even if reviewers do not have the Go toolchain installed on their local machines, they can build and run the service with Docker. This reduces dependency on the local Go environment and makes it possible to verify the service under the same runtime assumptions.

This project uses a multi-stage Docker build.

```text
builder stage
  -> uses the official Go image
  -> copies the Go module and source code
  -> compiles the server binary

runtime stage
  -> uses debian:bookworm-slim
  -> copies only the compiled server binary
  -> copies runtime reference fixtures
  -> creates the raw output directory
  -> runs the server binary
```

The final runtime image does not need the Go compiler, source tree, test files, module cache, or build cache. This keeps the runtime image focused on what is required to run the service.

In this repository, the final image contains:

```text
/app/server
/app/testdata/reference/users.json
/app/testdata/reference/tools.json
/app/data/raw/
```

The Dockerfile sets default runtime environment variables inside the image:

```text
PORT=8080
RAW_EVENTS_PATH=/app/data/raw/events.jsonl
USERS_PATH=/app/testdata/reference/users.json
TOOLS_PATH=/app/testdata/reference/tools.json
```

This design demonstrates build/runtime separation while keeping the v0.1.0 scope limited to local containerization.

## Docker run

Build the image from the multi-stage Dockerfile:

```bash
docker build -t go-ingestion-api .
```

Run the container:

```bash
docker run --rm -p 8080:8080 go-ingestion-api
```

The image uses the default runtime environment described in the Dockerfile design section.

Send a request to the running container from another terminal:

```bash
curl -i http://localhost:8080/healthz
```

```bash
curl -i -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  --data @testdata/payloads/valid_tool_usage_event.json
```

To persist runtime output to the host machine, run with a bind mount:

```bash
docker run --rm \
  -p 8080:8080 \
  --mount type=bind,src="$(pwd)/data/raw",dst=/app/data/raw \
  go-ingestion-api
```

An accepted event written inside the container appears on the host at:

```text
data/raw/events.jsonl
```

## Fixture data

The repository includes small fixture data under `testdata/`.

```text
testdata/
├── reference/
│   ├── users.json
│   └── tools.json
├── payloads/
│   ├── valid_tool_usage_event.json
│   ├── valid_tool_session_started_event.json
│   ├── invalid_missing_event_id.json
│   ├── invalid_unknown_user_id.json
│   ├── invalid_unknown_tool_code.json
│   ├── invalid_invalid_timestamp.json
│   ├── invalid_missing_prompt_count.json
│   ├── invalid_unknown_field.json
│   └── invalid_negative_token_count.json
└── sample_events.jsonl
```

The fixtures are intentionally small. They exist to make the request contract, validation rules, and JSONL output behavior easy to inspect.

## Relationship to access-governance-warehouse

This project demonstrates a small ingestion-boundary service that could sit upstream of a warehouse such as `access-governance-warehouse`.

`go-ingestion-api` focuses on accepting and validating event-level payloads. Analytical transformation, dimensional modeling, data tests, marts, and BI artifacts remain the responsibility of the dbt-based warehouse project.

This relationship is conceptual in v0.1.0. The two repositories are not wired together as a production system.

## Scope boundaries

In scope for v0.1.0:

- single-event HTTP ingestion
- strict JSON request handling
- structural event validation
- compact reference validation
- append-only local JSONL persistence
- local Docker containerization
- unit tests
- clear documentation

Out of scope for v0.1.0:

- batch endpoint
- duplicate event detection
- authentication and authorization
- Pub/Sub
- Kafka
- Cloud Run
- Kubernetes
- Terraform
- direct BigQuery writes
- dbt models
- BI dashboards
- Docker Compose
- production observability

## Production considerations

v0.1.0 is a local portfolio implementation, not a production deployment.

For a production ingestion service, the next design areas would be:

- authentication and authorization
- idempotency and duplicate event handling
- structured logging
- metrics and alerting
- persistent object storage or message queue integration
- retry and dead-letter handling
- schema versioning
- deployment configuration
- CI/CD pipeline
- security scanning for container images

These are intentionally excluded from v0.1.0 so the repository can focus on the ingestion contract itself.

## Future extensions

Possible future extensions after v0.1.0:

- `POST /events/batch`
- stricter `event_id` format validation
- duplicate event detection
- explicit schema version field
- Cloud Storage writer
- Pub/Sub publisher
- BigQuery load path
- Cloud Run deployment note

These are intentionally deferred to keep v0.1.0 focused on a small, explicit, tested ingestion boundary.

## License

MIT License. See `LICENSE` file.
