#!/usr/bin/env bash
# Boots the image and checks that it serves, keeps its data, and stops cleanly.
# CONTAINER_IMAGE names the image. The default is the published latest tag.
# CONTAINER_ENGINE names the engine that holds the image. The default is podman,
# or docker when podman is missing.
set -euo pipefail

engine="${CONTAINER_ENGINE:-$(command -v podman || command -v docker)}"
image="${CONTAINER_IMAGE:-ghcr.io/abyrne55/picoshare-hardened:latest}"
container="picoshare-verify"
volume="picoshare-verify-data"
base="http://127.0.0.1:14001"
# Docker has no secret mounts for plain containers, so mount a file instead.
# The file is world-readable because the container runs as user 65532, which
# differs from the host user that owns the file.
secret_dir="$(mktemp -d)"
printf '%s' 'container check passphrase' >"$secret_dir/secret"
chmod 0644 "$secret_dir/secret"
cleanup() {
  "$engine" rm -f "$container" >/dev/null 2>&1 || true
  "$engine" volume rm -f "$volume" >/dev/null 2>&1 || true
  rm -rf "$secret_dir"
}
trap 'cleanup' EXIT

start() {
  "$engine" rm -f "$container" >/dev/null 2>&1 || true
  "$engine" run -d --name "$container" -p 127.0.0.1:14001:4001 \
    -v "$volume:/data" \
    -v "$secret_dir/secret:/run/secrets/picoshare-secret:ro" \
    -e PS_SHARED_SECRET_FILE=/run/secrets/picoshare-secret \
    "$@" "$image" >/dev/null
}

wait_for_health() {
  for _ in $(seq 1 20); do
    if [ "$(curl -fsS -m 5 "$base/healthz" 2>/dev/null)" = "OK" ]; then
      return 0
    fi
    sleep 3
  done
  echo "The image did not serve /healthz within a minute. Logs:" >&2
  "$engine" logs "$container" || true
  exit 1
}

status() { curl -sS -m 10 -o /dev/null -w "%{http_code}" "$base$1"; }

stop_cleanly() {
  "$engine" stop --time 5 "$container" >/dev/null
  exit_code="$("$engine" inspect --format '{{.State.ExitCode}}' "$container")"
  if [ "$exit_code" != "0" ]; then
    echo "Container did not stop on SIGTERM (exit $exit_code). Logs:" >&2
    "$engine" logs "$container" || true
    exit 1
  fi
  echo "Container stopped on SIGTERM (exit $exit_code)."
}

check_probe() {
  if ! "$engine" exec "$container" /usr/local/bin/healthcheck; then
    echo "The healthcheck binary failed against a healthy server." >&2
    exit 1
  fi
  if "$engine" exec -e PORT=1 "$container" /usr/local/bin/healthcheck 2>/dev/null; then
    echo "The healthcheck binary passed against a closed port." >&2
    exit 1
  fi
  if "$engine" exec "$container" /bin/sh -c true >/dev/null 2>&1; then
    echo "The image contains a working /bin/sh; it should have none." >&2
    exit 1
  fi
  echo "Healthcheck passed and failed as expected; the image has no shell."
}

start
wait_for_health
echo "Server answered /healthz."
check_probe
for path in / /login /favicon.ico; do
  if [ "$(status "$path")" != "200" ]; then
    echo "Expected $path to answer 200 (got $(status "$path")). Logs:" >&2
    "$engine" logs "$container" || true
    exit 1
  fi
done
echo "Server answered /, /login and a static file."
stop_cleanly

# A new container on the same volume must start, with a read-only root and no
# /tmp mount, because the server writes only under /data.
start --read-only
wait_for_health
check_probe
echo "Server restarted on the same volume with a read-only root."
stop_cleanly
