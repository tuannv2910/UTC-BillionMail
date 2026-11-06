#!/bin/bash
# Pull the latest code, build the core image from source and restart BillionMail on the VPS.
#
#   sudo bash deploy.sh                       # pull main, backup DB, build, restart core
#   sudo bash deploy.sh --tz Asia/Ho_Chi_Minh # also set the timezone (restarts every container)
#   sudo bash deploy.sh --branch dev          # deploy another branch
#   sudo bash deploy.sh --no-pull             # rebuild the code already on disk
#   sudo bash deploy.sh --no-cache            # rebuild without the docker layer cache
#   sudo bash deploy.sh --skip-backup         # skip the PostgreSQL dump
#   sudo bash deploy.sh --rollback            # go back to the image used before the last deploy
#   sudo bash deploy.sh --image user/billionmail-core:abc123
#                                             # skip the build, use an image built elsewhere
#                                             # (pulled from a registry, or already loaded by ship.sh)
#
# Run it from the BillionMail directory (the one with docker-compose.yml and .env).
set -euo pipefail

cd "$(dirname "$(readlink -f "$0")")"

BRANCH=main
DO_PULL=1
DO_BACKUP=1
NO_CACHE=""
NEW_TZ=""
ROLLBACK=0
PREBUILT_IMAGE=""
IMAGE_REPO=billionmail-core-local
KEEP_IMAGES=3
KEEP_BACKUPS=5
BACKUP_DIR=./backup
CORE_SERVICE=core-billionmail
PGSQL_CONTAINER=billionmail-pgsql-billionmail-1

info() { echo -e "\033[36m==> $*\033[0m"; }
ok() { echo -e "\033[32m[OK] $*\033[0m"; }
warn() { echo -e "\033[33m[!] $*\033[0m"; }
die() { echo -e "\033[31m[X] $*\033[0m" >&2; exit 1; }

while [ $# -gt 0 ]; do
    case "$1" in
        --branch) BRANCH="${2:?--branch needs a value}"; shift 2 ;;
        --no-pull) DO_PULL=0; shift ;;
        --skip-backup) DO_BACKUP=0; shift ;;
        --no-cache) NO_CACHE="--no-cache"; shift ;;
        --tz) NEW_TZ="${2:?--tz needs a value, e.g. Asia/Ho_Chi_Minh}"; shift 2 ;;
        --rollback) ROLLBACK=1; shift ;;
        --image) PREBUILT_IMAGE="${2:?--image needs a value}"; shift 2 ;;
        -h|--help) sed -n '2,15p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
        *) die "Unknown option: $1 (see --help)" ;;
    esac
done

# ---------- checks ----------
[ "$(id -u)" = "0" ] || die "Run as root: sudo bash $0 $*"
[ -f docker-compose.yml ] || die "docker-compose.yml not found, run this script inside the BillionMail directory"
[ -s .env ] || die ".env not found, install BillionMail first (install.sh)"
command -v docker >/dev/null || die "docker is not installed"
if docker compose version >/dev/null 2>&1; then
    DC="docker compose"
elif command -v docker-compose >/dev/null; then
    DC="docker-compose"
else
    die "docker compose is not installed"
fi

env_get() { grep -E "^$1=" .env | tail -n1 | cut -d= -f2- | tr -d '"'"'" || true; }
env_set() {
    if grep -qE "^$1=" .env; then
        sed -i "s|^$1=.*|$1=$2|" .env
    else
        echo "$1=$2" >> .env
    fi
}

HTTPS_PORT="$(env_get HTTPS_PORT)"; HTTPS_PORT="${HTTPS_PORT:-443}"
PREV_IMAGE="$(env_get CORE_IMAGE)"
if [ -z "$PREV_IMAGE" ]; then
    # First deploy: remember the image the running core container uses so we can roll back to it
    PREV_IMAGE="$(docker inspect -f '{{.Config.Image}}' billionmail-core-billionmail-1 2>/dev/null || true)"
fi

