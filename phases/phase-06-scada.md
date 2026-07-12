# Phase 06 — SCADA

[← Back to Roadmap](../ROADMAP.md)

---

## Goal

Learn SCADA (Supervisory Control and Data Acquisition) architecture: supervisory control concepts, historians, alarms, and HMI (Human-Machine Interface) design principles. Build the platform's **backend API**, a **PostgreSQL-backed historian**, and a **Grafana dashboard** that behaves like a real SCADA HMI — the first phase where the platform produces something genuinely demo-able to a non-technical audience.

---

## Estimated Duration

- **Weeks:** 26–30 (5 weeks)
- **Study hours:** ~50 hours total (10/week)

---

## Why This Matters

SCADA systems are the primary way plant operators and engineers actually see and interact with what's happening in a facility — nearly every Industrial IoT Software Engineer role touches SCADA-adjacent work: building the data pipelines that feed a SCADA historian, building APIs that expose that data to modern tooling, or building the next-generation dashboards that are gradually replacing legacy HMI software. This phase is also where your backend engineering background pays off most directly and visibly: designing a good historian schema, building a clean REST API, and reasoning about alarm/threshold logic are exactly the skills you already have, now applied to an unfamiliar but learnable domain.

This phase also produces the most visually impressive portfolio artifact so far — a working Grafana dashboard is immediately legible to a hiring manager in a way that backend service code alone isn't.

---

## Learning Objectives

- [ ] I can explain SCADA architecture: data acquisition, supervisory control, and the HMI layer.
- [ ] I can explain what a historian is (revisited from Phase 01) and design a schema for one in PostgreSQL.
- [ ] I can explain alarm/event management concepts: thresholds, alarm states (active/acknowledged/cleared), alarm flooding, and why alarm design is a real engineering discipline, not an afterthought.
- [ ] I can explain HMI design principles (e.g., high-performance HMI / ISA-101 concepts) at a foundational level.
- [ ] I have built a Go backend API that ingests MQTT data and writes it to PostgreSQL.
- [ ] I have built a Grafana dashboard displaying live and historical data with alarm-style visual thresholds.

---

## Weekly Breakdown

### Week 26 — SCADA Architecture and Historian Design

| Category | Details |
|---|---|
| Topics | SCADA architecture overview (data acquisition, supervisory control, HMI), historian schema design for time-series industrial data |
| Videos | RealPars — "What is SCADA?" (~15 min) |
| Book Chapters | *Industrial Automation: Hands On* (Lamb) — SCADA chapter |
| Documentation | PostgreSQL docs — indexing and partitioning basics (relevant to time-series-style tables) |
| Hands-on Work | Design a PostgreSQL schema for storing sensor readings (tag name, timestamp, value, quality) plus an events/alarms table |
| Mini Project Piece | Add PostgreSQL to Compose (upgrading the Phase 00 placeholder); apply the historian schema as a migration |
| Expected Output | PostgreSQL running with the historian schema applied; schema diagram in `diagrams/` |

### Week 27 — Backend API: Ingesting MQTT Into PostgreSQL

| Category | Details |
|---|---|
| Topics | Building a Go service that subscribes to MQTT and writes to PostgreSQL, batch vs. per-message inserts, basic database connection pooling |
| Videos | — |
| Book Chapters | — |
| Documentation | `pgx` (Go PostgreSQL driver) documentation |
| Hands-on Work | Write a Go service subscribing to `plant/#` and inserting each reading into the historian table |
| Mini Project Piece | Build `backend-api`'s ingestion component: MQTT subscriber → PostgreSQL writer |
| Expected Output | Querying PostgreSQL directly (`psql`) shows live sensor readings accumulating in real time |

### Week 28 — Backend API: Query Endpoints

| Category | Details |
|---|---|
| Topics | REST API design for time-series queries (latest value, range query, aggregation), pagination for large historical ranges |
| Videos | — |
| Book Chapters | — |
| Documentation | — |
| Hands-on Work | Design and implement REST endpoints: `GET /tags/{tag}/latest`, `GET /tags/{tag}/history?from=&to=` |
| Mini Project Piece | Add REST query endpoints to `backend-api`; write basic API tests |
| Expected Output | `curl` against `backend-api` returns correct latest and historical values, verified against direct DB queries |

