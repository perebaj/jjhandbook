# Detecting Duplicate Telemetry in Flight

**Streaming Duplicate Detection Under Bounded Memory**

*By Jonathan Silva · November 30, 2026 · FOSDEM 2027 — Monitoring & Observability*

> A misconfigured OpenTelemetry Collector setup can quietly send the same telemetry multiple times over the network, multiplying your bill with zero new information. Querying your database after the data is stored cannot catch this at scale. Moving detection onto the live stream in Go solves the math — until tens of thousands of active services, hidden Go map memory costs, and waves of forced evictions teach two hard production lessons.

---

Most conversations about observability cost focus on sampling, chatty logs, or metric labels with too many unique values. Yet one of the most expensive problems in an OpenTelemetry (OTLP) pipeline is far simpler: **delivering the exact same record more than once over the network**. The same span, log line, or metric point — with the exact same timestamp — arrives multiple times.

The causes are familiar to anyone running Collectors in Kubernetes: multiple replicas scraping the same target without coordinating who is in charge, an old exporter forgotten after a migration, or a collector accidentally forwarding the same traffic down two paths at once. The result is a multiplied ingest bill, storage footprint, and query load for zero new information.

This kind of network duplication is easy to confuse with a *log storm*, where an application prints the same error message thousands of times at different timestamps. The two problems have opposite causes and fixes: a log storm is an application bug (repeated messages at distinct instants), whereas transport duplication is a collector configuration bug (the exact same emitted record carrying the exact same timestamp). Catching the configuration bug without running out of memory requires rethinking where and how we count unique records.

| Design Stage | Memory Growth | What Broke | Architectural Change |
| --- | --- | --- | --- |
| **Database `COUNT(DISTINCT)` after storage** | Grows with total rows, $O(N_{\text{rows}})$ | Database ran out of memory over hundreds of millions of rows | Drop batch queries; move detection onto the live ingest stream |
| **Streaming counter + exact Go maps per stream** | Bounded per stream, unbounded across streams | 990 MiB heap on a 1 GiB container at 86,672 active streams; GC stall | Add a global cap on exact entries (5M) and lower per-stream limit to 20k |
| **Global cap draining only down to 90%** | Bounded globally, unstable near ceiling | Evictions fired every 0.7 s, 83 warn logs, 16 KB allocations, 44k backlog | Drain down to 70%, use smaller 4 KB ($p=12$) counters on forced evictions, rate-limit logs |
| **Cached resource hash per batch + struct keys** | Bounded globally, <500 ns/record | 30.9% of allocations spent re-hashing the same resource attributes | Hash each OTLP resource block once and reuse it (~5× faster on metrics) |

*Table 1: Evolution of the duplicate telemetry detector from database queries after storage to a bounded-memory Go streaming engine (November 2026).*

## I. Why a Database Can't Do It

The obvious way to spot duplicate records is to query the observability database after the data lands: group by signal, scope, and service over a time window, and compute `count() / count(DISTINCT record_hash)`. On a small cluster, that works. At real telemetry volume, it collapses.

Checking exact uniqueness across every record requires memory proportional to the number of rows in the window, $O(N_{\text{rows}})$. Across traces, logs, and metrics, a large deployment easily produces hundreds of millions of records per window — at baseline rates around **15.6 billion records per day** (~180,000 records/s aggregate, with metrics peaking near 148,000 datapoints/s). No shared analytical database can spare gigabytes of per-query hash-table memory just to check whether an exporter was duplicated, and running the check in weekly batches delays detection by days.

Moving the check onto the live ingest stream (built and load-tested on an open-source stack: OpenTelemetry Collector, NATS, and Go) flips the problem. Every record passes by once. Instead of saving records or comparing pairs, a streaming detector keeps just two numbers per stream `(signal, scope, service)` over a fixed 15-minute window:

1. `total`: an exact integer count of eligible records.
2. `unique`: an estimated count of distinct records, maintained by a small fixed-size probabilistic counter (a *sketch*) using HyperLogLog (HLL).

