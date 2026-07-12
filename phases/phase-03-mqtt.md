# Phase 03 — MQTT

[← Back to Roadmap](../ROADMAP.md)

---

## Goal

Master MQTT as the dominant IoT messaging protocol: brokers, clients, topics, QoS levels, sessions, retained messages, last will, wildcards, Sparkplug B, and TLS. Stand up a real broker and write Go publisher/subscriber services that carry sensor data through the platform for the first time — this is the phase where the platform starts actually *moving data* between components instead of just generating it.

---

## Estimated Duration

- **Weeks:** 10–14 (5 weeks)
- **Study hours:** ~50 hours total (10/week)

---

## Why This Matters

MQTT is the single most commonly required skill across Industrial IoT Software Engineer, Edge Software Engineer, and MQTT Platform Engineer job postings. It's the lingua franca for getting data off constrained edge devices efficiently and reliably over unreliable networks — precisely the conditions industrial deployments operate under. If you've worked with Kafka, you already understand pub/sub deeply; this phase is largely about learning where MQTT's design deliberately differs from Kafka (lightweight clients, QoS semantics instead of offset commits, retained messages instead of compacted topics, last will instead of consumer group rebalancing) and why those differences exist — because MQTT is designed for thousands of resource-constrained, intermittently-connected clients, not a small number of always-on, high-throughput producers.

Sparkplug B specifically matters because it's the closest thing the industrial MQTT world has to a standard schema/topic convention, and naming it correctly in an interview signals real domain exposure, not just generic MQTT knowledge.

---

## Learning Objectives

- [ ] I can explain the MQTT publish/subscribe model and contrast it with point-to-point messaging.
- [ ] I can explain all three QoS levels and the delivery guarantees (and costs) of each.
- [ ] I can explain retained messages, last will and testament (LWT), and clean vs. persistent sessions.
- [ ] I can use topic wildcards (`+`, `#`) correctly and explain topic design best practices.
- [ ] I can explain what Sparkplug B adds on top of raw MQTT and why it exists.
- [ ] I can configure TLS for an MQTT broker and client.
- [ ] I have built Go MQTT publisher and subscriber services that move real sensor data through a broker with QoS 1, reconnect handling, and LWT configured correctly.

---

## Weekly Breakdown

### Week 10 — MQTT Fundamentals: Broker, Topics, Pub/Sub

