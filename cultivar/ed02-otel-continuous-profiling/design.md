# Desenho Editorial: Profiling Contínuo 100% OpenTelemetry em Kubernetes

**Série:** `CULTIVAR · Cadernos de Engenharia` — *Vol. 1, Edição 02*
**Referência de formato:** Mesmo padrão editorial, voz e rigor de `Vol. 1, Edição 01` (`blog-probabilistic-telemetry-design.md` / `artigo-estruturas-probabilisticas-pt.md`).

---

## 1. Intenção, Público e Voz Editorial

- **Público:** Engenheiros de software, Go, plataformas e SRE/observabilidade que já operam métricas, logs e traces em OpenTelemetry e querem entender — com rigor técnico e histórico — por que o quarto sinal (*profiles*) demorou tanto a existir, onde o profiling via eBPF para hoje, e como fechar o ciclo (CPU + heap + alocações + goroutines) usando exclusivamente componentes open-source do OpenTelemetry Collector.
- **Conexão narrativa:** Continuação natural de [*How to Set Up OpenTelemetry Profiling on a Local Kubernetes Cluster*](https://ollygarden.com/resources/blog/opentelemetry-profiling-on-a-local-kubernetes-cluster) (que resolve CPU via eBPF com zero instrumentação). A pergunta central aqui é: *como obter perfis de memória, alocações e goroutines continuamente em dezenas de serviços Go em produção sem abandonar o ecossistema aberto de OpenTelemetry por agentes proprietários ou scrapers paralelos?*
- **Estilo editorial (*Pesquisa FAPESP* & *Nature Reviews*):**
  - **Jornalismo científico-técnico em prosa contínua:** Nada de lista seca de YAML nem tom promocional. Cada bloco técnico nasce de uma restrição física ou arquitetural concreta — do overhead de instrumentação do `gprof` em 1982 às limitações de *unwinding* e alocação no eBPF atual.
  - **Boxes e Tabelas numerados:** Toda configuração (OCB `manifest.yaml`, `k8s_observer` + `receiver_creator`, `pprofreceiver`, pipeline `profiles` no gateway) e matriz comparativa vive em *Boxes* e *Tabelas* legendados, derivados diretamente do laboratório testado em `lab/`.
  - **Honestidade empírica sobre limites:** O sinal `profiles` ainda é `alpha`. Em vez de esconder arestas, uma seção dedicada documenta as limitações verificadas em código, PRs upstream e testes reais de cluster.
- **Idioma:** Português primeiro (`CULTIVAR` — `.md`, `.tex`, `.pdf`); adaptação posterior em Inglês opcional.

---

## 2. Guardrails de Publicação

1. **Zero nomes internos de serviços ou clientes:** Nenhum codinome interno de serviço, cluster privado, conta AWS ou organização de cliente. Usar exemplos genéricos (`go-worker`, `metrics-processor`, etc.).
2. **Nenhuma credencial ou endpoint privado:** Apenas placeholders ou endpoints locais (`otel-lgtm`, `localhost:4317`).
3. **Apenas fatos e referências verificados:** Toda afirmação sobre comportamento do Collector, schema OTLP ou Pyroscope deve citar o documento da SIG, PR upstream ou experimento em `lab/`.
4. **Distinção clara entre camadas:** Separar explicitamente coleta/transporte (100% OpenTelemetry / OTLP Profiles) de armazenamento/visualização (Pyroscope open-source / qualquer backend compatível com OTLP Profiles).

---

## 3. Arco Histórico e Estrutura por Seções

```mermaid
flowchart LR
    H1["1982 · gprof (UC Berkeley)<br/>Instrumentação vs. overhead"] --> H2["2010 · GWP (Google) & pprof<br/>Amostragem contínua em prod"]
    H2 --> H3["2011–2016 · Flame Graphs & eBPF<br/>Do runtime para o kernel"]
    H3 --> H4["2023–2026 · OTel Profiling SIG<br/>OTEP 0212/0239 & pprofile"]
    H4 --> H5["Arquitetura Híbrida OTel<br/>eBPF (CPU) + pprofreceiver (Mem/Goroutines)"]
```

### Plano de Seções

1. **Lead — O quarto pilar que faltava (e a fronteira entre kernel e runtime)**
   - Por que traces apontam *qual* requisição ficou lenta e métricas mostram *que* a CPU/RAM subiu, mas só profiles apontam a linha de código.
   - O dilema moderno em clusters Kubernetes com dezenas de serviços Go: o eBPF resolve CPU sem tocar no binário, mas não enxerga o alocador interno e as goroutines do runtime Go com o mesmo custo/maturidade.
   - **Tabela 1:** *Quatro abordagens de profiling contínuo em Kubernetes (SDK push, Alloy/Pyroscope scrape, eBPF puro, e OTel Collector híbrido eBPF + `pprofreceiver`)* — comparando sinais suportados, overhead, lock-in e maturidade.

2. **I. 1982–2010 — Do `gprof` ao Google-Wide Profiling: a matemática do baixo overhead**
   - Graham, Kessler & McKusick (UC Berkeley, *PLDI* 1982): contagem exata de chamadas inserindo ganchos em compilação e o efeito observador.
   - Ren et al. (Google, *IEEE Micro* 2010): *Google-Wide Profiling (GWP)* provando que amostragem estatística contínua (<1% overhead) em toda a frota encontra gargalos invisíveis em benchmarks sintéticos; o legado do formato `pprof` no runtime Go (`net/http/pprof`).

3. **II. 2011–2023 — Flame Graphs, eBPF e o salto para fora do processo**
   - Brendan Gregg e a visualização hierárquica de pilhas; amostragem no kernel Linux via `perf_event` + eBPF + leitura de `.gopclntab` sem recompilação nem símbolos de debug externos.
   - A doação do agente da Elastic para o OpenTelemetry (`opentelemetry-ebpf-profiler`) e a formalização do 4º sinal pela **Profiling SIG** (OTEP 0212 e OTEP 0239 / `pprofile`).
   - Por que memória em eBPF é fundamentalmente mais difícil que CPU: análise do *design doc `00003-memory-profiling`* (USDT/uprobes + rate limiting em loop fechado) vs. o que o runtime Go já mantém pronto em memória para `/debug/pprof/heap` (`inuse_space`, `inuse_objects`, `alloc_space`, `alloc_objects`).

4. **III. Fechando o ciclo 100% em OpenTelemetry: `k8s_observer` + `receiver_creator` + `pprofreceiver`**
   - A evolução recente no `opentelemetry-collector-contrib`: do PR inicial do `pprofreceiver` (`#38275`) ao modo `remote` (`#46781`), promoção a `alpha` (`#46925`), suporte ao sinal `profiles` no `receivercreator` (`#46978`) e o fix de ciclo de vida HTTP (`#52266`).
   - Como um único DaemonSet por node (`otel-profiler` via OCB) combina `profiling` (eBPF CPU) + `receiver_creator/pprof` (`heap` + `goroutine`), com `k8s_observer` limitado ao node local (`node: ${env:K8S_NODE_NAME}`) e injeção automática de `service.name` + `k8s.*` via `enhancingConsumer.ConsumeProfiles`.
   - **Box 1:** Manifesto OCB (`manifest.yaml`) mínimo combinando `ebpf-profiler`, `k8sobserver`, `receivercreator` e `pprofreceiver`.
   - **Box 2:** Pipeline do agente (`k8s_observer` + `receiver_creator` + `pprof/heap` + `pprof/goroutine` + `k8s_attributes` + `filter`).
   - **Box 3:** Pipeline `profiles` no Gateway OTel (`otlp` gRPC → `memory_limiter` → backend OTLP Profiles).

5. **IV. Relatório de campo — Seis limitações reais que encontramos nesse pipeline**
   - **1. Estabilidade `alpha` e deriva de schema OTLP:** `--feature-gates=service.profilesSupport` obrigatório e necessidade de alinhar versões entre agente e gateway (formato `pprofile` ainda muda entre minor releases).
   - **2. Maturidade de código recente:** `pprofreceiver` até `v0.162.0` não fechava `resp.Body` nem validava `StatusCode` — corrigido apenas no PR `#52266` (disponível na `v0.166.0`).
   - **3. Colisão de `mutex` e `block` no mapeamento `pprof` → OTLP → Pyroscope:** Ambos compartilham `sampleType`/`periodType` (`contentions`/`delay`), colapsando em `contentions:*` no backend; e a diferença de nomes (`space:*`, `goroutine:*`, `cpu:*` vs `memory:*`, `process_cpu:*`) que evita colisão com o `ebpf-profiler`.
   - **4. Clusters Kubernetes IPv6-only:** Go 1.27 rejeita endereços IPv6 sem colchetes; uso obrigatório de `` `joinHostPort(endpoint, 6060)` `` no `receiver_creator`.
   - **5. Fronteiras de rede e isolamento:** `default-deny-ingress` exige `NetworkPolicy` explícita na porta `6060`, serviços não podem bindar `127.0.0.1:6060`, e no `kind`/macOS o PID namespace aninhado impede o `ebpf-profiler` local (onde `pprof/cpu` serve de fallback de desenvolvimento).
   - **6. Transporte no backend:** OTLP/gRPC vs. OTLP/HTTP (Grafana Cloud Profiles rejeita atributos inteiros como `process.pid` via HTTP 400).
   - **Tabela 2:** *Resumo das limitações conhecidas, causa raiz (SIG/PR/kernel) e mitigação prática.*

6. **Coda — O valor de manter a coleta aberta**
   - Separar coleta aberta (OTel + OTLP Profiles) de backend (Pyroscope OSS, Parca, Grafana Cloud) como aposta estrutural de longo prazo — e quando ainda faz sentido esperar o `profiles` chegar a `beta` antes de aposentar alternativas em ambientes ultracríticos.

7. **Referências (Estilo bibliografia numerada *Nature*)**
   - Ver `references.md`.
