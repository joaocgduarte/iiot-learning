# Roadmap

This document is the master plan for the 40-week Industrial IoT curriculum: the full timeline, how phases depend on one another, what skills and technologies get introduced when, and exactly how the portfolio project evolves week over week.

Read this after [README.md](README.md) and before [STUDY_GUIDE.md](STUDY_GUIDE.md). Each phase is documented in full detail in its own file under [`phases/`](phases/) — this file is the map; the phase files are the terrain.

---

## Table of Contents

- [Timeline](#timeline)
- [Phase Overview](#phase-overview)
- [Milestones](#milestones)
- [Dependency Graph](#dependency-graph)
- [Skills Matrix](#skills-matrix)
- [Technology Map](#technology-map)
- [Portfolio Evolution](#portfolio-evolution)
- [How to Use This Roadmap](#how-to-use-this-roadmap)

---

## Timeline

40 weeks, ~10 hours/week, organized into 8 phases (9 phase files — Phase 00 is a short setup phase that precedes the 8 core phases named in the project brief).

| Phase | File | Weeks | Duration | Theme |
|-------|--------------------------------------------|---------|----------|---------------------------------------------------|
| 00 | `phase-00-setup.md` | 1–2 | 2 weeks | Tooling, repo scaffolding, Docker, Go refresh |
| 01 | `phase-01-industrial-fundamentals.md` | 3–6 | 4 weeks | OT vocabulary, industrial processes, virtual sensors |
| 02 | `phase-02-industrial-networking.md` | 7–9 | 3 weeks | Industrial network topology, protocol layering |
| 03 | `phase-03-mqtt.md` | 10–14 | 5 weeks | MQTT broker/client, Sparkplug B, Go MQTT services |
| 04 | `phase-04-industrial-protocols.md` | 15–20 | 6 weeks | Modbus TCP/RTU, OPC UA, Go protocol clients |
| 05 | `phase-05-plcs.md` | 21–25 | 5 weeks | PLC concepts, simulated PLC logic, ladder logic literacy |
| 06 | `phase-06-scada.md` | 26–30 | 5 weeks | SCADA architecture, historian, Grafana dashboard |
| 07 | `phase-07-edge-computing.md` | 31–35 | 5 weeks | Go Edge Gateway, Raspberry Pi deployment |
| 08 | `phase-08-capstone.md` | 36–40 | 5 weeks | Hardening, CI/CD, documentation, interview readiness |

**Total: 40 weeks / ~400 hours of focused study and build time.**

```text
Week:  1    5    10   15   20   25   30   35   40
       |----|----|----|----|----|----|----|----|
Phase: [00][  01  ][02][   03   ][    04    ][  05  ][  06  ][  07  ][  08  ]
```

---

## Phase Overview

**Phase 00 — Setup & Foundations (Weeks 1–2)**
Get the repository, tooling, and local Docker Compose environment in place. Refresh Go fundamentals with an industrial lens. No industrial concepts yet — this is pure engineering scaffolding so every later phase can focus on content, not environment setup.

**Phase 01 — Industrial Fundamentals (Weeks 3–6)**
Learn the vocabulary and mental models of industrial automation: processes, sensors, actuators, control loops, the Purdue Model, ISA-95, and how OT differs from IT in priorities (availability and determinism over feature velocity). Build a virtual sensor simulator in Go — the data source for the entire rest of the platform.

**Phase 02 — Industrial Networking (Weeks 7–9)**
Understand how industrial networks are actually built: fieldbuses, Ethernet/IP, VLAN segmentation, the Purdue Model's network zones, and why industrial networks are designed for isolation and determinism rather than throughput. Design and document the network topology for the platform.

**Phase 03 — MQTT (Weeks 10–14)**
Deep dive into MQTT as the dominant IoT messaging protocol: brokers, QoS, retained messages, last will, Sparkplug B, and TLS. Stand up a broker and write Go publisher/subscriber services that carry sensor data through the platform for the first time.

**Phase 04 — Industrial Protocols: Modbus & OPC UA (Weeks 15–20)**
The core OT protocol phase. Learn Modbus TCP/RTU (registers, function codes, master/slave) and OPC UA (address space, nodes, subscriptions, security). Stand up a PLC simulator and write Go clients that read real (simulated) industrial protocol data.

**Phase 05 — PLCs (Weeks 21–25)**
Understand what a PLC actually is, its scan cycle, and enough ladder logic to read and reason about real programs — without becoming a controls engineer. Wire simulated PLC logic into the platform so the data flowing through it is driven by real control logic, not just random noise.

**Phase 06 — SCADA (Weeks 26–30)**
Learn SCADA architecture: supervisory control, historians, alarms, and HMI design principles. Build the platform's backend API, PostgreSQL-backed historian, and a Grafana dashboard that behaves like a real SCADA HMI.

**Phase 07 — Edge Computing (Weeks 31–35)**
Learn edge computing patterns for industrial systems: local buffering, store-and-forward, intermittent connectivity, and resource-constrained deployment. Build the Go Edge Gateway that unifies the protocol clients and deploy the full stack onto a Raspberry Pi.

**Phase 08 — Capstone (Weeks 36–40)**
Harden the platform: CI/CD, testing, security review, monitoring, documentation polish, and a full architecture write-up. This is also the interview-preparation phase — turning the finished project into a narrative you can present confidently.

---

## Milestones

Concrete, checkable milestones — the "you know you're on track if..." markers for each phase.

| Week | Milestone |
|------|------------------------------------------------------------------------------|
| 2 | Docker Compose stack with a placeholder service builds and runs; repo scaffolding complete. |
| 6 | Virtual sensor simulator emits realistic time-series data for at least 3 sensor types. |
| 9 | Documented network topology diagram covering all 5 Purdue Model levels used in the platform. |
| 14 | MQTT broker running in Compose; Go publisher and subscriber exchange sensor data over MQTT with QoS 1. |
| 20 | Go services read live register/node data from a Modbus simulator and an OPC UA simulator. |
| 25 | Simulated PLC logic (scan-cycle-driven) governs at least one control loop feeding the platform. |
| 30 | Grafana dashboard displays live and historical data from PostgreSQL with alarm-style thresholds. |
| 35 | Full stack deployed and running unattended on a Raspberry Pi for 48+ hours. |
| 40 | Platform passes CI, has complete documentation, and you can present it end-to-end without notes. |

---

## Dependency Graph

Most phases are strictly sequential — each one relies on infrastructure or knowledge from the previous phase. A few skills (Go, Docker, Git) are reinforced continuously rather than owned by a single phase.

```text
Phase 00: Setup & Foundations
   │  (Go, Docker Compose, Git workflow — used by every later phase)
   ▼
Phase 01: Industrial Fundamentals
   │  (domain vocabulary, virtual sensors — the data source for everything downstream)
   ▼
Phase 02: Industrial Networking
   │  (network model — informs how MQTT and protocol traffic are segmented in Phase 03–04)
   ▼
Phase 03: MQTT ──────────────────────────────┐
   │  (message transport — reused in 05,06,07)│
   ▼                                          │
Phase 04: Industrial Protocols (Modbus/OPC UA)│
   │  (protocol clients — consumed by Edge     │
   │   Gateway in Phase 07)                    │
   ▼                                          │
Phase 05: PLCs                                │
   │  (control logic driving simulated data)   │
   ▼                                          │
Phase 06: SCADA ◄─────────────────────────────┘
   │  (historian + dashboard consume MQTT data directly, not only via Phase 05)
   ▼
Phase 07: Edge Computing
   │  (Edge Gateway unifies Phase 03 + Phase 04 work; deploys everything to Raspberry Pi)
   ▼
Phase 08: Capstone
      (hardens and documents everything above; adds nothing structurally new)
```

**Reinforced throughout (not owned by one phase):** Go proficiency, Docker Compose literacy, Git/GitHub workflow, and documentation discipline. Phase 00 introduces these; every phase after it exercises them again.

---

## Skills Matrix

| Skill | Introduced | Reinforced In | Target Proficiency by Week 40 |
|------------------------------|------------|-----------------------|---------------------------------------------------|
| Go for systems/network code | 00 | 03, 04, 07, 08 | Can write concurrent, testable Go services confidently |
| Docker & Docker Compose | 00 | All phases | Can design and debug multi-service Compose stacks |
| Git/GitHub workflow | 00 | All phases | Clean commit history, meaningful PRs, good READMEs |
| Industrial vocabulary (ISA-95, Purdue Model) | 01 | 02, 06 | Can use OT terminology correctly in a technical conversation |
| Control loop / sensor-actuator modeling | 01 | 05 | Can explain a control loop end to end |
| Industrial network design | 02 | 04, 07 | Can design a segmented network for a small industrial system |
| MQTT (broker, QoS, retained, LWT, Sparkplug B) | 03 | 06, 07 | Can design and debug an MQTT-based data pipeline |
| Modbus TCP/RTU | 04 | 05, 07 | Can write a Modbus client/server and debug register mapping issues |
| OPC UA (address space, subscriptions, security) | 04 | 07 | Can build an OPC UA client and reason about its information model |
| PLC scan cycle & ladder logic literacy | 05 | 06 | Can read a ladder logic program and explain what it does |
| SCADA architecture & historian design | 06 | 08 | Can design a historian schema and an alarm strategy |
| Edge computing patterns (buffering, store-and-forward) | 07 | 08 | Can design an edge service resilient to intermittent connectivity |
| Raspberry Pi / constrained deployment | 07 | 08 | Can deploy and operate a multi-service stack on constrained hardware |
| CI/CD for a multi-service platform | 08 | — | Can design a pipeline that tests and deploys the whole stack |
| System documentation & technical storytelling | 00 | All phases | Can present the whole platform, unaided, in an interview |

---

## Technology Map

Every technology in this table is introduced in exactly one phase and then becomes a permanent, load-bearing part of the final platform — nothing is used once and discarded.

| Technology | Category | Introduced | Role in Final Platform |
|-------------------------|------------------------|------------|--------------------------------------------------------------|
| Go | Language | 00 | Implements every custom service: simulator, protocol clients, gateway, backend API |
| Docker / Docker Compose | Orchestration | 00 | Runs and orchestrates the entire platform, locally and on the Pi |
| Git / GitHub | Version control | 00 | Hosts the portfolio; documents history and iteration |
| Virtual Sensor Simulator | Custom Go service | 01 | Root data source for the whole platform |
| Wireshark | Network analysis | 02 | Debug tool for inspecting Modbus/MQTT traffic |
| MQTT (Mosquitto/EMQX) | Messaging | 03 | Primary transport between edge and backend |
| Sparkplug B | MQTT payload spec | 03 | Standardizes topic/payload structure for industrial MQTT data |
| Modbus TCP/RTU | Industrial protocol | 04 | Protocol used by the PLC simulator to expose register data |
| OPC UA | Industrial protocol | 04 | Protocol used for structured, secure PLC data access |
| PLC Simulator (e.g. OpenPLC) | Simulation | 04–05 | Stands in for real PLC hardware; runs simulated control logic |
| PostgreSQL | Database | 06 | Historian store for time-series and event data |
| Grafana | Visualization | 06 | SCADA-style dashboard and alarm visualization |
| Prometheus | Metrics/monitoring | 06–07 | Platform health and operational metrics |
| Go Edge Gateway | Custom Go service | 07 | Unifies Modbus/OPC UA/MQTT into one edge process |
| Raspberry Pi + Raspberry Pi OS | Deployment target | 07 | Physical edge node running the gateway and supporting services |
| GitHub Actions | CI/CD | 08 | Tests and validates the platform on every push |

---

## Portfolio Evolution

This is the single most important table in the roadmap. It shows exactly what gets added to the Industrial IoT Platform at each phase — proof that the project grows continuously rather than being rebuilt or replaced.

| Phase | Added to the Platform | Sits In the Architecture At |
|-------|------------------------------------------------------------------------------|------------------------------------------|
| 00 | Repo scaffolding, base `docker-compose.yml`, Go module skeleton, CI stub | Foundation — not a data-path layer |
| 01 | `sensor-simulator` Go service emitting synthetic time-series data | Virtual Sensors |
| 02 | Documented network topology + Docker Compose network segmentation matching it | Between Virtual Sensors and PLC Simulator |
| 03 | MQTT broker service + `mqtt-publisher` / `mqtt-subscriber` Go services | MQTT Broker |
| 04 | `modbus-client` and `opcua-client` Go services + PLC simulator container | PLC Simulator → Modbus/OPC UA |
| 05 | Simulated ladder-logic-style control routine driving the PLC simulator's registers | PLC Simulator (control logic) |
| 06 | `backend-api` Go service, PostgreSQL schema, Grafana dashboards, alarm rules | Backend API → PostgreSQL → Grafana |
| 07 | `edge-gateway` Go service unifying protocol clients + MQTT publishing; Raspberry Pi deployment scripts | Go Edge Gateway; Raspberry Pi Deployment |
| 08 | GitHub Actions CI/CD, monitoring dashboards for the platform itself, full documentation pass | Wraps the entire stack (Docker Compose + CI/CD) |

By Week 40, every box in the architecture diagram from the README has a corresponding, committed, documented piece of the repository behind it.

---

## How to Use This Roadmap

1. Start at Phase 00, in order. Do not skip ahead — later phases assume the infrastructure and vocabulary from earlier ones.
2. Before starting a phase, re-read its row in the **Portfolio Evolution** table so you know what you're building toward.
3. Use the **Skills Matrix** to self-assess before moving to the next phase — if a skill's target proficiency doesn't feel true yet, spend an extra few days on it before continuing (see [STUDY_GUIDE.md](STUDY_GUIDE.md) for how to judge this).
4. Use the **Dependency Graph** if you ever need to understand *why* a phase is ordered where it is, or whether a piece of knowledge can safely be studied out of order.
5. Update the progress tracker in [README.md](README.md) as you complete each phase.

Next: [STUDY_GUIDE.md](STUDY_GUIDE.md) — how to actually execute each week of this roadmap.
