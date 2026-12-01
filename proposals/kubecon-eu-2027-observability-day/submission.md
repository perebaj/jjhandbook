# KubeCon + CloudNativeCon Europe 2027 (Barcelona) — Observability Day Submission

- **Event:** Observability Day (CNCF-Hosted Co-located Event at KubeCon + CloudNativeCon Europe 2027, Barcelona)
- **Submitted:** October 17, 2026, 3:21 PM
- **Session format:** Presentation: 25 minutes with 1 or 2 speaker(s) presenting on a topic
- **Level:** Intermediate
- **Topics:** Telemetry Pipelines + Data Engineering
- **Open Source Projects Used:** OpenTelemetry, Prometheus
- **Case study:** Yes
- **Presented before:** No
- **Submitted to KC+CNC EU 2027 main track:** No

---

## Description

An orphan span has lost its lineage in flight. Its parent never arrived, leaving a gap in visibility. Was it a real error? Did a deployment stop propagating context? When did it begin?

High cardinality creates a different problem. A metric attribute with little filtering value can multiply time series, consuming more resources and slowing queries.

Detecting either problem at ingest is not hard. Memory is. Spans arrive late and out of order, so you must wait before declaring a parent missing. That means retaining minutes of an endless stream. Exact state can require gigabytes.

We reduced that state to megabytes with two probabilistic data structures. A Bloom filter answers “have I seen this span?” HyperLogLog estimates distinct values without storing each one.

Our first detector kept the exact state and proved unsustainable. This talk explains the rewrite, how each structure works, and how they reveal telemetry problems before your next production incident.

## Benefits to the ecosystem

The cloud native community has largely solved how to emit telemetry. OpenTelemetry won. But this created a new challenge: trust and performance. Is the telemetry complete enough to trust? Is one attribute silently slowing down the entire system?

These problems often remain hidden until a production incident. Broken context propagation leaves gaps in traces exactly when you need to reconstruct what happened. High-cardinality attributes increase processing and query time while making useful signals harder to find.

Existing work tends to focus either on preventing telemetry problems at the source or on making observability backends more efficient. What is missing is detecting these problems while telemetry is still in flight, before incomplete traces and excessive cardinality undermine an investigation.

We found no previous KubeCon talk about detecting orphan spans and high-cardinality attributes at ingest using probabilistic data structures. This talk fills that gap by applying Bloom filters and HyperLogLog inside telemetry pipelines. Everything presented is vendor-neutral and applicable to any OpenTelemetry Collector or telemetry pipeline.
