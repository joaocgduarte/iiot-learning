# Phase 01 — Industrial Fundamentals

[← Back to Roadmap](../ROADMAP.md)

---

## Goal

Build the domain vocabulary and mental models of industrial automation that every later phase assumes: what a "process" is, how sensors and actuators relate to control loops, what the Purdue Model and ISA-95 describe, and why OT engineering culture prioritizes availability and determinism over feature velocity. Translate this into your first real platform component: a Go **virtual sensor simulator** that becomes the root data source for the rest of the roadmap.

---

## Estimated Duration

- **Weeks:** 3–6 (4 weeks)
- **Study hours:** ~40 hours total (10/week)

---

## Why This Matters

Every Industrial IoT Software Engineering job description assumes you understand the physical/operational context the software serves — even if you'll never personally program a PLC. Interviewers will ask things like "walk me through how a temperature reading gets from a sensor to a dashboard" and expect you to speak fluently about processes, control loops, and why industrial systems are architected the way they are (safety and uptime first, iteration speed second). Without this vocabulary, you'll sound like a backend engineer who read one blog post about IoT — with it, you'll sound like someone who can credibly sit in a room with controls engineers and plant IT staff and translate between them, which is precisely the job.

This phase is also the deepest "why" you'll get in the entire roadmap — later phases teach specific protocols and tools, but this phase teaches the reasoning that makes all of those choices make sense.

---

## Learning Objectives

- [ ] I can define and give examples of: process, sensor, actuator, control loop, setpoint, PID control (at a conceptual level, not tuning math).
- [ ] I can explain the Purdue Enterprise Reference Architecture (Purdue Model) levels 0–5 and where common technologies (PLCs, SCADA, MES, ERP) sit within it.
- [ ] I can explain ISA-95's purpose and its relationship to the Purdue Model.
- [ ] I can explain why OT prioritizes availability/determinism over rapid iteration, using at least one concrete failure scenario.
- [ ] I can describe the typical roles on an industrial engineering team (controls engineer, instrumentation engineer, OT/IT engineer, SCADA engineer) and how an Industrial IoT Software Engineer's role differs from and interacts with them.
- [ ] I can explain what a "digital twin" and a "historian" are, at a conceptual level, in the context of this platform.
- [ ] I have built a Go service that simulates at least 3 realistic sensor types with correlated, physically-plausible behavior (not just random noise).

---

## Weekly Breakdown

### Week 3 — Processes, Sensors, Actuators, Control Loops

| Category | Details |
|---|---|
| Topics | Industrial processes, sensors vs. actuators, open-loop vs. closed-loop control, setpoints, PID at a conceptual level |
| Videos | RealPars — "What is a Control Loop?" (~12 min); RealPars — "Sensors Explained" (~15 min) |
| Book Chapters | *Industrial Automation: Hands On* (Frank Lamb) — Ch. 1–3 |
| Documentation | ISA — "What is Automation?" overview page |
| Hands-on Work | Diagram (by hand or Excalidraw) a simple closed-loop control system for a tank-level process; label sensor, actuator, controller, setpoint |
| Mini Project Piece | Design doc: which sensor types the simulator will model (temperature, pressure, vibration) and their realistic value ranges/behavior |
| Expected Output | `notes/phase-01-industrial-fundamentals.md` contains the control loop diagram and sensor design doc |

### Week 4 — The Purdue Model and ISA-95

| Category | Details |
|---|---|
| Topics | Purdue Enterprise Reference Architecture levels 0–5, ISA-95 hierarchy (Enterprise, Site, Area, Line, Cell), how these two models relate |
| Videos | RealPars — "The Purdue Model Explained" (~15 min) |
| Book Chapters | *Industrial Automation: Hands On* — Ch. 4 (Networking/Architecture overview only; deep networking comes in Phase 02) |
| Documentation | ISA-95 overview (isa.org), NIST SP 800-82 §2 (Overview of ICS) — read the overview section only |
| Hands-on Work | Draw the Purdue Model levels 0–5 and annotate which layer of this roadmap's platform will eventually occupy each level |
| Mini Project Piece | Start `sensor-simulator` Go module scaffolding (package layout, config struct) |
| Expected Output | Annotated Purdue Model diagram in `diagrams/`; `sensor-simulator` module compiles with a stub `main.go` |