| Category | Details |
|---|---|
| Topics | Broker/client model, topics and topic hierarchy, publish/subscribe mechanics, basic wildcards (`+`, `#`) |
| Videos | HiveMQ — "MQTT Essentials" video series, Part 1–3 |
| Book Chapters | *MQTT Essentials* (HiveMQ, free online book) — Ch. 1–3 |
| Documentation | [MQTT.org — MQTT Specification v5.0](https://mqtt.org/mqtt-specification/) — read the intro and topic sections only this week |
| Hands-on Work | Install Mosquitto locally; use `mosquitto_pub`/`mosquitto_sub` CLI to manually publish/subscribe to a few topics with wildcards |
| Mini Project Piece | Stand up Mosquitto broker in Docker Compose, attached to `supervisory-net` from Phase 02 |
| Expected Output | Broker running in Compose; manual pub/sub via CLI tools works and is documented with a terminal transcript |

### Week 11 — QoS, Sessions, Retained Messages, Last Will

| Category | Details |
|---|---|
| Topics | QoS 0/1/2 semantics and tradeoffs, clean vs. persistent sessions, retained messages, last will and testament |
| Videos | HiveMQ — "MQTT Essentials" Part 6 (QoS), Part 8 (Retained Messages), Part 9 (Last Will) |
| Book Chapters | *MQTT Essentials* — Ch. 6, 8, 9 |
| Documentation | MQTT v5.0 spec — QoS and session sections |
| Hands-on Work | Using CLI tools, demonstrate the difference between QoS 0 and QoS 1 delivery under a simulated broker restart; set and observe a retained message; configure and trigger a last will message |
| Mini Project Piece | Design the topic structure for the platform's sensor data (e.g., `plant/line1/sensor/temperature`) |
| Expected Output | Written comparison of QoS behaviors observed hands-on; topic design doc committed to `notes/` |

### Week 12 — Go MQTT Client: Publisher

| Category | Details |
|---|---|
| Topics | Go MQTT client libraries (`eclipse/paho.mqtt.golang`), connection handling, publishing with QoS, reconnect logic |
| Videos | Short library-specific tutorial or README walkthrough for `paho.mqtt.golang` |
| Book Chapters | — |
| Documentation | `paho.mqtt.golang` GoDoc and README |
| Hands-on Work | Write a minimal Go program that connects to the broker and publishes a hardcoded message on a timer with QoS 1 |
| Mini Project Piece | Rewire `sensor-simulator` (from Phase 01) to publish real sensor readings over MQTT instead of stdout |
| Expected Output | `sensor-simulator` publishes to `plant/.../sensor/<type>` topics; confirmed via `mosquitto_sub` wildcard subscription |

### Week 13 — Go MQTT Client: Subscriber, LWT, and Reconnect Handling

| Category | Details |
|---|---|
| Topics | Subscribing with wildcards in Go, handling reconnects gracefully, configuring last will for the publisher, QoS on the subscribe side |
| Videos | — |
| Book Chapters | — |
| Documentation | `paho.mqtt.golang` — reconnect handling patterns (GitHub issues/examples are a good source here) |
| Hands-on Work | Write a Go subscriber service that logs all incoming sensor readings; kill and restart the broker to observe and fix reconnect behavior in both publisher and subscriber |
| Mini Project Piece | Add LWT to `sensor-simulator` publishing to `plant/.../status`; build `mqtt-subscriber` service that logs readings and status |
| Expected Output | Killing `sensor-simulator` mid-run causes an LWT message to appear on the status topic, observed by the subscriber |

### Week 14 — Sparkplug B and TLS

| Category | Details |
|---|---|
| Topics | Sparkplug B topic namespace and payload structure (NBIRTH/NDATA/NDEATH), why it exists, TLS for MQTT (broker cert config, client trust) |
| Videos | HiveMQ or Cirrus Link — "Introduction to Sparkplug B" (~20 min) |
| Book Chapters | Eclipse Sparkplug specification — read the overview and topic namespace sections (skip the full payload protobuf schema details unless implementing full compliance) |
| Documentation | Eclipse Sparkplug spec (sparkplug.eclipse.org); Mosquitto TLS configuration docs |
| Hands-on Work | Generate self-signed certs; configure Mosquitto for TLS; connect a Go client over TLS successfully |
| Mini Project Piece | Adopt Sparkplug-B-*inspired* topic naming (full protobuf payload compliance is optional/stretch); enable TLS on the broker and update both Go services to connect over TLS |
| Expected Output | Broker requires TLS; both publisher and subscriber connect successfully; topic naming documented against Sparkplug B conventions |

---

## Topics

**MQTT Core**
- Broker
- Client (publisher/subscriber roles, a client can be both)
- Topics and topic hierarchy (`/`-delimited)
- Publish
- Subscribe
- Wildcards: `+` (single-level), `#` (multi-level)

**Delivery & Reliability**
- QoS 0 (at most once)
- QoS 1 (at least once)
- QoS 2 (exactly once)
- Clean session vs. persistent session
- Retained messages
- Last Will and Testament (LWT)

**Industrial MQTT Conventions**
- Sparkplug B topic namespace (`spBv1.0/group/message_type/edge_node/device`)
- NBIRTH / NDEATH / DBIRTH / DDEATH / NDATA / DDATA message types
- Why Sparkplug B exists: state management and interoperability across MQTT-based industrial vendors

**Security**
- TLS for MQTT (port 8883)
- Broker-side certificate configuration
- Client trust store / certificate validation
- Username/password and client-certificate authentication (conceptual awareness)

---

## Resources

**Books**
| Resource | Why Useful | Read | Skip |
|----------|-----------|------|------|
| *MQTT Essentials* — HiveMQ (free online) | The best free, structured, example-driven MQTT reference available; written specifically to teach MQTT from first principles | All chapters (it's short) | — |

**Official Documentation**
| Resource | Why Useful |
|----------|-----------|
| [MQTT.org — MQTT v5.0 specification](https://mqtt.org/mqtt-specification/) | Canonical source of truth; worth being able to navigate directly, since job interviews sometimes probe spec-level detail |
| Eclipse Sparkplug specification (sparkplug.eclipse.org) | Canonical reference for the industrial MQTT convention you'll be asked about |
| Eclipse Mosquitto documentation | Broker you'll actually run; covers TLS config, ACLs, persistence |
| `eclipse/paho.mqtt.golang` GoDoc/README | The Go client library used throughout this phase and reused later |

**YouTube**
| Resource | Why Useful | Watch | Skip |
|----------|-----------|-------|------|
| HiveMQ — "MQTT Essentials" video series | Companion videos to the free book, same content in visual form | Whichever format (video or text) you retain better — no need to do both | — |
| Cirrus Link / HiveMQ — "Introduction to Sparkplug B" | Focused, vendor-adjacent-but-accurate overview of Sparkplug B | Full video | Deep protobuf payload byte-layout walkthroughs — reference later only if implementing full compliance |

**Courses**
| Resource | Why Useful |
|----------|-----------|
| — (HiveMQ's free book + hands-on work covers this phase thoroughly) | No paid course needed |

**Blog Posts**
| Resource | Why Useful |
|----------|-----------|
| HiveMQ blog — "MQTT vs. Kafka" | Directly useful for you specifically, given your Kafka background — clarifies where the two overlap and where they don't |

**GitHub Repositories**
| Resource | Why Useful |
|----------|-----------|
| [eclipse-paho/paho.mqtt.golang](https://github.com/eclipse-paho/paho.mqtt.golang) | The Go MQTT client library you'll build both services on top of |
| [eclipse/mosquitto](https://github.com/eclipse/mosquitto) | Broker source, useful for understanding config options beyond the docs when debugging |

---

## Study Priority

**Essentials (covers weeks 10–14's core exercises and the mini project)**
- *MQTT Essentials* (HiveMQ, free online book) — all chapters; the single best structured reference for this whole phase
- `eclipse/paho.mqtt.golang` GoDoc/README — needed for every Go exercise (5–6) and the publisher/subscriber build
- Eclipse Mosquitto TLS configuration docs — needed directly for exercise 6 and Week 14
- HiveMQ or Cirrus Link — "Introduction to Sparkplug B" — needed for the Sparkplug-inspired topic naming deliverable

**Good to Know**
- [MQTT.org — MQTT v5.0 specification](https://mqtt.org/mqtt-specification/) — intro, topic, QoS, session sections; worth being able to navigate directly
- HiveMQ blog — "MQTT vs. Kafka" — directly useful given your Kafka background, clarifies where your existing instincts transfer and where they don't
- Eclipse Sparkplug specification — overview + topic namespace sections

**Totally Optional**
- MQTT v5.0 spec, full read
- HiveMQ blog — "Shared Subscriptions"
- Sparkplug B full protobuf payload schema (only if pursuing full compliance as a stretch goal)

---

## Tools

| Tool | Why | When Used |
|------|-----|-----------|
| Eclipse Mosquitto | Lightweight, widely-used, easy-to-run-in-Docker MQTT broker | This phase onward |
| MQTT Explorer | GUI tool for visually inspecting topics, retained messages, and payloads live | This phase onward, especially useful in Phase 06 dashboard debugging |
| `mosquitto_pub` / `mosquitto_sub` CLI | Fast manual testing without writing code | This phase, and for debugging in every later phase |
| `eclipse/paho.mqtt.golang` | Go MQTT client library | This phase onward (Edge Gateway in Phase 07 depends on it) |
| OpenSSL | Generate self-signed certs for TLS setup | This phase, Week 14 |

---

## Hands-on Exercises

1. **(20 min)** Using `mosquitto_pub`/`mosquitto_sub`, publish and subscribe across a wildcard topic tree (`sensors/+/temperature`, `sensors/#`).
2. **(30 min)** Demonstrate QoS 0 vs. QoS 1 message loss by publishing while briefly stopping and restarting the broker container.
3. **(20 min)** Set a retained message on a topic, then start a fresh subscriber and observe it immediately receives the retained value.
4. **(30 min)** Configure a last will message on a test client, kill the client process ungracefully (`kill -9`), and observe the LWT message arrive on a subscriber.
5. **(45 min)** Write a minimal Go publisher using `paho.mqtt.golang` that reconnects automatically after a broker restart, logging reconnect attempts.
6. **(60 min)** Generate self-signed TLS certs, configure Mosquitto to require TLS, and get a Go client to connect successfully — debug whatever certificate trust errors come up (they will).

---

## Mini Project

**Goal:** Extend the platform so sensor data flows from `sensor-simulator` through a real MQTT broker to a logging subscriber, over TLS, using Sparkplug-B-inspired topic naming, QoS 1, and correct LWT handling.

**Architecture:**
```text
sensor-simulator (Go, MQTT publisher)
        │  MQTT over TLS, QoS 1
        ▼
   mosquitto (broker, supervisory-net)
        │
        ▼
mqtt-subscriber (Go, logs readings + LWT/status events)
```

**Folder Structure:**
```text
projects/platform/
├── cmd/
│   ├── sensor-simulator/     (updated: publishes over MQTT)
│   └── mqtt-subscriber/
│       └── main.go
├── internal/
│   ├── simulator/            (unchanged from Phase 01)
│   └── mqttclient/
│       └── client.go         (shared connect/reconnect logic)
├── deploy/
│   └── mosquitto/
│       ├── mosquitto.conf
│       └── certs/            (gitignored — generated locally, README explains how)
└── docker-compose.yml         (updated: mosquitto service on supervisory-net)
```

**Implementation Plan:**
1. Add `mosquitto` service to Compose, attached to `supervisory-net`, with a mounted `mosquitto.conf`.
2. Design topic namespace: `plant/line1/<node>/<sensor-type>` for data, `plant/line1/<node>/status` for LWT/birth messages (documented against Sparkplug B naming conventions).
3. Build shared `mqttclient` package handling connect, reconnect-with-backoff, and LWT registration.
4. Update `sensor-simulator` to publish readings via this client at QoS 1 instead of stdout.
5. Build `mqtt-subscriber` that subscribes to `plant/#`, logs data and status messages distinctly.
6. Add TLS: generate certs, configure Mosquitto, update both Go services to connect over `tls://`.

**Suggested Commits:**
```text
Add Mosquitto broker to docker-compose.yml on supervisory-net
Design and document MQTT topic namespace
Add shared mqttclient package with reconnect and LWT support
Rewire sensor-simulator to publish over MQTT at QoS 1
Build mqtt-subscriber service logging data and status topics
Add TLS certs and configure Mosquitto + Go clients for TLS
Document MQTT architecture in projects/platform/README.md
```

**Example Output:**
```text
mqtt-subscriber-1  | plant/line1/sensor-simulator/temperature = 63.1
mqtt-subscriber-1  | plant/line1/sensor-simulator/pressure    = 4.2
mqtt-subscriber-1  | plant/line1/sensor-simulator/status      = {"online":true}
--- sensor-simulator killed with SIGKILL ---
mqtt-subscriber-1  | plant/line1/sensor-simulator/status      = {"online":false}  ← LWT fired correctly
```

**Future Improvements:**
- Adopt full Sparkplug B payload compliance (protobuf-encoded NBIRTH/NDATA) as a stretch goal.
- Add broker-side ACLs restricting which client can publish to which topic prefix (Phase 08 hardening).
- Persist subscriber output somewhere durable instead of just logging (arrives naturally in Phase 06 with PostgreSQL).

---

## Portfolio Evolution

This phase adds the **MQTT Broker** layer of the architecture, plus the first real Go services that move data across it: `mqtt-subscriber` (new) and `sensor-simulator` (upgraded from stdout to real MQTT publishing). This is the first phase where the platform has genuine inter-service data flow instead of an isolated data generator.

---

## GitHub Deliverables

- [ ] `deploy/mosquitto/mosquitto.conf` (with TLS config)
- [ ] Updated `docker-compose.yml` with `mosquitto` service
- [ ] `internal/mqttclient/` shared package
- [ ] Updated `sensor-simulator` (publishes over MQTT/TLS)
- [ ] New `mqtt-subscriber` service
- [ ] MQTT topic namespace design doc in `notes/`
- [ ] Updated architecture diagram in `diagrams/` showing the MQTT layer
- [ ] Updated `projects/platform/README.md`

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

1. **How does MQTT's pub/sub model differ from a point-to-point protocol like plain TCP sockets?**
   Publishers and subscribers don't address each other directly — they interact only through the broker via topics, which decouples producers from consumers entirely (neither needs to know the other exists or how many there are).

2. **Explain the three MQTT QoS levels and when you'd choose each.**
   QoS 0 is fire-and-forget (no acknowledgment, possible loss) — fine for high-frequency, loss-tolerant telemetry. QoS 1 guarantees at-least-once delivery (possible duplicates) — good default for sensor data where duplicates are harmless. QoS 2 guarantees exactly-once delivery via a 4-part handshake — reserved for cases where duplicates or loss are both unacceptable, at a real latency/overhead cost.

3. **What's a retained message, and what problem does it solve?**
   The broker stores the last message published to a topic with the retain flag set, and immediately delivers it to any new subscriber — solving the "what's the current state" problem for a client that connects after the relevant data was published.

4. **What is Last Will and Testament (LWT), and why does it matter in industrial contexts specifically?**
   LWT is a message the broker publishes on a client's behalf if that client disconnects ungracefully — critical in industrial monitoring because it lets downstream systems immediately detect that an edge device or sensor went offline, rather than silently going stale.

5. **What's the difference between a clean session and a persistent session?**
   A clean session discards all subscription state and queued QoS 1/2 messages when a client disconnects; a persistent session retains them so a reconnecting client resumes exactly where it left off — important for clients on unreliable industrial networks that disconnect frequently.

6. **What do the `+` and `#` wildcards do in MQTT topic subscriptions?**
   `+` matches exactly one topic level (`sensors/+/temperature` matches `sensors/line1/temperature` but not `sensors/line1/zone2/temperature`); `#` matches any number of trailing levels and must be the last character in the filter.

7. **What is Sparkplug B and what problem does it solve that raw MQTT doesn't?**
   Raw MQTT defines transport but not payload structure or topic conventions — Sparkplug B standardizes both (a specific topic namespace and a protobuf payload schema with birth/death certificates for nodes and devices), enabling interoperability between different vendors' MQTT-based industrial systems and giving explicit, standardized online/offline state management.

8. **Given your Kafka background, what's the biggest conceptual difference between MQTT and Kafka?**
   MQTT is designed for many lightweight, often resource-constrained or intermittently-connected clients with a broker that holds minimal retained state per topic; Kafka is designed for high-throughput, durable, replayable log storage with consumer-group-managed offsets — MQTT's QoS is about delivery guarantees per message, while Kafka's durability comes from persisted, replicated logs and consumer-controlled offset commits.

9. **Why does MQTT run over TLS on port 8883 instead of plaintext, and what does TLS actually protect here?**
   TLS protects the confidentiality and integrity of data in transit between client and broker and allows the client to verify the broker's identity (and optionally vice versa via client certificates) — important because MQTT traffic often crosses network boundaries (e.g., edge-to-cloud) where it could otherwise be intercepted or tampered with.

10. **If a subscriber needs the current state of every sensor immediately upon connecting, how would you design that using only MQTT primitives?**
    Publish every sensor's current value with the retain flag set on its topic — a new subscriber immediately receives the latest retained value per topic upon subscribing, without needing to wait for the next periodic publish.

11. **What would you check first if a Go MQTT client keeps silently failing to reconnect after a broker restart?**
    Check whether the client library's automatic reconnect option is actually enabled and configured with a reasonable backoff, and whether the reconnect handler re-subscribes to topics (a naive reconnect that re-establishes the TCP connection but forgets to resubscribe will silently stop receiving messages).

12. **Why might you choose QoS 1 over QoS 2 for a sensor telemetry pipeline even though QoS 2 is stricter?**
    QoS 2's four-way handshake adds real latency and broker/client overhead; for telemetry where an occasional duplicate reading is harmless downstream (e.g., idempotent writes, or a historian that tolerates duplicate timestamps), QoS 1's at-least-once guarantee is sufficient and considerably cheaper.

13. **What's a practical reason an MQTT topic hierarchy would include the plant/line/node/device structure rather than a single flat topic per sensor?**
    A hierarchical structure lets consumers use wildcards to subscribe at whatever granularity they need (a whole line, a whole plant, or a single sensor) without the broker or publishers needing to know in advance who wants which slice of the data.

14. **How would you authenticate an MQTT client beyond just TLS encryption?**
    Common approaches are username/password over the TLS-encrypted connection, or mutual TLS using client certificates — the latter is common in industrial deployments because it ties identity to a device credential rather than a password that could be shared or leaked.

---

## Common Mistakes

- **Confusing QoS with "message importance" rather than "delivery guarantee."** QoS controls how reliably a message is delivered, not how urgently it should be processed — don't reach for QoS 2 just because a message "feels important" if occasional duplicates are actually harmless.
- **Forgetting to re-subscribe after a reconnect.** Many MQTT client libraries reconnect the underlying TCP connection automatically but do not automatically restore subscriptions unless you explicitly handle this in an `OnConnect` callback — a very common silent bug.
- **Setting retain on every message by habit.** Retained messages are for "current state," not history — retaining high-frequency telemetry pollutes the broker with a stale-quickly "last value" that's rarely what you actually want; use it deliberately (e.g., for status/birth messages), not universally.
- **Skipping LWT configuration because "the subscriber will just time out eventually."** Without LWT, there's no reliable way to distinguish "device is fine but idle" from "device silently died" — this matters a great deal in an industrial monitoring context and is worth getting right early.
- **Treating Sparkplug B as "just a topic naming convention."** It also defines a specific payload schema and explicit device/node lifecycle (birth/death) semantics — naming topics similarly without adopting any of the lifecycle semantics is only a partial, easily-misleading approximation.

---

## Additional Reading

- MQTT v5.0 spec, full read — worth doing once comfortable, since v5 adds features (reason codes, shared subscriptions, message expiry) beyond what this phase's exercises cover.
- HiveMQ blog — "Shared Subscriptions" — useful if you later want to load-balance MQTT consumers, relevant context for scaling a real deployment.

---

## End of Phase Summary

**What I learned:** MQTT's pub/sub model, QoS semantics, retained messages, LWT, wildcards, the Sparkplug B convention, and how to secure MQTT with TLS — plus built real Go publisher and subscriber services.

**How this connects to the next phase:** Phase 04 introduces Modbus and OPC UA — the protocols that will feed *into* the Edge Gateway alongside MQTT, which the gateway (Phase 07) will use to republish protocol data onto this same broker.

**How this improves my Industrial IoT Platform:** Added the MQTT Broker layer, a shared `mqttclient` Go package, and real inter-service data flow — sensor data now moves from the simulator, through a TLS-secured broker, to a subscriber, using industrial-standard topic conventions.
