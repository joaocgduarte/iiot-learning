# Projects

This directory holds the actual running code for the Industrial IoT Platform built throughout this roadmap.

The platform lives in a single, continuously-growing directory:

```text
projects/
└── platform/     ← the one portfolio project this entire roadmap builds, phase by phase
```

`platform/` is created in [Phase 00](../phases/phase-00-setup.md) and extended in every subsequent phase — see [ROADMAP.md](../ROADMAP.md#portfolio-evolution) for exactly what gets added when. There is deliberately no second project directory: this roadmap builds one coherent system end to end rather than a series of disconnected demos.

Each service inside `platform/` (e.g., `cmd/sensor-simulator`, `cmd/edge-gateway`, `cmd/backend-api`) should have its own focused documentation, per [STUDY_GUIDE.md](../STUDY_GUIDE.md#how-to-document-projects).
