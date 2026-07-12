# Phase 02 — Industrial Networking

[← Back to Roadmap](../ROADMAP.md)

---

## Goal

Understand how industrial networks are actually designed and wired: fieldbuses vs. Ethernet-based industrial networking, VLAN/zone segmentation aligned to the Purdue Model, and why industrial networks are built for isolation and determinism rather than raw throughput. Translate this into a documented network topology and matching Docker Compose network segmentation for the platform — the structural backbone that MQTT and protocol traffic will flow through starting next phase.

---

## Estimated Duration

- **Weeks:** 7–9 (3 weeks)
- **Study hours:** ~30 hours total (10/week)

---

## Why This Matters

Industrial IoT Software Engineers are frequently the people who have to explain to plant IT staff why the SCADA network can't just be bridged onto the corporate VLAN, or why a gateway needs to sit in a DMZ between OT and IT zones. Job postings for this role routinely mention "familiarity with OT network segmentation," "Purdue Model zones," or "IEC 62443 zones and conduits" — this phase is where you earn the right to speak to those requirements credibly. It also directly shapes real architecture decisions later in this roadmap: the Edge Gateway (Phase 07) exists specifically because industrial architecture wants a single, controlled point of contact between the OT network and everything else.

---

## Learning Objectives

- [ ] I can explain the difference between fieldbuses (e.g., Modbus RTU, Profibus) and industrial Ethernet (e.g., Modbus TCP, EtherNet/IP, PROFINET) and why both still coexist in real plants.
- [ ] I can explain VLAN segmentation and why it's used to separate Purdue Model levels.
- [ ] I can explain the concept of zones and conduits (IEC 62443) at a foundational level.
- [ ] I can explain why a DMZ sits between the OT and IT networks and what traffic is allowed to cross it.
- [ ] I can use Wireshark to capture and inspect basic network traffic, including a Modbus TCP conversation.
- [ ] I have designed and documented a network topology diagram for this roadmap's platform, and implemented matching Docker Compose network segmentation.

---

## Weekly Breakdown

### Week 7 — Fieldbuses, Industrial Ethernet, and the Physical Layer

| Category | Details |
|---|---|
| Topics | Fieldbus concepts (RS-485, Profibus), industrial Ethernet (Modbus TCP, EtherNet/IP, PROFINET at a conceptual level), why determinism matters more than raw bandwidth in OT |
| Videos | RealPars — "Industrial Networking Basics" (~15 min) |
| Book Chapters | *Industrial Automation: Hands On* (Lamb) — networking chapter |
| Documentation | Wireshark User's Guide — Ch. 4 (Capturing Live Network Data) |
| Hands-on Work | Install Wireshark; capture and inspect traffic on your own home/dev network to get comfortable with the tool before industrial protocols appear in Phase 04 |
| Mini Project Piece | Draft network topology diagram v1 (rough sketch of zones) |
| Expected Output | Wireshark capture screenshot saved in `assets/`; topology sketch in `diagrams/` |

### Week 8 — Segmentation: VLANs, Zones, Conduits, DMZs

| Category | Details |
|---|---|
| Topics | VLAN segmentation aligned to Purdue levels, IEC 62443 zones and conduits, OT/IT DMZ pattern, why "flat networks" are a common and dangerous anti-pattern in OT |
| Videos | RealPars or Palo Alto Networks (ICS security overview) — "OT/IT Segmentation Explained" (~15 min, vendor-neutral portions) |
| Book Chapters | NIST SP 800-82 — §5.4 (Network Segmentation/Architecture) |
| Documentation | IEC 62443 overview (summary articles are fine — the full standard is paywalled) |
| Hands-on Work | Redesign the topology sketch from Week 7 into a proper zone/conduit diagram: Enterprise zone, DMZ, Supervisory/SCADA zone, Control zone, Field zone |
| Mini Project Piece | Design Docker Compose network segmentation matching the zones (e.g., `it-network`, `dmz-network`, `ot-network`) |
| Expected Output | Finalized zone/conduit diagram; Compose network definitions drafted (not yet wired to services) |

### Week 9 — Implementing and Validating Network Segmentation