### Week 5 — OT vs. IT Culture, Roles, and Failure Modes

| Category | Details |
|---|---|
| Topics | OT vs. IT priorities (availability/determinism vs. velocity/elasticity), patching and change-control culture in OT, common industrial roles, real-world ICS incident case studies (at a conceptual, non-security-operational level) |
| Videos | Optional: short conference talk on OT/IT convergence (e.g., an S4x or ICS conference recording available on YouTube) |
| Book Chapters | NIST SP 800-82 — §2.2 (differences between IT and ICS security/operational objectives) |
| Documentation | — |
| Hands-on Work | Write a short (1-page) comparison table: IT priorities vs. OT priorities, with one concrete example each (e.g., "IT: rolling restart is fine; OT: unplanned restart can halt a production line") |
| Mini Project Piece | Implement the first sensor type (temperature) with realistic drift + noise model |
| Expected Output | Comparison table committed to `notes/`; temperature sensor emits plausible values on an interval |

### Week 6 — Digital Twins, Historians, and Finishing the Simulator

| Category | Details |
|---|---|
| Topics | Digital twin concept (as used in IIoT, not the marketing-heavy version), what a historian is and why it differs from a normal OLTP database, time-series data characteristics |
| Videos | Short explainer on digital twins vs. simulation (search "digital twin vs simulation" — pick a vendor-neutral one, e.g. an academic or conference explainer) |
| Book Chapters | — |
| Documentation | — |
| Hands-on Work | Implement pressure and vibration sensor types with cross-correlated behavior (e.g., vibration spikes correlate with pressure changes, simulating a real fault condition) |
| Mini Project Piece | Finish `sensor-simulator`: config-driven sensor set, structured log/stdout output, Dockerfile, Compose integration |
| Expected Output | `docker compose up` shows 3 sensor types emitting correlated, timestamped readings; committed and documented |

---

## Topics

**Industrial Process Concepts**
- Process variable (PV)
- Setpoint (SP)
- Sensor (measurement) vs. actuator (action)
- Open-loop vs. closed-loop control
- PID control (proportional / integral / derivative) — conceptual only, not tuning
- Batch vs. continuous processes

**Purdue Model / ISA-95**
- Level 0 — Physical process (sensors/actuators)
- Level 1 — Basic control (PLCs, RTUs)
- Level 2 — Supervisory control (SCADA/HMI)
- Level 3 — Operations management (MES, historians)
- Level 4 — Business logistics (ERP)
- Level 5 — Enterprise (corporate IT)
- ISA-95 hierarchy: Enterprise → Site → Area → Production Line → Work Cell

**OT vs. IT Culture**
- Availability and safety as top priorities
- Change control and patch cadence differences
- Deterministic timing requirements
- Air-gapping and network segmentation motivations (deepened in Phase 02)

**Digital Twins & Historians**
- Digital twin: a live, data-driven virtual representation of a physical asset/process
- Historian: purpose-built time-series store for industrial process data, distinct from transactional databases
- Data retention, compression, and aggregation patterns common to historians

---

## Resources

**Books**
| Resource | Why Useful | Read | Skip |
|----------|-----------|------|------|
| *Industrial Automation: Hands On* — Frank Lamb (McGraw-Hill) | Practitioner-written, assumes no automation background, covers exactly the fundamentals this phase needs | Ch. 1–4 | Chapters on specific vendor hardware selection — not relevant to this roadmap |
| NIST SP 800-82 (Guide to ICS Security) | Free, authoritative, the closest thing to a canonical "what is ICS and how does it differ from IT" reference | §2 (Overview), §2.2 (IT/ICS differences) | Deep security-control chapters — revisit only if you later specialize in ICS security |

**Official Documentation**
| Resource | Why Useful |
|----------|-----------|
| ISA (isa.org) overview pages on ISA-95 and the Purdue Model | Canonical definitions from the standards body itself |

