# Reproducible Lab — 100% OpenTelemetry Continuous Profiling (`v0.166.0`)

This directory contains the reproducible PoC artifacts validated on `kind` (2026-12-02) with:

- **OCB `v0.166.0`** building `otel-profiler` (`ebpf-profiler v0.0.202645` + `k8sobserver` + `receivercreator` + `pprofreceiver`).
- **Demo Go service (`app/main.go`)** generating CPU load, live heap retention, continuous allocations, goroutines, and mutex contention on `:6060/debug/pprof/`.
- **OTLP/gRPC `profiles` pipeline** shipping profiles via `otel-collector-gateway` to `grafana/otel-lgtm` (Pyroscope `v2.4.4`).

## Prerequisites

- `docker`
- `kind`
- `kubectl`
- `helm`

## Quick Start

Run `make` (or `make help`) to list all available targets, or spin up the full lab in one command:

```bash
make up
```

Or run each step individually:

```bash
make cluster           # Create the kind cluster and namespaces
make build             # Build otel-profiler and demo-go-service images
make load              # Import local images into the kind node (containerd-safe)
make deploy-workloads  # Apply otel-lgtm and go-worker-demo manifests
make deploy-profiler   # Install otel-profiler via Helm (v0.171.0)
```

Check pod status and open Grafana (`http://localhost:3000`) / Pyroscope (`http://localhost:4040`):

```bash
make status
make port-forward
```

Tear down the cluster when done:

```bash
make down
```

## Notes

- **macOS Docker Desktop (`kind`):** `kind` runs inside a nested PID namespace on macOS, which causes the `profiling` (eBPF) receiver to fail its startup PID self-check. For local macOS testing, remove `profiling` from `manifests/collector-values.yaml` (and disable `presets.profiling.enabled`) and add a `pprof/cpu` sub-receiver under `receiver_creator/pprof`. On real Linux nodes, keep `profiling` (eBPF CPU) + `receiver_creator/pprof` (`heap` + `goroutine`).
- **Gateway vs. direct LGTM:** `manifests/collector-values.yaml` preserves the two-tier reference endpoint (`otel-collector-gateway.observability.svc.cluster.local:4317`). To send directly to `otel-lgtm` in a single-tier local test, point `exporters.otlp_grpc/gateway.endpoint` to `otel-lgtm.observability.svc.cluster.local:4317`.
