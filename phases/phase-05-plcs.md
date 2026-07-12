# Phase 05 — PLCs

[← Back to Roadmap](../ROADMAP.md)

---

## Goal

Understand what a PLC (Programmable Logic Controller) actually is, how its scan cycle works, and enough ladder logic to read and reason about a real program — without becoming a controls engineer. Wire simulated PLC logic into the platform so the data flowing through `modbus-client` and `opcua-client` is driven by real control logic (a scan-cycle-based program reacting to simulated sensor inputs) instead of arbitrary register writes.

This phase is deliberately scoped to **literacy, not authorship as a career skill** — you're learning to read and reason about PLC programs the way a backend engineer might learn to read (but not necessarily write daily) SQL execution plans: enough to collaborate credibly with the people who do this full-time.

---

## Estimated Duration

- **Weeks:** 21–25 (5 weeks)
- **Study hours:** ~50 hours total (10/week)

---

## Why This Matters

Every Industrial IoT Software Engineer works adjacent to PLCs, even if they never program one professionally. You'll be asked to build software that consumes PLC data, sometimes to debug why a value from a PLC looks wrong, and occasionally to have a substantive conversation with a controls engineer about how their program's scan cycle affects your integration's timing assumptions. Not understanding PLCs at all is the single most common gap that makes an otherwise-strong backend engineer sound unconvincing in an Industrial IoT interview — and this gap is entirely fixable without becoming a controls engineer, which is exactly what this phase does.

Importantly: this roadmap explicitly does **not** turn you into a PLC programmer as a career skill. You will learn just enough ladder logic and scan-cycle reasoning to be dangerous and credible, then return to writing Go.

---

## Learning Objectives

- [ ] I can explain what a PLC is and how it differs from a general-purpose computer running control software.
- [ ] I can explain the PLC scan cycle: input scan, program execution, output scan, housekeeping.
- [ ] I can read a simple ladder logic diagram (contacts, coils, basic timers/counters) and explain what it does in plain English.
- [ ] I can explain the difference between a PLC and a PAC, and between a PLC and an RTU, at a conceptual level.
- [ ] I can explain why PLC scan time matters for real-time control and how it constrains the reliability guarantees an integrating system can assume.
- [ ] I have built simulated PLC logic (in software, not necessarily formal ladder logic) that models a real scan-cycle-driven control routine feeding the platform's Modbus/OPC UA simulators.

---

## Weekly Breakdown

### Week 21 — What Is a PLC, and the Scan Cycle

| Category | Details |
|---|---|
| Topics | PLC hardware overview (CPU, I/O modules, power supply — conceptual only), the scan cycle (input scan → program scan → output scan → housekeeping), PLC vs. PAC vs. RTU |
| Videos | RealPars — "What is a PLC?" and "The PLC Scan Cycle Explained" (~30 min combined) |
| Book Chapters | *Programmable Logic Controllers* (Frank Petruzella) — Ch. 1–2 |
| Documentation | — |
| Hands-on Work | Diagram the scan cycle by hand, annotated with a concrete example (e.g., a button press not being seen until the next input scan) |
| Mini Project Piece | Design doc: what simulated control routine will drive the platform's PLC simulator (e.g., a simple tank-fill/drain cycle with a high/low setpoint) |
| Expected Output | Scan cycle diagram in `diagrams/`; control routine design doc in `notes/` |

### Week 22 — Ladder Logic Basics: Contacts and Coils

| Category | Details |
|---|---|
| Topics | Ladder logic rungs, normally-open/normally-closed contacts, coils, basic AND/OR logic expressed as ladder rungs |
| Videos | RealPars — "Ladder Logic Basics" (~20 min) |
| Book Chapters | *Programmable Logic Controllers* (Petruzella) — Ch. 3–4 |
| Documentation | OpenPLC documentation — getting started guide |
| Hands-on Work | Install OpenPLC Runtime + Editor; write and simulate a simple rung (e.g., a start/stop motor circuit with seal-in logic) |
| Mini Project Piece | Set up OpenPLC as the platform's PLC simulator, replacing the Phase 04 generic simulator (or running alongside it if function differs) |
| Expected Output | OpenPLC running in Compose; a simple ladder program uploaded and simulated, observed via OpenPLC's web interface |