wait_healthy() {
    info "Waiting for the panel on https://127.0.0.1:${HTTPS_PORT} ..."
    for _ in $(seq 1 60); do
        code="$(curl -sk -o /dev/null -w '%{http_code}' "https://127.0.0.1:${HTTPS_PORT}/" || true)"
        if [ -n "$code" ] && [ "$code" != "000" ] && [ "$code" -lt 500 ]; then
            ok "Panel answers with HTTP ${code}"
            return 0
        fi
        sleep 3
    done
    return 1
}

# ---------- rollback ----------
if [ "$ROLLBACK" = "1" ]; then
    LAST="$(env_get CORE_IMAGE_PREVIOUS)"
    [ -n "$LAST" ] || die "No previous image recorded in .env (CORE_IMAGE_PREVIOUS)"
    docker image inspect "$LAST" >/dev/null 2>&1 || die "Image $LAST no longer exists"
    info "Rolling back core to $LAST"
    env_set CORE_IMAGE_PREVIOUS "$PREV_IMAGE"
    env_set CORE_IMAGE "$LAST"
    $DC up -d --no-deps "$CORE_SERVICE"
    wait_healthy || die "Panel did not come up, check: $DC logs --tail=200 $CORE_SERVICE"
    ok "Rolled back to $LAST"
    exit 0
fi

# ---------- low memory guard (the frontend build needs ~2GB) ----------
MEM_MB="$(free -m | awk '/^Mem:/{print $2}')"
SWAP_MB="$(free -m | awk '/^Swap:/{print $2}')"
if [ -z "$PREBUILT_IMAGE" ] && [ "$((MEM_MB + SWAP_MB))" -lt 3000 ]; then
    warn "RAM + swap = $((MEM_MB + SWAP_MB))MB, the build may be killed (OOM). Creating a 2GB swap file /swapfile-build"
    if [ ! -f /swapfile-build ]; then
        fallocate -l 2G /swapfile-build || dd if=/dev/zero of=/swapfile-build bs=1M count=2048
        chmod 600 /swapfile-build
        mkswap /swapfile-build >/dev/null
    fi
    swapon /swapfile-build 2>/dev/null || true
fi

# ---------- pull code ----------
if [ "$DO_PULL" = "1" ]; then
    command -v git >/dev/null || die "git is not installed"
    [ -d .git ] || die "This directory is not a git checkout, use --no-pull"
    if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
        warn "Local changes on the VPS:"
        git status --short --untracked-files=no
        STASH_NAME="deploy-$(date +%Y%m%d-%H%M%S)"
        git stash push -m "$STASH_NAME" >/dev/null
        STASHED=1
    fi
    info "Pulling origin/${BRANCH}"
    if git fetch origin "$BRANCH"; then
        git checkout "$BRANCH"
        git merge --ff-only "origin/${BRANCH}" || die "Cannot fast-forward ${BRANCH}. The VPS branch has commits that are not on origin, fix it by hand"
        ok "Code at $(git log -1 --format='%h %s')"
    elif [ -n "$PREBUILT_IMAGE" ]; then
        warn "git fetch failed, continuing with the code already on disk (the image is prebuilt)"
    else
        die "git fetch failed (no access to GitHub from the VPS?). Fix it, or build elsewhere with ship.sh"
    fi
    # Put the server's own config edits (postfix/dovecot conf written by install.sh) back on top
    if [ "${STASHED:-0}" = "1" ]; then
        if git stash pop >/dev/null; then
            ok "Kept the local changes on the VPS"
        else
            die "Local changes conflict with the new code. They are still saved in git stash (${STASH_NAME}); resolve with: git stash pop"
        fi
    fi
fi

REV="$(git rev-parse --short HEAD 2>/dev/null || date +%Y%m%d%H%M%S)"
NEW_IMAGE="${IMAGE_REPO}:${REV}"

