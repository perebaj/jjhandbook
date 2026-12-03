# Lab Reproduzível — Profiling Contínuo OTel (`v0.166.0`)

Este diretório preserva os artefatos da PoC validada em `kind` (2026-12-02) com:
- OCB `v0.166.0` compilando `otel-profiler` (`ebpf-profiler v0.0.202645` + `k8sobserver` + `receivercreator` + `pprofreceiver`).
- Aplicação Go de teste (`app/main.go`) gerando CPU, heap live, alocações contínuas, goroutines e contenção de mutex em `:6060/debug/pprof/`.
- Pipeline `profiles` OTLP/gRPC via `otel-collector-gateway` entregando para `grafana/otel-lgtm` (Pyroscope `v2.4.4`).

## Reprodução rápida em `kind`

```bash
# 1. Criar cluster isolado e namespaces
kind create cluster --name profiling-poc
kubectl --context kind-profiling-poc create namespace apps
kubectl --context kind-profiling-poc create namespace observability
kubectl --context kind-profiling-poc create namespace observability-node

# 2. Build das imagens locais
docker build -t otel-profiler:poc-0.166.0 ./profiler
docker build -t demo-go-service:poc ./app

# 3. Importar imagens no kind (Docker Desktop containerd-safe)
docker save --platform linux/arm64 demo-go-service:poc | docker exec -i profiling-poc-control-plane ctr --namespace=k8s.io images import -
docker save --platform linux/arm64 otel-profiler:poc-0.166.0 | docker exec -i profiling-poc-control-plane ctr --namespace=k8s.io images import -

# 4. Aplicar workloads (demo + otel-lgtm) e renderizar o Helm chart do Collector
kubectl --context kind-profiling-poc apply -f ./manifests/lgtm.yaml -f ./manifests/demo-app.yaml
```

> Nota: no Docker Desktop macOS, `kind` roda com PID namespace aninhado, fazendo o receiver `profiling` (eBPF) falhar no self-check de PID. No lab local de macOS, use apenas `receiver_creator/pprof` (incluindo `pprof/cpu`); em nodes Linux reais, habilite `profiling` (eBPF CPU) + `receiver_creator/pprof` (`heap` + `goroutine`).