The duplication factor is simply `total / unique`. A factor of `1.0` means every record carried new information; a factor of `N` means each measurement was paid for `N` times. Because Collector batch processors typically flush every few seconds, duplicate copies arrive within a small skew $\Delta t$ of each other; choosing a window $W$ much larger than $\Delta t$ (e.g., $W = 900\text{ s}$) keeps boundary-split pairs bounded near $\Delta t / W$, a few percent at most.

HyperLogLog uses $m = 2^p$ one-byte registers (16 KB at $p = 14$, giving a relative standard error $\mathrm{RSE} \approx 1.04 / \sqrt{m} \approx 0.81\%$). Because that estimate can slightly undercount as well as overcount — and undercounting the denominator would artificially inflate the ratio — we protect against false alarms by pushing the denominator up by three standard deviations:

$$\frac{\text{total}}{\hat{u} \times (1 + 3 \cdot \mathrm{RSE})} \ge 1.2$$

required across **two consecutive windows**. By construction, estimation error can delay a borderline finding near 1.2×, but it can *never* fabricate a false alarm on a healthy stream.

## II. Identity Is the Hardest Part

The math of `total / unique` is straightforward; deciding *when two OTLP records represent the same measurement* is where subtle bugs hide.

Record identity should hash the **entire** record by default and exclude only a short list of fields proven safe to ignore, rather than hand-picking a few fields to include. Leaving out fields arbitrarily makes distinct records look identical and fabricates false duplicates. In our calibration capture, ignoring all OTLP `Resource` attributes (the metadata identifying where telemetry came from, such as `k8s.pod.name` and `k8s.namespace.name`) to simplify hashing caused measurements from distinct pods to collide and created **517,000 false duplicate groups** on `k8sclusterreceiver` alone.

Three rules keep identity honest:

- **Canonical attribute order:** OTLP attribute maps carry no serialization order guarantee, and two Collectors may emit identical attributes in different order. Keys must be sorted before hashing so identity depends on content, not wire layout.
- **Event timestamp stays in identity:** Only records with a positive event timestamp are counted (collector-local observed time cannot substitute, because each collector stamps its own clock). Keeping the nanosecond event timestamp in the hash cleanly separates network copies from repeated application log messages emitted at different instants.
- **Two layered identity profiles:** Every record is hashed under *Exact* (full record, resource and timestamp included), catching gateway fan-out and duplicated exporters. Records from Collector receiver scopes (`prometheusreceiver`, `k8sclusterreceiver`) are also hashed under *Minus Collector Self-Stamp*, excluding per-instance messenger keys stamped by `resourcedetection` (`host.*`, `k8s.node.*`, `os.*`).

The exclusion list is governed strictly by replay evidence: excluded keys must identify the *messenger*, never the measured target. In 200 sampled scraper-fan-out duplicate groups, `host.*` and `k8s.node.*` differed in 200 of 200 groups, while `k8s.cluster.name`, `cloud.availability_zone`, and `service.instance.id` differed in zero — so zone and cluster keys stayed in identity. Crucially, the minus-collector profile never applies to SDK-produced scopes, where `host.*` describes the application instance itself.

## III. Why Time-Series Databases Don't Save You

A common reaction from metrics engineers is: *"Don't time-series databases already block duplicate samples at the same timestamp?"* They do — but only under a strict condition that OpenTelemetry Collector topologies routinely break: **every label on the two samples must match**.

In Prometheus, Mimir, Thanos, and VictoriaMetrics, timestamp uniqueness is enforced *per time series* (metric name plus exact label set). When two Collectors running on different Kubernetes nodes scrape the same target and attach `resourcedetection` attributes (`host.name`, `k8s.node.name`), promoting those attributes to labels turns the duplicate into a **brand-new time series**. No timestamp collision ever occurs, active series cardinality doubles, and aggregations like `sum(rate(...))` quietly report twice the real traffic.

