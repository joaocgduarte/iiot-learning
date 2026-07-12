# Phase 08 — Capstone

[← Back to Roadmap](../ROADMAP.md)

---

## Goal

Harden the entire Industrial IoT Platform built across Phases 00–07 into a polished, production-shaped, interview-ready portfolio piece. This phase adds no new architectural layer — it adds **CI/CD, testing discipline, security review, monitoring, and a full documentation pass**, and turns the finished project into a narrative you can present confidently, unaided, in an interview.

---

## Estimated Duration

- **Weeks:** 36–40 (5 weeks)
- **Study hours:** ~50 hours total (10/week)

---

## Why This Matters

The difference between "a project I built" and "a project I'd stand behind in production" is exactly what this phase builds — and it's what separates a portfolio that gets you an interview from one that gets you an offer. Hiring managers for Industrial IoT Software Engineer roles are evaluating not just whether you understand MQTT or Modbus, but whether you think like an engineer who has operated real systems: do you have tests, do you have CI, have you thought about security, can you observe your own system's health, and — critically — can you talk about tradeoffs and things you'd do differently. This phase is where all of that becomes concretely true of your platform, and where you rehearse turning 40 weeks of work into a coherent, confident interview narrative.

---

## Learning Objectives

- [ ] I have a complete CI/CD pipeline (GitHub Actions) that builds, tests, and validates every service in the platform on every push.
- [ ] I have meaningful test coverage across the platform's core logic (protocol clients, buffering, alarm detection, API endpoints).
- [ ] I have performed a basic security review of the platform (secrets handling, MQTT/API authentication, dependency vulnerabilities) and addressed or explicitly documented known gaps.
- [ ] I have platform-level monitoring (Prometheus metrics + a Grafana dashboard) showing the health of the platform's own services, not just the industrial process data.
- [ ] I have a complete, polished top-level architecture write-up tying every phase's contribution together.
- [ ] I can present the entire platform end-to-end, unaided, in under 10 minutes, and go deep on any single layer on request.

---

## Weekly Breakdown

### Week 36 — CI/CD Completion

| Category | Details |
|---|---|
| Topics | Multi-service CI pipelines, build matrix for multi-arch images, running integration tests against Compose in CI |
| Videos | — |
| Book Chapters | — |
| Documentation | GitHub Actions — matrix builds, `docker/build-push-action`, service containers for integration testing |
| Hands-on Work | Extend `ci.yml` to build/test every service in the platform, not just the original Phase 00 heartbeat service |
| Mini Project Piece | Full CI pipeline: build + unit test every Go service; spin up Compose in CI and run a basic smoke test against the running stack |
| Expected Output | A single green CI run building, testing, and smoke-testing the entire platform on every push |

### Week 37 — Test Coverage Pass

| Category | Details |
|---|---|
| Topics | Table-driven tests for protocol parsing logic, testing the store-and-forward buffer's edge cases, testing alarm state-transition logic, basic API endpoint tests |
| Videos | — |
| Book Chapters | — |
| Documentation | — |
| Hands-on Work | Write or complete tests for: Modbus/OPC UA data parsing, buffer eviction behavior, alarm threshold/state transitions, REST API handlers |
| Mini Project Piece | Fill test coverage gaps across `internal/` packages; add `go test ./...` coverage reporting to CI |
| Expected Output | Meaningful (not 100%, but deliberate) test coverage across core logic, visible in CI output |

### Week 38 — Security Review