**YouTube**
| Resource | Why Useful | Watch | Skip |
|----------|-----------|-------|------|
| RealPars channel (multiple videos) | Consistently the best free, clear, vendor-neutral explainer series for industrial automation fundamentals | "What is a Control Loop", "The Purdue Model Explained", "Sensors Explained" | Their PLC-brand-specific tutorials — save for Phase 05 if at all |

**Courses**
| Resource | Why Useful |
|----------|-----------|
| Coursera — "Industry 4.0 and Industrial IoT" (audit for free) | Gives a broader industry-context framing that complements the hands-on RealPars content |

**Blog Posts**
| Resource | Why Useful |
|----------|-----------|
| Inductive Automation blog — "What is a Historian?" | Clear, practitioner-written comparison of historians vs. relational databases |

**GitHub Repositories**
| Resource | Why Useful |
|----------|-----------|
| — (none required this phase) | This phase is conceptual; the simulator you build is original code, not based on a reference repo |

---

## Study Priority

Essentials unblock the hands-on exercises and let you start the `sensor-simulator` build immediately. Good to Know fills in full understanding and interview readiness. Optional is supplementary — skip freely under time pressure.

**Essentials (~45 min total — unlocks exercises 1–2 and the simulator build)**
- RealPars — "What is a Control Loop?"
- RealPars — "Sensors Explained"
- RealPars — "The Purdue Model Explained"

**Good to Know (needed for full Definition of Done / interview readiness)**
- *Industrial Automation: Hands On* (Lamb) — Ch. 1–4
- NIST SP 800-82 — §2 (Overview), §2.2 (IT/ICS differences) — unlocks exercise 3 (IT/OT comparison table)
- Inductive Automation blog — "What is a Historian?"

**Totally Optional**
- ISA (isa.org) overview pages on ISA-95 / Purdue Model, or the ISA-95 Wikipedia summary as a faster substitute
- Coursera — "Industry 4.0 and Industrial IoT" (audit)
- A vendor-neutral "digital twin vs. simulation" explainer video

---

## Tools

| Tool | Why | When Used |
|------|-----|-----------|
| Excalidraw or draw.io | Freeform diagramming for control loops and the Purdue Model | This phase and every later phase's architecture diagrams |
| Go 1.22+ | Implements the sensor simulator | This phase onward |
| Docker Compose (from Phase 00) | Runs the simulator alongside the platform | This phase onward |

---

## Hands-on Exercises

1. **(30 min)** Diagram a closed-loop control system for a simple tank-level process: sensor, controller, actuator, setpoint, feedback path.
2. **(45 min)** Draw the Purdue Model levels 0–5 and annotate each with a real example technology (sensor, PLC, SCADA, MES, ERP).
3. **(30 min)** Write a one-page IT-vs-OT priorities comparison table with concrete examples.
4. **(60 min)** Implement a Go function that generates a realistic sensor reading using a random walk with configurable drift and noise bounds (not `rand.Float64()` alone — needs continuity between readings).
5. **(45 min)** Implement cross-correlation between two simulated sensor signals (e.g., a simulated bearing fault that raises both vibration and temperature together for a period).

---

## Mini Project

**Goal:** Build `sensor-simulator`, a Go service that emits realistic, timestamped, correlated readings for at least 3 sensor types, forming the root data source for the entire platform.

**Architecture:**
```text
sensor-simulator (Go)
  ├── temperature sensor  ── random-walk model with slow drift
  ├── pressure sensor     ── random-walk model, weakly correlated with temperature
  └── vibration sensor    ── baseline + periodic simulated "fault" spikes correlated with pressure

Output: structured log lines (stdout) — stdin/stdout only in this phase;
        becomes MQTT-published data starting Phase 03.
```

**Folder Structure:**
```text
projects/platform/
├── cmd/
│   └── sensor-simulator/
│       └── main.go
├── internal/
│   └── simulator/
│       ├── sensor.go
│       ├── temperature.go
│       ├── pressure.go
│       └── vibration.go
├── docker-compose.yml   (updated: add sensor-simulator service)
└── Dockerfile.sensor-simulator
```