Even when labels *do* match, backend deduplication has three structural limits: (1) HA mechanisms in Mimir (`ha_tracker`) and Thanos (`--query.replica-label`) only work when explicit cluster and replica labels are pre-configured and match exactly — accidental dual exporters bypass them; (2) Thanos deduplicates at query time and VictoriaMetrics during background merges, meaning redundant samples still cross the network and ingest path; and (3) logs and traces stored in append-only backends (ClickHouse, Loki, Tempo) have no per-series timestamp lock at all.

| Backend | Same Labels + Same Timestamp | Different Collector Attributes (`host.*`, `k8s.node.*`) | Operational Blind Spot |
| --- | --- | --- | --- |
| **Prometheus (TSDB + OTLP)** | Same value ignored; different value rejected (`ErrDuplicateSampleForTimestamp`) | Promoted resource attributes create a **new series**; no collision | Per-series only; metrics only; duplicates still hit ingest |
| **Grafana Mimir** | Distributor rejects conflicting same-timestamp samples | Treated as separate series unless HA labels match | `ha_tracker` requires explicit `cluster` + `__replica__` labels |
| **Thanos** | Query-time deduplication merges identical HA timestamps | Refuses to merge if *any* label other than `replica` differs | Both copies are still ingested and stored; exact `--query.replica-label` required |
| **VictoriaMetrics** | With `-dedup.minScrapeInterval`, keeps newest timestamp (max value on tie) | Deduplicates identical label sets only; different nodes stay split | Requires explicit dedup interval; redundant traffic still crosses ingest |
| **ClickHouse / Loki / Tempo** | Append-only storage accepts byte-identical copies | Every copy is stored and queried | No timestamp-uniqueness lock exists for logs or spans |

*Table 2: How major open-source observability backends behave when duplicate telemetry arrives at the same timestamp, and why Collector resource stamps create a silent blind spot. Behavior and flags verified against official documentation as of December 2026.*

## IV. Failure 1: "Low MBs" Lied

Our initial design document claimed memory would stay in "single-digit megabytes." That calculation only priced the HyperLogLog sketches. It missed the exact hash set.

Below a per-key `volume_floor` (originally 100,000 records per window), HLL error dominates the 1.2× threshold, so low-volume keys were counted exactly in a Go `map[uint64]struct{}` with zero error. On paper, an 8-byte key looks cheap. In 64-bit Go, counting bucket headers and load-factor overhead, each live entry actually costs **~35 bytes**.

Production exposed the gap immediately. Real telemetry fleets exhibit a heavy long tail: **86,672 distinct tracked keys**, thousands of which sit in the tens of thousands of records per window — large enough to hold hefty maps, small enough never to cross the 100,000-record promotion floor. Inside the first 15-minute window, `go.memory.used` climbed to **990 MiB against a 1 GiB container limit**. The garbage collector ran almost continuously trying to hold the ceiling, and processing throughput collapsed well below arrival rate.

The flaw was structural: `volume_floor` bounded one key's worst case, not the sum across keys. The fix introduced a second, deterministic ceiling: `global_exact_entry_budget` (default 5,000,000 entries, ~175 MiB across all keys, windows, and profiles), paired with lowering `volume_floor` from 100,000 to 20,000. Whenever a new entry would push the running total over budget, the engine runs an **eviction sweep**: it selects the largest exact-set maps currently in memory and converts them early into compact HyperLogLog sketches until usage drops below a drain target. Memory became bounded by configuration rather than by how many keys happened to show up.

## V. Failure 2: Eviction Storms Near the Memory Ceiling

The global budget prevented OOMs on the next rollout, but it did not hold cheaply. Late in each 15-minute window, that eviction sweep (converting the largest exact maps into sketches) began firing every few seconds — tracking 37, 76, 179, 455, 1,067, 2,009, 2,696, and 3,125 evicted trackers inside a single minute.

