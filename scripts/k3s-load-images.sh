#!/usr/bin/env bash
# Build Observr Docker images locally and import them into a local k3s node.
set -euo pipefail

TAG="${TAG:-latest}"
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

SUDO=""
if [ "$(id -u)" -ne 0 ] && command -v sudo >/dev/null 2>&1; then
    SUDO="sudo"
fi

if ! command -v docker >/dev/null 2>&1; then
    echo "ERROR: docker is required to build images." >&2
    exit 1
fi

if ! $SUDO k3s ctr version >/dev/null 2>&1; then
    echo "ERROR: k3s ctr is not accessible. Run on your k3s node or with sudo." >&2
    exit 1
fi

build_and_import() {
    local image="observr/$1:${TAG}"
    local context="$2"
    local dockerfile="$3"

    echo "[k3s-images] Building ${image}..."
    docker build -t "${image}" -f "${dockerfile}" "${context}"

    echo "[k3s-images] Importing ${image} into k3s containerd..."
    docker save "${image}" | $SUDO k3s ctr images import -
}

build_and_import "ingestion-service" "./backend" "./backend/ingestion-service/Dockerfile"
build_and_import "worker-service"    "./backend" "./backend/worker-service/Dockerfile"
build_and_import "query-service"     "."         "./backend/query-service/Dockerfile"
build_and_import "alert-service"     "./backend" "./backend/alert-service/Dockerfile"
build_and_import "frontend"          "./frontend" "./frontend/Dockerfile"

echo "[k3s-images] All Observr images built and imported into k3s (tag: ${TAG})."
