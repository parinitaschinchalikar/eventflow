# eventflow design

## Goal

A service that accepts events (logs, errors, orders) over HTTP, queues them,
and stores them in Postgres. It runs as several copies on Kubernetes.

## Components

- **API**: validates requests, pushes events to Redis, serves reads.
- **Redis**: a list used as a queue between the API and the worker.
- **Worker**: pops events from Redis and inserts them into Postgres.
- **Postgres**: the permanent store.

The API and worker are the same Go binary, started with `--mode=api` or `--mode=worker`.

## Flow

1. Client sends `POST /events`.
2. API validates the body. Bad input gets `400`.
3. API gives the event an ID, pushes it to the Redis list `events:queue`, and returns `202`.
4. Worker pops the event and inserts it into Postgres.
5. If the insert fails, retry 3 times with backoff. After that, move the event to `events:dead`.
6. `GET /events` reads straight from Postgres.

`202` means "accepted for processing", not "saved". An event can be read back a moment later.

## Endpoints

| Method | Path | Purpose | Success |
|---|---|---|---|
| POST | `/events` | Submit an event | `202` with `{"id": "..."}` |
| GET | `/events` | List events | `200` with a JSON list |
| GET | `/healthz` | Process is alive | `200` |
| GET | `/readyz` | Postgres and Redis reachable | `200`, else `503` |
| GET | `/metrics` | Prometheus metrics | `200` |

### POST /events

Request body:
```json
{
  "source": "checkout-service",
  "level": "error",
  "message": "payment gateway timeout",
  "timestamp": "2026-12-13T17:00:00Z"
}
```

### GET /events

Query parameters:
- `level`: optional, one of `info`, `warn`, `error`
- `source`: optional, exact match
- `limit`: optional, default 50, max 200

Results are newest first.

## Validation rules

| Field | Required | Rule |
|---|---|---|
| `source` | yes | 1 to 100 characters |
| `level` | yes | one of `info`, `warn`, `error` |
| `message` | yes | 1 to 2000 characters |
| `timestamp` | no | RFC 3339 format. If missing, the server uses the current time |

Other rules:
- Request body is limited to 64 KB.
- Unknown JSON fields are rejected.
- Errors return JSON: `{"error": "level must be info, warn or error"}`.

## Database table

```sql
CREATE TABLE events (
    id          UUID PRIMARY KEY,
    source      TEXT        NOT NULL,
    level       TEXT        NOT NULL CHECK (level IN ('info', 'warn', 'error')),
    message     TEXT        NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_events_level_created ON events (level, created_at DESC);
```

- `occurred_at` is when the client says it happened.
- `created_at` is when we stored it.
- The API generates the UUID, so it can return the ID before the insert.
- The worker uses `INSERT ... ON CONFLICT (id) DO NOTHING`, so a retried event is not stored twice.

## Failure behaviour

| Failure | What happens |
|---|---|
| Redis is down | `POST /events` returns `503`. `/readyz` fails. |
| Postgres is down | Events wait in Redis. The worker retries. `/readyz` fails. |
| Worker crashes mid-insert | The event may be retried. The `ON CONFLICT` rule prevents duplicates. |
| Bad event, repeated failures | Moved to `events:dead` for manual inspection. |

## Metrics (planned)

- `http_requests_total` by path and status
- `events_accepted_total`
- `events_stored_total`
- `events_failed_total`
- `queue_length`
- `db_insert_duration_seconds`

## Out of scope for now

Authentication, a UI, Kafka, multiple event types, and event deletion.

## Build order

1. API with an in-memory store
2. Postgres store
3. Redis queue and worker
4. Logs, health checks and metrics
5. Docker, then Kubernetes
6. CI