Two interacting design choices caused these eviction storms. First, the sweep drained exact entries only down to a **90% low-water mark**, leaving just enough headroom that sustained inflow refilled the gap in under a second. Second, every evicted tracker allocated a full $p = 14$ HyperLogLog sketch (16 KB). Evicting thousands of trackers in a burst created a secondary allocation storm, while emitting an unthrottled warning log on every sweep turned the detector itself into a log-volume hazard.

Three independent changes eliminated the storms:

1. **Deeper drain target:** Drop the drain watermark from `0.9` to `0.7`, so each sweep buys a full minute of headroom instead of sub-second relief.
2. **Smaller forced-spill sketches:** Trackers evicted early by the global budget spill into $p = 12$ sketches (4 KB instead of 16 KB). The 3-sigma bound widens from 2.4% to 4.8%, still comfortably inside the 20% margin of the 1.2× threshold, while cutting spill-storm memory by 4×.
3. **Rate-limited logging, unthrottled metrics:** Cap the spill warning log at one aggregated line per minute while recording every sweep in an OTel counter.

Reproduced end-to-end on a containerized 17-minute load test crossing one window boundary (OpenTelemetry Collector + NATS + Go):

| 17-min Load-Test Metric | Before | After |
| --- | ---: | ---: |
| Drain watermark / forced HLL | 0.9 / $p=14$ | 0.7 / $p=12$ |
| Early-spill warn log lines | 83 | 9 |
| Shortest gap between sweeps | 0.7 s | 60.1 s |
| Peak container memory (2 GiB limit) | 2,048 MiB (100%) | 1,789 MiB (87%) |
| Pending backlog at stop | 44,231 msgs | 0 msgs |

*Table 3: Before/after numbers for the eviction-storm fix on a containerized 17-minute load test at 1× production rate (measured November 2026).*

## VI. Hot-Path Go Perf and Honest Limits

Once memory was bounded, CPU became the bottleneck under our 2 µs/record budget. Profiling under production-shaped batches (1,700 metric datapoints per message sharing 14 resource attributes) showed 30.9% of allocations and 21% of CPU spent re-folding the exact same resource attributes for every datapoint in the batch.

Folding a `ResourceHasher` once per OTLP resource block and cloning its hash state per record dropped metric hashing from **~1,200 ns to 225 ns/record** — roughly a **5× speedup** and half the allocations, verified by property tests against naive hashing across shuffled attribute orders. Two further Go cleanups compounded the gain: replacing a NUL-concatenated string map key with a comparable struct key (`map[Key]*keyState`) cut `B/op` by 16.6–29.7%, and pooling scratch buffers with `slices.SortFunc` removed reflection overhead from canonicalization. Across traces, logs, and metrics, `Engine.Apply` now holds at **382–452 ns/record**.

Three honest limitations remain open:

- **No per-tenant fairness:** A shared global budget allows one high-cardinality "whale" tenant to evict a small tenant's exact set early. Sharding consumers by tenant prefix is the clean path if isolation is needed.
- **Single-replica consumer constraint:** Running two replicas on the same consumer splits duplicate copies across processes, silently depressing `total / unique` below the fire threshold — a quieter failure than a crash because nothing visibly breaks.
- **Never fix this with a dedup processor:** A Collector deduplication processor masks the misconfiguration, adds stateful memory pressure to the pipeline, and cannot deduplicate across independent Collector instances. The right remediation is always to remove the redundant export or fix leader election.

## References

1. Flajolet, P., Fusy, É., Gandouet, O. & Meunier, F. *HyperLogLog: the analysis of a near-optimal cardinality estimation algorithm.* DMTCS Proc. (AofA '07) AH, 127–146 (2007).
2. OpenTelemetry Specification. *OTLP Protocol and Semantic Conventions* (Resource Detection & Collector Receivers). CNCF (2026).
3. Go Runtime Authors. *SwissTable / Map Implementation and Memory Overhead in 64-bit Go.* Go Standard Library Runtime Notes (2025–2026).
