#!/usr/bin/env bash
# Бэкап PostgreSQL обоих инстансов (Берлога + Vivid).
# Запускается по cron на сервере: /etc/cron.d/vivid-backups
# Дампы: /opt/backups/<инстанс>/<инстанс>-YYYYmmdd-HHMMSS.sql.gz, хранение 14 дней.
set -euo pipefail

BACKUP_ROOT="${BACKUP_ROOT:-/opt/backups}"
RETENTION_DAYS="${RETENTION_DAYS:-14}"
timestamp="$(date +%Y%m%d-%H%M%S)"

for target in "vivid-go-production-db-1:vivid-go-production" "vivid-independent-db-1:vivid-independent"; do
  container="${target%%:*}"
  name="${target##*:}"
  dir="$BACKUP_ROOT/$name"
  mkdir -p "$dir"
  file="$dir/${name}-${timestamp}.sql.gz"

  docker exec "$container" sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --no-owner --no-privileges' | gzip > "$file"
  gzip -t "$file"

  size="$(stat -c%s "$file")"
  if [ "$size" -lt 1024 ]; then
    echo "ERROR: backup too small: $file ($size bytes)" >&2
    exit 1
  fi

  find "$dir" -name '*.sql.gz' -mtime "+$RETENTION_DAYS" -delete
  echo "OK $file ($size bytes)"
done
