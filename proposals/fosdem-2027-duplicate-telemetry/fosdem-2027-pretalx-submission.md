# FOSDEM 2027 — Pretalx Submission

- **Track:** Monitoring and Observability
- **Event:** Sunday, January 31, 2027 (25 min talk + 5 min Q&A)
- **CfP Deadline:** December 2, 2026
- **Submit URL:** https://fosdem.org/submit

---

## Proposal Title

Detecting Duplicate Telemetry in Flight

## Abstract

A misconfigured OpenTelemetry Collector setup can quietly send the exact same span, log, or metric point multiple times over the network, multiplying ingest volume, storage, and query load with zero new information. Querying a database after the data lands cannot catch this at scale, because exact distinct counts grow with every row ingested. This talk shows how to detect duplicate streams in flight in Go using HyperLogLog and bounded exact maps, covering the practical memory limits, safe eviction thresholds, and hot-path hashing trade-offs that matter at real telemetry volume.

## Description

When teams investigate unexpected telemetry volume, they usually start with high-cardinality metric labels, verbose debug logs, oversized attributes, over-instrumented spans, or aggressive scrape intervals. Yet one of the most common failure modes in an OpenTelemetry (https://opentelemetry.io/) pipeline is far simpler: delivering the exact same record more than once over the network. Multiple OpenTelemetry Collector (https://github.com/open-telemetry/opentelemetry-collector) replicas scraping the same target without leader election, a leftover exporter after a migration, or accidental dual forwarding can silently multiply ingest volume several times over with zero new signal. Checking for exact duplicates in an analytical database after ingestion breaks down at scale, because grouping over full record identities requires memory proportional to every row stored.

Moving detection onto the live OTLP (https://opentelemetry.io/docs/specs/otlp/) ingest stream flips the problem. Built and load-tested on an entirely open-source stack with OpenTelemetry Collector, NATS (https://nats.io/), and Go (https://go.dev/), the streaming approach avoids storing raw records: each stream tracks an exact total count alongside an estimated distinct count using HyperLogLog, guarded by a conservative margin so estimation error never triggers a false alarm. This talk covers three real engineering challenges that don't show up in textbook sketches: defining OTLP record identity without fabricating duplicates across collector-stamped attributes, keeping memory bounded when tens of thousands of small streams live in exact Go maps, and avoiding eviction storms when a global memory cap sits too close to its ceiling.

You will leave with a vendor-neutral blueprint for detecting duplicate OTLP streams in bounded memory: practical rules for hashing OTLP records, an exact-map-plus-HyperLogLog hybrid with a global memory cap and safe eviction thresholds, the Go optimizations that keep the hot path fast, and why fixing your collector topology beats adding a deduplication processor.

## Notes (private to organizers)

- Speaker context: I designed, benchmarked, and operated this streaming OTLP duplicate-detection engine in Go, and load-tested the memory-cap and eviction trade-offs covered in the talk.
- Why existing TSDB guardrails don't catch this: I checked how Prometheus, Grafana Mimir, Thanos, and VictoriaMetrics handle same-timestamp duplicates. Per-series timestamp locks and HA deduplication (`ha_tracker`, `--query.replica-label`, `-dedup.minScrapeInterval`) only act when label sets match or explicit replica labels are pre-configured. When two OTel Collectors on different nodes attach their own resource attributes (`host.*`, `k8s.node.*`), backends treat the duplicate as a separate series, and append-only log/trace stores (ClickHouse, Loki, Tempo) have no timestamp-uniqueness lock at all. The talk includes a short breakdown of these blind spots.
- Strictly vendor-neutral: 100% open-source stack (OpenTelemetry Collector, OTLP, NATS, and Go) for both streaming detection and reproducible load tests. No product pitch; anyone running OpenTelemetry Collectors can apply the design and checklists directly.
- Planned pacing (25 min + 5 min Q&A):
  - 00-03 min: The invisible duplicate stream (network duplicates vs. log storms)
  - 03-06 min: Why a database `COUNT(DISTINCT)` can't do it at scale, and the streaming math (3-sigma bound)
  - 06-12 min: OTLP record identity (canonical ordering, timestamps, collector self-stamp exclusion)
  - 12-19 min: Bounding memory at real cardinality (long-tail Go maps, global entry budget, and eviction hysteresis)
  - 19-22 min: Hot-path Go performance (block resource-hash caching, struct map keys) and honest open limitations
  - 22-25 min: Takeaways and why fixing collector topology beats deduplication processors
