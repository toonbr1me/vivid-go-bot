#!/usr/bin/env bash
# Управление автономной установкой Vivid в /opt/vivid.
set -Eeuo pipefail
umask 077

ROOT="/opt/vivid"
COMPOSE_FILE="$ROOT/compose.yml"
VERSION_FILE="$ROOT/src/.vivid-version"
BACKUP_DIR="$ROOT/backups"
UPDATES_DIR="$ROOT/updates"
HEALTH_URL="http://127.0.0.1:8080/healthz"
SOURCE_ARCHIVE="https://github.com/toonbr1me/vivid-go-bot/archive/refs/heads/main.tar.gz"
BACKUP_RETENTION_DAYS=14

log() { printf '\n==> %s\n' "$*"; }
warn() { printf 'Внимание: %s\n' "$*" >&2; }
die() { printf 'Ошибка: %s\n' "$*" >&2; exit 1; }

usage() {
  cat <<'EOF'
Использование: vivid <команда> [аргумент]

  status          состояние контейнеров и healthz
  logs [app|db]   логи приложения или базы (Ctrl+C — выход)
  restart         применить конфигурацию и перезапустить стек
  doctor          диагностика внутри app-контейнера
  backup          создать gzip-дамп PostgreSQL
  update          обновить исходники из main, пересобрать и проверить стек
  version         версия и дата установленных исходников
EOF
}

if ((EUID != 0)); then
  command -v sudo >/dev/null 2>&1 || die "нужны права root или sudo."
  exec sudo -- "$0" "$@"
fi

command -v docker >/dev/null 2>&1 || die "Docker не найден."
docker compose version >/dev/null 2>&1 || die "плагин Docker Compose не найден."
[[ -f "$COMPOSE_FILE" ]] || die "установка не найдена: отсутствует $COMPOSE_FILE."

compose() {
  docker compose --project-directory "$ROOT" -f "$COMPOSE_FILE" "$@"
}

wait_healthy() {
  local attempt
  for ((attempt = 1; attempt <= 24; attempt++)); do
    if curl -fsS -o /dev/null "$HEALTH_URL"; then
      return 0
    fi
    sleep 5
  done
  return 1
}

running_container() {
  local service="$1"
  local container_id
  container_id="$(compose ps -q "$service")"
  [[ -n "$container_id" ]] || return 1
  [[ "$(docker inspect -f '{{.State.Running}}' "$container_id")" == "true" ]] || return 1
  printf '%s\n' "$container_id"
}

create_backup() {
  command -v gzip >/dev/null 2>&1 || die "не найдена команда gzip."
  local container_id timestamp file temporary size
  container_id="$(running_container db)" || die "контейнер db не запущен; бэкап невозможен."
  mkdir -p "$BACKUP_DIR"
  chmod 700 "$BACKUP_DIR"
  timestamp="$(date -u +%Y%m%d-%H%M%S)"
  file="$BACKUP_DIR/vivid-$timestamp.sql.gz"
  temporary="$file.part"
  rm -f "$temporary"

  if ! docker exec "$container_id" sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --no-owner --no-privileges' | gzip > "$temporary"; then
    rm -f "$temporary"
    die "pg_dump завершился с ошибкой."
  fi
  if ! gzip -t "$temporary"; then
    rm -f "$temporary"
    die "созданный архив бэкапа повреждён."
  fi
  size="$(stat -c%s "$temporary")"
  if ((size < 1024)); then
    rm -f "$temporary"
    die "бэкап подозрительно мал ($size байт); файл удалён."
  fi
  mv "$temporary" "$file"
  find "$BACKUP_DIR" -maxdepth 1 -type f -name 'vivid-*.sql.gz' -mtime "+$BACKUP_RETENTION_DAYS" -delete
  printf 'Бэкап создан: %s (%s байт)\n' "$file" "$size"
}

confirm() {
  local prompt="$1"
  local default="$2"
  local reply
  if ! IFS= read -r -p "$prompt" reply </dev/tty; then
    die "для подтверждения нужен интерактивный терминал."
  fi
  reply="${reply%$'\r'}"
  [[ -n "$reply" ]] || reply="$default"
  [[ "${reply,,}" =~ ^(y|yes|д|да)$ ]]
}

