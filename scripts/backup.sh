#!/bin/bash
# Backs up MongoDB and uploaded files from the docker-compose deployment.
# Credentials are read from .env in the project root; services must be running.
#
# Usage:  ./scripts/backup.sh
# Cron:   0 3 * * * cd /path/to/gulu-blog-pro && ./scripts/backup.sh >> backups/backup.log 2>&1
set -euo pipefail
umask 077

cd "$(dirname "$0")/.."

BACKUP_DIR="./backups"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
RETENTION_DAYS=30

# Read a single KEY=VALUE entry from .env without sourcing it (values may
# contain characters the shell would interpret).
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

MONGO_DUMP_URI="mongodb://${MONGO_USER}:${MONGO_PASS}@localhost:27017/${MONGO_DB:-gulu_blog}?authSource=admin"

mkdir -p "$BACKUP_DIR"

echo "[$(date)] Starting backup..."

# MongoDB: exclude private AI credentials, matching the application backup policy.
echo "Backing up MongoDB..."
docker compose exec -T mongo mongodump --uri="$MONGO_DUMP_URI" --db="${MONGO_DB:-gulu_blog}" --excludeCollection=ai_config --gzip --archive \
    > "$BACKUP_DIR/mongo_$TIMESTAMP.archive"

# Uploads: stream a tarball of the upload volume out of the app container.
echo "Backing up uploads..."
docker compose exec -T app tar -czf - -C /app uploads \
    > "$BACKUP_DIR/uploads_$TIMESTAMP.tar.gz"

# Clean old backups (keep last RETENTION_DAYS days)
find "$BACKUP_DIR" -name "mongo_*.archive" -mtime +$RETENTION_DAYS -delete
find "$BACKUP_DIR" -name "uploads_*.tar.gz" -mtime +$RETENTION_DAYS -delete

echo "[$(date)] Backup completed: $BACKUP_DIR/mongo_$TIMESTAMP.archive, $BACKUP_DIR/uploads_$TIMESTAMP.tar.gz"
