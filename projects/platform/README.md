# Platform

[![CI](https://github.com/joaocgduarte/iiot-learning/actions/workflows/ci.yml/badge.svg)](https://github.com/joaocgduarte/iiot-learning/actions/workflows/ci.yml)

This is the running system built throughout the [Industrial IoT Engineering roadmap](../../README.md) — one continuously-growing Go + Docker Compose stack, extended phase by phase rather than a series of disconnected demos. See [ROADMAP.md](../../ROADMAP.md#portfolio-evolution) for what gets added when.

## Goal

Phase 00 ([phases/phase-00-setup.md](../../phases/phase-00-setup.md)) stands up the scaffolding every later phase builds on: a Go module with a sane layout, a Docker Compose stack that starts cleanly, and CI that builds/vets/tests on every push. There's no industrial content yet — that starts in Phase 01, where `heartbeat` becomes the sensor simulator.

## Architecture

```text
docker-compose.yml
 ├── heartbeat (Go)  ── logs a heartbeat once a second; will become the sensor simulator (Phase 01)
 └── db (postgres:16) ── placeholder; will become the historian (Phase 06)
```

```text
platform/
├── cmd/
│   └── heartbeat/
│       └── main.go              # entrypoint: wires the service, handles SIGINT/SIGTERM
├── internal/
│   ├── domain/
│   │   └── heartbeat.go         # Heartbeat type + HeartbeatHandler interface
│   └── heartbeat/service/
│       ├── service.go           # ticker-driven implementation
│       └── service_test.go
├── docker-compose.yml
├── Dockerfile.heartbeat         # multi-stage build -> alpine
├── Makefile
└── go.mod
```

`heartbeat` ticks once a second, emits a `Heartbeat{Msg, Num}` over a channel, and shuts down cleanly on `SIGINT`/`SIGTERM` via `context.Context` cancellation. `db` is currently just a healthchecked Postgres container with no consumer yet.

## Prerequisites

- Go 1.26+
- Docker Engine + Compose plugin

## Running the stack

```bash
make up    # docker compose up -d --build
make logs  # tail all service logs (add s=<service> to scope, e.g. s=heartbeat)
make ps    # show status of running services
make down  # stop and remove all services
```

Expected output (`make logs s=heartbeat`):

```text
heartbeat-1  | 2026/07/12 19:17:48 INFO heartbeat tick=1
heartbeat-1  | 2026/07/12 19:17:49 INFO heartbeat tick=2
```

`db` exposes Postgres on `localhost:5432` (user `myuser`, db `dummy` — see `docker-compose.yml`); `heartbeat` waits on its healthcheck via `depends_on: condition: service_healthy` before starting.

## Building and testing locally

```bash
make build     # builds every cmd/* binary into bin/ (picked up automatically)
make vet       # go vet ./...
make test      # go test ./...
make test-race # go test -race -cover ./...
make fmt       # fail if any file isn't gofmt'ed
make ci        # fmt + vet + test + build, same as GitHub Actions
```

CI ([.github/workflows/ci.yml](../../.github/workflows/ci.yml)) runs `vet`, `test-race`, and `build` on every push/PR that touches this directory.

## Known limitations

- `db` has no schema or consumer yet — it's a placeholder container until Phase 06 (historian).
- `heartbeat` only logs to stdout; no persistence, metrics, or health endpoint.
- No `.env`/config layer yet — Postgres credentials are hardcoded in `docker-compose.yml` for local dev only.

## Future improvements

- Replace `heartbeat` with the real sensor simulator (Phase 01).
- Add structured JSON logging once log aggregation matters (Phase 06+).
- Add multi-stage build caching once CI run time becomes a concern (Phase 08).
