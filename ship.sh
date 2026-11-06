#!/bin/bash
# Build the core image on THIS machine (no GitHub Actions needed) and get it onto the VPS.
# Needs Docker running locally (Docker Desktop on Windows: run from Git Bash or WSL).
#
# 1) Copy the image straight to the VPS over SSH, then deploy it there:
#      bash ship.sh --ssh root@180.93.122.142
#      bash ship.sh --ssh root@180.93.122.142 --port 2222 --dir /root/utc-datn/be/UTC-BillionMail
#      bash ship.sh --ssh root@180.93.122.142 -- --tz Asia/Ho_Chi_Minh   # args after -- go to deploy.sh
#
# 2) Push to a registry (Docker Hub, GHCR...), then on the VPS: sudo bash deploy.sh --image <printed name>
#      docker login                     # once
#      bash ship.sh --push docker.io/<user>/billionmail-core
#
# Options: --no-cache (full rebuild), --no-deploy (only copy the image, do not restart anything)
set -euo pipefail

cd "$(dirname "$(readlink -f "$0")")"

SSH_TARGET=""
SSH_PORT=22
REMOTE_DIR=/root/utc-datn/be/UTC-BillionMail
PUSH_REPO=""
NO_CACHE=""
DO_DEPLOY=1
DEPLOY_ARGS=()
IMAGE_REPO=billionmail-core-local

info() { echo -e "\033[36m==> $*\033[0m"; }
ok() { echo -e "\033[32m[OK] $*\033[0m"; }
die() { echo -e "\033[31m[X] $*\033[0m" >&2; exit 1; }

while [ $# -gt 0 ]; do
    case "$1" in
        --ssh) SSH_TARGET="${2:?--ssh needs user@host}"; shift 2 ;;
        --port) SSH_PORT="${2:?--port needs a value}"; shift 2 ;;
        --dir) REMOTE_DIR="${2:?--dir needs a value}"; shift 2 ;;
        --push) PUSH_REPO="${2:?--push needs a repository, e.g. docker.io/user/billionmail-core}"; shift 2 ;;
        --no-cache) NO_CACHE="--no-cache"; shift ;;
        --no-deploy) DO_DEPLOY=0; shift ;;
        --) shift; DEPLOY_ARGS=("$@"); break ;;
        -h|--help) sed -n '2,15p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
        *) die "Unknown option: $1 (see --help)" ;;
    esac
done

[ -n "$SSH_TARGET" ] || [ -n "$PUSH_REPO" ] || die "Choose --ssh user@host or --push <repository> (see --help)"
command -v docker >/dev/null || die "docker is not installed"
docker info >/dev/null 2>&1 || die "Docker is not running. Start Docker Desktop and try again"

REV="$(git rev-parse --short HEAD 2>/dev/null || date +%Y%m%d%H%M%S)"
if [ -n "$(git status --porcelain --untracked-files=no 2>/dev/null)" ]; then
    REV="${REV}-dirty$(date +%H%M%S)"
    echo -e "\033[33m[!] Uncommitted changes are included in this build (tag ${REV})\033[0m"
fi
LOCAL_IMAGE="${IMAGE_REPO}:${REV}"

# ---------- build (always amd64, the VPS architecture) ----------
info "Building ${LOCAL_IMAGE} for linux/amd64"
DOCKER_BUILDKIT=1 docker build $NO_CACHE --platform linux/amd64 \
    -f Dockerfiles/core/Dockerfile -t "$LOCAL_IMAGE" .
ok "Built ${LOCAL_IMAGE} ($(docker image inspect -f '{{.Size}}' "$LOCAL_IMAGE" | awk '{printf "%.0fMB", $1/1024/1024}'))"

# ---------- push to a registry ----------
if [ -n "$PUSH_REPO" ]; then
    REMOTE_IMAGE="${PUSH_REPO}:${REV}"
    docker tag "$LOCAL_IMAGE" "$REMOTE_IMAGE"
    docker tag "$LOCAL_IMAGE" "${PUSH_REPO}:latest"
    info "Pushing ${REMOTE_IMAGE}"
    docker push "$REMOTE_IMAGE" || die "Push failed, run: docker login (for GHCR: docker login ghcr.io)"
    docker push "${PUSH_REPO}:latest"
    ok "Pushed ${REMOTE_IMAGE}"
    if [ -z "$SSH_TARGET" ]; then
        echo
        echo "On the VPS run:"
        echo "   cd ${REMOTE_DIR} && git pull && sudo bash deploy.sh --image ${REMOTE_IMAGE}"
        exit 0
    fi
fi

# ---------- copy over SSH ----------
SSH_OPTS=(-p "$SSH_PORT" -o ServerAliveInterval=30)
SSH=(ssh "${SSH_OPTS[@]}" "$SSH_TARGET")
info "Checking SSH ${SSH_TARGET}:${SSH_PORT}"
"${SSH[@]}" "test -f '${REMOTE_DIR}/docker-compose.yml'" \
    || die "Cannot reach ${SSH_TARGET} or ${REMOTE_DIR}/docker-compose.yml does not exist (use --dir)"

if [ -n "$PUSH_REPO" ]; then
    DEPLOY_IMAGE="${PUSH_REPO}:${REV}"
else
    DEPLOY_IMAGE="$LOCAL_IMAGE"
    info "Copying image to the VPS (compressed, may take a few minutes)"
    docker save "$LOCAL_IMAGE" | gzip -1 | "${SSH[@]}" "gunzip | docker load"
    ok "Image loaded on the VPS"
fi

# Send the latest deploy.sh too, so the VPS can deploy even before git pull works there
"${SSH[@]}" "cd '${REMOTE_DIR}' && cat > deploy.sh.new && { cmp -s deploy.sh.new deploy.sh && rm -f deploy.sh.new || mv deploy.sh.new deploy.sh; }" < deploy.sh

if [ "$DO_DEPLOY" = "0" ]; then
    echo
    echo "Image is on the VPS. To switch to it:"
    echo "   cd ${REMOTE_DIR} && sudo bash deploy.sh --image ${DEPLOY_IMAGE}"
    exit 0
fi

info "Deploying ${DEPLOY_IMAGE} on the VPS"
REMOTE_CMD="cd '${REMOTE_DIR}' && bash deploy.sh --image '${DEPLOY_IMAGE}'"
for a in "${DEPLOY_ARGS[@]}"; do REMOTE_CMD+=" '${a}'"; done
# sudo only when the SSH user is not root (-t lets sudo ask for the password)
ssh "${SSH_OPTS[@]}" -t "$SSH_TARGET" "if [ \$(id -u) -eq 0 ]; then ${REMOTE_CMD}; else sudo bash -c \"${REMOTE_CMD}\"; fi"
ok "Done"
