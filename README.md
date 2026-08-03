# Analytics Backend

Self-hosted event analytics backend written in Go. It accepts client events over HTTP, buffers them with Redis Streams, processes them with background workers, stores them in PostgreSQL and ClickHouse, indexes them in Elasticsearch, and exposes real-time and historical analytics endpoints.

## What This Repo Includes

- Go API server for ingestion, feed, analytics, search, SSE, and metrics
- Redis for buffering, recent feed storage, Pub/Sub streaming, and worker queues
- PostgreSQL for relational event and aggregation data
- ClickHouse for OLAP analytics queries
- Elasticsearch for event search
- Prometheus and Grafana for monitoring
- Docker Compose setup for running the full stack locally or on a server

## Tech Stack

- Language: Go
- Web framework: Gin
- Queue and cache: Redis Streams, Redis Sorted Sets, Redis Pub/Sub
- Relational database: PostgreSQL
- Analytics database: ClickHouse
- Search: Elasticsearch
- Metrics and dashboards: Prometheus, Grafana
- Containerization: Docker, Docker Compose
- ID generation: Snowflake IDs

## Core Features

- High-throughput event ingestion through `POST /event`
- Redis-stream-backed worker processing
- Persistence-first recent feed through `GET /events/recent`
- Live event streaming through `GET /events/stream`
- Search through `GET /search/events`
- ClickHouse-backed analytics through `GET /analytics/clickhouse`
- Alternate analytics paths through `GET /analytics/sequential` and `GET /analytics/mapreduce`
- Prometheus metrics through `GET /metrics`

## Architecture

1. Events are accepted by the API and assigned a Snowflake ID.
2. Events are written to the Redis `events` stream.
3. Aggregator workers read batches from Redis consumer groups.
4. Raw events are written to PostgreSQL and ClickHouse.
5. Aggregated relational records are written to PostgreSQL.
6. Processed events are pushed to the recent feed and published to SSE subscribers.
7. Events are queued for search indexing and indexed into Elasticsearch by dedicated indexer workers.

## Configuration Files

This repo already has config files, but they serve different purposes:

- `config.example.yaml`
  Use this as the starting point for local or server setup.
- `config.yaml`
  The app reads this file at runtime.
- `config.docker.yaml`
  Used inside the app container where service names like `redis` and `db` resolve through Docker networking.

If someone forks the repo, the easiest setup flow is:

1. Copy `config.example.yaml` to `config.yaml`
2. Replace credentials, hosts, and ports as needed
3. Start dependencies
4. Run the app

## Quick Start

### Option 1: Run Everything With Docker Compose

This is the easiest way for someone forking the repo to self-host it.

```bash
docker compose up -d --build
```

Services exposed by default:

- API: `http://localhost:8080`
- Grafana: `http://localhost:3000`
- Prometheus: `http://localhost:9090`
- PostgreSQL: `localhost:5434`
- Redis: `localhost:6380`
- ClickHouse HTTP: `localhost:8123`
- ClickHouse native: `localhost:9000`
- Elasticsearch: `http://localhost:9200`

### Option 2: Run The App Locally Against Local Services

1. Start Redis, PostgreSQL, ClickHouse, and Elasticsearch
2. Copy `config.example.yaml` to `config.yaml`
3. Adjust the values for your machine
4. Run:

```bash
go run main.go
```

## Example Local Config

```yaml
server:
  port: 8080

redis:
  addr: "localhost:6380"
  password: ""
  db: 0
  pool_size: 500
  min_idle_conns: 50

postgres:
  host: "localhost"
  port: 5434
  user: "postgres"
  password: "password"
  dbname: "testing"
  sslmode: "disable"

clickhouse:
  addr:
    - "localhost:9000"
  database: "default"
  username: "testing"
  password: "testing"

elasticsearch:
  addr: "http://localhost:9200"
  index: "events-search"
  username: ""
  password: ""
```

## API Endpoints

- `POST /event`
- `GET /events`
- `GET /events/recent`
- `GET /events/stream`
- `GET /search/events`
- `GET /analytics/clickhouse`
- `GET /analytics/sequential`
- `GET /analytics/mapreduce`
- `GET /metrics`

### Sample Event Payload

```json
{
  "user_id": "user_123",
  "action": "click",
  "element": "signup_button",
  "duration": 1.42,
  "timestamp": "2026-04-10T10:00:00Z"
}
```

## Search Example

```bash
curl "http://localhost:8080/search/events?q=click&size=20"
```

Supported search parameters include:

- `q`
- `action`
- `user_id`
- `from`
- `to`
- `size`
- `cursor`

## Monitoring

The monitoring stack is included in Docker Compose.

- Prometheus scrapes the backend metrics endpoint
- Grafana is provisioned with Prometheus and ClickHouse datasources
- Grafana loads a starter observability dashboard automatically
- Prometheus loads starter alert rules automatically

## Demoing Observability

For a controlled observability demo, the repo now supports demo-only fault injection and Go runtime profiling.

1. Set `server.demo.enabled: true` in `config.yaml`
2. Set `server.demo.pprof_enabled: true` if you want live heap and goroutine profiles
3. Start the stack with `docker compose up -d --build`
4. Generate traffic with either:

```bash
go run ./cmd/loadtest -level high -duration 2m
```

or:

```bash
go run ./cmd/stress
```

5. Inject controlled faults while watching Grafana and Prometheus:

```bash
curl -X POST http://localhost:8080/demo/faults/config \
  -H "Content-Type: application/json" \
  -d "{\"ingest_fixed_delay_ms\":300,\"ingest_error_rate\":0.1}"
```

```bash
curl -X POST http://localhost:8080/demo/faults/config \
  -H "Content-Type: application/json" \
  -d "{\"memory_leak_mb_per_sec\":16,\"memory_leak_max_mb\":256}"
```

6. Reset demo faults after the run:

```bash
curl -X POST http://localhost:8080/demo/faults/reset
```

Useful demo endpoints:

- `GET /demo/faults/status`
- `GET /debug/pprof/`
- `GET /debug/pprof/heap`
- `GET /debug/pprof/goroutine`

The Grafana dashboard includes forecast panels for heap growth and stream backlog, and Prometheus now includes predictive alerts using `predict_linear(...)`.

## Notes For Self-Hosting

- This repo is straightforward for technical users to fork and self-host.
- It is currently best suited for self-hosted or internal deployments.
- For internet-facing shared deployments, you should still add authentication, secret management, and stricter CORS controls.

## Development

Run tests with:

```bash
go test ./...
```
