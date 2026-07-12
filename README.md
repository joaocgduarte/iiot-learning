# Industrial IoT Roadmap

[![CI](https://github.com/joaocgduarte/iiot-learning/actions/workflows/ci.yml/badge.svg)](https://github.com/joaocgduarte/iiot-learning/actions/workflows/ci.yml)

**A 40-week, project-driven curriculum for experienced backend engineers transitioning into Industrial IoT Software Engineering.**

This repository is both a study plan and a living portfolio. It is the record of one engineer — an ~8-year backend engineer working in Go, distributed systems, and Kafka — building the specific knowledge and one production-quality platform needed to credibly apply for Industrial IoT Software Engineer roles.

If you are a backend or distributed-systems engineer looking to move into industrial software, you can follow this repository step by step, phase by phase, commit by commit.

---

## Table of Contents

- [Repository Overview](#repository-overview)
- [Learning Philosophy](#learning-philosophy)
- [Who This Is For](#who-this-is-for)
- [Study Schedule](#study-schedule)
- [Weekly Routine](#weekly-routine)
- [Repository Structure](#repository-structure)
- [Progress Tracker](#progress-tracker)
- [Recommended Hardware](#recommended-hardware)
- [Recommended Software](#recommended-software)
- [The Final Portfolio Project](#the-final-portfolio-project)
- [FAQ](#faq)
- [Motivation](#motivation)

---

## Repository Overview

Industrial IoT (IIoT) sits at the intersection of two worlds that rarely talk to each other:

- **Operational Technology (OT)** — PLCs, sensors, Modbus, OPC UA, SCADA, factory floors, decades-old protocols, and a culture that prizes uptime and determinism above all else.
- **Information Technology (IT)** — APIs, message brokers, databases, containers, observability, and a culture that prizes iteration speed and elastic scale.

Industrial IoT Software Engineers are the people who bridge these two worlds: they take data from physical processes (temperature, pressure, vibration, machine state) and turn it into software that is reliable, observable, and useful to the business — dashboards, alerts, historians, digital twins, predictive maintenance pipelines.

This repository is structured as **8 phases across 40 weeks**. Each phase:

1. Teaches a specific slice of industrial or platform knowledge.
2. Immediately applies that knowledge to a hands-on exercise.
3. Extends **one continuously-growing portfolio project** — an Industrial IoT Platform.
4. Ends with a concrete GitHub deliverable: code, diagrams, documentation, and a working system.

There is no throwaway work. Everything you build in Week 1 is still running, still relevant, and still growing in Week 40.

---

## Learning Philosophy

This roadmap is built on five principles:

1. **Understanding over speed.** 40 weeks is deliberate, not a compromise. Industrial systems fail expensively and quietly; shortcuts learned now become bad instincts later. Every phase is sized so you finish it able to explain it without notes.

2. **One project, not fifteen toy demos.** Tutorial-hopping produces a GitHub profile full of disconnected `hello-world` repos. This roadmap produces **one deep, coherent system** that can be walked through end-to-end in an interview — because that is what interviewers actually want to see.

3. **Backend engineer, not automation engineer.** You are not becoming a PLC programmer, an electrical engineer, or a controls specialist. You are learning enough OT to be dangerous and credible — enough to design and build the software layer that sits on top of it. We consciously exclude PCB design, embedded firmware, RTOS internals, and electrical engineering.

4. **Everything ships.** Every week involves writing code or configuration that gets committed. Every phase produces something visible: a diagram, a running service, a dashboard, a README. Portfolios are judged by what's visible, not by what you privately understood.

5. **Learn like an engineer joining a new domain, not like a student.** You already know how to design systems, model failure modes, and read documentation critically. This roadmap treats industrial protocols and concepts as a new *domain* layered on skills you already have — not as a new discipline to be learned from zero.

---

## Who This Is For

This roadmap assumes you are:

- An experienced backend/distributed-systems engineer (roughly 5+ years) comfortable with Go, REST/gRPC APIs, Docker, Linux, PostgreSQL, Kafka or similar messaging systems, and basic AWS.
- Someone who has **never touched PLCs, SCADA, Modbus, OPC UA, or industrial networking** and wants an honest, structured on-ramp.
- Targeting roles such as: Industrial IoT Software Engineer, Edge Software Engineer, Industrial Backend Engineer, Industrial Platform Engineer, Connected Devices Engineer, MQTT Platform Engineer, or OPC UA Software Engineer.
- **Not** trying to become a PLC/controls/automation engineer. This roadmap deliberately does not go deep into ladder logic, electrical design, or RTOS-level firmware — those are different careers with different curricula.
- Able to commit **~10 hours a week** for **40 weeks**, and prefers steady progress over cramming.

If you're a controls engineer trying to learn *software*, this roadmap will still be useful, but it's written from the opposite starting point — assume software fluency, teach industrial concepts.

---

## Study Schedule

Total weekly time budget: **~10 hours**, spread to fit around full-time work.

| Day | Hours | Typical Use |
|-----------|-------|--------------------------------------------------------------|
| Monday | 1h | Theory / reading / documentation |
| Tuesday | 1h | Theory / reading / documentation |
| Wednesday | 1h | Hands-on exercise |
| Thursday | 1h | Hands-on exercise |
| Friday | 1h | Review + light coding |
| Saturday | 3h | Deep work block — mini project implementation |
| Sunday | 2h | Project continuation + weekly wrap-up/documentation |
| **Total** | **10h** | |

The roadmap is designed around **40 weeks**, organized into 8 phases of roughly 4–6 weeks each. It is intentionally **not compressed** — see [ROADMAP.md](ROADMAP.md) for the full phase-by-phase timeline, dependency graph, and skills matrix.

> This is a pace, not a deadline. If a week needs 12 hours instead of 10, take them. If life gets in the way and a week gets skipped, resume — do not compress the following week to "catch up." Understanding is the metric, not calendar adherence.

---

## Weekly Routine

Every week in this roadmap follows the same rhythm, described in full in [STUDY_GUIDE.md](STUDY_GUIDE.md):

1. **Read/watch** the assigned resources for the week (Mon–Tue).
2. **Do** the hands-on exercises tied to those resources (Wed–Thu).
3. **Review** what was learned; fix gaps; write/update notes (Fri).
4. **Build** — extend the portfolio project with the week's mini-milestone (Sat).
5. **Document and commit** — write up what was built, update diagrams, push to GitHub, update the progress tracker (Sun).

Each phase file under [`phases/`](phases/) breaks this down further into a week-by-week table with explicit topics, resources, exercises, and expected output.

---

## Repository Structure

```text
industrial-iot-roadmap/
├── README.md                     # This file — start here
├── ROADMAP.md                    # Full 40-week roadmap, timeline, dependency graph, skills matrix
├── STUDY_GUIDE.md                # How to study, take notes, use GitHub, and prep for interviews
│
├── phases/                       # One file per phase — the curriculum itself
│   ├── phase-00-setup.md
│   ├── phase-01-industrial-fundamentals.md
│   ├── phase-02-industrial-networking.md
│   ├── phase-03-mqtt.md
│   ├── phase-04-industrial-protocols.md
│   ├── phase-05-plcs.md
│   ├── phase-06-scada.md
│   ├── phase-07-edge-computing.md
│   └── phase-08-capstone.md
│
├── projects/                     # The portfolio project itself, phase by phase
├── resources/                    # Curated books, docs, courses, papers, repos
├── notes/                        # Personal study notes per phase/topic
├── diagrams/                     # Architecture diagrams (system, sequence, network)
└── assets/                       # Screenshots, exported dashboards, recordings
```

---

## Progress Tracker

Update this table as phases are completed. This is the fastest way for you — or anyone reviewing this repo — to see where things stand.

| Phase | Title | Weeks | Status | Portfolio Milestone |
|-------|----------------------------------|--------|-------------|--------------------------------------------------|
| 00 | Setup & Foundations | 1–2 | ✅ Complete | Repo scaffolding, tooling, Docker Compose skeleton |
| 01 | Industrial Fundamentals | 3–6 | ⬜ Not started | Domain vocabulary, virtual sensor simulator |
| 02 | Industrial Networking | 7–9 | ⬜ Not started | Network topology for the platform |
| 03 | MQTT | 10–14 | ⬜ Not started | MQTT broker + Go publisher/subscriber services |
| 04 | Industrial Protocols (Modbus/OPC UA) | 15–20 | ⬜ Not started | PLC simulator + Go protocol clients |
| 05 | PLCs | 21–25 | ⬜ Not started | Simulated PLC logic driving the platform |
| 06 | SCADA | 26–30 | ⬜ Not started | SCADA-style dashboard + historian |
| 07 | Edge Computing | 31–35 | ⬜ Not started | Go Edge Gateway + Raspberry Pi deployment |
| 08 | Capstone | 36–40 | ⬜ Not started | Full platform hardening, CI/CD, final documentation |

Status legend: ⬜ Not started · 🟨 In progress · ✅ Complete

---

## Recommended Hardware

| Item | Purpose | Required? |
|-------------------------------|--------------------------------------------------------|------------------|
| Development laptop/desktop | Runs Docker Compose stack, IDE, simulators | Required |
| Raspberry Pi 4 (4GB+) | Final edge gateway deployment target (Phase 07–08) | Required by Phase 07 |
| microSD card (32GB+) | Raspberry Pi OS + application storage | Required by Phase 07 |
| USB-to-Ethernet adapter | Stable networking for the Pi during field-like testing | Recommended |
| A cheap real sensor (DHT22 over GPIO, or a USB-RS485 adapter + any Modbus RTU sensor, ~$10–20) | One real physical reading feeding `edge-gateway`, alongside the simulated data (Phase 07 stretch exercise) | Optional but recommended — cheap, low-EE-risk, and closes an otherwise-guaranteed interview follow-up ("so you've only ever talked to simulators?") |
| Second machine / VM / cheap PLC (e.g. used Siemens/Allen-Bradley) | Optional real-hardware validation | Optional, not required — simulators are used throughout |

You do **not** need to buy a real PLC. The entire roadmap is designed around software simulators (Phase 05 covers this explicitly) so the project remains accessible and inexpensive. A Raspberry Pi is the only piece of physical hardware that is required, and only from Phase 07 onward. The one real sensor above is optional, but strongly recommended if your budget allows it.

---

## Recommended Software

| Tool | Purpose | Introduced In |
|---------------------------------|---------------------------------------------|----------------|
| Docker & Docker Compose | Run the entire platform as composable services | Phase 00 |
| Go (1.22+) | Edge gateway, protocol clients, backend API | Phase 00 |
| Git & GitHub CLI | Version control, portfolio hosting | Phase 00 |
| Wireshark | Inspect industrial network traffic (Modbus, MQTT) | Phase 02 |
| Mosquitto (or EMQX) | MQTT broker | Phase 03 |
| MQTT Explorer | Visual MQTT debugging | Phase 03 |
| ModbusPal / pymodbus | Modbus PLC simulation | Phase 04–05 |
| open62541 / Prosys OPC UA Simulator | OPC UA server simulation | Phase 04–05 |
| PostgreSQL | Time-series-capable relational store for platform data | Phase 03–06 |
| TimescaleDB (extension, optional) | Purpose-built time-series storage compared against vanilla Postgres | Phase 06 (stretch) |
| Prometheus | Metrics collection for the platform | Phase 06–07 |
| Grafana | Dashboards for SCADA-style visualization | Phase 06 |
| CODESYS or Siemens WinCC/TIA Portal or Ignition (pick one, optional) | Hands-on exposure to a real commercial/semi-commercial SCADA/HMI tool — this platform's own dashboard stays on Grafana; this is exposure, not a replacement | Phase 06 (stretch) — see the phase file for which fits your target region/market |
| AWS IoT Core or Azure IoT Hub (free tier, optional) | Managed cloud IoT platform exposure via MQTT bridging — this roadmap is otherwise entirely self-hosted, and this fills a gap commonly asked about in interviews | Phase 07 (stretch) |
| GitHub Actions | CI/CD for the platform | Phase 08 |

Exact installation steps and version pins are documented per-phase in [`phases/`](phases/) and in [`resources/`](resources/).

---

## The Final Portfolio Project

By Week 40, this repository contains one complete, documented, runnable **Industrial IoT Platform**, following this data path:

```text
Virtual Sensors
      ↓
PLC Simulator
      ↓
Modbus / OPC UA
      ↓
Go Edge Gateway
      ↓
MQTT Broker
      ↓
Backend API
      ↓
PostgreSQL
      ↓
Prometheus
      ↓
Grafana
      ↓
Industrial Dashboard
      ↓
Docker Compose
      ↓
Raspberry Pi Deployment
```

Every layer of this diagram is introduced by a specific phase, implemented in that phase's mini project, and never abandoned — later phases build on top of, not around, earlier work. See [ROADMAP.md](ROADMAP.md) for the full portfolio evolution table showing exactly what gets added at each stage.

By the end, the platform includes:

- Simulated industrial sensors and a PLC simulator generating realistic process data.
- Modbus and OPC UA clients written in Go, talking to that simulator.
- A Go-based Edge Gateway that normalizes protocol data and republishes it over MQTT.
- A backend API and PostgreSQL store for ingesting and querying platform data.
- Prometheus metrics and a Grafana-based SCADA-style dashboard.
- Full Docker Compose orchestration for the entire stack.
- A real deployment onto a Raspberry Pi, acting as the physical edge node.
- CI/CD via GitHub Actions.
- Architecture diagrams and production-grade documentation throughout.

This is the artifact you point to in interviews and say: "here's a system I designed and built end to end, across the OT/IT boundary."

---

## FAQ

**Do I need to know electronics or buy real industrial hardware?**
No. Everything runs in simulation until the Raspberry Pi deployment in Phase 07, and the Pi is used purely as a low-power Linux edge device — no electrical work involved.

**Is this roadmap trying to turn me into a PLC/controls engineer?**
No. It teaches you enough OT concepts to design and build software that interacts credibly with PLCs, SCADA, and industrial protocols. Ladder logic depth, electrical design, and RTOS/firmware work are explicitly out of scope.

**What if I already know MQTT or Docker?**
Skim the corresponding phase, complete the mini project quickly, and move on — see [STUDY_GUIDE.md](STUDY_GUIDE.md) for guidance on how to know when you're ready to skip ahead versus when you should slow down.

**Can I compress this into less than 40 weeks?**
You can, but it isn't recommended. The pacing assumes ~10 hours/week for a working professional and is designed to build lasting understanding, not to be sped through. If you have significantly more time available, consider going deeper on each phase's "Additional Reading" rather than compressing the schedule.

**What if I fall behind schedule?**
Resume from where you are. Do not skip the mini project for a phase to "catch up" — the mini projects are the parts of this roadmap that actually build your portfolio and your understanding.

**Do I need a real PLC or SCADA license?**
No. All protocol and SCADA work is done against open-source simulators. This is explicitly called out per-phase.

**Why is this roadmap entirely self-hosted — no AWS IoT Core, Azure IoT Hub, or a commercial SCADA/HMI product like Ignition/WinCC?**
Deliberately, so the core 40 weeks teaches transferable protocol and architecture fundamentals instead of one vendor's console. But "have you used a managed cloud IoT platform" and "have you touched a real SCADA/HMI product" are both common interview questions this core path alone won't answer — Phase 06 and Phase 07 each include an explicit, scoped stretch exercise (a real SCADA/HMI tool, and an MQTT bridge to AWS IoT Core / Azure IoT Hub) specifically to close that gap cheaply, without derailing the main build. Which specific SCADA/HMI tool is worth your time depends on your target region/industry — see the Phase 06 file for a breakdown.

**Is Go required, or can I use another language?**
Go is used throughout because it fits the target roles (edge gateways and industrial backends are commonly written in Go or C/C++) and because it matches the author's existing backend background. If you use another language, you can still follow this roadmap's structure — you'll just need to substitute equivalent libraries per phase.

---

## Motivation

Industrial IoT is one of the fastest-growing, least-saturated niches in backend/platform engineering. Factories, utilities, and logistics companies are digitizing operational data at scale, and there is a persistent shortage of engineers who can speak both "distributed systems" and "PLC/SCADA" fluently.

Most backend engineers never cross into this space because the on-ramp looks intimidating: unfamiliar protocols, unfamiliar vocabulary, and a perception that you need an electrical engineering background to get started. This roadmap exists to prove that isn't true — a solid backend engineer, given a structured 40-week plan and one real project to build, can cross that gap and come out the other side with a genuinely credible, demonstrable Industrial IoT skill set.

---

**Next step:** read [ROADMAP.md](ROADMAP.md) for the full 40-week plan, then [STUDY_GUIDE.md](STUDY_GUIDE.md) before starting [`phases/phase-00-setup.md`](phases/phase-00-setup.md).