**Implementation Plan:**
1. Define a `Sensor` interface (`Read(t time.Time) Reading`) shared by all sensor types.
2. Implement `temperature.go` with a random-walk model bounded to a realistic range (e.g., 18–95°C for an industrial process).
3. Implement `pressure.go`, weakly correlated with temperature via a shared noise source.
4. Implement `vibration.go` with baseline noise plus periodic simulated fault windows that also nudge pressure/temperature.
5. Wire all three into a `main.go` that reads on a configurable interval (default 1s) and logs structured output.
6. Add Dockerfile + Compose entry; confirm it runs alongside the Phase 00 services.

**Suggested Commits:**
```text
Define Sensor interface and Reading type
Implement temperature sensor with random-walk model
Implement pressure sensor correlated with temperature
Implement vibration sensor with periodic fault simulation
Wire sensors into sensor-simulator main with configurable interval
Add Dockerfile and Compose entry for sensor-simulator
Document sensor-simulator in projects/platform/README.md
```

**Example Output:**
```text
sensor-simulator-1  | 2026-02-01T09:00:00Z temp=62.4C pressure=4.1bar vibration=0.02g
sensor-simulator-1  | 2026-02-01T09:00:01Z temp=62.5C pressure=4.1bar vibration=0.02g
sensor-simulator-1  | 2026-02-01T09:00:15Z temp=68.9C pressure=4.6bar vibration=0.31g  ← simulated fault window
```

**Future Improvements:**
- Publish over MQTT instead of stdout (Phase 03).
- Make fault windows configurable/scriptable for demo scenarios (Phase 06 dashboard demos).
- Add more sensor types (flow, level) if time allows.

---

## Portfolio Evolution

This phase adds the **Virtual Sensors** layer of the architecture — the very first box in the platform diagram. `sensor-simulator` is the root data source that every downstream phase (MQTT, protocol clients, gateway, backend, dashboard) ultimately consumes, directly or indirectly, for the rest of the roadmap.

---

## GitHub Deliverables

- [ ] `projects/platform/internal/simulator/` with 3 sensor implementations
- [ ] `projects/platform/cmd/sensor-simulator/main.go`
- [ ] Updated `docker-compose.yml` including `sensor-simulator`
- [ ] Purdue Model diagram in `diagrams/`
- [ ] Control loop diagram in `diagrams/`
- [ ] `notes/phase-01-industrial-fundamentals.md` with vocabulary, IT/OT comparison table
- [ ] Updated `projects/platform/README.md` documenting the simulator

---

## Definition of Done

- [ ] I understand every topic in this phase.
- [ ] I completed every hands-on exercise.
- [ ] I built the project and it runs via `docker compose up`.
- [ ] Everything is committed to GitHub.
- [ ] Documentation is complete.
- [ ] I can explain this phase without notes.
- [ ] I could discuss this topic in an interview.

---

## Interview Questions

1. **What's the difference between a sensor and an actuator?**
   A sensor measures a physical quantity (temperature, pressure) and reports it; an actuator takes an action on the physical world (opening a valve, starting a motor) based on control logic.

2. **What is a control loop, and what does "closed-loop" mean specifically?**
   A control loop continuously measures a process variable, compares it to a setpoint, and adjusts an actuator to minimize the difference. "Closed-loop" means the sensor's feedback is actually used to adjust control action — as opposed to open-loop, where the actuator acts without measuring the outcome.

3. **At a conceptual level, what do the P, I, and D in PID control each do?**
   Proportional reacts to the current error, Integral corrects for accumulated past error (eliminating steady-state offset), and Derivative reacts to the rate of change of error (damping oscillation/overshoot).

4. **What are the 6 levels of the Purdue Model, and give an example technology at each?**
   Level 0: physical process/sensors, Level 1: PLCs/RTUs, Level 2: SCADA/HMI, Level 3: MES/historians, Level 4: ERP/business logistics, Level 5: corporate enterprise IT.

5. **Why does OT prioritize availability over rapid patching, unlike typical IT systems?**
   Unplanned downtime on a production line can cost enormous amounts per hour and, in some industries, create safety hazards — so OT change control is deliberately slow and rigorously tested, trading iteration speed for predictability.

