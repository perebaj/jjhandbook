# Article Design: Probabilistic Data Structures for Telemetry at Scale in Go

## 1. Intent, Audience & Editorial Voice

- **Audience:** Software, Go, and distributed-systems engineers who work with maps, sets, and SQL `COUNT(DISTINCT)` daily, have encountered names like *Bloom filter* or *HyperLogLog* in passing, and want an accessible, intellectually rigorous mental model of what broad problem each structure solves and how it behaves on real telemetry streams.
- **Connection to OllyGarden's narrative:** Where [*Your agents trust your telemetry. Should they?*](https://ollygarden.com/resources/blog/your-agents-trust-your-telemetry) examines *what* breaks when human engineers and automated agents trust flawed signals at face value, this piece examines the **computational physics of auditing those signals in flight**: how to inspect continuous OpenTelemetry streams in Go when exact bookkeeping would consume more memory than the systems being observed.
- **Editorial Style (*Pesquisa FAPESP* & *Nature* Feature / Review):**
  - **Narrative science journalism, not a tutorial listicle:** Each section unfolds as a chapter in a 53-year intellectual lineage (from 1970 core-memory constraints to 2023 streaming theory), naming the researchers, their institutions, and the specific conceptual bottleneck that forced each invention.
  - **Continuous, measured prose:** Ideas travel in cohesive paragraphs rather than bullet-point walls, developer slang, or marketing superlatives. Probability is explained through concrete physical intuitions (typesetting dictionaries, pigeonhole collisions, longest runs of coin flips, vote cancellation) before introducing equations.
  - **Captioned Boxes, Tables, and Figures:** Just as *Nature* Reviews and *Pesquisa FAPESP* separate narrative flow from technical apparatus, each ~25-line stdlib Go implementation and the comparison matrix sit in **numbered, captioned Boxes** (*Box 1*, *Table 1*). A reader can read the prose uninterrupted from start to finish, while an engineer can study or run each self-contained Go snippet independently.
  - **Empirical field reporting for OllyGarden's Go pipelines:** Production lessons are written in an observational, empirical register (*"When deployed against live OpenTelemetry streams, however, textbook assumptions meet skewed distributions..."*), connecting theory to concrete Go runtime mechanics (slice allocation under GC, 64-bit hash lane independence, 35-byte map entries, $3\sigma$ error margins).
- **Language:** English (matching `ollygarden.com/resources/blog`).

### Sample Opening Lead (Tone Calibration)

> In July 1970, Burton H. Bloom, then a computer scientist at the Computer Usage Company in Massachusetts, published a five-page paper on a mundane typesetting bottleneck: hyphenating half a million English words on machines whose fast core memory was measured in kilobytes. Roughly ninety percent of English words followed simple syllabic rules, while the remaining fifty thousand exceptions had to be fetched from slow magnetic disks. Storing an exact index of those exceptions in memory was impossible; querying the disk for every word brought the typesetter to a crawl. Bloom proposed abandoning a premise that computer science had treated as sacred — that a data structure must never be wrong — and introduced what he called *allowable errors*. Half a century later, the magnetic disks are gone, replaced by distributed applications emitting millions of OpenTelemetry spans, log records, and metric datapoints per second, yet the physical bargain Bloom struck governs how modern observability pipelines stay afloat.

---

## 2. Publishing & Naming Guardrails (Herbarium Contract)

