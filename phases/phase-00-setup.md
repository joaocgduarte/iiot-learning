# Phase 00 — Setup & Foundations

[← Back to Roadmap](../ROADMAP.md)

---

## Goal

Get every piece of tooling, repository scaffolding, and workflow habit in place *before* touching any industrial concept. By the end of this phase, you should be able to run `docker compose up` and get a working (if trivial) multi-service stack, have a Go module that builds and tests cleanly, and have a GitHub repository that already looks professional — so that every phase from here on can focus entirely on Industrial IoT content instead of environment setup.

This phase deliberately contains **zero industrial content**. That starts in Phase 01.

---

## Estimated Duration

- **Weeks:** 1–2
- **Study hours:** ~20 hours total (10/week)

---

## Why This Matters

Industrial IoT Software Engineers work across a wide surface area: edge devices, message brokers, databases, dashboards, and CI/CD, usually all orchestrated with Docker Compose or Kubernetes. In real IIoT teams, a new engineer's first weeks are almost always spent getting comfortable with the existing repo layout, build tooling, and deployment scripts before writing a line of protocol code. This phase simulates that — except you're building the scaffolding yourself, which means you'll actually understand every piece of it later when something breaks at 11pm.

Getting this right also matters for the portfolio itself: hiring managers skim GitHub repos. A repository with a clean structure, a working Compose file, and a real CI badge on day one signals engineering maturity before they've read a single line of your protocol code.

---

## Learning Objectives