### Week 23 — Timers, Counters, and a Real Control Routine

| Category | Details |
|---|---|
| Topics | Timer instructions (TON/TOF conceptually), counters, combining contacts/coils/timers into a real small control routine |
| Videos | RealPars — "Timers and Counters in Ladder Logic" (~15 min) |
| Book Chapters | *Programmable Logic Controllers* (Petruzella) — Ch. 5–6 |
| Documentation | OpenPLC Editor documentation on supported instruction set |
| Hands-on Work | Write a ladder program for a simple tank-fill/drain control loop: fill when level low, stop at high setpoint, drain after a timed delay |
| Mini Project Piece | Implement the tank-fill/drain routine in OpenPLC, wired to expose its state via Modbus (OpenPLC natively supports this) |
| Expected Output | OpenPLC's simulated tank level oscillates between high/low setpoints over time, observable via a Modbus register read |

### Week 24 — Wiring PLC Logic Into the Existing Protocol Clients

| Category | Details |
|---|---|
| Topics | Mapping OpenPLC's exposed Modbus registers onto the platform's existing `modbus-client`, reconciling this with the Phase 01 sensor simulator's data model |
| Videos | — |
| Book Chapters | — |
| Documentation | — |
| Hands-on Work | Update `modbus-client`'s register mapping to match OpenPLC's actual register layout; confirm end-to-end data flow (OpenPLC → modbus-client → MQTT) |
| Mini Project Piece | Update `modbus-client` config/mapping; verify the platform's MQTT topics now carry PLC-driven tank-level data |
| Expected Output | `mosquitto_sub` on `plant/#` shows tank level values that rise and fall on the timescale defined by the ladder program, not random noise |

### Week 25 — PLC vs. PAC vs. RTU, and Interview Synthesis

| Category | Details |
|---|---|
| Topics | PLC vs. PAC (Programmable Automation Controller) vs. RTU (Remote Terminal Unit) — when each is used, how scan time constrains integration reliability assumptions |
| Videos | RealPars — "PLC vs PAC vs RTU" (if available) or equivalent comparison content |
| Book Chapters | — |
| Documentation | — |
| Hands-on Work | Write a short doc explaining, in your own words, how a PLC's fixed scan time affects what latency guarantees a system reading its data over Modbus can assume |
| Mini Project Piece | Finalize documentation: update architecture diagram to show OpenPLC as the PLC Simulator layer with real control logic; write up the full control routine's behavior |
| Expected Output | Updated architecture diagram; `notes/phase-05-plcs.md` complete with scan-time reasoning and PLC/PAC/RTU comparison |

---

## Topics

**PLC Fundamentals**
- CPU, I/O modules, power supply (conceptual hardware overview only)
- The scan cycle: input scan → program execution → output scan → housekeeping/diagnostics
- Scan time and its implications for control loop timing and integration latency assumptions
- PLC vs. PAC vs. RTU

**Ladder Logic**
- Rungs
- Normally-open (NO) and normally-closed (NC) contacts
- Coils
- Basic Boolean logic expressed as ladder rungs (AND, OR, NOT via contact arrangement)
- Seal-in / latching circuits
- Timers (TON — timer on delay, conceptually) and counters

**PLC Simulation Tooling**
- OpenPLC Runtime and Editor
- Exposing PLC state via Modbus (or OPC UA) from a simulated PLC

---

## Resources

**Books**
| Resource | Why Useful | Read | Skip |
|----------|-----------|------|------|
| *Programmable Logic Controllers* — Frank Petruzella (McGraw-Hill) | The standard, widely-used intro PLC textbook; clear, well-illustrated, assumes no prior automation background | Ch. 1–6 | Vendor-specific programming software chapters (e.g., specific Allen-Bradley software walkthroughs) — use OpenPLC instead for hands-on work |

**Official Documentation**
| Resource | Why Useful |
|----------|-----------|
| OpenPLC documentation (openplcproject.com) | The simulator you'll actually run and program against |
| IEC 61131-3 overview (summary articles; full standard is paywalled) | The standard defining ladder logic and other PLC programming languages — useful for knowing the term even if not reading the full spec |