Per [2026-09-16-insights-findings-catalog-design.md](file:///Users/jonathansilva/herbarium/docs/superpowers/specs/2026-09-16-insights-findings-catalog-design.md#L74-L115) and [catalog.mdx](file:///Users/jonathansilva/herbarium/src/docs/data/docs/en/insights/catalog.mdx):

1. **Zero internal codenames:** Internal service names stay out of the article. Every telemetry case study is named strictly by **what it detects**, matching Herbarium's public display names and linking deployed findings to `https://docs.ollygarden.com/docs/insights/catalog/<slug>/`.
2. **Deployed vs. general stream analyses:** Link deployed Herbarium catalog pages ([Orphaned Spans](https://docs.ollygarden.com/docs/insights/catalog/orphaned-spans/), [Stale Debug Log in Production](https://docs.ollygarden.com/docs/insights/catalog/stale-debug-log-in-production/), [Excessive Metric Datapoint Rate](https://docs.ollygarden.com/docs/insights/catalog/excessive-metric-datapoint-rate/), [Noisy Service (Internal Spans)](https://docs.ollygarden.com/docs/insights/catalog/noisy-service-internal-spans/), [Suspicious PII Leakage](https://docs.ollygarden.com/docs/insights/catalog/suspicious-pii-leakage/), [High-Cardinality Metric Attribute](https://docs.ollygarden.com/docs/insights/catalog/high-cardinality-metric-attribute/), [Log Storm](https://docs.ollygarden.com/docs/insights/catalog/log-storm/)). Describe duplicate-delivery ratios and HTTP access-log-to-metrics collapse as general streaming analyses without claiming unpublished catalog pages.
3. **No customer names or internal cluster traffic figures:** Express memory and throughput relationships strictly through explicit sizing formulas (for example, sizing six 5-minute buckets for a 40,000-span/s budget at `0.1%` false-positive probability yields ~120 MB).
4. **Constructive framing:** Present telemetry defects as routine consequences of distributed systems — forgotten incident flags, default SDK intervals, retry loops without backoff — rather than developer negligence.

---

## 3. Magazine Structure & Intellectual Arc

Each of the five core movements answers **one fundamental question about a stream**, bridges from the **original scientific paper** to a **captioned Go Box** (stdlib-only, runnable), and closes with **empirical observations from live OpenTelemetry detection** under a unifying engineering constraint: *probabilistic errors may suppress a borderline detection, never fabricate a false one*.

```mermaid
flowchart LR
    P1["1970 · Bloom (CUC)<br/>Allowable false positives"] --> Q1["Membership:<br/>Have I seen X before?"]
    P2["1982 · Misra & Gries (UT Austin / Cornell)<br/>2005 · Metwally et al. (UCSB)"] --> Q2["Heavy Hitters:<br/>Which Xs dominate?"]
    P3["2005 · Cormode & Muthukrishnan<br/>(DIMACS, Rutgers)"] --> Q3["Frequency:<br/>How often did X appear?"]
    P4["2007 · Flajolet et al.<br/>(INRIA Rocquencourt)"] --> Q4["Cardinality:<br/>How many distinct Xs?"]
    P5["2002 · Bar-Yossef et al. (BJKST)<br/>2022/23 · Chakraborty, Vinodchandran, Meel & Knuth"] --> Q5["Adaptive Sampling:<br/>Cardinality + attribution"]
```

### Section-by-Section Plan

1. **Lead & The Asymmetric Error Bargain**
   - From Bloom's 1970 hyphenation dictionary to continuous OpenTelemetry streams; why `map[string]struct{}` scales linearly with distinct keys ($O(N)$) and why observability auditors require **one-sided error** (missing an anomaly in one 5-minute window is recoverable because structural bugs repeat; fabricating a false finding erodes trust).
   - **Table 1 (Captioned):** *Five questions on unbounded streams — comparing question, structure, origin, space bound, error direction, and telemetry defect detected.*

2. **I. Membership (*"Have I seen this item before?"*) — The Bloom Filter (1970)**
   - **Research arc:** Burton H. Bloom (*Communications of the ACM*, 1970): replacing stored keys with $k$ bit positions in an $m$-bit array ($\approx -1.44 \log_2 \varepsilon$ bits per element — roughly 10 bits for 1% false positives regardless of whether the key is 16 bytes or 16 kilobytes), guaranteeing zero false negatives.
   - **Box 1:** Minimal bit-array Bloom filter in pure Go (`hash/maphash`).
   - **In OpenTelemetry streams:** Detecting **[Orphaned Spans](https://docs.ollygarden.com/docs/insights/catalog/orphaned-spans/)** (spans whose `parent_span_id` never arrived) without assembling traces in external storage, using a rotating ring of six 5-minute Bloom filters paired with a 5-minute delay ring queue — where a `0.1%` false positive merely forgives one missing parent in a thousand and never invents an orphan. Brief contrast with **[Stale Debug Log in Production](https://docs.ollygarden.com/docs/insights/catalog/stale-debug-log-in-production/)**, intersecting today's `DEBUG` log fingerprints with daily Bloom filters from 14+ days prior.

3. **II. Point Frequency (*"How many times has this item appeared?"*) — The Count-Min Sketch (2005)**
   - **Research arc:** Graham Cormode & S. Muthukrishnan at DIMACS, Rutgers University (*Journal of Algorithms*, 2005): why earlier stream summaries required $O(1/\varepsilon^2)$ space, and how a $d \times w$ counter matrix ($w = \lceil e/\varepsilon \rceil$, $d = \lceil \ln(1/\delta) \rceil$) turns hash collisions into a bounded one-sided overestimate eliminated by taking the row-wise minimum.
   - **Box 2:** Minimal Count-Min Sketch in pure Go.
   - **In OpenTelemetry streams:** Acting as a fixed-memory admission gate ahead of exact tracking for **[Excessive Metric Datapoint Rate](https://docs.ollygarden.com/docs/insights/catalog/excessive-metric-datapoint-rate/)** and **[Noisy Service (Internal Spans)](https://docs.ollygarden.com/docs/insights/catalog/noisy-service-internal-spans/)**, and driving lock-free adaptive sampling (`atomic.Uint64`) when scanning attributes for **[Suspicious PII Leakage](https://docs.ollygarden.com/docs/insights/catalog/suspicious-pii-leakage/)** — including the empirical trap of deriving four rows from a single 64-bit hash ($w^{-4} \to w^{-2}$ full-row collisions) and fixing it with four independent 32-bit hash lanes.

4. **III. Cardinality (*"How many distinct items passed through?"*) — HyperLogLog (2007)**
   - **Research arc:** Philippe Flajolet (INRIA Rocquencourt) with Éric Fusy, Olivier Gandouet, & Frédéric Meunier (*AofA*, 2007), building on Flajolet & Martin (1985): binary leading-zero streaks as coin flips, stochastic averaging across $m = 2^p$ registers, and why replacing the geometric mean with the **harmonic mean** ($m / \sum 2^{-R_j}$) damped extreme outliers without discarding registers to achieve $\text{RSE} \approx 1.04/\sqrt{m}$.
   - **Box 3:** Minimal leading-zero harmonic-mean estimator in pure Go (`math/bits.LeadingZeros64`).
   - **In OpenTelemetry streams:** Estimating series cardinality for **[High-Cardinality Metric Attribute](https://docs.ollygarden.com/docs/insights/catalog/high-cardinality-metric-attribute/)** and computing stream duplication/collapse ratios (`total / unique`). Highlights two production adaptations: converting HLL's symmetric error into a one-sided test via a **$3\sigma$ denominator margin** (`estimate * (1 + 3·RSE)`), amortizing 16,384-register scans adaptively, and pairing exact Go maps (~35 bytes/entry) below volume floors with HLL spill budgets.

5. **IV. Heavy Hitters (*"Which specific items dominate the stream?"*) — Misra-Gries (1982) & Space-Saving (2005)**
   - **Research arc:** Why sketches that discard keys cannot name offenders; how Jayadev Misra (UT Austin) and David Gries (Cornell University) generalized majority-vote cancellation to $k$ counters in 1982 (*Science of Computer Programming*, guaranteeing survival above $N/(k+1)$ with zero overcount); and how Ahmed Metwally, Divyakant Agrawal, & Amr El Abbadi at UC Santa Barbara (*ICDT*, 2005) inverted replacement into *Space-Saving* (zero undercount).
   - **Box 4:** Minimal Misra-Gries heavy-hitter table in pure Go.
   - **In OpenTelemetry streams:** Separating high-throughput service templates from genuine **[Log Storm](https://docs.ollygarden.com/docs/insights/catalog/log-storm/)** events (>100 identical messages/sec) when ~90% of log bodies appear only once — plus the Go garbage-collector finding where singleton eviction churn consumed 84% of CPU in slice allocations until bucket rings were recycled through a bounded free list.

6. **V. Adaptive Hash Halving (*"Can we estimate cardinality and name the culprit without up-front sketches?"*) — From BJKST (2002) to CVM (2022/2023)**
   - **Research arc:** Sourav Chakraborty (ISI Kolkata), N. V. Vinodchandran (Nebraska–Lincoln), & Kuldeep S. Meel (NUS) (*ESA*, 2022) and Donald E. Knuth's 2023 Stanford note christening **CVM**: adaptive buffer halving using elementary probability; paired with Gibbons & Tirthapura (2001) / Bar-Yossef et al. (**BJKST**, 2002) replacing random coin flips with **power-of-two hash bitmasks** (`fp & mask == 0`) so duplicate arrivals are naturally idempotent.
   - **Box 5:** Minimal hash-halving distinct estimator in pure Go.
   - **In OpenTelemetry streams:** Scaling **[High-Cardinality Metric Attribute](https://docs.ollygarden.com/docs/insights/catalog/high-cardinality-metric-attribute/)** across fleets where >99% of metrics are tiny: a `1-in-256` discovery mask allocates zero state for quiet metrics, tightens losslessly to `1-in-16` for rising candidates, coarsens above `4,096` samples, and supports **leave-one-out attribute collapse** to identify the exact label causing the explosion rather than merely the label with the highest standalone count.

7. **Coda — Three Structures in One Five-Minute Window, and When Plain Maps Win**
   - Show how evaluating whether HTTP access logs should collapse into metrics combines a **Bloom filter** (deduplicating retried records), **HyperLogLog** (estimating resulting metric series with a $3\sigma$ bound), and **Space-Saving** (naming the five busiest routes) inside one window struct — closing with the sober engineering rule that below a few thousand bounded keys, Go's built-in `map` remains unbeatable, and probabilistic structures earn their keep precisely where streams are unbounded and error direction is engineered on purpose.

8. **References (Academic Citation Block, *Nature* style)**
   - Numbered bibliography (`1. Bloom, B. H. Commun. ACM 13, 422–426 (1970)...` through Knuth 2023) at the foot of the article.

---

## 4. Deliverable Location & Validation

- **Drafting target (default unless overridden):** Standalone Markdown draft artifact first (with a companion runnable `go test` verification suite in scratch to prove every Box compiles and behaves as claimed), ready to copy into `ollygarden-com/content/blog/<slug>/index.md` once the prose is approved.
