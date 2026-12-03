# Dossiê de Referências Primárias (História, SIGs e PRs)

Todas as URLs e números de PR abaixo foram verificados diretamente contra os repositórios upstream em 2026-12-02.

## 1. Linhagem Histórica (Papers & Referências Clássicas)

1. **Graham, S. L., Kessler, P. B. & McKusick, M. K.** *gprof: a Call Graph Execution Profiler.* Proceedings of the 1982 SIGPLAN Symposium on Compiler Construction (SIGPLAN Notices 17, 120–126, 1982).
2. **Ren, G., Tune, E., Moseley, T., Shi, Y., Rus, S. & Hundt, R.** *Google-Wide Profiling: A Continuous Profiling Infrastructure for Data Centers.* IEEE Micro 30(4), 65–79 (2010).
3. **Gregg, B.** *The Flame Graph.* Communications of the ACM 59(6), 48–57 (2016) (visualização originalmente proposta em 2011).
4. **Go Runtime & `pprof` format:** `github.com/google/pprof` (`proto/profile.proto`) e pacote padrão `net/http/pprof` / `runtime/pprof`.
5. **Cox, R.** *Profiling Go Programs.* The Go Blog (junho de 2011; atualizado em maio de 2013): `https://go.dev/blog/pprof` *(evidência oficial da integração do `pprof` do Google na biblioteca padrão Go)*.

## 2. OpenTelemetry Profiling SIG & Especificação Oficial

5. **OTEP 0212 — Profiling Vision:**
   `https://github.com/open-telemetry/oteps/blob/main/text/profiles/0212-profiling-vision.md`
6. **OTEP 0239 — Profiles Data Model:**
   `https://github.com/open-telemetry/oteps/blob/main/text/profiles/0239-profiles-data-model.md`
7. **OpenTelemetry Profiles Specification & Semantic Conventions:**
   - `https://github.com/open-telemetry/opentelemetry-specification/blob/main/specification/profiles/README.md`
   - `https://github.com/open-telemetry/opentelemetry-specification/blob/main/specification/profiles/data-format.md`
   - `https://github.com/open-telemetry/opentelemetry-specification/blob/main/specification/profiles/pprof.md`
   - `https://github.com/open-telemetry/opentelemetry-specification/blob/main/specification/profiles/mappings.md`
   - `https://github.com/open-telemetry/semantic-conventions/blob/main/docs/general/profiles.md` (*Profiles Attributes & Compatibility with pprof*)
   - `https://github.com/open-telemetry/opentelemetry-collector-contrib/blob/main/pkg/translator/pprof/pprof_to_profiles.go` (*`ConvertPprofToProfiles` — um `pprofile.Profile` por `SampleType`, preservando `PeriodType`*)
   - `https://github.com/open-telemetry/opentelemetry-proto/pull/610` (*`profiles: use single sample_type per Profile` — racional de processamento paralelo e direcionado com dicionário compartilhado*)
8. **OpenTelemetry eBPF Profiler — Design Docs:**
   - Memory & Allocation Profiling (`00003-memory-profiling`, acompanhado no PR `#1693`): `https://github.com/open-telemetry/opentelemetry-ebpf-profiler/tree/main/design-docs/00003-memory-profiling`
   - Off-CPU Profiling (`00001-off-cpu-profiling`): `https://github.com/open-telemetry/opentelemetry-ebpf-profiler/tree/main/design-docs/00001-off-cpu-profiling`
   - Custom Labels (`00002-custom-labels`): `https://github.com/open-telemetry/opentelemetry-ebpf-profiler/tree/main/design-docs/00002-custom-labels`
   - Collector API (`159-collector-api`): `https://github.com/open-telemetry/opentelemetry-ebpf-profiler/tree/main/design-docs/159-collector-api`

## 3. PRs Verificados — `open-telemetry/opentelemetry-collector-contrib`

### `receiver/pprofreceiver`
- **#38275** (2025-03-05) — `[receiver/pprof] New pprof receiver`
  `https://github.com/open-telemetry/opentelemetry-collector-contrib/pull/38275`
- **#45411** (2026-02-04) — `[pprofreceiver] add file scraper to read pprof files`
  `https://github.com/open-telemetry/opentelemetry-collector-contrib/pull/45411`
- **#46781** (2026-03-13) — `[receiver/pprof] support HTTP remote endpoint and self-scraping`
  `https://github.com/open-telemetry/opentelemetry-collector-contrib/pull/46781`
- **#46925** (2026-03-15) — `[receiver/pprof] promote to alpha`
  `https://github.com/open-telemetry/opentelemetry-collector-contrib/pull/46925`
- **#48451** (2026-05-18) — `[receiver/pprofreceiver] Implement push mode`
  `https://github.com/open-telemetry/opentelemetry-collector-contrib/pull/48451`
- **#49353** (2026-07-15) — `[receiver/pprof] set instrumentation scope name`
  `https://github.com/open-telemetry/opentelemetry-collector-contrib/pull/49353`
- **#52266** (2026-10-23) — `[receiver/pprof] Check HTTP status, close body and honor context in HTTP scraper` *(fix crítico do leak de `resp.Body` ausente na `v0.162.0`, presente na `v0.166.0`)*
  `https://github.com/open-telemetry/opentelemetry-collector-contrib/pull/52266`

### `receiver/receivercreator` & `extension/observer/k8sobserver`
- **#46978** (2026-04-02) — `[receiver/receivercreator] add support for profiles signal`
  `https://github.com/open-telemetry/opentelemetry-collector-contrib/pull/46978`
- **#43684** (2025-11-26) — `feat: include container name, container ID, and container image to port endpoint`
  `https://github.com/open-telemetry/opentelemetry-collector-contrib/pull/43684`

### Helm Chart & Collector Core
- **OpenTelemetry Helm Charts (`opentelemetry-collector` `v0.171.0`)** — `presets.profiling` injeta automaticamente `profiling` em `service.pipelines.profiles.receivers`:
  `https://github.com/open-telemetry/opentelemetry-helm-charts/tree/main/charts/opentelemetry-collector`
- **OpenTelemetry Collector Issue `#15121`** — `Support per-metric internal telemetry level configuration` (`service.telemetry.metrics.views` restrito a `level: detailed` na `v0.166.0`):
  `https://github.com/open-telemetry/opentelemetry-collector/issues/15121`

## 4. Contexto Relacionado (Blog OllyGarden)

- **Kröhling, J. P.** *How to Set Up OpenTelemetry Profiling on a Local Kubernetes Cluster.* OllyGarden Blog:
  `https://ollygarden.com/resources/blog/opentelemetry-profiling-on-a-local-kubernetes-cluster`
