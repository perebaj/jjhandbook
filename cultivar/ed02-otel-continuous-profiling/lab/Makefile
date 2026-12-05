CLUSTER_NAME ?= profiling-poc
KUBE_CONTEXT ?= kind-$(CLUSTER_NAME)
ARCH ?= $(shell uname -m | sed -e 's/x86_64/amd64/' -e 's/aarch64/arm64/')
PLATFORM ?= linux/$(ARCH)

PROFILER_IMAGE ?= otel-profiler:poc-0.166.0
DEMO_IMAGE ?= demo-go-service:poc
OTEL_CHART_VERSION ?= 0.171.0

KUBECTL := kubectl --context $(KUBE_CONTEXT)

.PHONY: help up cluster build load deploy-workloads deploy-profiler status port-forward down clean

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

up: cluster build load deploy-workloads deploy-profiler ## Create cluster, build/load images, and deploy the full lab

cluster: ## Create the kind cluster and required namespaces
	kind create cluster --name $(CLUSTER_NAME)
	$(KUBECTL) create namespace apps --dry-run=client -o yaml | $(KUBECTL) apply -f -
	$(KUBECTL) create namespace observability --dry-run=client -o yaml | $(KUBECTL) apply -f -
	$(KUBECTL) create namespace observability-node --dry-run=client -o yaml | $(KUBECTL) apply -f -

build: ## Build local otel-profiler and demo-go-service images
	docker build --platform $(PLATFORM) -t $(PROFILER_IMAGE) ./profiler
	docker build --platform $(PLATFORM) -t $(DEMO_IMAGE) ./app

load: ## Import local images into the kind control-plane node
	docker save --platform $(PLATFORM) $(DEMO_IMAGE) | docker exec -i $(CLUSTER_NAME)-control-plane ctr --namespace=k8s.io images import -
	docker save --platform $(PLATFORM) $(PROFILER_IMAGE) | docker exec -i $(CLUSTER_NAME)-control-plane ctr --namespace=k8s.io images import -

deploy-workloads: ## Deploy otel-lgtm and the demo Go service
	$(KUBECTL) apply -f ./manifests/lgtm.yaml -f ./manifests/demo-app.yaml

deploy-profiler: ## Install or upgrade otel-profiler via the OpenTelemetry Helm chart
	helm repo add open-telemetry https://open-telemetry.github.io/opentelemetry-helm-charts 2>/dev/null || true
	helm repo update open-telemetry
	helm upgrade --install otel-profiler open-telemetry/opentelemetry-collector \
		--kube-context $(KUBE_CONTEXT) \
		--namespace observability-node \
		--version $(OTEL_CHART_VERSION) \
		-f ./manifests/collector-values.yaml

status: ## Show pod status across lab namespaces
	$(KUBECTL) get pods -n apps
	$(KUBECTL) get pods -n observability
	$(KUBECTL) get pods -n observability-node

port-forward: ## Port-forward Grafana (3000) and Pyroscope (4040) from otel-lgtm
	$(KUBECTL) -n observability port-forward svc/otel-lgtm 3000:3000 4040:4040

down: ## Delete the kind cluster
	kind delete cluster --name $(CLUSTER_NAME)

clean: down ## Alias for down
