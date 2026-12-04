#!/bin/bash
# Restores MongoDB and uploaded files into the docker-compose deployment.
# Credentials are read from .env in the project root; services must be running.
#
# Usage:   ./scripts/restore.sh <backup_prefix>
# Example: ./scripts/restore.sh 20240101_120000
set -euo pipefail

cd "$(dirname "$0")/.."

BACKUP_DIR="./backups"
PREFIX="${1:-}"

if [ -z "$PREFIX" ]; then
    echo "Usage: ./scripts/restore.sh <backup_prefix>"
    echo "Example: ./scripts/restore.sh 20240101_120000"
    echo ""
    echo "Available backups:"
    ls -1 "$BACKUP_DIR" 2>/dev/null || echo "  (none)"
    exit 1
fi

env_get() {
    grep -E "^$1=" .env 2>/dev/null | tail -n1 | cut -d= -f2- || true
}

MONGO_USER="$(env_get MONGO_ROOT_USERNAME)"
MONGO_PASS="$(env_get MONGO_ROOT_PASSWORD)"
MONGO_DB="$(env_get MONGO_DB_NAME)"

if [ -z "$MONGO_USER" ] || [ -z "$MONGO_PASS" ]; then
    echo "ERROR: MONGO_ROOT_USERNAME / MONGO_ROOT_PASSWORD not found in .env" >&2
    exit 1
fi

MONGO_RESTORE_URI="mongodb://${MONGO_USER}:${MONGO_PASS}@localhost:27017/${MONGO_DB:-gulu_blog}?authSource=admin"

echo "Restoring from backup: $PREFIX"
echo "WARNING: MongoDB collections will be DROPPED and replaced by the backup."
read -r -p "Continue? (yes/no): " CONFIRM
if [ "$CONFIRM" != "yes" ]; then
    echo "Restore cancelled."
    exit 0
fi

# Restore MongoDB
if [ -f "$BACKUP_DIR/mongo_$PREFIX.archive" ]; then
    echo "Restoring MongoDB..."
    docker compose exec -T mongo mongorestore --uri="$MONGO_RESTORE_URI" --nsExclude='*.ai_config' --gzip --archive --drop \
        < "$BACKUP_DIR/mongo_$PREFIX.archive"
    echo "MongoDB restored."
else
    echo "MongoDB backup not found: $BACKUP_DIR/mongo_$PREFIX.archive"
fi

# Restore uploads (extracted over the existing volume contents; files not in
# the backup are kept).
if [ -f "$BACKUP_DIR/uploads_$PREFIX.tar.gz" ]; then
    echo "Restoring uploads..."
    docker compose exec -T app tar -xzf - -C /app \
        < "$BACKUP_DIR/uploads_$PREFIX.tar.gz"
    echo "Uploads restored."
else
    echo "Uploads backup not found: $BACKUP_DIR/uploads_$PREFIX.tar.gz"
fi

echo "Restore completed."