# ---------- backup database ----------
if [ "$DO_BACKUP" = "1" ]; then
    if docker ps --format '{{.Names}}' | grep -qx "$PGSQL_CONTAINER"; then
        mkdir -p "$BACKUP_DIR"
        DBUSER="$(env_get DBUSER)"; DBNAME="$(env_get DBNAME)"
        DUMP="${BACKUP_DIR}/${DBNAME}-$(date +%Y%m%d-%H%M%S).sql.gz"
        info "Backing up database ${DBNAME} -> ${DUMP}"
        docker exec "$PGSQL_CONTAINER" pg_dump -U "$DBUSER" "$DBNAME" | gzip > "$DUMP"
        ok "Backup $(du -h "$DUMP" | cut -f1)"
        ls -1t "${BACKUP_DIR}"/*.sql.gz 2>/dev/null | tail -n +$((KEEP_BACKUPS + 1)) | xargs -r rm -f || true
    else
        warn "Container $PGSQL_CONTAINER is not running, skipping the backup"
    fi
fi

# ---------- build (or take a prebuilt image) ----------
if [ -n "$PREBUILT_IMAGE" ]; then
    NEW_IMAGE="$PREBUILT_IMAGE"
    if docker image inspect "$NEW_IMAGE" >/dev/null 2>&1; then
        ok "Using local image ${NEW_IMAGE}"
    else
        info "Pulling ${NEW_IMAGE}"
        docker pull "$NEW_IMAGE" || die "Cannot pull ${NEW_IMAGE} (private registry? run: docker login)"
    fi
else
    info "Building image ${NEW_IMAGE} (frontend + backend, takes a few minutes)"
    DOCKER_BUILDKIT=1 docker build $NO_CACHE -f Dockerfiles/core/Dockerfile -t "$NEW_IMAGE" -t "${IMAGE_REPO}:latest" .
    ok "Built ${NEW_IMAGE}"
fi

# ---------- switch image / timezone ----------
if [ -n "$PREV_IMAGE" ] && [ "$PREV_IMAGE" != "$NEW_IMAGE" ]; then
    env_set CORE_IMAGE_PREVIOUS "$PREV_IMAGE"
fi
env_set CORE_IMAGE "$NEW_IMAGE"

if [ -n "$NEW_TZ" ]; then
    [ -f "/usr/share/zoneinfo/${NEW_TZ}" ] || warn "Timezone ${NEW_TZ} is not in /usr/share/zoneinfo, check the spelling"
    info "Setting TZ=${NEW_TZ}"
    env_set TZ "$NEW_TZ"
    info "Recreating all containers so they pick up the new timezone"
    $DC up -d --force-recreate
else
    info "Restarting ${CORE_SERVICE}"
    $DC up -d --no-deps "$CORE_SERVICE"
fi

# ---------- verify ----------
if ! wait_healthy; then
    warn "Panel did not answer. Last logs:"
    $DC logs --tail=80 "$CORE_SERVICE" || true
    if [ -n "$PREV_IMAGE" ]; then
        warn "Rolling back to ${PREV_IMAGE}"
        env_set CORE_IMAGE "$PREV_IMAGE"
        $DC up -d --no-deps "$CORE_SERVICE"
    fi
    die "Deploy failed"
fi

# ---------- cleanup ----------
info "Removing old ${IMAGE_REPO} images (keeping the newest ${KEEP_IMAGES})"
KEEP_PREV="$(env_get CORE_IMAGE_PREVIOUS)"
docker images "$IMAGE_REPO" --format '{{.Repository}}:{{.Tag}}' \
    | grep -v ':latest$' \
    | tail -n +$((KEEP_IMAGES + 1)) \
    | grep -vx "$NEW_IMAGE" | grep -vx "${KEEP_PREV:-none}" \
    | xargs -r docker rmi >/dev/null 2>&1 || true
docker image prune -f >/dev/null 2>&1 || true

echo
ok "Deployed ${NEW_IMAGE}"
echo "   Panel     : https://$(env_get BILLIONMAIL_HOSTNAME):${HTTPS_PORT} (or https://<VPS IP>:${HTTPS_PORT})"
echo "   Timezone  : $(env_get TZ)"
echo "   Logs      : $DC logs -f --tail=100 ${CORE_SERVICE}"
echo "   Rollback  : sudo bash deploy.sh --rollback"
