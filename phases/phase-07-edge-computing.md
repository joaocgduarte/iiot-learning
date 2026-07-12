# Phase 07 — Edge Computing

[← Back to Roadmap](../ROADMAP.md)

---

## Goal

Learn edge computing patterns specific to industrial systems: local buffering, store-and-forward under intermittent connectivity, and designing software for resource-constrained hardware. Build the platform's **Go Edge Gateway** — a single service that unifies the Modbus and OPC UA protocol clients built in Phase 04 with MQTT publishing, replacing two separate client processes with one cohesive edge service — and deploy the **entire platform** onto a **Raspberry Pi**, proving it can run unattended on real constrained hardware.

---

## Estimated Duration

- **Weeks:** 31–35 (5 weeks)
- **Study hours:** ~50 hours total (10/week)

---

## Why This Matters

"Edge Software Engineer" is one of this roadmap's explicit target roles, and edge computing is the layer where Industrial IoT diverges most sharply from typical cloud backend work: your code runs on hardware with limited CPU/memory/storage, over networks that can drop for minutes or hours, and it has to behave correctly through all of that without a human around to restart it. This phase is where you build the muscle for that — patterns like store-and-forward buffering (don't lose data during an outage; replay it when connectivity returns) and graceful degradation are exactly what separates cloud-native engineers from ones who can credibly claim edge experience.

Deploying to a real Raspberry Pi (not just a "works on my laptop" Docker Compose stack) is also a significant, concrete portfolio signal — it's the difference between "I built a system" and "I built a system and operated it on real constrained hardware," which is precisely the kind of evidence hiring managers for Edge/Industrial IoT roles are looking for.

---

## Learning Objectives

