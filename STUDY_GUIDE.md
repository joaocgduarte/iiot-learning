# Study Guide

This document explains **how** to execute this roadmap — not what to learn, but how to study, document, and evaluate your own progress so that 40 weeks from now you have both real understanding and a portfolio that proves it.

Read this once fully before starting [`phases/phase-00-setup.md`](phases/phase-00-setup.md), then come back to specific sections as needed.

---

## Table of Contents

- [How to Study](#how-to-study)
- [How to Take Notes](#how-to-take-notes)
- [How to Use GitHub](#how-to-use-github)
- [How to Document Projects](#how-to-document-projects)
- [How to Review Progress](#how-to-review-progress)
- [How to Know When to Move Forward](#how-to-know-when-to-move-forward)
- [Interview Preparation Strategy](#interview-preparation-strategy)

---

## How to Study

You already know how to learn technical material — you've done it professionally for years. The difference here is domain, not method. A few adjustments matter specifically for this roadmap:

**1. Treat OT concepts as a new domain layered on skills you already have, not as a new discipline.**
When you hit Modbus, don't think "I need to learn electrical engineering." Think "this is a wire protocol with a request/response model and a specific addressing scheme — I already know how to learn a wire protocol." Anchor every new industrial concept to something you already understand from distributed systems (e.g., MQTT retained messages ≈ compacted Kafka topics; PLC scan cycles ≈ an event loop with a fixed tick rate; OPC UA subscriptions ≈ a pub/sub API with server-side filtering).

**2. Read/watch before you build, but don't over-read.**
Each week's resources are scoped to roughly 2 hours of consumption (Mon–Tue) before 2+ hours of hands-on work (Wed–Thu). If you find yourself wanting to read a third book chapter before writing any code, that's a sign to stop reading and start building — you'll learn the rest by hitting it in practice.

**3. Build before the answer feels obvious.**
If an exercise feels trivial before you've done it, do it anyway — industrial protocols have sharp edges (byte ordering, register addressing off-by-ones, QoS semantics) that only show up when you actually implement something.

**4. Keep a running list of "things I don't understand yet."**
Don't stop and rabbit-hole every time something is unclear. Write it down, keep moving, and revisit at the end of the week during the Friday review slot. Most of these resolve themselves once you've built the week's exercise.

**5. Prefer official documentation over blog posts once you have basic vocabulary.**
Blog posts are good for a first pass ("what even is Sparkplug B"). Official specs and docs (MQTT spec, OPC UA reference, Modbus spec) are what you'll be expected to navigate on the job — get comfortable with them early rather than always reaching for a tutorial.

**6. Timebox theory. Don't timebox building.**
If a mini project is taking longer than the phase's estimated hours, that's fine — extend it. If a reading assignment is taking longer than planned, cut it short and move to hands-on work; you'll retain more from building than from finishing every page.

---

## How to Take Notes

Notes live in [`notes/`](notes/), one file (or folder) per phase, e.g. `notes/phase-03-mqtt.md`.

**What to write down:**
- New vocabulary, in your own words, not copied definitions. If you can't explain a term without echoing the source, you don't understand it yet.
- Diagrams you draw by hand while learning (even rough ones) — these force you to externalize your mental model.
- Every "wait, why does it work like that?" moment, along with the answer once you find it. These become your best interview stories later.
- Gotchas and surprises encountered while building the mini project (e.g., "Modbus holding registers are 16-bit but the sensor value needs 32 bits, so it's split across two registers").
- Links between this week's topic and something you already know from backend/distributed systems work — this is what makes the knowledge stick.

**What not to write down:**
- Verbatim copies of documentation. If you want a reference copy, link to it instead — see [`resources/`](resources/).
- Step-by-step tutorials you followed exactly. Your commit history already records what you built; notes should record what you *understood*.

**Format:** plain Markdown, one heading per topic, short bullet points over long paragraphs. Optimize for "can I skim this in 5 minutes before an interview," not for prose quality.

---

## How to Use GitHub

This repository *is* your portfolio. Treat commits, branches, and READMEs as artifacts a hiring manager might actually read.

**Commit discipline:**
- Commit at the end of every study session that touches code or docs — small, frequent commits beat one giant end-of-phase commit.
- Write commit messages that explain *why*, not just *what* (e.g. `Add QoS 1 retry logic to mqtt-publisher — broker restarts were silently dropping in-flight messages` rather than `fix bug`).
- Use the imperative mood, consistent with standard Go/OSS convention: `Add`, `Fix`, `Refactor`, not `Added`, `Fixing`.

**Branching:**
- For solo learning work, committing directly to `main` per phase is acceptable — but consider using a short-lived branch per mini project (`phase-03-mqtt`) and merging via a self-reviewed PR. This builds the habit of writing PR descriptions, which you'll need professionally.
- Tag the repository at the end of each phase (`git tag phase-03-complete`) so you can always check out the platform exactly as it existed at that milestone — useful for both review and for demonstrating progression later.

**PR descriptions (even self-merged):**
- What changed and why.
- Screenshot or terminal output showing it working.
- Any tradeoffs or things you'd do differently with more time.

**Repository hygiene:**
- Every service should have its own `README.md` inside its folder under `projects/`, in addition to the phase-level documentation in `phases/`.
- `.gitignore` real secrets, credentials, and local-only config from day one (Phase 00) — never commit a `.env` file with real values, even in a learning repo.
- Keep the top-level `README.md` progress tracker current — it's the first thing anyone (including you, months later) will look at.

---

## How to Document Projects

Documentation is not an afterthought here — it is graded as part of "done." Every mini project should be documented the way you'd document a production service, because that's the muscle this roadmap is building.

**Every project folder under `projects/` should contain:**
1. **README.md** — goal, architecture diagram (even ASCII), how to run it, how to test it, known limitations.
2. **Architecture diagram** — stored in [`diagrams/`](diagrams/), referenced from the README. Use simple tools (draw.io, Mermaid, Excalidraw, or plain ASCII) — the clarity matters more than the tool.
3. **Setup instructions** that actually work if followed cold, ideally verified by walking through them again after a few days away from the project.
4. **A "Future Improvements" section** — naming what you'd do with more time is a strong interview signal and keeps a paper trail of your own growth in judgment.

**Screenshots and recordings** go in [`assets/`](assets/), organized by phase, and are linked from the relevant project README — a Grafana dashboard or MQTT Explorer session is much more convincing as a screenshot than as a paragraph of description.

**Diagrams** — every phase that changes the platform's architecture should produce (or update) a diagram in [`diagrams/`](diagrams/) showing the full data path with that phase's addition highlighted. By Week 40 this becomes a visual history of how the platform grew.

---

## How to Review Progress

**Weekly (Sunday, part of the 2-hour block):**
- Re-read your notes from the week.
- Confirm the week's "Expected Output" (from the phase file's Weekly Breakdown) actually exists and works.
- Update the phase's checklist progress.

**End of phase (before starting the next phase):**
- Walk through the phase's full **Definition of Done** checklist. Every box must be honestly checked, not assumed.
- Attempt to explain the phase's core concepts out loud, from memory, in under 5 minutes, as if to a colleague. If you can't, that's a signal — see the next section.
- Review the phase's **Interview Questions** section and answer each one without looking at the model answer first, then compare.
- Tag the repo (`git tag phase-0X-complete`) and update the progress tracker in `README.md`.

**Monthly (roughly every 4 weeks, spanning phase boundaries):**
- Re-read the **Portfolio Evolution** table in [ROADMAP.md](ROADMAP.md) and confirm the running platform still matches what it claims — architecture drift is easy to miss incrementally and obvious in hindsight.
- Re-run the entire Docker Compose stack from a clean clone to confirm nothing has silently rotted or depended on undocumented local state.

---

## How to Know When to Move Forward

Moving to the next phase too early is the single biggest risk in a self-directed roadmap like this — it compounds, because every later phase assumes the previous one is solid (see the [Dependency Graph](ROADMAP.md#dependency-graph)).

Use this checklist before advancing from any phase:

- [ ] I can explain every topic in the phase's Learning Objectives without notes.
- [ ] I completed every hands-on exercise, not just the mini project.
- [ ] The mini project runs cleanly from a fresh `docker compose up` on a clean clone.
- [ ] All code and documentation for the phase are committed and pushed to GitHub.
- [ ] I answered the phase's interview questions from memory, then checked them against the model answers.
- [ ] I can sketch the phase's core architecture/diagram from memory, on a blank page.
- [ ] I reviewed the "Common Mistakes" section for the phase and can say which ones I personally made.

If more than one or two boxes are shaky, spend extra days on the phase rather than proceeding — there is no schedule penalty for this (see [Study Schedule](README.md#study-schedule)); there is a real cost to building Phase 05 on a shaky Phase 03.

Conversely, if a phase covers material you already know well (e.g., you've used Docker Compose professionally for years), it's fine to move quickly through the reading and jump straight to the mini project — just don't skip the mini project itself, since it's what extends the portfolio.

---

## Interview Preparation Strategy

The goal of this roadmap is not just knowledge — it's the ability to walk into an interview and talk convincingly about a real system you built. Prepare for that from early on, not just in Phase 08.

**Throughout the roadmap:**
- Treat every phase's **Interview Questions** section as a running interview-prep bank. Keep your own written answers in `notes/interview-prep.md`, updated phase by phase, not written from scratch at Week 40.
- After finishing each phase, write 2–3 sentences in your notes about a real decision or tradeoff you made while building that phase's mini project (e.g., "chose QoS 1 over QoS 2 for the sensor pipeline because occasional duplicate readings are harmless downstream, and QoS 2's handshake overhead wasn't worth it"). These become your STAR-format interview stories.

**By Phase 08 (capstone), be able to:**
- Give a 2-minute overview of the entire platform, unaided, covering the full data path from Virtual Sensors to Grafana.
- Give a 10-minute deep dive into any single layer (MQTT, Modbus/OPC UA, the Edge Gateway, or the historian) on request.
- Explain at least three real tradeoffs you made and why, and at least one thing you'd redesign with more time.
- Explain how this platform's architecture maps onto a real industrial deployment (which parts are simplified for a learning project, and what would change at production scale — e.g., redundant brokers, HA PostgreSQL, real PLC hardware, network segmentation enforced at the switch level rather than in Compose).

**Positioning your background:**
You are not pretending to be a controls engineer — you're an experienced backend/distributed-systems engineer who has deliberately built OT/IT-bridging expertise. Frame interview answers this way explicitly: your Kafka/microservices experience is *why* you can reason clearly about MQTT QoS and store-and-forward at the edge, not something to hide behind the new industrial vocabulary.

**Mock interviews:**
Once you reach Phase 06 (SCADA) or later, start doing at least one mock interview a month (with a peer, mentor, or even structured self-recording) walking through the live platform — practice narrating the architecture out loud is a different skill from understanding it silently.

---

Next: begin [`phases/phase-00-setup.md`](phases/phase-00-setup.md).