6. **What is a historian, and how does it differ from a normal relational database used in backend engineering?**
   A historian is purpose-built for high-volume, high-frequency time-series data with built-in compression, interpolation, and retention policies — optimized for "give me this tag's value trend over the last 30 days," not for relational joins or transactional consistency.

7. **What is ISA-95 and why does it matter to an Industrial IoT Software Engineer?**
   ISA-95 defines a standard hierarchy (Enterprise → Site → Area → Line → Cell) and standard data models for integrating business systems with control systems — it gives a shared vocabulary for where a given piece of software or data sits in an organization.

8. **What is a digital twin, distinct from a simulation?**
   A digital twin is a virtual representation kept continuously synchronized with a real physical asset via live data, used for monitoring/prediction; a simulation models behavior without necessarily being tied to a live real-world counterpart (though a digital twin often uses simulation techniques internally).

9. **Why did this project simulate sensors instead of starting with a Modbus/OPC UA connection to a real PLC?**
   To decouple learning protocol mechanics from learning the underlying physical/process concepts, and to keep the project accessible without real hardware — the simulator provides a controlled, realistic, reproducible data source that later phases connect to via real industrial protocols.

10. **What's the difference between a batch process and a continuous process?**
    A batch process produces discrete quantities with a defined start/end (e.g., mixing a chemical batch); a continuous process runs indefinitely at steady state (e.g., a continuous rolling mill) — this affects how control loops and historians are designed for each.

11. **What roles exist on a typical industrial engineering team, and how does an Industrial IoT Software Engineer relate to them?**
    Controls/automation engineers program PLCs and design control logic; instrumentation engineers select/calibrate sensors; SCADA engineers build supervisory systems; an Industrial IoT Software Engineer typically builds the software layer that connects to and sits above these systems — bridging OT data to modern IT tooling (APIs, cloud, dashboards) without directly programming control logic.

12. **Why is network segmentation such a big deal in OT, foreshadowing Phase 02?**
    A compromised or misbehaving IT-side system must not be able to directly affect physical control systems — segmentation limits blast radius and protects safety-critical control loops from IT-originated disruption.

---

## Common Mistakes

- **Treating this phase as "not real work" because there's no protocol code yet.** The vocabulary and mental models here are what make every later phase's design decisions make sense — skipping ahead to Phase 03 without this foundation leads to shallow understanding of *why* MQTT/Modbus/OPC UA are designed the way they are.
- **Building a sensor simulator that's just `rand.Float64()` in a loop.** Real industrial signals have continuity (a temperature reading doesn't teleport 40 degrees between samples) and correlation (a bearing fault raises both vibration and temperature) — a naive random simulator won't produce data that later phases (alarms, dashboards, anomaly framing) can meaningfully react to.
- **Confusing the Purdue Model with a strict physical network diagram.** It's a conceptual/functional hierarchy; real deployments don't always map cleanly onto exactly 6 physical layers, and that's fine — the model is a reasoning tool, not a wiring diagram.
- **Assuming "historian" just means "time-series database" like InfluxDB/TimescaleDB with no further nuance.** Those are legitimate modern historian implementations, but understand *why* historians exist (as distinct from OLTP databases) before treating them as interchangeable with any TSDB.

---

## Additional Reading

- ISA-95 Wikipedia overview — useful as a fast-reference summary once you've read the ISA source material.
- NIST SP 800-82, full document — worth returning to before Phase 06 (SCADA) for its treatment of supervisory control architecture.
- "The Fourth Industrial Revolution" (Klaus Schwab) — optional, broader industry-context reading, not technical.

---

## End of Phase Summary

**What I learned:** The core vocabulary and mental models of industrial automation — control loops, the Purdue Model, ISA-95, and how OT engineering culture differs from IT — plus built my first real platform component, a Go sensor simulator producing realistic, correlated data.

**How this connects to the next phase:** Phase 02 (Industrial Networking) takes the Purdue Model learned here and goes deep on how these levels are actually wired together on real industrial networks — directly informing how the platform's Docker Compose network topology should be segmented.

**How this improves my Industrial IoT Platform:** Added the `sensor-simulator` service — the Virtual Sensors layer of the architecture and the root data source for every phase that follows.