- [ ] I can explain store-and-forward buffering and why it matters for edge devices on unreliable networks.
- [ ] I can explain the tradeoffs of resource-constrained deployment (CPU, memory, disk, power) and how they shape software design decisions.
- [ ] I can explain common edge architecture patterns: local processing vs. cloud processing, edge-to-cloud data flow, and why some logic runs at the edge rather than centrally.
- [ ] I have built a Go Edge Gateway unifying Modbus, OPC UA, and MQTT publishing into a single service with local buffering during broker outages.
- [ ] I have deployed the full platform (or an appropriately scoped subset) to a Raspberry Pi and run it unattended for 48+ hours.
- [ ] I can explain what changed (and what didn't) about the platform's code when moving from a laptop/Compose environment to a Raspberry Pi.

---

## Weekly Breakdown

### Week 31 — Edge Computing Concepts and Store-and-Forward

| Category | Details |
|---|---|
| Topics | Edge vs. cloud processing tradeoffs, store-and-forward buffering, intermittent connectivity handling, resource-constrained design considerations |
| Videos | A vendor-neutral "Edge Computing Explained" overview (~15 min; search and verify vendor-neutrality) |
| Book Chapters | *Designing Data-Intensive Applications* (Kleppmann) — reread the section on handling partial failure/network unreliability with an edge-computing lens (you likely read this book for backend work already; this is a targeted re-application, not first-time reading) |
| Documentation | — |
| Hands-on Work | Design (on paper) a store-and-forward buffer for the Edge Gateway: what gets buffered, size/eviction limits, replay-on-reconnect behavior |
| Mini Project Piece | Design doc for the Go Edge Gateway's architecture, consolidating `modbus-client` + `opcua-client` + MQTT publishing into one service |
| Expected Output | Edge Gateway design doc committed to `notes/`, including the buffering design |

### Week 32 — Building the Unified Edge Gateway

| Category | Details |
|---|---|
| Topics | Consolidating multiple protocol clients into one service, internal architecture (goroutines per protocol client, shared publishing pipeline) |
| Videos | — |
| Book Chapters | — |
| Documentation | — |
| Hands-on Work | Refactor `modbus-client` and `opcua-client` logic into a single `edge-gateway` service with one MQTT publishing path |
| Mini Project Piece | Build `edge-gateway` v1: both protocol clients running as goroutines, publishing to MQTT through a shared client |
| Expected Output | `edge-gateway` replaces the two separate services in Compose; MQTT data flow unchanged from the consumer's perspective |

### Week 33 — Store-and-Forward Buffering Implementation

| Category | Details |
|---|---|
| Topics | Implementing a bounded local buffer (in-memory or disk-backed), replay behavior on MQTT reconnect, backpressure/eviction policy when the buffer fills |
| Videos | — |
| Book Chapters | — |
| Documentation | — |
| Hands-on Work | Stop the MQTT broker for several minutes while `edge-gateway` keeps polling; confirm buffered readings are replayed correctly once the broker returns |
| Mini Project Piece | Implement store-and-forward buffering in `edge-gateway`, with a documented, bounded eviction policy |
| Expected Output | A broker outage no longer causes data loss (within the buffer's configured bound); replay confirmed via MQTT subscriber logs |

### Week 34 — Raspberry Pi Setup and Deployment

| Category | Details |
|---|---|
| Topics | Raspberry Pi OS setup, cross-compiling Go binaries / building multi-arch Docker images, deploying Docker Compose on a Pi, resource monitoring on constrained hardware |
| Videos | Official Raspberry Pi OS setup video/guide |
| Book Chapters | — |
| Documentation | Docker docs — multi-platform builds (`buildx`); Raspberry Pi OS documentation |
| Hands-on Work | Flash Raspberry Pi OS, set up SSH access, install Docker + Compose plugin on the Pi |
| Mini Project Piece | Build multi-arch (amd64 + arm64) images for all custom Go services; deploy the full Compose stack to the Pi |
| Expected Output | `docker compose up` succeeds on the Pi itself, all services running, dashboard reachable from another machine on the network |

### Week 35 — Long-Running Validation and Resource Profiling

| Category | Details |
|---|---|
| Topics | Operating an unattended edge deployment, basic resource monitoring (CPU/memory/disk on the Pi), what changes (if anything) about software design for constrained hardware |
| Videos | — |
| Book Chapters | — |
| Documentation | — |
| Hands-on Work | Let the full stack run unattended on the Pi for 48+ hours; monitor resource usage; document any issues encountered (thermal throttling, memory growth, disk fill from logs, etc.) |
| Mini Project Piece | Final Edge Gateway polish based on real Pi-run observations; write up the deployment + resource findings |
| Expected Output | 48+ hour unattended run completed and documented, including a resource usage summary and any fixes applied as a result |

---

## Topics

**Edge Computing Concepts**
- Edge vs. cloud processing tradeoffs (latency, bandwidth, autonomy during outages)
- Store-and-forward buffering
- Backpressure and bounded buffer eviction policies
- Graceful degradation under partial failure

**Constrained Hardware Considerations**
- CPU/memory/disk/power constraints on devices like a Raspberry Pi
- Cross-compilation and multi-architecture container images (arm64 vs. amd64)
- Log volume and disk usage management on constrained storage
- Resource monitoring on constrained hardware

**Unified Edge Gateway Architecture**
- Consolidating multiple protocol clients into a single deployable service
- Internal concurrency patterns (goroutines per data source, shared publishing pipeline)
- Configuration for a service with multiple upstream protocol dependencies

---

## Resources

**Books**
| Resource | Why Useful | Read | Skip |
|----------|-----------|------|------|
| *Designing Data-Intensive Applications* — Martin Kleppmann | You likely already own/have read this for backend work; its treatment of partial failure, network unreliability, and replication is directly reusable for edge buffering design | Reread Ch. 8 (Trouble with Distributed Systems) specifically through an edge-computing lens | No need to reread the whole book — this is a targeted, second-pass reference |

**Official Documentation**
| Resource | Why Useful |
|----------|-----------|
| Raspberry Pi OS documentation (raspberrypi.com) | Setup and configuration reference for the deployment target |
| Docker docs — multi-platform builds (`buildx`) | Needed to build images that actually run on the Pi's ARM architecture |

**YouTube**
| Resource | Why Useful | Watch | Skip |
|----------|-----------|-------|------|
| Official Raspberry Pi setup videos | Fast, accurate walkthrough of OS flashing and initial config | Setup video only | — |
| Any reputable "Docker on Raspberry Pi" walkthrough | Practical gotchas specific to running Compose on ARM hardware | Full video | Videos focused on Kubernetes/k3s on Pi — out of scope for this roadmap |

**Courses**
| Resource | Why Useful |
|----------|-----------|
| — (this phase is primarily hands-on; no dedicated course needed) | — |

**Blog Posts**
| Resource | Why Useful |
|----------|-----------|
| "Store-and-Forward Pattern for IoT Edge Devices" style posts (search and verify technical accuracy) | Grounds the buffering design in established IoT architecture patterns |

**GitHub Repositories**
| Resource | Why Useful |
|----------|-----------|
| — (Edge Gateway is original code building on Phase 03/04 work) | No reference repo required |

---

## Study Priority

**Essentials (unlocks exercises 1–6 and the core mini project)**
- *Designing Data-Intensive Applications* (Kleppmann) — reread Ch. 8 (Trouble with Distributed Systems) through an edge lens; directly informs the buffer design (exercise 1, 3)
- Raspberry Pi OS documentation — needed for exercise 4 (flashing + SSH)
- Docker docs — multi-platform builds (`buildx`) — needed for exercise 5 (multi-arch images)
- Official Raspberry Pi OS setup video

**Good to Know**
- Any reputable "Docker on Raspberry Pi" walkthrough — practical ARM-specific gotchas
- "Store-and-Forward Pattern for IoT Edge Devices"-style blog posts

**Totally Optional**
- AWS IoT Core / Azure IoT Hub free-tier docs (only if attempting the cloud-bridge stretch exercise 8)
- Real sensor wiring guides, e.g. DHT22 over GPIO (only if attempting the real-hardware stretch exercise 7)
- Kleppmann, Ch. 9 (Consistency and Consensus) — deeper reading on replay/buffering guarantees
- IoT edge architecture pattern papers from a major cloud provider's docs

---

## Tools

| Tool | Why | When Used |
|------|-----|-----------|
| Raspberry Pi 4 (4GB+) + Raspberry Pi OS | Physical edge deployment target | This phase onward |
| Docker `buildx` | Build multi-architecture images for both dev machine (amd64) and Pi (arm64) | This phase onward |
| `htop` / `docker stats` | Resource monitoring on the Pi during the long-running validation | This phase |
| SSH | Remote access to the Pi for deployment and monitoring | This phase onward |
| A cheap real sensor (e.g., DHT22 temp/humidity over GPIO, ~$10, or a USB-RS485 adapter + any cheap Modbus RTU sensor) | Optional stretch — gives you one real physical reading instead of only ever having talked to simulators | Stretch exercise, this phase |
| AWS IoT Core (free tier) or Azure IoT Hub (free tier) | Optional stretch — MQTT bridging to a managed cloud IoT platform, a very commonly required skill this roadmap otherwise never touches | Stretch exercise, this phase |

---

## Hands-on Exercises

1. **(45 min)** Design (on paper) a bounded store-and-forward buffer: what data structure, what size limit, what happens when full (drop oldest vs. drop newest vs. reject new).
2. **(60 min)** Refactor `modbus-client` and `opcua-client` into goroutines within a single `edge-gateway` binary sharing one MQTT publishing client.
3. **(45 min)** Implement the store-and-forward buffer; write a test that stops the MQTT connection, generates readings, then confirms they're all replayed correctly on reconnect.
4. **(30 min)** Flash Raspberry Pi OS onto a microSD card and get SSH access working headlessly (no monitor/keyboard).
5. **(45 min)** Build multi-arch Docker images for all custom services using `docker buildx` and confirm they run correctly on the Pi.
6. **(30 min)** Monitor resource usage (`docker stats`, `htop`) on the Pi under normal operation and note baseline CPU/memory/disk figures for later comparison.
7. **(stretch, ~2 hrs)** Wire one real, cheap sensor into the Pi (a GPIO temp/humidity sensor like a DHT22, or a real Modbus RTU device over a USB-RS485 adapter) and have `edge-gateway` read it alongside the simulated data. This is the one point in the whole roadmap where you touch real hardware I/O instead of a simulator — worth doing specifically so you have a real answer, not a hypothetical one, when an interviewer asks about it.
8. **(stretch, ~3 hrs)** Bridge Mosquitto to AWS IoT Core or Azure IoT Hub's free tier (Mosquitto supports native MQTT bridging via `mosquitto.conf`; both clouds document the TLS/cert setup needed). Forward one topic upstream and confirm the message lands in the cloud console. This roadmap deliberately stays self-hosted throughout, but "have you used a managed IoT platform" is common enough in job postings that a half-day of hands-on exposure now is worth it.
9. **(stretch, ~1 hr)** Write a short doc (`notes/fleet-scaling.md`): this platform assumes one edge gateway. What would change to operate 50 or 500 of them — device identity/provisioning, per-device TLS certs and rotation, remote config, OTA update delivery, detecting a gateway that's gone silent vs. one that's just idle? You don't need to build any of this, but being able to reason about it out loud is exactly the kind of follow-up question this phase's single-Pi deployment invites.

---

## Mini Project

**Goal:** Consolidate the platform's protocol clients into a single Go Edge Gateway with store-and-forward buffering, and deploy the full platform to a Raspberry Pi for a validated 48+ hour unattended run.

**Architecture:**
```text
                    edge-gateway (Go, runs on Raspberry Pi)
   ┌──────────────────────────────────────────────────┐
   │  modbus goroutine ──┐                             │
   │                     ├──► store-and-forward buffer │──► MQTT publish
   │  opcua goroutine  ──┘         (bounded, replay-on-reconnect)
   └──────────────────────────────────────────────────┘
                    │
                    ▼ MQTT (over TLS, existing)
         mosquitto → backend-api → PostgreSQL → Grafana
       (all running on the same Raspberry Pi via Compose)
```

**Folder Structure:**
```text
projects/platform/
├── cmd/
│   └── edge-gateway/       (replaces cmd/modbus-client, cmd/opcua-client)
│       └── main.go
├── internal/
│   ├── edgegateway/
│   │   ├── modbus.go
│   │   ├── opcua.go
│   │   ├── buffer.go        (store-and-forward implementation)
│   │   └── publisher.go
├── deploy/
│   └── raspberry-pi/
│       ├── docker-compose.pi.yml   (Pi-specific overrides if needed)
│       └── DEPLOY.md               (step-by-step Pi deployment instructions)
└── docker-compose.yml       (updated: edge-gateway replaces modbus-client/opcua-client)
```

**Implementation Plan:**
1. Design and document the store-and-forward buffer (bounded size, eviction policy, replay semantics).
2. Refactor Modbus and OPC UA client logic (from Phase 04) into `edge-gateway`'s internal package, each as a goroutine feeding a shared buffer.
3. Implement the buffer and wire it between the protocol goroutines and the MQTT publisher.
4. Validate buffering behavior by simulating broker outages.
5. Set up the Raspberry Pi: flash OS, install Docker + Compose, configure SSH.
6. Build and push/transfer multi-arch images; deploy the full stack via Compose on the Pi.
7. Run unattended for 48+ hours; monitor and document resource usage and any issues found.

**Suggested Commits:**
```text
Design store-and-forward buffer architecture in notes/
Refactor modbus-client and opcua-client into unified edge-gateway
Implement bounded store-and-forward buffer with replay-on-reconnect
Add tests simulating broker outage and buffer replay
Add multi-arch Docker builds via buildx for all services
Add Raspberry Pi deployment docs and Compose overrides
Document 48-hour Raspberry Pi validation run and resource findings
```

**Example Output:**
```text
edge-gateway (on Pi)  | modbus goroutine: read tank_level=64.2
edge-gateway (on Pi)  | opcua goroutine: pressure=4.1
--- mosquitto container stopped for 3 minutes ---
edge-gateway (on Pi)  | WARN: MQTT publish failed, buffering (buffer size: 42/1000)
--- mosquitto restarted ---
edge-gateway (on Pi)  | reconnected, flushing buffer (42 messages)
edge-gateway (on Pi)  | buffer flushed, resuming live publish
```

**Future Improvements:**
- Make the buffer disk-backed instead of in-memory, surviving a full `edge-gateway` process restart, not just a broker outage.
- Add Prometheus metrics for buffer depth and flush events (natural fit alongside Phase 06/08 monitoring work).
- Add remote update/deployment tooling instead of manual Pi redeploys (stretch goal, could tie into Phase 08 CI/CD).
- If skipped this phase, revisit the real-sensor and cloud-bridge stretch exercises before Phase 08 — both are cheap now and expensive to retrofit into an interview narrative later.

---

## Portfolio Evolution

This phase adds the **Go Edge Gateway** layer of the architecture (replacing the two separate protocol client services from Phase 04 with one unified, production-shaped service) and the **Raspberry Pi Deployment** layer — the final two boxes in the README's architecture diagram. By the end of this phase, the entire platform, top to bottom, runs on real constrained edge hardware, not just a development laptop.

---

## GitHub Deliverables

- [ ] `internal/edgegateway/` with buffer, protocol client, and publisher code
- [ ] `cmd/edge-gateway/main.go`
- [ ] Buffer design doc and tests
- [ ] `deploy/raspberry-pi/DEPLOY.md`
- [ ] Multi-arch build configuration (`buildx` setup, documented)
- [ ] Resource usage / 48-hour validation write-up in `notes/`
- [ ] Updated architecture diagram showing Edge Gateway + Raspberry Pi deployment
- [ ] Updated `projects/platform/README.md`
- [ ] (stretch) `notes/fleet-scaling.md` — writeup on what changes at 50–500 gateways
- [ ] (stretch) Real sensor reading flowing through `edge-gateway` alongside simulated data
- [ ] (stretch) One topic bridged from Mosquitto to AWS IoT Core or Azure IoT Hub, confirmed in the cloud console

---

## Definition of Done

- [ ] I understand every topic in this phase.
- [ ] I completed every hands-on exercise.
- [ ] I built the project and the full stack runs unattended on a Raspberry Pi for 48+ hours.
- [ ] Everything is committed to GitHub.
- [ ] Documentation is complete.
- [ ] I can explain this phase without notes.
- [ ] I could discuss this topic in an interview.

---

## Interview Questions

1. **What is store-and-forward buffering, and what problem does it solve at the edge?**
   It's a pattern where data is held locally when the upstream destination (e.g., an MQTT broker) is unreachable, then replayed once connectivity is restored — solving the problem of silent data loss during network or broker outages, which are common and expected on industrial networks rather than exceptional.

2. **What tradeoffs does a bounded buffer force you to make, and how would you choose an eviction policy?**
   A bounded buffer must eventually decide what to do when full: drop the oldest data (favoring recency), drop the newest/reject new writes (favoring completeness of older data), or apply downsampling — the right choice depends on whether recent or historical continuity matters more for the specific data and downstream use case.

3. **Why deploy to a real Raspberry Pi instead of just demonstrating the platform via Docker Compose on a laptop?**
   Constrained hardware surfaces real issues (resource limits, ARM architecture compatibility, thermal/power characteristics, unattended operation reliability) that a always-on, resource-abundant laptop never exposes — and for an Edge Software Engineer role specifically, demonstrated real-hardware deployment is a meaningfully stronger signal than a Compose file that "should" work on constrained hardware.

4. **What has to change to build a Go Docker image that runs on a Raspberry Pi versus a typical amd64 development machine?**
   The image needs to target the Pi's CPU architecture (typically arm64 for a Raspberry Pi 4 running a 64-bit OS) — this is handled via multi-platform builds (`docker buildx`) producing an image manifest with the correct architecture variant, rather than assuming amd64 everywhere.

5. **Why consolidate the Modbus and OPC UA clients into a single Edge Gateway service instead of keeping them as separate deployables?**
   A single gateway process simplifies operational deployment on constrained edge hardware (fewer containers, less overhead, a single point of resource monitoring and failure handling) and reflects how real industrial edge gateways are typically architected — one device/process aggregating multiple protocol sources before forwarding upstream.

6. **What kinds of failures would you specifically want to test for during a multi-day unattended run that a short manual test wouldn't catch?**
    Memory growth/leaks accumulating slowly over time, log files filling constrained disk space, thermal throttling under sustained load, and rare reconnect-logic edge cases that only surface after many outage/recovery cycles — short tests only exercise the "happy path" plus one or two manually-triggered failures.

7. **How would you decide what data processing happens at the edge versus centrally in the backend?**
    Processing that reduces bandwidth needs (aggregation, filtering), that must continue working during connectivity loss (basic alarm detection, safety-relevant logic), or that has strict local latency requirements belongs at the edge; processing that benefits from a global view, more compute, or centralized data (historical trend analysis, cross-site aggregation) belongs centrally.

8. **What's a concrete risk of running an unbounded in-memory buffer on a resource-constrained edge device?**
    An extended outage could grow the buffer until it exhausts available memory, potentially crashing the process (and losing all buffered data at once) rather than gracefully degrading — this is exactly why the buffer must be explicitly bounded with a defined eviction policy.

9. **Why might disk-backed buffering be preferable to in-memory buffering for a real industrial edge gateway?**
    A disk-backed buffer survives a process restart or a power event, not just a network outage — for genuinely critical data, this durability guarantee matters far more than the added implementation complexity and I/O overhead it introduces.

10. **How would you monitor an edge device you don't have physical access to on a daily basis?**
    Expose health/resource metrics (e.g., via Prometheus, foreshadowing Phase 08) that can be scraped centrally, ensure logs are either shipped centrally or rotated to avoid filling local disk, and design the software to fail safe and restart cleanly (e.g., via a process supervisor or container restart policy) without requiring manual intervention.

11. **What changes about this platform's design if you had to operate 500 edge gateways instead of one?**
    Device identity and provisioning can no longer be manual (each gateway needs its own credentials/certs, issued and rotated at scale, not a shared `.env` file); configuration and software updates need a remote delivery mechanism instead of SSH-ing in by hand; and "is this gateway down or just idle" becomes a real monitoring problem that a single Prometheus scrape target doesn't solve — this is the gap between a working prototype and an operable fleet, and it's a completely different set of problems than the protocol/buffering work this phase focuses on.

12. **Why bridge to a managed cloud IoT platform (AWS IoT Core / Azure IoT Hub) instead of just running your own broker at the edge, as this platform does?**
    A self-hosted broker is the right call for understanding MQTT mechanics and for genuinely edge-local traffic, but a managed cloud IoT platform adds things that get painful to build yourself at fleet scale — per-device identity and cert management, device shadows/twins for reconciling desired vs. reported state, and managed OTA delivery. In practice, a lot of real deployments do both: a local broker/gateway for on-site resilience, bridged upstream to a managed platform for fleet-level concerns.

---

## Common Mistakes

- **Building an unbounded buffer "to be safe about not losing data."** This inverts the actual risk — an unbounded buffer on constrained hardware can crash the entire process during a long outage, guaranteeing total data loss instead of the bounded, partial loss a properly-sized buffer would produce.
- **Assuming code that works on an amd64 dev machine will "just work" on a Pi's ARM architecture without rebuilding images.** Container images are architecture-specific; this is a very common first surprise when moving to Raspberry Pi deployment.
- **Skipping the actual multi-day unattended run and calling the phase done after a quick smoke test.** Many edge-relevant bugs (memory growth, disk fill, rare reconnect races) only appear after sustained real-world operation — the 48-hour run is not optional padding, it's the point of the exercise.
- **Not accounting for log volume on a device with limited disk space.** Verbose debug logging that's harmless on a laptop with hundreds of GB free can fill a Pi's storage within days if left unmanaged — configure log rotation/levels deliberately before the long-running validation.
- **Treating the Edge Gateway consolidation as "just moving files into one folder."** The point is a genuinely unified service with shared concurrency and a real buffering layer between the protocol sources and the publisher — a superficial merge without addressing the actual coordination and buffering logic misses the phase's core lesson.

---

## Additional Reading

- Any well-regarded paper or writeup on "IoT edge architecture patterns" from a major cloud provider's IoT documentation (read for pattern awareness — this roadmap intentionally doesn't lock into any single cloud vendor's specific edge product).
- Kleppmann, *Designing Data-Intensive Applications*, Ch. 9 (Consistency and Consensus) — optional deeper reading if you want to reason further about buffering/replay guarantees under partial failure.

---

## End of Phase Summary

**What I learned:** Edge computing patterns (store-and-forward buffering, constrained-hardware design tradeoffs), how to consolidate multiple protocol clients into a single production-shaped Go service, and how to build, deploy, and validate that service on real Raspberry Pi hardware.

**How this connects to the next phase:** Phase 08 (Capstone) hardens everything built across all seven prior phases — adding CI/CD, security review, monitoring, and full documentation — turning the working platform built here into a polished, interview-ready portfolio piece.

**How this improves my Industrial IoT Platform:** Added the Go Edge Gateway (unifying and replacing the separate Modbus/OPC UA clients) with store-and-forward buffering, and deployed the entire platform to a Raspberry Pi, validated over a 48+ hour unattended run — every layer of the architecture now runs on real edge hardware.