rollback_update() {
  local previous_dir="$1"
  warn "обновление не прошло; возвращаю предыдущие compose и исходники."
  rm -rf "$ROOT/src"
  mv "$previous_dir/src" "$ROOT/src"
  cp -a "$previous_dir/compose.yml" "$COMPOSE_FILE"
  if compose up -d && wait_healthy; then
    warn "откат выполнен, предыдущая версия отвечает на healthz."
  else
    warn "откат запущен, но healthz не восстановился. Проверьте 'vivid status' и 'vivid logs app'."
  fi
}

update_installation() {
  local command_name
  for command_name in curl tar gzip diff cmp sed find sort; do
    command -v "$command_name" >/dev/null 2>&1 || die "для обновления нужна команда '$command_name'."
  done
  [[ -d "$ROOT/src" ]] || die "не найдены установленные исходники $ROOT/src."
  mkdir -p "$UPDATES_DIR"

  local timestamp update_dir new_src release_id
  timestamp="$(date -u +%Y%m%d-%H%M%S)"
  update_dir="$(mktemp -d "$UPDATES_DIR/$timestamp.XXXXXX")"
  new_src="$update_dir/src"
  release_id="update-$(basename "$update_dir")"
  mkdir -p "$new_src"

  log "Скачивание свежего main в $update_dir"
  if ! curl -fsSL --retry 3 --connect-timeout 15 "$SOURCE_ARCHIVE" -o "$update_dir/source.tar.gz"; then
    die "не удалось скачать архив main."
  fi
  if ! tar -xzf "$update_dir/source.tar.gz" --strip-components=1 -C "$new_src"; then
    die "не удалось распаковать архив main."
  fi
  [[ -f "$new_src/Dockerfile" && -d "$new_src/cmd/vivid" ]] || die "скачанный архив не похож на исходники Vivid."

  if diff -qr --exclude=.vivid-version "$ROOT/src" "$new_src" >/dev/null; then
    rm -rf "$update_dir"
    printf 'Изменений в main нет: установленная версия актуальна.\n'
    return 0
  fi

  local -a global_changes=()
  local relative file name
  while IFS= read -r relative; do
    [[ -n "$relative" ]] || continue
    if [[ ! -f "$ROOT/src/$relative" ]]; then
      global_changes+=("Новая миграция: $relative")
    fi
  done < <(cd "$new_src" && find internal/storage/migrations -type f -print | sort)

  if ! diff -qr "$ROOT/src/deploy" "$new_src/deploy" > "$update_dir/deploy.diff"; then
    while IFS= read -r relative; do
      [[ -n "$relative" ]] && global_changes+=("deploy/: $relative")
    done < "$update_dir/deploy.diff"
  fi
  if ! cmp -s "$ROOT/src/install.sh" "$new_src/install.sh"; then
    global_changes+=("Изменён install.sh")
  fi

  declare -A release_file_names=()
  shopt -s nullglob
  for file in "$ROOT/src"/CHANGELOG* "$ROOT/src"/BREAKING* "$new_src"/CHANGELOG* "$new_src"/BREAKING*; do
    [[ -f "$file" ]] && release_file_names["${file##*/}"]=1
  done
  shopt -u nullglob
  for name in "${!release_file_names[@]}"; do
    if [[ ! -f "$ROOT/src/$name" ]]; then
      global_changes+=("Добавлен $name")
    elif [[ ! -f "$new_src/$name" ]]; then
      global_changes+=("Удалён $name")
    elif ! cmp -s "$ROOT/src/$name" "$new_src/$name"; then
      global_changes+=("Изменён $name")
    fi
  done

  local backup_done=0
  if ((${#global_changes[@]} > 0)); then
    printf '\nГЛОБАЛЬНОЕ ОБНОВЛЕНИЕ: обнаружены изменения, требующие внимания:\n'
    for relative in "${global_changes[@]}"; do
      printf '  - %s\n' "$relative"
    done
    printf 'Рекомендуется сначала изучить изменения и сохранить резервную копию БД.\n'
    confirm "Продолжить глобальное обновление? [y/N]: " "n" || die "обновление отменено; ничего не изменено."
    if confirm "Сделать резервную копию автоматически перед продолжением? [Y/n]: " "y"; then
      create_backup
      backup_done=1
    else
      die "обновление отменено. Сделайте 'vivid backup' вручную и повторите команду."
    fi
  else
    confirm "Обычное обновление: пересобрать и перезапустить Vivid? [y/N]: " "n" || die "обновление отменено; ничего не изменено."
  fi

  if ((backup_done == 0)); then
    log "Автоматический бэкап перед обновлением"
    create_backup
  fi

  local previous_dir="$update_dir/previous"
  mkdir -p "$previous_dir"
  cp -a "$COMPOSE_FILE" "$previous_dir/compose.yml"
  {
    printf 'version=%s\n' "$release_id"
    printf 'installed_at=%s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    printf 'source=%s\n' "$SOURCE_ARCHIVE"
  } > "$new_src/.vivid-version"

  mv "$ROOT/src" "$previous_dir/src"
  mv "$new_src" "$ROOT/src"
  sed -i -E "s|^([[:space:]]*image:[[:space:]]*vivid-go-bot:).*$|\1$release_id|" "$COMPOSE_FILE"

  log "Пересборка образа vivid-go-bot:$release_id"
  if ! compose build app; then
    rollback_update "$previous_dir"
    return 1
  fi
  log "Перезапуск обновлённого стека"
  if ! compose up -d; then
    rollback_update "$previous_dir"
    return 1
  fi
  if ! wait_healthy; then
    rollback_update "$previous_dir"
    return 1
  fi

  if [[ -f "$ROOT/src/scripts/vivid.sh" ]]; then
    install -m 755 "$ROOT/src/scripts/vivid.sh" /usr/local/bin/vivid || warn "CLI обновить не удалось; приложение уже работает."
  fi
  log "Обновление завершено, healthz отвечает"
  printf 'Установлена версия %s. Предыдущие исходники: %s\n' "$release_id" "$previous_dir/src"
}

show_version() {
  if [[ -f "$VERSION_FILE" ]]; then
    local version installed_at source_url key value
    version="неизвестно"
    installed_at="неизвестно"
    source_url="неизвестно"
    while IFS='=' read -r key value; do
      case "$key" in
        version) version="$value" ;;
        installed_at) installed_at="$value" ;;
        source) source_url="$value" ;;
      esac
    done < "$VERSION_FILE"
    printf 'Версия: %s\nУстановлено (UTC): %s\nИсточник: %s\n' "$version" "$installed_at" "$source_url"
  else
    printf 'Версия неизвестна: отсутствует %s\n' "$VERSION_FILE"
    stat -c 'Дата изменения исходников: %y' "$ROOT/src"
  fi
}