| Category | Details |
|---|---|
| Topics | Secrets management review, MQTT broker ACLs and TLS review, API authentication, dependency vulnerability scanning, revisiting OPC UA security policy (from Phase 04's "None" simplification) |
| Videos | — |
| Book Chapters | NIST SP 800-82 — revisit §5 (Recommended Practices) with fresh eyes, now that the whole platform exists |
| Documentation | `govulncheck` documentation; Mosquitto ACL file documentation |
| Hands-on Work | Run `govulncheck` against the codebase; add Mosquitto ACLs restricting which client can publish/subscribe to which topic prefixes; add basic API authentication (e.g., a shared API key or JWT) to `backend-api`; upgrade OPC UA client/simulator to a real security policy if time allows |
| Mini Project Piece | Apply security hardening fixes found; document any known, deliberately-deferred gaps and why they were deferred |
| Expected Output | `SECURITY.md` documenting the platform's security posture, what was hardened, and what's explicitly out of scope for a learning project |

### Week 39 — Platform Self-Monitoring

| Category | Details |
|---|---|
| Topics | Instrumenting Go services with Prometheus metrics, building an "operations" Grafana dashboard distinct from the SCADA process dashboard (service health, not process data) |
| Videos | Prometheus official "Getting Started" guide walkthrough |
| Book Chapters | — |
| Documentation | `prometheus/client_golang` documentation |
| Hands-on Work | Add a `/metrics` endpoint to `backend-api` and `edge-gateway` (buffer depth, message throughput, error counts); add Prometheus to Compose scraping both |
| Mini Project Piece | Build a second Grafana dashboard: platform operations (service uptime, buffer depth, ingestion rate, error rate) — separate from the Phase 06 SCADA process dashboard |
| Expected Output | Two distinct, working Grafana dashboards: one for the simulated industrial process, one for the platform's own operational health |

### Week 40 — Documentation Pass and Interview Rehearsal

| Category | Details |
|---|---|
| Topics | Full architecture write-up, README polish across the whole repo, interview narrative construction |
| Videos | — |
| Book Chapters | — |
| Documentation | — |
| Hands-on Work | Full read-through and polish of every README in the repo; verify every diagram matches the current, final architecture; do at least one full mock interview walkthrough of the platform |
| Mini Project Piece | Final `projects/platform/README.md` rewrite: complete architecture overview, all layers, all tradeoffs, all "future improvements" consolidated; record or write out your 2-minute platform overview narrative |
| Expected Output | A repository a stranger could clone, run, and understand end-to-end from documentation alone; a rehearsed, confident interview narrative for the whole project |

---

## Topics

**CI/CD**
- Multi-service build/test pipelines
- Docker multi-arch build matrices in CI
- Running integration/smoke tests against a live Compose stack in CI

**Testing**
- Table-driven tests for protocol/data parsing logic
- Testing concurrent/buffering logic for edge cases (full buffer, rapid reconnect cycles)
- API handler testing

**Security**
- Secrets management (env vars, `.gitignore`, avoiding hardcoded credentials)
- MQTT broker ACLs
- API authentication (API keys or JWT, at a foundational level)
- Dependency vulnerability scanning (`govulncheck`)
- Revisiting deferred security simplifications from earlier phases (e.g., OPC UA `SecurityPolicy: None`)

**Monitoring**
- Prometheus metrics instrumentation in Go (`prometheus/client_golang`)
- The distinction between process data (SCADA dashboard) and platform operations data (this phase's new dashboard)

**Documentation & Communication**
- Writing a complete system architecture document
- Constructing and rehearsing a technical narrative for an interview

---

## Resources

**Books**
| Resource | Why Useful | Read | Skip |
|----------|-----------|------|------|
| NIST SP 800-82 | Revisit §5 (Recommended Practices) now that the full platform exists, for a more concrete second pass | §5 | Re-reading earlier conceptual sections already covered in Phase 01 |

**Official Documentation**
| Resource | Why Useful |
|----------|-----------|
| GitHub Actions — matrix builds, service containers | Needed to extend CI to the full platform |
| `prometheus/client_golang` documentation | Instrumentation library for Go services |
| `govulncheck` documentation (go.dev) | Official Go vulnerability scanning tool |
| Mosquitto ACL file documentation | Needed to implement topic-level access control |

**YouTube**
| Resource | Why Useful | Watch | Skip |
|----------|-----------|-------|------|
| Prometheus official "Getting Started" video/guide | Fast, accurate instrumentation walkthrough | Full guide | Advanced federation/HA setup content — out of scope at this project's scale |

**Courses**
| Resource | Why Useful |
|----------|-----------|
| — (this phase is primarily applied hardening work across material already learned) | No new course required |

**Blog Posts**
| Resource | Why Useful |
|----------|-----------|
| "How to Prepare for a Systems Design Interview" style posts, applied to your own project | Useful framing for the Week 40 interview rehearsal work |

**GitHub Repositories**
| Resource | Why Useful |
|----------|-----------|
| [prometheus/client_golang](https://github.com/prometheus/client_golang) | Prometheus Go instrumentation library |
| [golang/vuln](https://github.com/golang/vuln) (`govulncheck`) | Official Go vulnerability scanner |

---

## Study Priority

**Essentials (unlocks exercises 1–5 and the mini project)**
- GitHub Actions docs — matrix builds, service containers; needed for exercises 1–2 (CI extension + smoke test)
- `govulncheck` documentation (go.dev) — needed for exercise 3
- Mosquitto ACL file documentation — needed for exercise 4
- `prometheus/client_golang` documentation — needed for exercise 5
- NIST SP 800-82 — §5 (Recommended Practices), revisited with the full platform now in mind — directly informs `SECURITY.md`

**Good to Know**
- Prometheus official "Getting Started" guide/video
- "How to Prepare for a Systems Design Interview"-style posts, applied to your own project — useful for the Week 40 narrative rehearsal (exercise 6)

**Totally Optional**
- "The Twelve-Factor App" (12factor.net) — final revisit against the finished platform
- General "how to talk about your projects in interviews" resources

---

## Tools

| Tool | Why | When Used |
|------|-----|-----------|
| `govulncheck` | Scans Go code and dependencies for known vulnerabilities | This phase, ideally wired into CI going forward |
| `prometheus/client_golang` | Instruments Go services with metrics | This phase |
| Prometheus (already planned in the architecture) | Scrapes and stores platform operational metrics | This phase |
| GitHub Actions (extended) | Full-platform CI/CD | This phase |

---

## Hands-on Exercises

1. **(45 min)** Extend the CI workflow to build and test every service in the platform via a build matrix.
2. **(45 min)** Write a smoke test that runs `docker compose up` in CI and confirms the dashboard/API responds successfully before tearing down.
3. **(60 min)** Run `govulncheck` against the codebase, triage findings, and fix or explicitly document each one.
4. **(45 min)** Add Mosquitto ACLs so `sensor-simulator` can only publish (not subscribe) and `backend-api` can only subscribe (not publish) to the relevant topic prefixes.
5. **(45 min)** Add a `/metrics` Prometheus endpoint to `edge-gateway` exposing buffer depth and message counts.
6. **(30 min)** Write and time yourself giving a 2-minute spoken overview of the entire platform, then refine it.

---

## Mini Project

**Goal:** Harden the complete platform with full CI/CD, meaningful test coverage, a security review, platform self-monitoring, and a final documentation and interview-narrative pass.

**Architecture (additions only — no new data-path boxes, this phase wraps the existing architecture):**
```text
GitHub Actions
  ├── build + test every service (matrix)
  └── docker compose smoke test

edge-gateway ──┐
backend-api  ──┴──► /metrics ──► Prometheus ──► Grafana (ops dashboard, NEW — separate from SCADA dashboard)

mosquitto (ACLs added)
backend-api (API auth added)
```

**Folder Structure:**
```text
.github/workflows/
└── ci.yml                  (extended: matrix build/test, Compose smoke test)
projects/platform/
├── internal/*/*_test.go    (test coverage across all packages)
├── deploy/
│   ├── mosquitto/
│   │   └── acl.conf         (new)
│   └── prometheus/
│       └── prometheus.yml   (new)
├── SECURITY.md              (new)
└── README.md                (final rewrite)
```

**Implementation Plan:**
1. Extend CI to a build matrix covering every service, plus a Compose-based smoke test stage.
2. Fill test coverage gaps identified across `internal/` packages; wire coverage reporting into CI.
3. Run `govulncheck`; fix findings or document deferrals in `SECURITY.md`; add Mosquitto ACLs; add basic API authentication to `backend-api`.
4. Instrument `edge-gateway` and `backend-api` with Prometheus metrics; add Prometheus to Compose; build the operations Grafana dashboard.
5. Rewrite `projects/platform/README.md` as the definitive, final architecture document; verify every diagram is current.
6. Write and rehearse the 2-minute platform overview and prepare deep-dive notes per layer.

**Suggested Commits:**
```text
Extend CI to build/test matrix across all platform services
Add Compose-based smoke test stage to CI
Add missing unit tests across internal packages; wire coverage into CI
Run govulncheck and fix/document findings in SECURITY.md
Add Mosquitto ACLs restricting per-service topic access
Add API authentication to backend-api
Instrument edge-gateway and backend-api with Prometheus metrics
Add Prometheus service and operations Grafana dashboard
Final rewrite of projects/platform/README.md and architecture diagram
```

**Example Output:**
```text
CI:  ✓ build (6 services)  ✓ test (coverage: 71%)  ✓ compose smoke test
$ govulncheck ./...
No vulnerabilities found.
Grafana "Platform Operations" dashboard:
  edge-gateway uptime: 48h12m   buffer depth: 0/1000   ingestion rate: 3.2 msg/s   error rate: 0.0%
```

**Future Improvements:**
- Add distributed tracing across the ingestion path (sensor → gateway → broker → API → DB) as a stretch goal beyond this roadmap's scope.
- Add automated deployment to the Raspberry Pi from CI (currently manual per Phase 07).
- Add a proper secrets manager instead of `.env`-based configuration if extending this project professionally.

---

## Portfolio Evolution

This phase adds **no new architecture box** — it wraps the entire platform built across Phases 00–07 with CI/CD, tests, security hardening, and self-monitoring, and produces the final, polished documentation. This is the phase where the project transitions from "a working system" to "a portfolio piece ready to support real job applications."

---

## GitHub Deliverables

- [ ] Extended `.github/workflows/ci.yml` (matrix build/test + Compose smoke test)
- [ ] Test files across all `internal/` packages with coverage reporting
- [ ] `SECURITY.md`
- [ ] `deploy/mosquitto/acl.conf`
- [ ] API authentication in `backend-api`
- [ ] `deploy/prometheus/prometheus.yml` + Prometheus in Compose
- [ ] Operations Grafana dashboard (provisioned, alongside the existing SCADA dashboard)
- [ ] Final, complete `projects/platform/README.md`
- [ ] Final architecture diagram reflecting the complete platform

---

## Definition of Done

- [ ] I understand every topic in this phase.
- [ ] I completed every hands-on exercise.
- [ ] I built the project and CI is fully green across the whole platform.
- [ ] Everything is committed to GitHub.
- [ ] Documentation is complete and final.
- [ ] I can explain the entire 40-week platform, end to end, without notes.
- [ ] I could confidently discuss any layer of this platform in an interview.

---

## Interview Questions

1. **Walk me through this platform end to end, from sensor to dashboard.**
   *(This is the phase's core rehearsed answer — see your own 2-minute narrative from Week 40; it should trace Virtual Sensors → PLC Simulator → Modbus/OPC UA → Edge Gateway → MQTT → Backend API → PostgreSQL → Grafana, naming the phase each layer was built in and one key design decision at each step.)*

2. **What would you change if this needed to support 10,000 sensors instead of 3?**
   The historian schema and query patterns would need real time-series-optimized storage (e.g., TimescaleDB or a dedicated historian), the MQTT broker would need clustering/sharding consideration, and the Edge Gateway's buffering strategy would need to account for much higher throughput per device — this project's simplifications (single PostgreSQL instance, single broker) were reasonable at learning scale but are explicit, named tradeoffs, not oversights.

3. **What's the single biggest simplification in this platform versus a real production industrial deployment, and why was it acceptable here?**
   Running with minimal/no OPC UA security policy and a single-instance, non-redundant broker and database are the biggest simplifications — acceptable because the learning goal was protocol/architecture fluency across the full stack rather than production-grade high availability, and both are explicitly documented as deferred rather than silently ignored.

4. **How do you know your CI pipeline actually catches real regressions, not just style issues?**
   Because it runs a genuine build, unit tests with real coverage across core logic (protocol parsing, buffering, alarms, API handlers), and a Compose-based smoke test that exercises the full running stack — not just linting, which is a common trap that gives false confidence.

5. **What security gaps does this platform still have, and why weren't they fully closed?**
   *(Answer directly from your own `SECURITY.md` — e.g., "the MQTT broker uses self-signed certs rather than a real CA-issued chain, acceptable for a local learning deployment but would need a proper PKI in production.")* Being able to name specific, real gaps confidently (rather than claiming the system is fully secure) is itself a strong interview signal.

6. **How would you debug a report that sensor data is missing from the dashboard for the last hour?**
   Check each layer of the pipeline in order: is `edge-gateway` still running and polling (check its metrics/buffer depth), is MQTT connectivity healthy, is `backend-api`'s ingestion still consuming and writing to PostgreSQL, and finally whether Grafana's query range/data source is correct — the platform's own operations dashboard (built this phase) is designed to answer most of this without needing to SSH into individual containers.

7. **Why does the platform have two separate Grafana dashboards instead of one?**
   They serve different audiences and purposes: the SCADA dashboard shows the simulated industrial process (what an operator cares about), while the operations dashboard shows the platform's own software health (what an SRE/on-call engineer cares about) — conflating them would make both less useful for their respective audience.

8. **What was the hardest bug you hit across this entire project, and how did you find it?**
   *(Answer from your own notes — likely candidates: an off-by-one Modbus register bug from Phase 04, a silent MQTT resubscribe-after-reconnect bug from Phase 03, or a buffer/memory growth issue discovered during the Phase 07 48-hour run — the specificity of a real bug story is exactly what makes this answer strong.)*

9. **If you had another 6 months, what would you build next on top of this platform?**
   *(Answer from your own judgment — reasonable answers include: full Sparkplug B protobuf compliance, a real historian database (TimescaleDB), distributed tracing, a proper secrets manager, or extending the ladder logic to a more complex multi-routine control scenario.)*

10. **How does your backend/distributed-systems background specifically show up in how you built this platform?**
    Point to concrete decisions: choosing QoS 1 over 2 based on idempotency reasoning familiar from at-least-once messaging systems, designing the store-and-forward buffer using the same partial-failure reasoning as distributed systems literature, and building the backend API and historian schema with the same rigor as any production REST service — this platform isn't "a backend engineer pretending to know OT," it's a backend engineer's skill set deliberately extended into OT.

---

## Common Mistakes

- **Treating this phase as optional polish rather than core work.** The hardening and documentation done here is a large part of what makes the difference between a portfolio that gets read past the README and one that doesn't — don't rush it to "finish the roadmap."
- **Writing `SECURITY.md` as a list of everything that's insecure with no reasoning.** The goal is to demonstrate judgment — for each gap, explain *why* it's an acceptable simplification for a learning project and what you'd do differently in production, not just enumerate weaknesses.
- **Chasing 100% test coverage instead of meaningful coverage.** Testing the genuinely tricky logic (buffer eviction edge cases, alarm state transitions, protocol parsing edge cases) matters far more than mechanically covering every trivial getter/setter.
- **Skipping the actual interview rehearsal because "I understand it, I don't need to practice saying it."** Explaining a complex system fluently out loud, under mild pressure, is a distinct skill from silently understanding it — this is exactly the skill that determines how Phase 08's work (and the whole roadmap) actually lands in a real interview.
- **Letting documentation drift from the final architecture.** After 40 weeks of incremental changes, diagrams and READMEs written in Phase 01–03 can easily be stale — the Week 40 full read-through and reconciliation pass is not busywork, it's the last check that the repository is trustworthy as a portfolio artifact.

---

## Additional Reading

- "The Twelve-Factor App" (12factor.net) — worth a final revisit now that the whole platform exists, to see how many factors it satisfies and which it deliberately doesn't.
- Any well-regarded "how to talk about your projects in interviews" resource — useful alongside your own Week 40 narrative rehearsal.

---

## End of Phase Summary

**What I learned:** How to hardening a multi-service platform for real-world credibility — full CI/CD, meaningful test coverage, a security review with explicit tradeoff documentation, platform self-monitoring, and how to turn 40 weeks of incremental work into a coherent, confidently-presented interview narrative.

**How this connects to the next phase:** There is no next phase — this is the capstone. The "next phase" is applying: using this repository as the centerpiece of applications to Industrial IoT Software Engineer, Edge Software Engineer, and related roles, and continuing to extend the platform opportunistically as you keep learning.

**How this improves my Industrial IoT Platform:** The platform is now fully tested, secured (with explicitly documented tradeoffs), observable at both the process and platform-operations level, deployed on real edge hardware, and completely documented — a finished, credible, production-shaped Industrial IoT Platform spanning Virtual Sensors through Raspberry Pi Deployment, built and understood one phase at a time over 40 weeks.
