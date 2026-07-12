# Phase 04 — Industrial Protocols: Modbus & OPC UA

[← Back to Roadmap](../ROADMAP.md)

---

## Goal

Learn the two protocols that define most real-world OT/IT integration work: **Modbus** (TCP and RTU) and **OPC UA**. Understand Modbus's simple register/function-code model and OPC UA's richer address-space/subscription model, and why both still coexist in industry (Modbus for its simplicity and ubiquity, OPC UA for its security and semantic richness). Stand up a PLC simulator exposing both protocols, and write Go clients that read live (simulated) industrial data — the first point in this roadmap where the platform talks to something that behaves like a real PLC.

---

## Estimated Duration

- **Weeks:** 15–20 (6 weeks)
- **Study hours:** ~60 hours total (10/week)

---

## Why This Matters

Modbus and OPC UA are the two protocols named in the overwhelming majority of "OPC UA Software Engineer," "Industrial IoT Software Engineer," and "Industrial Backend Engineer" job postings. Modbus is decades old, trivially simple, and still everywhere — you will encounter it in nearly any real industrial integration project, often talking to equipment that predates modern security practices entirely. OPC UA is the modern, vendor-neutral, security-and-semantics-aware protocol that most new industrial software architectures are standardizing on. An Industrial IoT Software Engineer who can competently build clients for both, and articulate *why* you'd choose one over the other for a given integration, is exactly the profile these job postings are describing.

This is also the phase where your existing distributed-systems instincts transfer most directly: Modbus's request/response model over TCP will feel familiar from any RPC work you've done, and OPC UA's address-space/subscription model will feel familiar if you've worked with structured pub/sub or GraphQL-style typed data models.

---

## Learning Objectives

- [ ] I can explain the Modbus data model: coils, discrete inputs, holding registers, input registers.
- [ ] I can explain Modbus function codes for reading/writing each register type.
- [ ] I can explain the difference between Modbus TCP and Modbus RTU and why both exist.
- [ ] I can explain the master/slave (client/server) relationship in Modbus.
- [ ] I can explain OPC UA's address space model: nodes, references, and the information model.
- [ ] I can explain OPC UA subscriptions and monitored items, and how they differ from simple polling.
- [ ] I can explain OPC UA's security model (endpoints, security policies, certificates) at a conceptual level.
- [ ] I have built Go Modbus and OPC UA clients that read live data from simulators, handling connection failures gracefully.
- [ ] I can explain, with a concrete example, when you'd choose Modbus over OPC UA or vice versa for a new integration.

---

## Weekly Breakdown

### Week 15 — Modbus Data Model and Function Codes

| Category | Details |
|---|---|
| Topics | Modbus data model (coils, discrete inputs, holding registers, input registers), function codes (01, 02, 03, 04, 05, 06, 15, 16), master/slave terminology |
| Videos | RealPars — "What is Modbus?" (~15 min) |
| Book Chapters | *Industrial Automation: Hands On* (Lamb) — Modbus chapter |
| Documentation | Modbus.org — "MODBUS Application Protocol Specification v1.1b3" — read §4 (data model) and §6 (function codes) only |
| Hands-on Work | Install ModbusPal or a similar simulator; use a generic Modbus client tool to read/write coils and registers manually |
| Mini Project Piece | Stand up a Modbus TCP simulator (e.g., `oitc/modbus-server` or ModbusPal in Docker) exposing a handful of registers |
| Expected Output | Simulator running in Compose; manual read/write via a GUI tool confirmed and screenshotted |

### Week 16 — Modbus TCP vs. RTU, and Building a Go Modbus Client

