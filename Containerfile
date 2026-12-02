# Build with: podman build -t picoshare .
FROM quay.io/hummingbird/go:1.27 AS build
USER 0
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH="${TARGETARCH:-$(go env GOARCH)}" \
    go build -trimpath -ldflags "-s -w" -o /out/picoshare ./cmd/picoshare
RUN mkdir -p /rootfs/data

# The probe must be statically linked because the runtime image has no libc.
# The plain rust image has no package manager, so build in the -builder variant
# and install the static glibc.
FROM quay.io/hummingbird/rust:1.100-builder AS healthcheck
USER 0
ARG TARGETARCH
RUN dnf install -y glibc-static && dnf clean all
WORKDIR /src
COPY healthcheck ./
RUN set -eu; \
    case "${TARGETARCH:-$(uname -m)}" in \
      amd64|x86_64) triple=x86_64-unknown-linux-gnu ;; \
      arm64|aarch64) triple=aarch64-unknown-linux-gnu ;; \
      *) echo "Unsupported architecture: ${TARGETARCH}" >&2; exit 1 ;; \
    esac; \
    export RUSTFLAGS="-C target-feature=+crt-static"; \
    cargo test  --release --locked --offline --target "${triple}"; \
    cargo build --release --locked --offline --target "${triple}"; \
    cp "target/${triple}/release/healthcheck" /healthcheck; \
    if readelf -lW /healthcheck | grep -q INTERP \
        || readelf -dW /healthcheck | grep -q NEEDED; then \
      echo "healthcheck is dynamically linked" >&2; exit 1; \
    fi

FROM quay.io/hummingbird/static:latest
COPY --from=build --chown=65532:0 /out/picoshare /usr/local/bin/picoshare
COPY --from=build --chown=65532:0 /rootfs/data /data
COPY --from=healthcheck --chown=0:0 --chmod=0755 /healthcheck /usr/local/bin/healthcheck
# There is no HEALTHCHECK instruction on purpose: Podman's default OCI format
# drops it. The Quadlet sets HealthCmd=/usr/local/bin/healthcheck instead.
ENV PORT=4001
WORKDIR /data
VOLUME /data
EXPOSE 4001
USER 65532
ENTRYPOINT ["/usr/local/bin/picoshare"]
CMD ["-db", "/data/store.db"]