### Week 29 — Grafana Dashboard and Alarm Concepts

| Category | Details |
|---|---|
| Topics | Alarm/event concepts (thresholds, active/acknowledged/cleared states, alarm flooding and rationalization), HMI design principles (ISA-101 high-performance HMI concepts) |
| Videos | RealPars — "What is Alarm Management?" (~15 min); a short "High Performance HMI" explainer if available |
| Book Chapters | — |
| Documentation | Grafana documentation — PostgreSQL data source, alerting basics |
| Hands-on Work | Connect Grafana to PostgreSQL; build a first panel showing live tank-level data with a threshold-colored gauge |
| Mini Project Piece | Build the core Grafana dashboard: live values, historical trend panels, threshold-based coloring |
| Expected Output | Grafana dashboard showing at least 3 panels: live gauge, historical trend, and a simple alarm-state indicator |

### Week 30 — Alarms End-to-End and Dashboard Polish

| Category | Details |
|---|---|
| Topics | Implementing alarm detection logic, alarm state transitions, HMI-inspired dashboard layout/coloring conventions (avoiding "Christmas tree" alarm screens) |
| Videos | — |
| Book Chapters | — |
| Documentation | — |
| Hands-on Work | Implement threshold-crossing detection in `backend-api` (or a small dedicated service) writing alarm events to the events table; surface active alarms in Grafana |
| Mini Project Piece | Finish alarm pipeline end-to-end; polish dashboard layout following high-performance HMI principles (muted palette except for real alarm states) |
| Expected Output | Manually pushing the simulated tank level past a threshold produces a visible, correctly colored alarm in Grafana within a few seconds |

---

## Topics

**SCADA Architecture**
- Data acquisition layer
- Supervisory control layer
- HMI (Human-Machine Interface) layer
- Relationship to the Purdue Model (Level 2, revisited from Phase 01)