| Category | Details |
|---|---|
| Topics | Modbus TCP framing vs. RTU serial framing (conceptual — RTU won't be physically wired in this roadmap), Go Modbus client libraries |
| Videos | — |
| Book Chapters | — |
| Documentation | `goburrow/modbus` (or similar) GoDoc/README |
| Hands-on Work | Write a minimal Go program that connects to the Week 15 simulator and reads a holding register on demand |
| Mini Project Piece | Begin `modbus-client` Go service: connect, read configured registers on an interval |
| Expected Output | `modbus-client` logs live register values read from the simulator every N seconds |

### Week 17 — Wiring Modbus Into the Platform

| Category | Details |
|---|---|
| Topics | Mapping Modbus register values to meaningful sensor readings, error handling for a flaky/disconnected Modbus slave, republishing protocol data onto MQTT |
| Videos | — |
| Book Chapters | — |
| Documentation | — |
| Hands-on Work | Simulate a disconnected/unreachable Modbus slave (stop the simulator container) and confirm `modbus-client` handles it without crashing |
| Mini Project Piece | Finish `modbus-client`: register-to-sensor-name mapping, reconnect handling, publish parsed readings to MQTT (`plant/line1/modbus-client/...`) |
| Expected Output | Killing and restarting the Modbus simulator causes `modbus-client` to log a clear error and recover automatically without a full service restart |

### Week 18 — OPC UA Fundamentals: Address Space and Information Model

| Category | Details |
|---|---|
| Topics | OPC UA address space, nodes, node classes (Variable, Object, Method), references, the information model concept |
| Videos | RealPars — "What is OPC UA?" (~15 min) |
| Book Chapters | *OPC Unified Architecture* (Mahnke, Leitner, Damm) — Ch. 1–3 (skim; this book is dense — prioritize the conceptual chapters over deep spec chapters) |
| Documentation | OPC Foundation — OPC UA Part 3 (Address Space Model) overview sections only |
| Hands-on Work | Install an OPC UA simulator (e.g., open62541-based demo server or Prosys OPC UA Simulation Server); browse its address space with UaExpert |
| Mini Project Piece | Stand up an OPC UA simulator exposing a handful of variable nodes in Compose |
| Expected Output | UaExpert connected to the simulator, address space browsed and screenshotted |

### Week 19 — OPC UA Subscriptions, Security, and a Go Client

| Category | Details |
|---|---|
| Topics | OPC UA subscriptions and monitored items (server-push vs. polling), security policies and endpoints, certificate-based authentication (conceptual + minimal hands-on) |
| Videos | — |
| Book Chapters | *OPC Unified Architecture* — subscriptions and security chapters (skim depth, not full spec depth) |
| Documentation | `gopcua/opcua` GoDoc/README |
| Hands-on Work | In UaExpert, create a subscription on a variable node and observe live value-change notifications, contrasted with manually polling a read |
| Mini Project Piece | Build `opcua-client` Go service: connect, browse or hardcode node IDs, subscribe to value changes |
| Expected Output | `opcua-client` logs value-change notifications as they occur (not on a fixed poll timer) |

### Week 20 — Wiring OPC UA Into the Platform and Modbus vs. OPC UA Synthesis

| Category | Details |
|---|---|
| Topics | Republishing OPC UA subscription data onto MQTT, comparing Modbus and OPC UA design philosophies, choosing the right protocol for a given integration |
| Videos | — |
| Book Chapters | — |
| Documentation | — |
| Hands-on Work | Write a short comparison doc: Modbus vs. OPC UA across security, data modeling richness, ease of implementation, and typical use cases |
| Mini Project Piece | Finish `opcua-client`: publish parsed subscription updates to MQTT (`plant/line1/opcua-client/...`); update architecture diagram to show both protocol clients feeding MQTT |
| Expected Output | Both `modbus-client` and `opcua-client` running simultaneously, both publishing to MQTT, both visible via `mosquitto_sub` on `plant/#` |

---

## Topics

**Modbus**
- Data model: coils (read/write bit), discrete inputs (read-only bit), holding registers (read/write 16-bit), input registers (read-only 16-bit)
- Function codes: 01 (Read Coils), 02 (Read Discrete Inputs), 03 (Read Holding Registers), 04 (Read Input Registers), 05 (Write Single Coil), 06 (Write Single Register), 15 (Write Multiple Coils), 16 (Write Multiple Registers)
- Master/slave (client/server) roles
- Modbus TCP framing (MBAP header) vs. Modbus RTU (serial, CRC-based framing)
- Register addressing conventions and off-by-one pitfalls (0-based vs. 1-based addressing confusion)
- Multi-register values (e.g., 32-bit floats split across two 16-bit registers, byte/word ordering)

**OPC UA**
- Address space and the information model
- Node classes: Object, Variable, Method, ObjectType, VariableType, ReferenceType
- References between nodes (HasComponent, HasProperty, Organizes, etc.)
- NodeIds (numeric, string, GUID)
- Sessions and endpoints
- Subscriptions and monitored items (server-push notification model)
- Security policies (None, Basic256Sha256, etc.) and message security modes (Sign, SignAndEncrypt)
- Certificate-based client/server authentication (conceptual)

**Protocol Comparison**
- Simplicity/ubiquity (Modbus) vs. security/semantic richness (OPC UA)
- Polling (typical Modbus usage) vs. subscription/push (native OPC UA)
- Where each is still dominant in real industrial deployments today

---

## Resources

**Books**
| Resource | Why Useful | Read | Skip |
|----------|-----------|------|------|
| *Industrial Automation: Hands On* (Lamb) | Continues the practitioner framing from earlier phases, now applied to Modbus specifically | Modbus chapter | — |
| *OPC Unified Architecture* — Mahnke, Leitner, Damm (Springer) | The reference book on OPC UA, written by editors of the spec itself | Ch. 1–3 (concepts), subscriptions chapter, security chapter (conceptual level) | Deep binary-encoding/wire-format chapters — not required to build a client using a library |

**Official Documentation**
| Resource | Why Useful |
|----------|-----------|
| Modbus.org — "MODBUS Application Protocol Specification v1.1b3" (free PDF) | Canonical, short, and genuinely readable — Modbus's simplicity means the real spec is approachable, unlike most industrial standards |
| OPC Foundation — OPC UA specification parts (Part 3: Address Space Model, Part 4: Services) | Canonical reference; read overview sections, treat full parts as lookup references rather than cover-to-cover reading |
| `goburrow/modbus` or `grid-x/modbus` GoDoc | Go Modbus client library documentation |
| `gopcua/opcua` GoDoc | Go OPC UA client library documentation |

**YouTube**
| Resource | Why Useful | Watch | Skip |
|----------|-----------|-------|------|
| RealPars — "What is Modbus?" and "What is OPC UA?" | Consistently reliable vendor-neutral explainer series, continuing from earlier phases | Both videos | — |
| Prosys OPC UA — demo/tutorial videos on their simulation server and UaExpert | Practical walkthroughs of the exact tools used in this phase's hands-on work | Setup + browsing + subscription demo videos | Deep configuration videos for production OPC UA server deployment — not needed here |

**Courses**
| Resource | Why Useful |
|----------|-----------|
| — (this phase is well covered by the book + official docs + hands-on simulator work) | No paid course required |

**Blog Posts**
| Resource | Why Useful |
|----------|-----------|
| "Modbus vs OPC UA: What's the Difference?" (search and pick a vendor-neutral, technically accurate one — cross-check claims against the official specs) | Useful synthesis piece for Week 20's comparison exercise |

**GitHub Repositories**
| Resource | Why Useful |
|----------|-----------|
| [goburrow/modbus](https://github.com/goburrow/modbus) or [grid-x/modbus](https://github.com/grid-x/modbus) | Go Modbus client/server library |
| [gopcua/opcua](https://github.com/gopcua/opcua) | Go OPC UA client library, actively maintained |
| [open62541/open62541](https://github.com/open62541/open62541) | Open-source OPC UA stack; useful if you want a self-hosted simulator instead of Prosys |

---

## Study Priority

**Essentials (unlocks exercises 1–6 and both Go clients)**
- RealPars — "What is Modbus?" and "What is OPC UA?"
- Modbus.org — "MODBUS Application Protocol Specification v1.1b3" — §4 (data model) and §6 (function codes) only; short and directly needed for exercises 1–3
- OPC Foundation — OPC UA Part 3 (Address Space Model) — overview sections only; needed for exercises 4–5 (UaExpert)
- `goburrow/modbus` (or `grid-x/modbus`) GoDoc/README — needed for exercise 2 / `modbus-client`
- `gopcua/opcua` GoDoc/README — needed for exercise 6 / `opcua-client`

**Good to Know**
- *Industrial Automation: Hands On* (Lamb) — Modbus chapter
- *OPC Unified Architecture* (Mahnke, Leitner, Damm) — Ch. 1–3 (skim), subscriptions and security chapters (conceptual level)
- Prosys OPC UA tutorial videos — setup, browsing, subscription demos
- A vendor-neutral "Modbus vs OPC UA" blog comparison — useful for the exercise 7 write-up

**Totally Optional**
- OPC UA Part 4 (Services) — full read
- Modbus.org FAQ page — real-world quirks and vendor inconsistencies

---

## Tools

| Tool | Why | When Used |
|------|-----|-----------|
| ModbusPal or `oitc/modbus-server` (Docker) | Modbus TCP simulator standing in for a real PLC | This phase, reused in Phase 05 |
| Prosys OPC UA Simulation Server (free tier) or open62541 demo server | OPC UA simulator standing in for a real PLC's OPC UA interface | This phase, reused in Phase 05 |
| UaExpert | Free OPC UA client GUI for browsing address spaces and testing subscriptions before writing code | This phase |
| A generic Modbus client GUI (e.g., "ModbusTool" or similar free utility) | Manual register read/write testing before writing code | This phase |
| `goburrow/modbus` / `grid-x/modbus` (Go) | Go Modbus client library | This phase onward |
| `gopcua/opcua` (Go) | Go OPC UA client library | This phase onward |

---

## Hands-on Exercises

1. **(30 min)** Using a Modbus GUI client, manually read holding registers and discrete inputs from the simulator; write a few values back and confirm they persist.
2. **(45 min)** Write a Go program using a Modbus client library that reads a single holding register and prints its value.
3. **(30 min)** Deliberately misconfigure a register address (off-by-one) and observe/debug the resulting incorrect or error response — document what happened.
4. **(30 min)** In UaExpert, browse an OPC UA simulator's address space and identify at least 3 different node classes.
5. **(30 min)** In UaExpert, create a subscription on a variable node and observe live value-change notifications versus manually re-reading the value.
6. **(45 min)** Write a Go program using `gopcua/opcua` that connects, browses for a known node ID, and subscribes to its value changes, logging each notification.
7. **(30 min)** Write the Modbus vs. OPC UA comparison doc covering at least: security, data modeling, typical use cases, and ease of client implementation.

---

## Mini Project

**Goal:** Stand up a PLC simulator exposing both Modbus TCP and OPC UA interfaces, and build two Go client services (`modbus-client`, `opcua-client`) that read live data from it and republish parsed readings onto the platform's MQTT broker.

**Architecture:**
```text
                 ┌─────────────────────┐
                 │   plc-simulator       │  (exposes Modbus TCP + OPC UA)
                 └─────────┬─────┬───────┘
                       Modbus    OPC UA
                            │     │
                    ┌───────▼┐  ┌▼────────┐
                    │modbus- │  │opcua-   │
                    │client  │  │client   │
                    └───┬────┘  └────┬────┘
                        │            │
                        └────┬───────┘
                             ▼
                        mosquitto (MQTT broker)
```

**Folder Structure:**
```text
projects/platform/
├── cmd/
│   ├── modbus-client/
│   │   └── main.go
│   └── opcua-client/
│       └── main.go
├── internal/
│   ├── modbusclient/
│   │   └── client.go
│   ├── opcuaclient/
│   │   └── client.go
│   └── mqttclient/        (reused from Phase 03)
├── deploy/
│   └── plc-simulator/     (Docker config for whichever simulator combo is used)
└── docker-compose.yml      (updated: plc-simulator, modbus-client, opcua-client added to control-net)
```

**Implementation Plan:**
1. Add a Modbus TCP simulator and an OPC UA simulator to Compose (either two containers, or one combined PLC simulator if using something like OpenPLC that can expose both).
2. Place both simulators and the two new client services on `control-net` (from Phase 02's segmentation).
3. Build `modbus-client`: connect, poll configured holding registers on an interval, map raw values to named readings, publish to MQTT.
4. Build `opcua-client`: connect, subscribe to configured node IDs, publish value-change notifications to MQTT as they arrive.
5. Both clients must handle disconnection from their respective simulator gracefully (log + retry, not crash).
6. Update the architecture diagram to show both protocol paths converging on MQTT.

**Suggested Commits:**
```text
Add Modbus TCP simulator to docker-compose.yml on control-net
Build modbus-client: connect, poll registers, log values
Add register-to-sensor-name mapping and MQTT publishing to modbus-client
Add reconnect handling to modbus-client
Add OPC UA simulator to docker-compose.yml on control-net
Build opcua-client: connect, browse nodes, subscribe to value changes
Add MQTT publishing and reconnect handling to opcua-client
Document Modbus vs. OPC UA comparison in notes/
Update architecture diagram with both protocol clients
```

**Example Output:**
```text
modbus-client-1  | read holding_register[0]=624 -> temperature=62.4C -> published plant/line1/modbus-client/temperature
opcua-client-1   | subscription notification: ns=2;s=Pressure = 4.2 -> published plant/line1/opcua-client/pressure
--- plc-simulator (modbus) stopped ---
modbus-client-1  | ERROR: connection to plc-simulator:502 lost, retrying in 2s...
modbus-client-1  | reconnected, resuming polling
```

**Future Improvements:**
- Add write support (Modbus function code 06/16, OPC UA method calls) once a real control-loop use case exists in Phase 05.
- Add Modbus RTU-over-TCP-gateway simulation for closer realism (stretch goal).
- Harden OPC UA security (currently likely running with `SecurityPolicy: None` for simplicity) — revisit in Phase 08.

---

## Portfolio Evolution

This phase adds the **PLC Simulator** and the **Modbus / OPC UA** protocol layers of the architecture, plus two new Go services (`modbus-client`, `opcua-client`) that bridge those protocols onto the MQTT broker built in Phase 03. This is the point where the platform first talks to something that behaves like real industrial control hardware.

---

## GitHub Deliverables

- [ ] `deploy/plc-simulator/` configuration (Modbus + OPC UA simulators)
- [ ] `internal/modbusclient/` and `cmd/modbus-client/`
- [ ] `internal/opcuaclient/` and `cmd/opcua-client/`
- [ ] Updated `docker-compose.yml`
- [ ] Modbus vs. OPC UA comparison doc in `notes/`
- [ ] UaExpert address-space screenshot in `assets/`
- [ ] Updated architecture diagram
- [ ] Updated `projects/platform/README.md`

---

## Definition of Done

- [ ] I understand every topic in this phase.
- [ ] I completed every hands-on exercise.
- [ ] I built the project and both clients run via `docker compose up`.
- [ ] Everything is committed to GitHub.
- [ ] Documentation is complete.
- [ ] I can explain this phase without notes.
- [ ] I could discuss this topic in an interview.

---

## Interview Questions

1. **What are the four Modbus data types, and which are read-only vs. read/write?**
   Coils (read/write, 1-bit), discrete inputs (read-only, 1-bit), holding registers (read/write, 16-bit), input registers (read-only, 16-bit).

2. **What's the difference between Modbus TCP and Modbus RTU?**
   Modbus TCP runs over Ethernet/IP with an added MBAP header for framing and typically no CRC (TCP already guarantees integrity); Modbus RTU runs over serial links (RS-485/RS-232) with compact binary framing and a CRC checksum for error detection, since serial links lack TCP's built-in reliability.

3. **How would you represent a 32-bit floating-point value over Modbus, which only has 16-bit registers?**
   Split across two consecutive holding registers, with a device-specific convention for byte/word order (big-endian vs. little-endian, and which register holds the high vs. low word) — this convention must be confirmed per device, as it's not standardized.

4. **What is the OPC UA address space, and how does it differ from a flat list of registers like Modbus?**
   The address space is a graph of interconnected nodes (Objects, Variables, Methods, Types) linked by typed references, forming a rich, browsable, self-describing information model — versus Modbus's flat, numerically-addressed registers with no inherent semantic meaning attached.

5. **What's the practical difference between polling and an OPC UA subscription?**
   Polling means the client repeatedly asks "what's the value now?" on a timer, incurring latency and unnecessary traffic when nothing has changed; a subscription has the server push a notification only when a monitored value actually changes (within configured sampling/publishing intervals), which is more efficient and lower-latency for detecting changes.

6. **Why might a real industrial deployment still use Modbus in 2026 instead of OPC UA everywhere?**
   Enormous amounts of installed legacy equipment only speaks Modbus, it's trivially simple to implement in constrained devices, and for many simple point-to-point integrations its lack of built-in security/semantics is an acceptable tradeoff — replacing working, validated equipment purely for protocol modernity is rarely justified.

7. **What security does Modbus provide natively, and what does that imply for real deployments?**
   None — Modbus has no built-in authentication or encryption, which is why Modbus networks are expected to be protected entirely by network-level isolation (the segmentation from Phase 02), not by the protocol itself.

8. **What does OPC UA's security model add on top of that?**
   Configurable security policies (encryption algorithms), message security modes (sign-only or sign-and-encrypt), and certificate-based authentication for both client and server — security is a first-class, built-in part of the protocol rather than something bolted on at the network layer.

9. **What is a NodeId in OPC UA, and what forms can it take?**
   A NodeId uniquely identifies a node within a namespace; it can be numeric, string, GUID, or opaque-byte-string, and is always qualified by a namespace index to avoid collisions between different vendors'/servers' node identifiers.

10. **How would you debug a Modbus client that reads the wrong value from a known-correct register?**
    Check for an addressing convention mismatch (0-based vs. 1-based register numbering is a classic source of off-by-one errors), verify the function code matches the register type being targeted, and check byte/word ordering if the value spans multiple registers.

11. **What would make you choose to build a new integration on OPC UA rather than Modbus, given a free choice?**
    If the integration needs built-in security, a richer self-describing data model (so clients don't need out-of-band documentation of what each register means), or an efficient change-notification model rather than constant polling, OPC UA is the better-suited protocol.

12. **What's a "monitored item" in OPC UA, and how does it relate to a subscription?**
    A monitored item represents one specific node being watched for changes (with its own sampling interval and filter); a subscription is the container that batches notifications from potentially many monitored items into periodic publish messages sent to the client.

13. **Why does this platform's `modbus-client` and `opcua-client` republish onto MQTT instead of, say, writing directly to a database?**
    Publishing onto MQTT keeps the protocol clients decoupled from whatever consumes the data downstream (a database, a dashboard, an alerting system) — any number of subscribers can consume the same normalized data stream without the protocol clients needing to know about them, consistent with the platform's overall pub/sub architecture.

14. **What would you need to change in this platform's design to support writing values back to the PLC (e.g., changing a setpoint from the dashboard)?**
    Add a reverse data path: an MQTT topic the protocol clients subscribe to for write commands, translated into a Modbus write function code (05/06/15/16) or an OPC UA method call/write service request — and critically, add validation/authorization before allowing any write path to reach a real control system.

---

## Common Mistakes

- **Confusing 0-based and 1-based Modbus register addressing.** Some tools/documentation number registers starting at 1 (matching vendor manuals) while the wire protocol itself is 0-indexed — this causes a near-universal first debugging session of "why is my value off by one register."
- **Assuming OPC UA subscriptions are "real-time push" with zero latency.** Subscriptions have configurable sampling and publishing intervals — data is still sampled and batched, just far more efficiently than naive polling, not instantaneous by magic.
- **Running everything with `SecurityPolicy: None` and forgetting to revisit it.** It's reasonable to start with no security while learning the address space/subscription model, but don't let "None" become the permanent state of the project without at least documenting it as a known simplification (and ideally hardening it in Phase 08).
- **Treating Modbus's simplicity as a sign it's "outdated" or "not worth learning deeply."** Its ubiquity in real installed industrial equipment means you will very likely use it professionally regardless of how modern your overall architecture is — depth here has direct job-relevant payoff.
- **Writing a Modbus/OPC UA client without any reconnect/error handling "for the demo."** Real industrial links drop constantly (network blips, PLC reboots, maintenance windows) — a client that crashes instead of reconnecting is not representative of production-quality work and won't hold up in Phase 07's extended Raspberry Pi run.

---

## Additional Reading

- OPC UA Part 4 (Services) — worth a deeper read once comfortable with the address space model, for understanding how browse/read/write/subscribe requests actually work at the service level.
- Modbus.org FAQ page — good source of real-world Modbus quirks and vendor inconsistencies that the spec itself glosses over.

---

## End of Phase Summary

**What I learned:** The Modbus data model and function codes, the OPC UA address space and subscription model, how to build Go clients for both against simulators, and how to reason about when each protocol is the right choice.

**How this connects to the next phase:** Phase 05 (PLCs) goes one level deeper — instead of a generic simulator exposing arbitrary registers/nodes, you'll wire in simulated PLC scan-cycle logic that actually *drives* the values `modbus-client` and `opcua-client` read, closing the loop between control logic and the data this platform has been consuming.

**How this improves my Industrial IoT Platform:** Added the PLC Simulator layer and two protocol client services (`modbus-client`, `opcua-client`), both publishing normalized data onto the existing MQTT broker — the platform now has a real (simulated) OT data source feeding it through industry-standard protocols.
