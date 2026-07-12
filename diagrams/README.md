# Diagrams

Architecture diagrams for the platform, updated as it grows across phases.

Recommended contents by the end of the roadmap:

```text
diagrams/
├── architecture-overview.*      ← the full data path (README.md's diagram, kept in sync)
├── network-topology.*           ← Phase 02: Purdue-Model-aligned zone diagram
├── control-loop-basics.*        ← Phase 01: sensor/actuator/setpoint diagram
├── purdue-model.*                ← Phase 01: annotated with this platform's own layers
├── scan-cycle.*                  ← Phase 05: PLC scan cycle diagram
├── historian-schema.*            ← Phase 06: PostgreSQL schema diagram
```

Any format is fine — Excalidraw (`.excalidraw` + exported `.png`), draw.io (`.drawio` + exported `.png`), or Mermaid source committed alongside a rendered image. What matters is that every diagram referenced from a phase file or README actually exists here and is kept current — see [STUDY_GUIDE.md](../STUDY_GUIDE.md#how-to-review-progress) on checking for architecture-diagram drift during monthly reviews.

`architecture-overview.*` is the most important file here: it should always reflect the platform's *current* state, updated at the end of every phase per that phase's [Portfolio Evolution](../ROADMAP.md#portfolio-evolution) entry.