**Historian Design**
- Tag-based time-series data modeling (tag name, timestamp, value, quality/status)
- Data quality/status flags (good, bad, uncertain)
- Retention and downsampling/aggregation strategies (conceptual, applied lightly at this project's scale)

**Alarm & Event Management**
- Thresholds (high, high-high, low, low-low)
- Alarm states: active, acknowledged, cleared
- Alarm flooding and rationalization (why too many alarms is a real, documented industry problem)
- Basic event logging distinct from continuous historian data

**HMI Design Principles**
- ISA-101 high-performance HMI concepts (muted palettes, reserving color for genuine abnormal states)
- Avoiding "Christmas tree" dashboards (excessive color/decoration obscuring what actually matters)

**Backend API**
- REST endpoint design for time-series data (latest value, ranged history, aggregation)
- MQTT-to-database ingestion patterns
- Connection pooling and basic query performance considerations

---

## Resources

**Books**
| Resource | Why Useful | Read | Skip |
|----------|-----------|------|------|
| *Industrial Automation: Hands On* (Lamb) | Continues the practitioner framing, now covering SCADA specifically | SCADA chapter | — |

**Official Documentation**
| Resource | Why Useful |
|----------|-----------|
| PostgreSQL documentation — indexing, partitioning | Directly informs the historian schema design |
| Grafana documentation — data sources, panels, alerting | The dashboard tool used throughout this phase and reused in Phase 07–08 |
| `jackc/pgx` GoDoc | Go PostgreSQL driver used in `backend-api` |

**YouTube**
| Resource | Why Useful | Watch | Skip |
|----------|-----------|-------|------|
| RealPars — "What is SCADA?" and "What is Alarm Management?" | Continues the reliable explainer series | Both videos | — |
| Grafana official tutorial videos | Practical dashboard-building walkthroughs | Getting-started + PostgreSQL data source videos | Enterprise-only feature videos — not relevant to this project |

**Courses**
| Resource | Why Useful |
|----------|-----------|
| Grafana Labs free "Grafana Fundamentals" course (grafana.com) | Structured, official, free introduction directly applicable to this phase's dashboard work |

**Blog Posts**
| Resource | Why Useful |
|----------|-----------|
| "High Performance HMI" explainer articles (search for ISA-101-aligned content) | Grounds the dashboard design work in an actual industry standard rather than arbitrary visual choices |

**GitHub Repositories**
| Resource | Why Useful |
|----------|-----------|
| [jackc/pgx](https://github.com/jackc/pgx) | Go PostgreSQL driver |
| [grafana/grafana](https://github.com/grafana/grafana) | Reference for advanced panel/provisioning configuration if needed beyond the docs |
| [timescale/timescaledb](https://github.com/timescale/timescaledb) | Postgres extension used in the optional hypertable stretch exercise — ships as a drop-in Docker image (`timescale/timescaledb`) so it's a config change, not a rewrite |

---

## Study Priority

**Essentials (unlocks exercises 1–7 and the core mini project)**
- RealPars — "What is SCADA?"
- PostgreSQL docs — indexing and partitioning basics; needed for exercise 1 (schema design)
- `jackc/pgx` GoDoc — needed for exercises 2–4 (`backend-api` ingestion + REST endpoints)
- Grafana documentation — PostgreSQL data source, alerting basics; needed for exercise 5
- RealPars — "What is Alarm Management?" — needed for exercise 6

**Good to Know**
- *Industrial Automation: Hands On* (Lamb) — SCADA chapter
- "High Performance HMI" / ISA-101-aligned explainer articles — needed for exercise 7 (dashboard redesign)
- Grafana Labs free "Grafana Fundamentals" course — structured alternative/supplement to the docs

**Totally Optional**
- TimescaleDB docs (only if attempting the stretch exercise 8)
- Regional SCADA/HMI tool exposure — CODESYS, Siemens WinCC/TIA Portal, or Ignition (pick one based on target market, stretch exercise 9)
- `grafana/grafana` repo — advanced panel/provisioning reference beyond the docs

**Regional SCADA/HMI Exposure (stretch, pick one based on target market)**
| Resource | Why Useful |
|----------|-----------|
| CODESYS (free trial, codesys.com) | Vendor-neutral IEC 61131-3 runtime used across many EU automation vendors (WAGO, Beckhoff, Festo, Bosch Rexroth) — good general default if targeting the EU market broadly |
| Siemens WinCC / TIA Portal (trial license) | Dominant in DACH and much of continental Europe wherever Siemens PLCs are installed — worth it specifically if targeting Siemens-heavy shops |
| Ignition (Inductive Automation, free trial) + free "Inductive University" certification | The most commonly named SCADA platform in US postings; growing but not dominant in the EU — still worth the free cert if open to US-remote or water/wastewater/food-and-bev roles |

---

## Tools

| Tool | Why | When Used |
|------|-----|-----------|
| PostgreSQL (upgraded from Phase 00 placeholder) | Historian data store | This phase onward |
| TimescaleDB extension (optional) | Purpose-built time-series storage on top of Postgres — try it against the same schema to compare with vanilla Postgres | Stretch exercise, this phase |
| Grafana | SCADA-style dashboard and alerting | This phase onward |
| `jackc/pgx` (Go) | PostgreSQL driver for `backend-api` | This phase onward |
| `golang-migrate` or similar | Manage historian schema migrations cleanly | This phase onward |
| `psql` CLI | Manual database inspection while developing | This phase |

---

## Hands-on Exercises

1. **(45 min)** Design a PostgreSQL schema for tag-based time-series data plus an events/alarms table; diagram it.
2. **(45 min)** Write a Go service subscribing to an MQTT topic and inserting each message into PostgreSQL.
3. **(45 min)** Implement a REST endpoint returning the latest value for a given tag, backed by a real query.
4. **(45 min)** Implement a REST endpoint returning a time-ranged history for a tag, with pagination.
5. **(30 min)** Connect Grafana to PostgreSQL and build a single panel showing a live gauge with threshold-based coloring.
6. **(45 min)** Implement basic threshold-crossing alarm detection logic and write resulting alarm events to the events table.
7. **(30 min)** Redesign your first dashboard draft using high-performance HMI principles: remove unnecessary color, reserve red/yellow strictly for real alarm states.
8. **(stretch, ~2 hrs)** Convert the historian table to a TimescaleDB hypertable (`SELECT create_hypertable(...)`) instead of plain PostgreSQL; compare query performance for a ranged aggregation query before/after. TimescaleDB and InfluxDB come up constantly in real historian work — this is cheap to try now and gives you a concrete, first-hand answer to "why not just use vanilla Postgres at scale?" instead of a textbook one.
9. **(stretch, ~3–4 hrs)** Spend a session in a real commercial/semi-commercial SCADA/HMI tool connected to this phase's Modbus/OPC UA simulators, purely for exposure — this project's own dashboard stays on Grafana, this is about not being a total stranger to the tools you'll be asked about in an interview. Pick based on your target market: **CODESYS** (free trial, vendor-neutral IEC 61131-3 runtime used by WAGO/Beckhoff/Festo/Bosch Rexroth — good general EU choice) or **Siemens WinCC/TIA Portal** (dominant in DACH and much of continental Europe if you're likely to interview with Siemens-PLC shops) over **Ignition** (Inductive Automation's free trial + free "Inductive University" certification — very strong signal for US-remote roles or water/wastewater/food-and-bev, less of a default in the EU market). Don't do all three; pick the one closest to where you're actually applying.

---

## Mini Project

**Goal:** Build a complete SCADA-style supervisory layer: `backend-api` ingesting MQTT data into a PostgreSQL historian, exposing REST query endpoints, detecting threshold alarms, and a Grafana dashboard presenting it all following high-performance HMI principles.

**Architecture:**
```text
mosquitto (MQTT broker, existing)
        │
        ▼
   backend-api (Go)
    ├── MQTT ingestion → PostgreSQL historian table
    ├── Alarm detection → PostgreSQL events table
    └── REST API (latest value, history, active alarms)
        │
        ▼
   PostgreSQL
        │
        ▼
     Grafana  ──  SCADA-style dashboard (live gauges, trends, alarm panel)
```

**Folder Structure:**
```text
projects/platform/
├── cmd/
│   └── backend-api/
│       └── main.go
├── internal/
│   ├── ingest/           (MQTT subscriber → DB writer)
│   ├── alarms/           (threshold detection logic)
│   ├── historian/        (query layer)
│   └── api/              (REST handlers)
├── migrations/
│   ├── 0001_create_readings.sql
│   └── 0002_create_alarms.sql
├── deploy/
│   └── grafana/
│       ├── provisioning/
│       │   ├── datasources/postgres.yml
│       │   └── dashboards/scada-dashboard.json
└── docker-compose.yml     (updated: postgres upgraded, backend-api + grafana added)
```

**Implementation Plan:**
1. Design and apply the historian + alarms schema via migrations.
2. Build `backend-api`'s ingestion component: subscribe to `plant/#`, parse readings, insert into the historian table.
3. Build REST endpoints for latest value and time-ranged history.
4. Implement threshold-crossing alarm detection (e.g., tank level > 90% = high alarm), writing to the alarms table with active/cleared state transitions.
5. Add an active-alarms REST endpoint.
6. Provision Grafana with a PostgreSQL data source and build the dashboard: live gauges, historical trend panels, an alarm summary panel.
7. Apply high-performance HMI design principles to the final dashboard layout.

**Suggested Commits:**
```text
Design and apply historian and alarms schema migrations
Build MQTT-to-PostgreSQL ingestion in backend-api
Add REST endpoint: latest value by tag
Add REST endpoint: historical range query by tag
Implement threshold-crossing alarm detection with state transitions
Add REST endpoint: active alarms
Provision Grafana with PostgreSQL data source
Build SCADA-style dashboard with live, trend, and alarm panels
Apply high-performance HMI design principles to dashboard layout
Document backend-api and dashboard in projects/platform/README.md
```

**Example Output:**
```text
$ curl localhost:8080/tags/tank_level/latest
{"tag":"tank_level","value":91.4,"timestamp":"2026-05-10T14:02:03Z","quality":"good"}

$ curl localhost:8080/alarms/active
[{"tag":"tank_level","state":"active","threshold":"high","raised_at":"2026-05-10T14:01:58Z"}]
```
Grafana dashboard: a muted-gray-and-blue layout with a single red gauge for the tank level, currently in alarm.

**Future Improvements:**
- Add alarm acknowledgment workflow (currently only active/cleared, no operator "ack" step) — natural fit for Phase 08 hardening.
- Add data retention/downsampling policy once historical data volume grows meaningfully.
- Add authentication to the REST API (currently open, acceptable for a local learning platform, not for anything beyond it).
- If you skipped the TimescaleDB stretch exercise, revisit it before Phase 08 — "vanilla Postgres vs. a real time-series engine" is a near-guaranteed interview question for this layer.

---

## Portfolio Evolution

This phase adds the **Backend API**, **PostgreSQL**, and **Grafana / Industrial Dashboard** layers of the architecture — three consecutive boxes in the README's architecture diagram, all in one phase. This is the point where the platform becomes genuinely presentable: a live, threshold-aware dashboard driven by real (simulated) PLC data flowing through MQTT.

---

## GitHub Deliverables

- [ ] `migrations/` with historian and alarms schema
- [ ] `internal/ingest/`, `internal/alarms/`, `internal/historian/`, `internal/api/`
- [ ] `cmd/backend-api/main.go`
- [ ] `deploy/grafana/provisioning/` with datasource and dashboard JSON
- [ ] Updated `docker-compose.yml`
- [ ] Historian schema diagram in `diagrams/`
- [ ] Dashboard screenshot(s) in `assets/`
- [ ] Updated architecture diagram
- [ ] Updated `projects/platform/README.md`

---

## Definition of Done

- [ ] I understand every topic in this phase.
- [ ] I completed every hands-on exercise.
- [ ] I built the project and the dashboard displays live, correctly-alarming data via `docker compose up`.
- [ ] Everything is committed to GitHub.
- [ ] Documentation is complete.
- [ ] I can explain this phase without notes.
- [ ] I could discuss this topic in an interview.

---

## Interview Questions

1. **What are the three conceptual layers of a SCADA system?**
   Data acquisition (collecting field data), supervisory control (allowing operators to issue commands based on that data), and the HMI (the interface operators actually see and interact with).

2. **Why does a historian schema typically use a tag-based model instead of a normalized relational schema per sensor type?**
   Industrial systems often have thousands of arbitrarily-named "tags" (data points) that get added/changed over time without schema migrations for each one — a generic (tag, timestamp, value, quality) model scales to that without constant schema churn, at the cost of losing some relational structure a fully normalized design would offer.

3. **What is a "quality" or "status" flag on a historian reading, and why does it matter?**
   It indicates whether a given value should be trusted (e.g., "good," "bad," "uncertain") — a sensor or communication fault can produce a technically-present but meaningless value, and downstream consumers (dashboards, alarms) need to know not to treat it as real data.

4. **What's the difference between "high" and "high-high" alarm thresholds, and why have both?**
   "High" is typically a warning-level threshold prompting operator attention; "high-high" is a more severe threshold indicating a more urgent or dangerous condition, often triggering more aggressive automated or procedural responses — having both allows graduated response rather than a single binary alarm state.

5. **What is "alarm flooding," and why is it considered a real engineering problem rather than just an annoyance?**
   Alarm flooding is when a single underlying issue cascades into dozens or hundreds of simultaneous alarms, overwhelming an operator's ability to identify the actual root cause — poorly rationalized alarm systems have been directly implicated in real industrial incidents where operators couldn't identify the critical alarm buried in noise.

6. **What does "high-performance HMI" mean, and what's a concrete design change it recommends?**
   It's an ISA-101-aligned design philosophy emphasizing muted, low-saturation color palettes for normal operation, reserving bright colors (red, yellow) strictly for genuine abnormal states — as opposed to traditional "Christmas tree" HMIs that use bright colors decoratively, making real alarms harder to notice.

7. **Why ingest MQTT data into PostgreSQL via a dedicated backend service rather than having Grafana query MQTT directly?**
   MQTT has no native query/historical-range capability — a broker only knows about currently-subscribed topics and (optionally) one retained message per topic, not a queryable history; a database is needed to support the "give me the last 24 hours of this tag" queries a dashboard requires.

8. **How would you design a REST endpoint to return a large historical range efficiently?**
   Support pagination or time-bucketed aggregation (e.g., return one point per minute for a week-long query rather than every raw sample) so response sizes and processing stay bounded regardless of how the range or the platform's ingestion frequency grows.

9. **What's a reasonable database indexing strategy for a table storing (tag, timestamp, value) rows queried mostly by tag and time range?**
   A composite index on (tag, timestamp) supports the most common query pattern (filter by tag, range on timestamp) efficiently; for a project at production time-series scale, this is also the point where a purpose-built time-series extension (e.g., TimescaleDB) or database becomes worth considering.

10. **How would you distinguish "the sensor value crossed a threshold once and immediately went back" from "the sensor value has been over threshold for 10 minutes" in your alarm design?**
    Track explicit alarm state transitions (active/cleared) with timestamps in the events table, rather than only checking the instantaneous value each time — this also naturally supports adding a debounce/dwell-time requirement before raising an alarm, to avoid flapping alarms from noisy signals.

11. **Why might a real SCADA deployment separate the historian database from the operational/alarm database, even though this project's mini project uses one PostgreSQL instance for both?**
    At larger scale, historian write volume (continuous high-frequency inserts) and alarm/event query patterns (lower volume, different access patterns, often needing higher availability for operator-facing systems) can have different performance and availability requirements that justify separating them — the shared setup here is a reasonable simplification at this project's scale.

12. **What's the argument for building a custom REST API here instead of pointing Grafana directly at PostgreSQL?**
    A dedicated API layer lets you enforce business logic (alarm state semantics, authorization, rate limiting) and provides a stable integration surface for other consumers beyond Grafana (e.g., a future mobile app or another internal tool) — pointing a dashboard tool directly at a database works for a single consumer but doesn't generalize.

---

## Common Mistakes

- **Designing an over-normalized historian schema with a separate table per sensor type.** This doesn't scale to how real industrial tag counts grow and makes adding new sensor types require schema migrations — a generic tag-based model (with a lookup table for tag metadata if needed) is the standard approach for a reason.
- **Building alarm logic that only checks the instantaneous current value with no state tracking.** This produces flapping/noisy alarms and can't answer basic questions like "how long has this been in alarm" — track explicit state transitions.
- **Making the dashboard visually busy "to look impressive."** This directly contradicts high-performance HMI principles and, worse, is an actively bad habit to demonstrate in an interview context where the interviewer may know the ISA-101 philosophy.
- **Skipping database indexing until performance becomes a visible problem.** Even at this project's small scale, designing the indexing strategy deliberately (rather than reactively) is the habit worth building, since it's the same reasoning that matters enormously at production scale.
- **Treating "alarm" and "event" as the same thing.** An alarm implies an abnormal condition requiring attention with defined state transitions; an event can be any logged occurrence (a value change, a login, a configuration change) — conflating them muddies both the schema design and the dashboard's alarm panel.

---

## Additional Reading

- ISA-101 (High Performance HMI) — summary articles, since the full standard is paywalled; worth understanding well given how directly it shapes dashboard design decisions.
- Ian Nimmo's writings and talks on alarm management and high-performance HMI — a widely-cited practitioner voice in this specific space.

---

## End of Phase Summary

**What I learned:** SCADA architecture, historian schema design, alarm/event management concepts including alarm flooding, high-performance HMI design principles, and how to build a full ingestion-to-dashboard pipeline in Go, PostgreSQL, and Grafana.

**How this connects to the next phase:** Phase 07 (Edge Computing) will unify the protocol clients (Modbus, OPC UA) and MQTT publishing built so far into a single Go Edge Gateway, and deploy the entire stack — including this phase's backend API and dashboard — onto a Raspberry Pi, introducing constrained-resource and intermittent-connectivity considerations.

**How this improves my Industrial IoT Platform:** Added the Backend API, PostgreSQL historian, and Grafana SCADA-style dashboard layers — the platform now ingests, stores, alarms on, and visually presents its data end-to-end, and is genuinely demo-able.