- [ ] I can scaffold a Go module with a sane project layout (`cmd/`, `internal/`, `pkg/` as needed).
- [ ] I can write a `docker-compose.yml` that runs multiple services and understand `depends_on`, networks, volumes, and environment variables.
- [ ] I can set up a basic GitHub Actions workflow that builds and tests a Go project on push.
- [ ] I understand and apply a clean Git commit/branch workflow (see [STUDY_GUIDE.md](../STUDY_GUIDE.md#how-to-use-github)).
- [ ] I can write a project README that a stranger could use to run the project cold.
- [ ] I have refreshed Go concurrency basics (goroutines, channels, context cancellation) enough to use them confidently in later services.

---

## Weekly Breakdown

### Week 1 — Repository, Go, and Docker Refresh

| Category | Details |
|-----------------|---------------------------------------------------------------------------------|
| Topics | Go project layout, Go modules, Go concurrency refresher, Docker fundamentals |
| Videos | "Go Modules Explained" (freeCodeCamp Go course, modules section, ~20 min) |
| Book Chapters | *Learning Go* (Bodner) — Ch. 1–2 (skim if already fluent), Ch. 13 (concurrency refresher) |
| Documentation | [go.dev/doc/modules](https://go.dev/doc/modules), [Docker Compose docs — Overview](https://docs.docker.com/compose/) |
| Hands-on Work | Initialize the repo, create the Go module, write a "hello edge" service that logs a heartbeat every second using a goroutine + ticker |
| Mini Project Piece | Repo scaffolding: full directory structure per [README.md](../README.md#repository-structure) |
| Expected Output | `git log` shows an initial commit with the full folder structure and a passing `go build ./...` |

### Week 2 — Docker Compose, CI, and Documentation Habits

| Category | Details |
|-----------------|---------------------------------------------------------------------------------|
| Topics | Docker Compose multi-service stacks, networks/volumes, GitHub Actions basics, documentation conventions |
| Videos | "Docker Compose Tutorial" (Docker official YouTube, ~25 min) |
| Book Chapters | *Docker Deep Dive* (Poulton) — Ch. on Compose only (skip Swarm chapters, not needed here) |
| Documentation | [GitHub Actions — Quickstart](https://docs.github.com/en/actions/quickstart), [Compose file reference](https://docs.docker.com/compose/compose-file/) |
| Hands-on Work | Write `docker-compose.yml` running the Week 1 Go service plus a placeholder second service (e.g. `postgres:16`); confirm they can reach each other over the Compose network |
| Mini Project Piece | GitHub Actions workflow: `go build`, `go vet`, `go test ./...` on every push |
| Expected Output | Green CI badge in the README; `docker compose up` starts both services without errors |

---

## Topics

**Go (refresher, applied)**
- Modules and `go.mod`/`go.sum`
- Project layout conventions (`cmd/`, `internal/`, `pkg/`)
- Goroutines and channels
- `context.Context` for cancellation and timeouts
- Structured logging (`log/slog` or `zerolog`)
- Table-driven tests

**Docker & Docker Compose**
- Images vs. containers
- `Dockerfile` basics (multi-stage builds for Go binaries)
- Compose services, networks, volumes
- Environment variable injection and `.env` files
- `depends_on` and startup ordering pitfalls

**Git & GitHub Workflow**
- Commit message conventions
- Branching for solo projects
- Tags for milestones
- `.gitignore` hygiene for secrets and build artifacts

**CI/CD (introductory)**
- GitHub Actions workflow syntax
- Build/test/vet pipeline for Go
- Status badges

---

## Resources

**Books**
| Resource | Why Useful | Read | Skip |
|----------|-----------|------|------|
| *Learning Go* — Jon Bodner (O'Reilly) | Best modern refresher for idiomatic Go, especially concurrency and error handling patterns you'll lean on heavily later | Ch. 1–2 (skim), Ch. 6 (errors), Ch. 13 (concurrency) | Ch. on generics if unfamiliar — nice-to-have, not required for this roadmap |
| *Docker Deep Dive* — Nigel Poulton | Clear, concise, practitioner-focused Docker book | Chapters on images, containers, and Compose | Docker Swarm chapters — not used anywhere in this roadmap |

**Official Documentation**
| Resource | Why Useful |
|----------|-----------|
| [go.dev/doc](https://go.dev/doc/) | Canonical Go reference; get comfortable navigating it now |
| [Docker Compose file reference](https://docs.docker.com/compose/compose-file/) | You will write and modify Compose files in every remaining phase |
| [GitHub Actions documentation](https://docs.github.com/en/actions) | CI/CD is added incrementally starting this phase, finished in Phase 08 |

**YouTube**
| Resource | Why Useful | Watch | Skip |
|----------|-----------|-------|------|
| Docker official "Docker Compose Tutorial" | Fast, accurate overview of Compose concepts | Full video (~25 min) | — |
| TechWorld with Nana — "Docker Compose in 15 minutes" | Good visual model for networks/volumes if the official docs feel too dry | Full video | — |

**Courses**
| Resource | Why Useful |
|----------|-----------|
| freeCodeCamp — "Learn Go Programming" (YouTube, free) | Free, thorough refresher; use only the modules/concurrency sections if you're already Go-proficient |

**Blog Posts**
| Resource | Why Useful |
|----------|-----------|
| "Standard Go Project Layout" (golang-standards/project-layout on GitHub) | Common reference point for structuring Go repos — use as inspiration, not gospel |

**GitHub Repositories**
| Resource | Why Useful |
|----------|-----------|
| [golang-standards/project-layout](https://github.com/golang-standards/project-layout) | Reference for `cmd/`, `internal/`, `pkg/` conventions used throughout this roadmap |

---

## Tools

| Tool | Why | When Used |
|--------------------|---------------------------------------------------------|------------------------------|
| Go 1.22+ | Language for every custom service in the platform | Every phase |
| Docker Desktop / Docker Engine + Compose plugin | Runs the entire platform locally | Every phase |
| Git + GitHub CLI (`gh`) | Version control and repo/PR management from the terminal | Every phase |
| VS Code or GoLand | Editor with strong Go tooling (gopls, debugging) | Every phase |
| `golangci-lint` | Catches style and correctness issues early | Every phase, wired into CI this phase |

---

## Hands-on Exercises

1. **(30 min)** Initialize the Go module and write a single `main.go` that starts a goroutine printing a heartbeat log line every second, cleanly shut down via `context.Context` and OS signal handling (`SIGINT`/`SIGTERM`).
2. **(30 min)** Write a `Dockerfile` that multi-stage builds the heartbeat service into a small final image (`FROM golang:1.22 AS build` → `FROM gcr.io/distroless/static` or `scratch`).
3. **(45 min)** Write a `docker-compose.yml` with the heartbeat service and a `postgres:16` container; confirm via `docker compose logs` that both start and the Postgres healthcheck passes.
4. **(30 min)** Write a GitHub Actions workflow (`.github/workflows/ci.yml`) running `go build ./...`, `go vet ./...`, and `go test ./...` on every push and PR.
5. **(20 min)** Write `.gitignore` covering Go build artifacts, `.env` files, and IDE folders; verify with `git status` that nothing sensitive is tracked.

---

## Mini Project

**Goal:** Stand up the repository skeleton and a minimal but real Docker Compose + CI pipeline that every future phase builds on top of.

**Architecture:**
```text
docker-compose.yml
 ├── heartbeat-service (Go)  ── logs a heartbeat, will later become the sensor simulator
 └── postgres (placeholder) ── will later become the historian in Phase 06
```

**Folder Structure:**
```text
industrial-iot-roadmap/
├── projects/
│   └── platform/
│       ├── docker-compose.yml
│       ├── go.mod
│       ├── cmd/
│       │   └── heartbeat/
│       │       └── main.go
│       ├── internal/
│       └── Dockerfile.heartbeat
├── .github/
│   └── workflows/
│       └── ci.yml
```

**Implementation Plan:**
1. Create `projects/platform/` as the root of the actual running system (this directory is what grows for the next 40 weeks).
2. Initialize the Go module (`go mod init github.com/<you>/industrial-iot-roadmap/projects/platform`).
3. Write the heartbeat service with clean shutdown handling.
4. Write the Dockerfile and Compose file.
5. Add the GitHub Actions workflow.
6. Write `projects/platform/README.md` documenting how to run the stack.

**Suggested Commits:**
```text
Initialize repository structure and top-level docs
Add Go module and heartbeat service with graceful shutdown
Add Dockerfile and docker-compose.yml for heartbeat + postgres
Add GitHub Actions CI workflow (build, vet, test)
Add platform README with run instructions
```

**Example Output:**
```text
$ docker compose up
heartbeat-1  | 2026-01-05T10:00:01Z INFO heartbeat tick=1
heartbeat-1  | 2026-01-05T10:00:02Z INFO heartbeat tick=2
postgres-1   | ... database system is ready to accept connections
```

**Future Improvements:** (to revisit in later phases)
- Replace the heartbeat service with the real sensor simulator (Phase 01).
- Add structured logging output (JSON) once log aggregation matters (Phase 06+).
- Add multi-stage build caching once CI run time becomes a concern (Phase 08).

---

## Portfolio Evolution

This phase adds the **foundation only** — no data-path component yet. Specifically, it establishes:
- The `projects/platform/` directory that every future phase will add services into.
- The base `docker-compose.yml` that every future phase will extend with new services.
- The CI pipeline that every future phase's code will run through.

Nothing in this phase appears in the architecture diagram from the README — it's the scaffolding the diagram gets built on top of, starting in Phase 01.

---

## GitHub Deliverables

- [ ] `projects/platform/` directory with working Go module
- [ ] `docker-compose.yml` running at least 2 services successfully
- [ ] `.github/workflows/ci.yml` with a passing green build
- [ ] `projects/platform/README.md` with setup/run instructions
- [ ] Root `README.md` and `ROADMAP.md` already committed (from repository setup)
- [ ] `.gitignore` covering secrets and build artifacts

---

## Definition of Done

- [ ] I understand every topic in this phase.
- [ ] I completed every hands-on exercise.
- [ ] I built the mini project and it runs via `docker compose up` from a clean clone.
- [ ] Everything is committed to GitHub with a green CI badge.
- [ ] Documentation (`projects/platform/README.md`) is complete and accurate.
- [ ] I can explain this phase's setup without notes.
- [ ] I could discuss my tooling/CI choices in an interview.

---

## Interview Questions

1. **Why use Docker Compose instead of running services directly on the host during development?**
   Compose gives you reproducible, isolated, declarative multi-service environments — anyone can clone the repo and get the exact same running system, which matters even more in IIoT where services often depend on specific broker/database versions.

2. **What's the difference between `CMD` and `ENTRYPOINT` in a Dockerfile?**
   `ENTRYPOINT` defines the fixed executable that always runs; `CMD` supplies default arguments to it that can be overridden at `docker run` time. Combining both gives a container a fixed behavior with configurable defaults.

3. **Why use a multi-stage Docker build for a Go service?**
   To keep the final image small and secure — the build stage has the full Go toolchain, but the final stage only needs the compiled static binary, often on a minimal or distroless base image.

4. **What does `depends_on` actually guarantee in Docker Compose, and what does it not guarantee?**
   It only guarantees container *start order*, not that the dependency is actually ready to accept connections. That's why healthchecks are used alongside `depends_on: condition: service_healthy` for real readiness.

5. **Why use `context.Context` for cancellation instead of a plain boolean flag or channel?**
   `context.Context` propagates cancellation and deadlines through a call chain uniformly, integrates with the standard library (HTTP clients, etc.), and avoids every function needing a custom cancellation mechanism.

6. **What's the purpose of `go vet` versus a linter like `golangci-lint`?**
   `go vet` catches a narrow set of correctness issues the compiler doesn't (e.g., wrong `Printf` verbs); `golangci-lint` aggregates many linters for style, potential bugs, and unused code.

7. **Why keep `internal/` separate from `pkg/` in a Go project layout?**
   `internal/` packages are enforced by the Go toolchain to be unimportable from outside the module, which is useful for genuinely private implementation details; `pkg/` (when used) signals code intended for external reuse.

8. **What goes wrong if you commit a `.env` file with real credentials to a public repo?**
   Credentials become permanently part of git history (even if later deleted, they remain in old commits) and can be scraped by bots within minutes of a public push — always `.gitignore` real secrets and commit only `.env.example`.

9. **Why set up CI in Phase 00 instead of waiting until the platform is more complete?**
   Establishing the build/test/vet pipeline early means every subsequent commit is validated automatically, catching regressions immediately rather than accumulating undetected breakage across 40 weeks.

10. **What's a graceful shutdown, and why does it matter for a service that will eventually talk to a message broker?**
    Graceful shutdown means handling termination signals to finish in-flight work and close connections cleanly (e.g., flushing an MQTT client's queued messages) instead of dying abruptly — this matters a lot once the service holds broker connections or database transactions.

11. **Why tag Git commits at phase boundaries instead of relying only on commit messages?**
    Tags give you a stable, named reference to check out the exact state of the platform at a milestone — useful for demonstrating progression or bisecting regressions later.

12. **What's the tradeoff between a monorepo (one repo, many services) and one repo per service?**
    A monorepo simplifies cross-service changes and keeps a coherent history (appropriate for a portfolio project meant to be read end-to-end); separate repos scale better for independent deploy cadences and team ownership boundaries, which matters more at production scale than in a learning project.

---

## Common Mistakes

- **Skipping graceful shutdown "for now."** It's tempting to `Ctrl+C` your way through early services, but shutdown handling is much easier to build in from the start than to retrofit once three services depend on clean teardown order.
- **Committing secrets before setting up `.gitignore`.** Set up `.gitignore` in your very first commit, not after you've already accidentally committed a `.env` file.
- **Over-engineering the folder structure on day one.** Don't create `pkg/`, `internal/`, and five subpackages before you have code that needs separating — start flat and split when a real boundary appears.
- **Treating Compose `depends_on` as a readiness guarantee.** This causes flaky "connection refused" errors on `docker compose up` that seem to disappear on retry — add real healthchecks instead of assuming start order equals readiness.
- **Writing CI that only lints, not builds/tests.** A CI badge that's green because it only checks formatting gives false confidence — make sure `go build` and `go test` are both actually part of the pipeline.

---

## Additional Reading

- ["12 Factor App"](https://12factor.net/) — still broadly relevant for how to structure configuration and process management, even for a non-SaaS platform like this one.
- Go blog: ["Error handling and Go"](https://go.dev/blog/error-handling-and-go) — worth a read if your error-handling instincts are rusty.

---

## End of Phase Summary

**What I learned:** How to scaffold a clean Go + Docker Compose + CI project from scratch, and re-established comfort with Go concurrency and graceful shutdown patterns.

**How this connects to the next phase:** Phase 01 introduces the actual industrial domain — the virtual sensor simulator you build there will slot directly into the `docker-compose.yml` and CI pipeline established here, using the exact same patterns (Go service, Dockerfile, Compose entry, CI build).

**How this improves my Industrial IoT Platform:** Nothing user-facing yet — this phase built the foundation (repo layout, Compose file, CI pipeline) that every subsequent phase's work will sit on top of.
