# go-ingestion-api

[![CI](https://github.com/ShikiIchitose/go-ingestion-api/actions/workflows/ci.yml/badge.svg)](https://github.com/ShikiIchitose/go-ingestion-api/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/ShikiIchitose/go-ingestion-api?sort=semver&display_name=tag)](https://github.com/ShikiIchitose/go-ingestion-api/releases/latest)
[![License](https://img.shields.io/github/license/ShikiIchitose/go-ingestion-api)](LICENSE)

AI tool usage eventを取り込むための、最小構成のGo製HTTP ingestion APIです。

`go-ingestion-api` は、HTTP requestごとに1件のJSON eventを受け取り、HTTP contractとevent contractを検証し、compactなuser/tool referenceと照合した上で、受理されたeventをappend-only JSONL raw storageへ書き込みます。

このrepositoryは意図的に小さく保っています。full data platformでも、warehouse projectでも、dashboard projectでもありません。analytics engineering layerの上流に置けるingestion boundaryに焦点を当てています。

```text
event-producing system
  -> go-ingestion-api
  -> append-only raw JSONL
  -> future warehouse raw source
  -> dbt models
  -> marts / BI
```

## まず試してみるには

このrepositoryを素早く確認する場合は、まず次のコマンドから始めてください。

```bash
go test ./...
```

```bash
go run ./cmd/server
```

別のterminalで次を実行します。

```bash
curl -i http://localhost:8080/healthz
```

```bash
curl -i -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  --data @testdata/payloads/valid_tool_usage_event.json
```

containerized pathを確認する場合は、次を実行します。

```bash
docker build -t go-ingestion-api .
docker run --rm -p 8080:8080 go-ingestion-api
```

containerはserverをforegroundで実行します。上記と同じ `curl` commandsは別のterminalから実行してください。

これにより、v0.1.0の中心的な処理経路を確認できます。

```text
valid JSON event
  -> strict request validation
  -> reference validation
  -> append-only JSONL output
```

## なぜGoか

このprojectでは、target problemがdata analysisやtransformationではなく、小さなHTTP ingestion boundaryであるため、PythonではなくGoを採用しています。

Pythonは、analytics、data engineering scripts、warehouse-adjacent toolingにおいて有力なdefault choiceです。一方で、このrepositoryでは、HTTP requestを受け取り、strict ingestion contractを適用し、append-only raw eventsを書き込み、小さなcontainerized runtimeとしてpackagingできるcompact serviceを示すことを目的にしています。

実務では、Gin、Echo、chiのようなweb framework/routerは有力な選択肢になります。これらを使うと、routing、middleware、request parsing、response handlingなどをframework側の抽象化に委ねながら効率よく実装できます。

一方で、このprojectでは、その処理の流れを隠さず、HTTP ingestion boundaryの責務をコード上で明示的に示すために、あえてGo standard libraryを使っています。

Goは、このscopeに対して次の点で適しています。

- statically typedなcompiled serviceを実装できる
- 成熟したstandard library HTTP serverを持つ
- explicit error handlingを行いやすい
- HTTP request handlingに対するstraightforwardなconcurrency supportがある
- compiled server binaryとしてsimpleにdeployできる
- multi-stage Docker buildにより、Go toolchainをbuilder stageに残し、runtime imageにはcompiled binaryと必要なfixturesだけを含められる

このprojectの意図は、portfolio全体でPythonを置き換えることではありません。むしろ、downstreamのPython tooling、dbt models、warehouse tables、BI workflowsの手前でeventsを受け取り検証するingestion service boundaryという、data platformの別layerをGoで示すためのrepositoryです。

## このprojectで示していること

- Go standard libraryによるHTTP server design
- ingestionのためのstrict HTTP request contract
- unknown field rejectionを伴うstrict JSON decoding
- required-field validationとvalue validation
- `user_id` と `tool_code` に対するreference-aware validation
- append-only JSONL raw event persistence
- 小さくtestしやすいpackage boundaries
- multi-stage Dockerfileとbuild/runtime separationを使ったlocal Docker containerization
- environment variablesによるruntime configuration

## 設計判断

| Decision | Rationale |
|---|---|
| Go standard library HTTP server | serviceを小さく保ち、HTTP boundaryを明示するため |
| No web framework | v0.1.0では、request handlingをframework特有の作法の背後に隠さないため |
| One event per request | 最小実用単位のingestionを定義するため |
| Strict `Content-Type` check | requestの解釈が曖昧になることを防ぐため |
| Unknown JSON fields rejected | producer側のschema driftを早期に可視化するため |
| Required numeric fields | missing valueとexplicit zero valueを区別するため |
| Reference validation for users and tools | 受理されたeventsがcompact reference dataと整合することを保証するため |
| Append-only JSONL output | 既存recordsを書き換えずに、受理されたraw eventsを保持するため |
| Multi-stage Docker build | build-time dependenciesをruntime imageから分離するため |

## 構成と責務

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

## ディレクトリ構成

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

runtime outputは次のpathに書き込まれます。

```text
data/raw/events.jsonl
```

runtime JSONL fileは意図的にgitignoreしています。`testdata/` 配下のfixturesのみをcommit対象にしています。

## APIのエンドポイント

### `GET /healthz`

health check endpointです。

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

requestごとに1件のeventをingestします。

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

## Requestの受け入れ条件

`POST /events` はstrict ingestion contractを適用します。

| Rule | Behavior |
|---|---|
| HTTP method | `POST` のみ許可 |
| Content-Type | `application/json` が必須 |
| Charset | `application/json; charset=utf-8` は許可 |
| Body size | 最大1 MiB |
| JSON fields | unknown fieldsはreject |
| Request shape | requestごとに1つのJSON object |
| Accepted output | JSONLに1行1JSON objectとしてappend |

unsupported methodは `405 Method Not Allowed` を返します。

## Eventの形式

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
| `event_id` | string | yes | non-emptyであること |
| `occurred_at` | string | yes | valid RFC 3339 timestampであること |
| `user_id` | string | yes | users reference fileに存在すること |
| `tool_code` | string | yes | tools reference fileに存在すること |
| `event_type` | string | yes | allowed event typeであること |
| `session_id` | string | yes | non-emptyであること |
| `prompt_count` | integer | yes | 0以上であること |
| `input_tokens` | integer | yes | 0以上であること |
| `output_tokens` | integer | yes | 0以上であること |

Supported event types:

```text
tool_session_started
prompt_submitted
```

`tool_session_started` の場合、numeric fieldsは明示的にzeroとして送信します。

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

## 検証ルール

このserviceは次をvalidateします。

- required string fields
- required numeric count fields
- RFC 3339 timestamp format
- allowed `event_type`
- non-negative numeric counts
- known `user_id`
- known `tool_code`
- strict JSON field set

v0.1.0では、次のbusiness-level conditionsはvalidateしません。

- duplicate `event_id`
- event ordering
- session lifecycle consistency
- `prompt_submitted` が `tool_session_started` の後に来ているか
- userがtoolの利用をapprovedされているか
- monthly usage consistency
- spend reconciliation

これらのchecksは、downstreamのwarehouseまたはanalytical modeling layerの責務です。

## エラー時のresponse

rejected requestsは固定のJSON response shapeを使用します。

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

## JSONとJSONLの使い分け

このprojectではJSONとJSONLの両方を使用します。

JSONは、single request payloadsとsmall reference datasetsに使用します。

```text
testdata/reference/users.json
testdata/reference/tools.json
testdata/payloads/*.json
```

JSONLは、append-only event logsに使用します。

```text
testdata/sample_events.jsonl
data/raw/events.jsonl
```

JSONLは、1行に1つのJSON objectを保存します。これにより、file全体を書き換えずにnew eventsを追加できるため、append-only raw event storageに適しています。

## Runtime設定

このserviceはenvironment variablesでconfigします。

| Variable | Default | Purpose |
|---|---|---|
| `PORT` | `8080` | HTTP server port |
| `RAW_EVENTS_PATH` | `data/raw/events.jsonl` | accepted eventsのoutput path |
| `USERS_PATH` | `testdata/reference/users.json` | user reference file |
| `TOOLS_PATH` | `testdata/reference/tools.json` | tool reference file |

すべての値にはdefaultがあるため、最小のlocal runでは明示的なenvironment variablesは不要です。

## テストで確認している範囲

test suiteは、v0.1.0の主要なingestion boundary behaviorをcoverしています。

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

## ローカルでの実行

testsを実行します。

```bash
go test ./...
```

または:

```bash
make test
```

GitHub Actions CIは、pushesおよびpull requests時にGo test suiteを実行し、Docker imageをbuildすることで、main review pathを検証します。

local serverを起動します。

```bash
go run ./cmd/server
```

または:

```bash
make run
```

別のterminalでserviceを確認します。

```bash
curl -i http://localhost:8080/healthz
```

valid eventを送信します。

```bash
curl -i -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  --data @testdata/payloads/valid_tool_usage_event.json
```

appendされたraw outputを確認します。

```bash
cat data/raw/events.jsonl
wc -l data/raw/events.jsonl
```

## Dockerfileの設計

Dockerfileは、このserviceを再現可能なlocal container environmentで実行できるようにするために含めています。

Go toolchainをlocal machineに用意していないreviewerでも、Dockerがあればserviceをbuild/runできます。これにより、local Go環境への依存を減らしながら、同じruntime前提で動作確認できます。

このprojectではmulti-stage Docker buildを使用しています。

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

final runtime imageには、Go compiler、source tree、test files、module cache、build cacheは不要です。これにより、runtime imageをservice実行に必要なものだけに集中させています。

このrepositoryのfinal imageには、次が含まれます。

```text
/app/server
/app/testdata/reference/users.json
/app/testdata/reference/tools.json
/app/data/raw/
```

Dockerfileは、image内にdefault runtime environment variablesを設定します。

```text
PORT=8080
RAW_EVENTS_PATH=/app/data/raw/events.jsonl
USERS_PATH=/app/testdata/reference/users.json
TOOLS_PATH=/app/testdata/reference/tools.json
```

この設計により、v0.1.0のscopeをlocal containerizationに限定しつつ、build/runtime separationを示しています。

## Dockerでの実行

multi-stage Dockerfileからimageをbuildします。

```bash
docker build -t go-ingestion-api .
```

containerを実行します。

```bash
docker run --rm -p 8080:8080 go-ingestion-api
```

このimageは、Dockerfileの設計sectionで説明したdefault runtime environmentを使用します。

running containerに対して、別のterminalからrequestを送ります。

```bash
curl -i http://localhost:8080/healthz
```

```bash
curl -i -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  --data @testdata/payloads/valid_tool_usage_event.json
```

runtime outputをhost machineに永続化する場合は、bind mountを使って実行します。

```bash
docker run --rm \
  -p 8080:8080 \
  --mount type=bind,src="$(pwd)/data/raw",dst=/app/data/raw \
  go-ingestion-api
```

container内で書き込まれたaccepted eventは、host側の次のpathに表示されます。

```text
data/raw/events.jsonl
```

## 検証用のfixture data

このrepositoryには、`testdata/` 配下に小さなfixture dataを含めています。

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

fixturesは意図的に小さくしています。request contract、validation rules、JSONL output behaviorをinspectしやすくするためです。

## access-governance-warehouseとの関係

このprojectは、`access-governance-warehouse` のようなwarehouseの上流に置ける、小さなingestion-boundary serviceを示すものです。

`go-ingestion-api` は、event-level payloadsの受け取りと検証に焦点を当てています。analytical transformation、dimensional modeling、data tests、marts、BI artifactsは、dbt-based warehouse project側の責務として分離しています。

v0.1.0におけるこの関係はconceptualなものです。2つのrepositoriesはproduction systemとして接続されているわけではありません。

## v0.1.0のscope

v0.1.0でscope内とするもの:

- single-event HTTP ingestion
- strict JSON request handling
- structural event validation
- compact reference validation
- append-only local JSONL persistence
- local Docker containerization
- unit tests
- clear documentation

v0.1.0でscope外とするもの:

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

## Production化に向けた考慮点

v0.1.0はlocal portfolio implementationであり、production deploymentではありません。

production ingestion serviceにする場合、次の設計領域が必要になります。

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

これらは、repositoryがingestion contract自体に集中できるように、v0.1.0では意図的に除外しています。

## 今後の拡張候補

v0.1.0以降のfuture extensionsとしては、次が考えられます。

- `POST /events/batch`
- stricter `event_id` format validation
- duplicate event detection
- explicit schema version field
- Cloud Storage writer
- Pub/Sub publisher
- BigQuery load path
- Cloud Run deployment note

これらは、v0.1.0をsmall、explicit、testedなingestion boundaryに集中させるため、意図的に後回しにしています。

## License

MIT License. See `LICENSE` file.