**YouTube**
| Resource | Why Useful | Watch | Skip |
|----------|-----------|-------|------|
| RealPars — PLC and ladder logic series | Continues the reliable vendor-neutral explainer series from earlier phases | "What is a PLC?", "PLC Scan Cycle", "Ladder Logic Basics", "Timers and Counters" | Vendor-specific hardware configuration videos |
| OpenPLC official tutorial videos | Practical walkthroughs of the exact tool used this phase | Setup + first program videos | Advanced/industrial deployment videos — not needed for simulation use |

**Courses**
| Resource | Why Useful |
|----------|-----------|
| — (Petruzella's book + RealPars + OpenPLC hands-on work covers this phase thoroughly) | No paid course required |

**Blog Posts**
| Resource | Why Useful |
|----------|-----------|
| "Ladder Logic 101" style posts (search and pick a clear, example-driven one) | Good supplementary reinforcement alongside Petruzella's book |

**GitHub Repositories**
| Resource | Why Useful |
|----------|-----------|
| [thiagoralves/OpenPLC_v3](https://github.com/thiagoralves/OpenPLC_v3) | The PLC simulator runtime used throughout this phase and Phase 06 |

---

## Study Priority

**Essentials (unlocks all 6 hands-on exercises and the mini project)**
- RealPars — "What is a PLC?" and "The PLC Scan Cycle Explained"
- RealPars — "Ladder Logic Basics"
- RealPars — "Timers and Counters in Ladder Logic"
- RealPars — "PLC vs PAC vs RTU" (or equivalent comparison content) — needed for exercise 6
- OpenPLC documentation — getting started guide; needed to actually run exercises 2–4

**Good to Know**
- *Programmable Logic Controllers* (Petruzella) — Ch. 1–6
- OpenPLC Editor documentation — supported instruction set
- OpenPLC official tutorial videos

**Totally Optional**
- IEC 61131-3 overview articles (summary only — full standard is paywalled)
- "Ladder Logic 101"-style blog posts

---

## Tools

| Tool | Why | When Used |
|------|-----|-----------|
| OpenPLC Runtime + Editor | Free, open-source PLC simulator supporting ladder logic and Modbus exposure — the closest thing to "a real PLC" available without hardware | This phase onward |
| Modbus GUI client (from Phase 04) | Manually inspect OpenPLC's exposed registers while developing the ladder program | This phase |

---

## Hands-on Exercises

1. **(30 min)** Diagram the PLC scan cycle by hand with a concrete annotated example (e.g., a button press only registering on the next input scan).
2. **(45 min)** In OpenPLC Editor, write and simulate a start/stop motor circuit with seal-in (latching) logic.
3. **(30 min)** Add a timer to the motor circuit so it automatically stops after a fixed duration; observe the behavior in simulation.
4. **(60 min)** Design and implement a tank-fill/drain control routine: fill when level is low, stop at a high setpoint, drain after a timed delay, repeat.
5. **(30 min)** Write a short explanation of how PLC scan time constrains the latency guarantees a Modbus client reading that PLC's data can assume.
6. **(20 min)** Write a comparison table: PLC vs. PAC vs. RTU, with a typical use case for each.

---

## Mini Project

**Goal:** Replace the platform's generic Modbus register simulator with OpenPLC running a real scan-cycle-driven tank-fill/drain control routine, and update `modbus-client` to consume its actual register layout.

**Architecture:**
```text
OpenPLC (ladder logic: tank fill/drain control routine)
        │ Modbus TCP (registers reflect real control state)
        ▼
   modbus-client (updated register mapping)
        │ MQTT
        ▼
   mosquitto (existing broker)
```

**Folder Structure:**
```text
projects/platform/
├── deploy/
│   └── openplc/
│       ├── docker-compose fragment or Dockerfile
│       └── programs/
│           └── tank_fill_drain.st (or .ladder project file exported from OpenPLC Editor)
├── internal/
│   └── modbusclient/    (updated register mapping)
└── docker-compose.yml    (updated: openplc replaces/joins the Phase 04 modbus simulator)
```

**Implementation Plan:**
1. Add OpenPLC Runtime to Compose on `control-net`.
2. Design the tank-fill/drain control routine: a level variable that rises when a (simulated) fill coil is on, falls when a drain coil is on, with contacts for high/low setpoints controlling both.
3. Build the routine in OpenPLC Editor, upload to the runtime, confirm it runs and cycles correctly via OpenPLC's web dashboard.
4. Update `modbus-client`'s register mapping to match OpenPLC's actual holding register layout for the tank level.
5. Confirm end-to-end: OpenPLC's cycling tank level flows through `modbus-client` onto MQTT.
6. Update the architecture diagram and documentation.

**Suggested Commits:**
```text
Add OpenPLC runtime to docker-compose.yml on control-net
Add tank fill/drain ladder program to deploy/openplc/programs
Upload and verify ladder program runs correctly in OpenPLC
Update modbus-client register mapping to match OpenPLC layout
Verify end-to-end data flow from OpenPLC through modbus-client to MQTT
Document PLC scan cycle and control routine design in notes/
Update architecture diagram to show OpenPLC as PLC Simulator
```

**Example Output:**
```text
modbus-client-1  | tank_level=18.2% (draining)
modbus-client-1  | tank_level=15.9% (draining)
modbus-client-1  | tank_level=14.8% -> low setpoint reached, fill started
modbus-client-1  | tank_level=22.1% (filling)
...
modbus-client-1  | tank_level=85.3% -> high setpoint reached, drain started
```

**Future Improvements:**
- Add a second, interacting control routine (e.g., a pump protecting against dry-run) as a stretch goal.
- Expose the same control state over OPC UA from OpenPLC (it supports both) to keep `opcua-client` meaningfully populated with PLC-driven data too.
- Add manual override capability (write path) once the dashboard (Phase 06) can send commands.

---

## Portfolio Evolution

This phase doesn't add a new architectural box — it **upgrades** the existing PLC Simulator layer (from Phase 04's generic register simulator to OpenPLC running real scan-cycle ladder logic) and updates `modbus-client`'s register mapping to match. The platform's data is now driven by genuine control logic rather than arbitrary values, making every downstream layer (SCADA dashboard, historian) meaningfully more realistic.

---

## GitHub Deliverables

- [ ] OpenPLC added to `docker-compose.yml`
- [ ] Ladder program / control routine files in `deploy/openplc/programs/`
- [ ] Updated `internal/modbusclient/` register mapping
- [ ] Scan cycle diagram in `diagrams/`
- [ ] PLC vs. PAC vs. RTU comparison in `notes/`
- [ ] Updated architecture diagram
- [ ] Updated `projects/platform/README.md`

---

## Definition of Done

- [ ] I understand every topic in this phase.
- [ ] I completed every hands-on exercise.
- [ ] I built the project and OpenPLC's control routine runs correctly via `docker compose up`.
- [ ] Everything is committed to GitHub.
- [ ] Documentation is complete.
- [ ] I can explain this phase without notes.
- [ ] I could discuss this topic in an interview.

---

## Interview Questions

1. **What are the four stages of a PLC scan cycle?**
   Input scan (read all physical/simulated inputs into memory), program execution (run the ladder logic/program against that input snapshot), output scan (write computed outputs to physical/simulated outputs), and housekeeping/diagnostics (communications, self-checks) before repeating.

2. **Why does a PLC read all inputs at the start of a scan rather than reading them live as the program executes?**
   Taking a consistent snapshot at the start of the scan ensures the entire program executes against the same input state, avoiding race conditions where a value could change mid-program and produce logic based on inconsistent data.

3. **What is a "rung" in ladder logic?**
   One horizontal line of logic in a ladder diagram, evaluated left to right — typically a combination of contacts (conditions) that, if satisfied, energize a coil (output) on the right side of the rung.

4. **What's the difference between a normally-open and a normally-closed contact in ladder logic?**
   A normally-open (NO) contact passes logical "power" through the rung only when its associated bit is true/on; a normally-closed (NC) contact passes power when its associated bit is false/off — this maps directly to AND/NOT-style Boolean logic expressed visually.

5. **What is a "seal-in" or latching circuit, and why is it needed?**
   A seal-in circuit uses the output coil's own contact, wired in parallel with a momentary start input, to keep the coil energized after the momentary input releases — necessary because a push-button input is only true for the instant it's pressed, but the resulting state (e.g., "motor running") needs to persist.

6. **How does PLC scan time affect the latency guarantees a system integrating with that PLC over Modbus can assume?**
   A value read over Modbus reflects the state as of the PLC's last output/input scan, not the instantaneous physical state — if scan time is, say, 10ms, that's roughly the resolution/latency floor for how fresh any read value can be, which matters when reasoning about end-to-end pipeline latency.

7. **What's the difference between a PLC and a PAC (Programmable Automation Controller)?**
   A PAC is generally a more powerful, more general-purpose controller supporting more complex programming (structured text, higher-level languages, more sophisticated data types) and often better native networking/integration support, blurring the line toward general embedded computing — while a traditional PLC is more narrowly focused on simple, highly deterministic ladder-logic-style control.

8. **What's the difference between a PLC and an RTU (Remote Terminal Unit)?**
   An RTU is typically used for remote monitoring/control over longer distances (common in utilities/oil & gas, often over radio or cellular links) and historically has simpler local logic than a PLC, which is generally used for local, high-speed, deterministic control at a single site.

9. **Why does this roadmap use OpenPLC as a simulator instead of buying a real PLC?**
   To keep the roadmap accessible and inexpensive while still exercising the exact same integration surface (Modbus/OPC UA, scan-cycle-driven state) a real PLC would present — the actual protocol client code written against OpenPLC transfers directly to a real PLC with no conceptual changes needed.

10. **What's a timer instruction (e.g., TON) used for in ladder logic, and give a concrete example.**
    A Timer On-delay (TON) instruction energizes its output only after its input condition has been true continuously for a configured duration — used, for example, to delay draining a tank for 5 seconds after the high setpoint is reached, to avoid rapid on/off cycling from sensor noise near the threshold.

11. **How would you explain to a backend engineer why "just add more logging" doesn't fully solve latency debugging on a PLC-integrated system?**
    Because part of the latency is inherent to the PLC's fixed scan cycle and its I/O update timing, not something visible in or fixable from the software layer alone — understanding the scan cycle is necessary to correctly attribute where latency in an end-to-end pipeline actually comes from.

12. **Why might a controls engineer be skeptical of a software engineer proposing to change something at the PLC level?**
    Because PLC programs directly control physical processes, sometimes with real safety implications, and OT change-control culture (from Phase 01) treats even small logic changes with a rigor that IT engineers may initially find slow — respecting that process, rather than pushing for IT-style rapid iteration, is a key part of working credibly in this space.

---

## Common Mistakes

- **Trying to become a full PLC programmer instead of staying at the literacy level this phase targets.** It's tempting to go deep into IEC 61131-3's other languages (Function Block Diagram, Structured Text, Sequential Function Charts) — resist the urge; this roadmap targets reading/reasoning fluency, not professional ladder-logic authorship, and going deeper here trades time away from the Go/platform work that differentiates your actual target role.
- **Building overly complex ladder logic for the mini project.** A simple, correct tank-fill/drain routine that clearly demonstrates scan-cycle-driven state is more valuable for this roadmap's goals than an elaborate multi-routine program that's hard to explain cleanly in an interview.
- **Assuming Modbus register values update instantly when ladder logic changes.** Remember the scan cycle: there's always some latency between a logic condition becoming true and the corresponding register value being reflected and read externally.
- **Skipping the "why this matters for integration latency" reasoning in favor of just getting the ladder program working.** The mechanical skill (building a working ladder program) is less important for your target role than the conceptual skill (reasoning about how scan cycles affect the systems you'll actually build).

---

## Additional Reading

- IEC 61131-3 overview articles — useful for recognizing the other PLC programming languages (Structured Text, Function Block Diagram) by name, even without deep study.
- OpenPLC project documentation on its Modbus and OPC UA server capabilities — useful reference for Phase 06 if you extend the control routine's exposed data further.

---

## End of Phase Summary

**What I learned:** What a PLC actually is, how its scan cycle works, enough ladder logic to read and build a real small control routine, and how scan time constrains integration latency assumptions.

**How this connects to the next phase:** Phase 06 (SCADA) builds the supervisory layer that watches this phase's PLC-driven data over time — the historian and dashboard you'll build next need genuinely dynamic, control-logic-driven data (which this phase now provides) to be meaningfully demonstrable.

**How this improves my Industrial IoT Platform:** Upgraded the PLC Simulator layer from arbitrary register values to OpenPLC running a real scan-cycle-driven tank-fill/drain control routine, and updated `modbus-client` to match — the platform's data now reflects genuine control logic rather than synthetic noise.
