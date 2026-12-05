FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder
WORKDIR /build
COPY manifest.yaml .

ARG OCB_VERSION=0.166.0
ARG OCB_SHA256_AMD64=3f36e7dd204fd2c541cf1ef67babbb75d40a7bb8236223596717d0a9bcf364b8
ARG OCB_SHA256_ARM64=d0744004b9799bb797b23ef14e4d112e375892e994f72f7f67a2b5b998969362
ARG BUILDARCH
ARG TARGETOS
ARG TARGETARCH
RUN case "$BUILDARCH" in \
      amd64) OCB_SHA256="$OCB_SHA256_AMD64" ;; \
      arm64) OCB_SHA256="$OCB_SHA256_ARM64" ;; \
      *) echo "Unsupported builder architecture: $BUILDARCH" >&2; exit 1 ;; \
    esac && \
    wget -qO /usr/bin/ocb \
    "https://github.com/open-telemetry/opentelemetry-collector-releases/releases/download/cmd%2Fbuilder%2Fv${OCB_VERSION}/ocb_${OCB_VERSION}_linux_${BUILDARCH}" && \
    echo "${OCB_SHA256}  /usr/bin/ocb" | sha256sum -c - && \
    chmod +x /usr/bin/ocb

ENV CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH
RUN ocb --config=manifest.yaml

FROM alpine:3.24.2

LABEL org.opencontainers.image.title="otel-profiler"

ARG USER_UID=10001
USER ${USER_UID}

COPY --from=builder /build/_build/otel-profiler /otel-profiler

ENTRYPOINT ["/otel-profiler"]
CMD ["--config", "/etc/otel-profiler/config.yaml"]
