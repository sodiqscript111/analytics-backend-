# Analytics Backend & Real-time Dashboard [work in progress]

A highly-concurrent, self-hosted event analytics stack featuring a Go-powered ingestion API and a dynamic React/Next.js real-time dashboard. 

The backend accepts client events over HTTP, resolves ultra-fast IP geolocation using L1 memory caching and Singleflight deduplication, buffers data with Redis Streams, processes it with background workers, stores it in PostgreSQL, indexes it in Elasticsearch, and broadcasts live feeds directly to the frontend via Server-Sent Events (SSE).

## What This Repo Includes

- **Go API Server:** High-throughput ingestion, IP geolocation, search, analytics, and SSE broadcasting.
- **Next.js Frontend:** A dark-mode, terminal-aesthetic React dashboard for real-time visualization.
- **Redis:** Buffering (Streams), recent feed storage (Sorted Sets), Pub/Sub for scalable SSE, and worker queues.
- **PostgreSQL:** Relational event and aggregation data storage.
- **Elasticsearch:** Fast, faceted event search.
- **Prometheus & Grafana:** Full monitoring and observability stack.
- **Docker Compose:** Full stack local setup.

## Tech Stack

- **Languages:** Go, TypeScript, React
- **Web Frameworks:** Gin (Backend), Next.js (Frontend)
- **Queue & Cache:** Redis Streams, Redis Pub/Sub, `sync.Map` (L1 Cache)
- **Relational Database:** PostgreSQL
- **Search:** Elasticsearch
- **Concurrency Patterns:** `golang.org/x/sync/singleflight` for cache stampede prevention.
- **Containerization:** Docker, Docker Compose

## Core Features

- **Ultra-Fast Geolocation:** Resolves IPs to countries dynamically using an in-memory L1 cache and Singleflight to prevent API thundering herds.
- **Live Event Streaming:** Real-time dashboard powered by `GET /events/stream` (Server-Sent Events) and Redis Pub/Sub.
- **High-throughput Ingestion:** `POST /event` handles tens of thousands of requests per second.
- **Redis-stream-backed Worker Processing:** Decouples fast HTTP ingestion from slow database writes.
- **Persistence-first Recent Feed:** Fast lookups through `GET /events/recent`.
- **Search:** Faceted search through `GET /search/events`.

## Architecture

1. Events hit the API (`POST /event`).
2. The Go backend extracts the IP address or `Cf-Ipcountry` header.
3. The Geolocation module resolves the IP via L1 Cache or a `singleflight` deduplicated API call.
4. The enriched event is assigned a Snowflake ID and pushed to a Redis stream.
5. Aggregator workers read batches from the Redis stream and write the raw/aggregated data to PostgreSQL.
6. The backend publishes the new event to a Redis Pub/Sub channel.
7. Active Server-Sent Events (SSE) connections broadcast the live event instantly to the Next.js dashboard.
8. Dedicated indexer workers push the events into Elasticsearch.

## Quick Start

### Option 1: Run Everything With Docker Compose

```bash
docker compose up -d --build
```

Services exposed:
- **Frontend Dashboard:** `http://localhost:3000` (or configured port)
- **Go API:** `http://localhost:8080`
- **Grafana:** `http://localhost:3000`
- **Prometheus:** `http://localhost:9090`
- **PostgreSQL:** `localhost:5434`
- **Redis:** `localhost:6380`
- **Elasticsearch:** `http://localhost:9200`

### Option 2: Run The App Locally Against Local Services

1. Start Redis, PostgreSQL, and Elasticsearch.
2. Copy `config.example.yaml` to `config.yaml` and adjust values.
3. Run the Go backend:
```bash
go run main.go
```
4. Run the Next.js frontend:
```bash
cd frontend
npm install
npm run dev
```

## API Endpoints

- `POST /event` (Ingestion)
- `GET /events`
- `GET /events/recent`
- `GET /events/stream` (SSE Stream)
- `GET /search/events`
- `GET /analytics/sequential`
- `GET /analytics/mapreduce`
- `GET /metrics`

### Sample Event Payload

```json
{
  "user_id": "user_123",
  "action": "click",
  "element": "signup_button",
  "location": "GB",
  "duration": 1.42,
  "timestamp": "2026-04-10T10:00:00Z"
}
```

## Development & Testing

The Go backend features a robust automated test suite, specifically verifying the concurrent performance of the Singleflight IP caching logic and event handler extraction.

Run tests with:

```bash
go test ./... -v
```
