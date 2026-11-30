# FOSDEM 2027 — Pretalx Submission

- **Track:** Monitoring and Observability
- **Event:** Sunday, January 31, 2027 (25 min talk + 5 min Q&A)
- **CfP Deadline:** December 2, 2026
- **Submit URL:** https://fosdem.org/submit

---

## Proposal Title

Catching Duplicate OTLP Streams in Flight: HyperLogLog, Go Maps, and Two Production OOMs

## Abstract

A misconfigured OpenTelemetry Collector setup can quietly send the exact same span, log, or metric point two to six times over the network, multiplying your observability bill with zero new information. Querying your database after the data lands cannot catch this at scale, because exact distinct counts grow with every row ingested. This talk shows how we moved duplicate-stream detection onto the live ingest stream in Go using HyperLogLog and bounded exact maps—and walks through the two production out-of-memory incidents that forced us to rethink memory caps, eviction hysteresis, and hot-path hashing.

## Description

Most talks on observability cost focus on sampling, chatty logs, or high-cardinality metric labels. Yet one of the most expensive failure modes in an OpenTelemetry (https://opentelemetry.io/) pipeline is far simpler: delivering the exact same record more than once over the network. Multiple OpenTelemetry Collector (https://github.com/open-telemetry/opentelemetry-collector) replicas scraping the same target without leader election, a leftover exporter after a migration, or accidental dual forwarding can silently multiply ingest volume—in one real deployment, by nearly 6x—with zero new signal. Checking for exact duplicates in an analytical database after ingestion breaks down at scale, because grouping over full record identities requires memory proportional to every row stored.

We moved detection onto the live OTLP (https://opentelemetry.io/docs/specs/otlp/) ingest stream, built and load-tested on an entirely open-source stack: OpenTelemetry Collector, NATS (https://nats.io/), and Go (https://go.dev/). Instead of storing raw records, each stream tracks an exact total count alongside an estimated distinct count using HyperLogLog, guarded by a conservative margin so estimation error never triggers a false alarm. Along the way, we hit three real engineering traps: defining OTLP record identity without fabricating duplicates across collector-stamped attributes, running out of memory on tens of thousands of small streams kept in exact Go maps, and triggering eviction storms when our global memory cap stayed too close to its ceiling.

You will leave with a vendor-neutral blueprint for detecting duplicate OTLP streams in bounded memory: practical rules for hashing OTLP records, an exact-map-plus-HyperLogLog hybrid with a global memory cap and hysteresis, the Go optimizations that kept the hot path fast, and why fixing your collector topology beats adding a deduplication processor.

## Notes (private to organizers)

- Speaker context: I designed, benchmarked, and operated this streaming OTLP duplicate-detection engine in Go in production, and debugged both memory incidents covered in the talk.
- Strictly vendor-neutral: 100% open-source stack (OpenTelemetry Collector, OTLP, NATS, and Go) for both production detection and reproducible load tests. No product pitch; anyone running OpenTelemetry Collectors can apply the design and checklists directly.
- Planned pacing (25 min + 5 min Q&A):
  - 00–03 min: The invisible 2–6x bill (network duplicates vs. log storms)
  - 03–06 min: Why a database `COUNT(DISTINCT)` can't do it at scale, and the streaming math (3-sigma bound)
  - 06–12 min: OTLP record identity (canonical ordering, timestamps, collector self-stamp exclusion)
  - 12–19 min: Two production memory incidents (86k long-tail Go maps OOM + 0.7s spill thrash and fixes)
  - 19–22 min: Hot-path Go performance (block resource-hash caching, struct map keys) and honest open limitations
  - 22–25 min: Takeaways and why fixing collector topology beats deduplication processors