| Category | Details |
|---|---|
| Topics | Docker Compose custom networks in practice, verifying isolation, documenting a network topology for a real audience |
| Videos | — |
| Book Chapters | — |
| Documentation | [Docker networking docs](https://docs.docker.com/network/) |
| Hands-on Work | Wire `sensor-simulator` (from Phase 01) into the "field" network and confirm via `docker network inspect` and a connectivity test that it cannot reach a service placed in the "enterprise" network |
| Mini Project Piece | Finalize the network topology diagram and matching Compose network config; document the reasoning in a network design doc |
| Expected Output | `docker-compose.yml` with named networks matching the topology diagram; `diagrams/network-topology.png` (or `.excalidraw`/`.drawio`) committed |

---

## Topics

**Fieldbuses & Industrial Ethernet**
- RS-485 / RS-232 physical layer basics
- Profibus, DeviceNet (conceptual awareness only — no deep protocol study, superseded by Modbus/OPC UA focus in Phase 04)
- Modbus TCP, EtherNet/IP, PROFINET as industrial-Ethernet equivalents of older fieldbuses
- Why determinism (bounded, predictable latency) matters more than throughput for control traffic

**Segmentation**
- VLANs and why they're used to isolate broadcast domains
- Purdue Model levels mapped onto network zones
- IEC 62443 zones and conduits
- DMZ pattern between OT and IT
- The "flat network" anti-pattern and why it's still common in legacy plants

**Network Analysis Tooling**
- Wireshark capture basics, filters, following a TCP stream
- Reading a packet capture at a conceptual level (source/destination, protocol, payload)

**Applied Segmentation (Docker Compose)**
- Custom bridge networks
- Attaching a service to multiple networks
- Verifying isolation between networks

---

## Resources

**Books**
| Resource | Why Useful | Read | Skip |
|----------|-----------|------|------|
| *Industrial Automation: Hands On* (Lamb) | Continues from Phase 01 with a practitioner's view of industrial networking | Networking chapter | Vendor-specific hardware sections |
| NIST SP 800-82 | Free, authoritative treatment of ICS network architecture and segmentation | §5.4 (Network Architecture) | Deep security-control catalog sections (relevant later if specializing in ICS security, not required here) |

**Official Documentation**
| Resource | Why Useful |
|----------|-----------|
| [Docker networking docs](https://docs.docker.com/network/) | You'll implement the segmentation you design this phase directly in Compose |
| Wireshark User's Guide | Reference for capture filters and display filters, used again in Phase 04 |

**YouTube**
| Resource | Why Useful | Watch | Skip |
|----------|-----------|-------|------|
| RealPars — "Industrial Networking Basics" | Clear, vendor-neutral overview | Full video | — |
| Any ICS-security-conference talk on OT/IT segmentation (e.g., S4 conference recordings) | Real-world framing of why segmentation matters, often with incident examples | Watch one, skip if short on time | Deep technical security-tooling demos — not needed for this phase's scope |

**Courses**
| Resource | Why Useful |
|----------|-----------|
| — (no dedicated course required) | This phase is well covered by the book + NIST doc + hands-on Wireshark/Compose work |

**Blog Posts**
| Resource | Why Useful |
|----------|-----------|
| Any well-regarded explainer on "IEC 62443 zones and conduits" (search and pick one from an ICS security vendor's blog, cross-check against NIST 800-82 for accuracy) | IEC 62443 itself is paywalled; good blog summaries cover the zones/conduits model adequately for this phase's depth |

**GitHub Repositories**
| Resource | Why Useful |
|----------|-----------|
| — (none required) | Segmentation design and Compose config are original work this phase |

---

## Study Priority

**Essentials (unlocks exercises 2–5 and the mini project)**
- RealPars — "Industrial Networking Basics"
- NIST SP 800-82 — §5.4 (Network Architecture) — informs the zone diagram (exercise 2)
- A well-regarded blog explainer on "IEC 62443 zones and conduits" — needed directly for exercise 3
- [Docker networking docs](https://docs.docker.com/network/) — needed directly for exercises 4–5 and the Compose network segmentation mini project

**Good to Know**
- *Industrial Automation: Hands On* (Lamb) — networking chapter
- Wireshark User's Guide — Ch. 4 (Capturing Live Network Data) — helps exercise 1 go smoothly

**Totally Optional**
- An ICS-security-conference talk on OT/IT segmentation (e.g., S4 conference recordings)
- NIST SP 800-82, §5 in full

---

## Tools

| Tool | Why | When Used |
|------|-----|-----------|
| Wireshark | Inspect network traffic; foundational skill for debugging Modbus/MQTT later | This phase, reused in Phase 03–04 |
| Docker Compose networks | Implements the segmentation designed this phase | This phase onward |
| Excalidraw / draw.io | Network topology diagramming | This phase, referenced throughout the rest of the roadmap |

---

## Hands-on Exercises

1. **(30 min)** Install Wireshark and capture 60 seconds of traffic on your own network; identify at least 3 different protocols in the capture.
2. **(45 min)** Draw a Purdue-Model-aligned network zone diagram for a hypothetical small factory (Enterprise, DMZ, Supervisory, Control, Field).
3. **(30 min)** Research and write a short explanation (5–8 sentences) of IEC 62443 zones and conduits in your own words.
4. **(45 min)** Create three custom Docker Compose networks (`it-net`, `dmz-net`, `ot-net`) and attach placeholder containers to each; use `docker network inspect` to confirm they're isolated as expected.
5. **(30 min)** Attempt (and fail) to `ping` or `curl` between two containers on different, non-bridged Compose networks; document the failure as evidence of correct isolation.

---

## Mini Project

**Goal:** Design and implement a documented, Purdue-Model-aligned network topology for the platform, expressed as real Docker Compose network segmentation.

**Architecture:**
```text
                     ┌─────────────────────┐
                     │   enterprise-net     │  (future: none of our services live here yet)
                     └─────────┬───────────┘
                               │
                     ┌─────────▼───────────┐
                     │      dmz-net         │  (future: backend API, Phase 06)
                     └─────────┬───────────┘
                               │
                     ┌─────────▼───────────┐
                     │  supervisory-net      │  (future: MQTT broker, Phase 03)
                     └─────────┬───────────┘
                               │
                     ┌─────────▼───────────┐
                     │    control-net        │  (future: edge gateway, protocol clients)
                     └─────────┬───────────┘
                               │
                     ┌─────────▼───────────┐
                     │     field-net          │  (current: sensor-simulator)
                     └───────────────────────┘
```

**Folder Structure:**
```text
diagrams/
└── network-topology.excalidraw (or .png export)
projects/platform/
└── docker-compose.yml   (updated: named networks added, sensor-simulator attached to field-net)
notes/
└── phase-02-industrial-networking.md  (design rationale doc)
```

**Implementation Plan:**
1. Finalize the zone diagram (5 zones matching Purdue levels used in this platform).
2. Define matching named networks in `docker-compose.yml`.
3. Attach `sensor-simulator` to `field-net` only.
4. Add a placeholder container temporarily on `enterprise-net` purely to prove isolation, then remove it (or leave a comment noting it was a validation step).
5. Write the design rationale doc explaining *why* each zone boundary exists and what's allowed to cross it (this becomes essential context for Phase 07's Edge Gateway design).

**Suggested Commits:**
```text
Add network topology diagram to diagrams/
Define zone-aligned named networks in docker-compose.yml
Attach sensor-simulator to field-net
Validate network isolation between zones
Document network design rationale in notes/
```

**Example Output:**
```text
$ docker network inspect platform_field-net
[... shows sensor-simulator attached, no other services present ...]

$ docker compose exec sensor-simulator ping enterprise-placeholder
ping: bad address 'enterprise-placeholder'   ← expected: proves isolation
```

**Future Improvements:**
- Add network policies enforcing which specific ports may cross each zone boundary (revisit in Phase 08 hardening).
- Model a real DMZ pattern with an explicit reverse proxy/gateway container once the backend API exists (Phase 06–07).

---

## Portfolio Evolution

This phase adds the **network segmentation layer** sitting conceptually between Virtual Sensors and everything downstream — it doesn't add a new visible service, but it defines the Docker Compose network topology that every future service placement (MQTT broker, PLC simulator, Edge Gateway, backend API) will respect for the rest of the roadmap.

---

## GitHub Deliverables

- [ ] `diagrams/network-topology.*` — Purdue-aligned zone diagram
- [ ] Updated `docker-compose.yml` with named, zone-aligned networks
- [ ] Wireshark capture screenshot in `assets/`
- [ ] `notes/phase-02-industrial-networking.md` — design rationale
- [ ] Updated `projects/platform/README.md` describing the network model

---

## Definition of Done

- [ ] I understand every topic in this phase.
- [ ] I completed every hands-on exercise.
- [ ] I built the project (network segmentation) and validated isolation.
- [ ] Everything is committed to GitHub.
- [ ] Documentation is complete.
- [ ] I can explain this phase without notes.
- [ ] I could discuss this topic in an interview.

---

## Interview Questions

1. **Why do industrial networks still use fieldbuses like Profibus alongside modern Ethernet?**
   Fieldbuses are deeply embedded in legacy installed equipment with long hardware lifespans (decades), and replacing them is costly and risky — industrial Ethernet is used for newer deployments and higher-level integration, so both coexist for a long time in real plants.

2. **What does "determinism" mean in the context of industrial networking, and why does it matter more than throughput?**
   Determinism means bounded, predictable message latency — a control loop needs its sensor reading and actuator command to arrive within a guaranteed time window, or the physical process can become unstable; raw throughput is far less important than this guarantee.

3. **What is the Purdue Model's relationship to network segmentation?**
   The Purdue Model's functional levels (0–5) are commonly mapped directly onto network zones, so that traffic between levels is deliberate and controlled rather than freely flowing across a flat network.

4. **What are "zones and conduits" in IEC 62443?**
   Zones group assets with similar security requirements; conduits are the controlled communication paths between zones — the model is used to design and reason about where security controls (firewalls, one-way gateways) should sit.

5. **Why is a DMZ placed between the OT and IT networks?**
   To ensure no traffic flows directly between the corporate IT network and the control network — data that needs to cross (e.g., production data going to a historian used by the business) passes through intermediary DMZ services that broker and validate it, limiting the blast radius of a compromise on either side.

6. **What's a "flat network," and why is it a common but dangerous anti-pattern in OT?**
   A flat network has no segmentation — everything is reachable from everything else. It's common in older plants because segmentation wasn't originally designed in, but it means a single compromised or misbehaving device can potentially reach safety-critical control systems directly.

7. **How would you verify that two Docker Compose networks are actually isolated from each other?**
   Attempt connectivity (`ping`, `curl`, `nc`) between containers on the two networks and confirm it fails; also inspect each network via `docker network inspect` to confirm which containers are actually attached to each.

8. **What's the difference between a VLAN and a Docker Compose custom network, conceptually?**
   A VLAN segments broadcast domains at the physical/data-link network layer across real switches; a Compose network is a software-defined bridge network local to a Docker host — conceptually analogous (both create isolated broadcast/reachability domains) but operating at very different layers and scales.

9. **Why might a gateway device (foreshadowing Phase 07) be architected to sit at a zone boundary rather than have services in different zones talk directly?**
   A single, well-audited chokepoint is far easier to secure, monitor, and reason about than many ad hoc cross-zone connections — this is the same principle behind API gateways in traditional backend architecture, applied to the OT/IT boundary.

10. **What would you look for in a Wireshark capture to identify Modbus TCP traffic?**
    Modbus TCP typically runs on TCP port 502; Wireshark has a built-in Modbus/TCP dissector that decodes function codes and register addresses once you filter on `modbus` or port 502 traffic.

---

## Common Mistakes

- **Treating network segmentation as a firewall-rules exercise only.** Segmentation is first and foremost an architectural decision about what's allowed to talk to what — the specific firewall/ACL implementation is secondary to getting the zone model right.
- **Over-relying on `depends_on` and default Compose networking without explicit named networks.** By default, Compose puts everything on one network unless you define and assign networks explicitly — this silently defeats the entire point of this phase if you don't set it up deliberately.
- **Skipping the Wireshark exercises because "I'll learn it when I need it in Phase 04."** Getting comfortable with capture/filter basics now, on familiar traffic, makes learning to read unfamiliar industrial protocol captures in Phase 04 much less overwhelming.
- **Designing a zone model with too many or too few zones for this project's actual scale.** Five zones matching the Purdue levels is the right level of fidelity for this roadmap — don't over-engineer with sub-zones that add complexity without teaching anything new.

---

## Additional Reading

- IEC 62443 series overview (summary articles) — worth revisiting before any job interview that specifically mentions ICS/OT security.
- NIST SP 800-82, §5 in full — good deeper reading once Phase 04 protocol work makes the network diagrams more concrete.

---

## End of Phase Summary

**What I learned:** How industrial networks are segmented by function and risk (Purdue Model zones, IEC 62443 zones/conduits, DMZ patterns), and how to implement matching network isolation using Docker Compose.

**How this connects to the next phase:** Phase 03 (MQTT) introduces the first cross-zone protocol traffic in the platform — the MQTT broker will sit in the supervisory zone designed this phase, and understanding *why* that placement matters comes directly from this phase's work.

**How this improves my Industrial IoT Platform:** Added a documented, Purdue-aligned network topology and matching Docker Compose network segmentation — the structural backbone every future service will be placed into deliberately, not accidentally.
