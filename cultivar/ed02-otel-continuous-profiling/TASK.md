# Task: CULTIVAR Vol. 1, Ed. 02 — Profiling Contínuo 100% OpenTelemetry em Kubernetes

- **Formato de referência:** `CULTIVAR · Cadernos de Engenharia` (mesmo padrão editorial, tipografia LaTeX/PDF e rigor documental de `ed01` — ver `~/.gemini/antigravity-cli/brain/5b6c42af-55b8-4a1e-846e-fa658a4ced22/`).
- **Diretório do micro projeto:** `jjhandbook/cultivar/ed02-otel-continuous-profiling/`
- **Status:** `draft-ready` (artigo completo em PT redigido e compilado em LaTeX/PDF — 8 páginas, revisão final pendente antes de publicar/commitar).

## Escopo

- Escrever o artigo em prosa contínua de jornalismo científico/engenharia (*Pesquisa FAPESP* / *Nature Reviews*), ligando a linhagem histórica do profiling (1982–2026) ao 4º sinal do OpenTelemetry e à arquitetura combinada **`ebpf-profiler` + `k8s_observer` + `receiver_creator` + `pprofreceiver`** rodando sobre um único pipeline **OTLP Profiles**.
- Fundamentar cada decisão e limitação em fontes primárias: papers históricos, OTEPs (0212, 0239), especificação oficial da Profiling SIG, design docs do `opentelemetry-ebpf-profiler` e PRs reais do `opentelemetry-collector-contrib`.
- Manter cada Box de configuração/código ancorado no laboratório reproduzível em `lab/`.
- Documentar honestamente as limitações conhecidas do pipeline atual (estabilidade `alpha`, schema drift entre versões, colisão `mutex`/`block` em `contentions:*`, IPv6 `joinHostPort`, `default-deny` NetworkPolicy, OTLP/gRPC obrigatório no Grafana Cloud Profiles, PID namespace aninhado no `kind`/macOS, e o fix `resp.Body.Close()` do PR `#52266`).

## Checklist

- [x] Validar arquitetura end-to-end localmente em `kind` com os YAMLs de produção (`lab/`).
- [x] Coletar e verificar referências primárias (OTEPs, Profiling SIG specs, design docs eBPF e PRs do `opentelemetry-collector-contrib`) em `references.md`.
- [x] Definir desenho editorial, guardrails e estrutura de seções/Boxes em `design.md`.
- [x] Aprofundar leitura de 3 documentos primários antes de redigir:
  - `open-telemetry/opentelemetry-specification/specification/profiles/pprof.md` + `semantic-conventions/docs/general/profiles.md` + `pkg/translator/pprof/pprof_to_profiles.go` (mapeamento `pprof` → `pprofile` e por que `mutex`/`block` colidem).
  - `open-telemetry/opentelemetry-ebpf-profiler/design-docs/00003-memory-profiling/README.md` (limitações atuais do eBPF para memória/alocações).
  - PRs `#46781`, `#46978`, `#52266` no `opentelemetry-collector-contrib` (decisões de design e trade-offs registrados nas reviews).
- [x] Redigir versão completa em Português (`artigo-profiling-otel-pt.md`) seguindo `design.md` (incluindo lições verificadas de rollout em cluster `v0.166.0`).
- [x] Compilar versão LaTeX + PDF (`artigo-profiling-otel-pt.tex` / `.pdf`) reaproveitando o template visual do Vol. 1, Ed. 01 (`tectonic`, 8 páginas sem erros nem *overflows*).
- [x] Adaptar versão em Inglês (`article-profiling-otel-en.md` / `.tex` / `.pdf`, 8 páginas).

## Arquivos deste micro projeto

- `TASK.md` — este checklist.
- `design.md` — desenho editorial, voz, guardrails, arco narrativo e plano de seções/Boxes.
- `references.md` — bibliografia histórica, documentos oficiais das SIGs e PRs verificados.
- `artigo-profiling-otel-pt.md` — artigo completo em Markdown (*CULTIVAR Vol. 1, Ed. 02*).
- `artigo-profiling-otel-pt.tex` / `artigo-profiling-otel-pt.pdf` — versão editorial LaTeX/PDF em Português (duas colunas).
- `article-profiling-otel-en.md` — artigo completo em Markdown em Inglês (*CULTIVAR Vol. 1, Issue 02*).
- `article-profiling-otel-en.tex` / `article-profiling-otel-en.pdf` — versão editorial LaTeX/PDF em Inglês (8 páginas, duas colunas).
- `lab/` — laboratório reproduzível (OCB `manifest.yaml`, `Dockerfile`, app Go de teste e overrides baseados nos HelmReleases de produção).