command_name="${1:-}"
case "$command_name" in
  status)
    compose ps
    if health_output="$(curl -fsS "$HEALTH_URL")"; then
      printf 'healthz: %s\n' "$health_output"
    else
      die "healthz не отвечает на $HEALTH_URL."
    fi
    ;;
  logs)
    service="${2:-}"
    [[ -z "${3:-}" ]] || die "слишком много аргументов для logs."
    case "$service" in
      "") compose logs --tail=200 --follow ;;
      app|db) compose logs --tail=200 --follow "$service" ;;
      *) die "неизвестный сервис '$service'. Допустимо: app или db." ;;
    esac
    ;;
  restart)
    compose up -d
    compose restart app
    wait_healthy || die "стек запущен, но healthz не ответил в течение 2 минут. Проверьте 'vivid logs app'."
    printf 'Vivid перезапущен, healthz отвечает.\n'
    ;;
  doctor)
    command -v timeout >/dev/null 2>&1 || die "для безопасного запуска doctor нужна команда timeout (coreutils)."
    app_id="$(running_container app)" || die "контейнер app не запущен."
    if timeout 60s docker exec "$app_id" vivid doctor; then
      :
    else
      doctor_status=$?
      warn "команда doctor недоступна или завершилась с ошибкой (код $doctor_status)."
      printf 'Если образ собран из старой версии без doctor, выполните vivid update.\n'
      printf 'Базовая диагностика: vivid status; журнал ошибок: vivid logs app.\n'
      exit "$doctor_status"
    fi
    ;;
  backup)
    create_backup
    ;;
  update)
    update_installation
    ;;
  version)
    show_version
    ;;
  ""|-h|--help|help)
    usage
    ;;
  *)
    usage >&2
    die "неизвестная команда '$command_name'."
    ;;
esac
