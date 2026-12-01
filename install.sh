#!/usr/bin/env bash
# Установка Vivid на отдельный Linux-сервер:
# curl -fsSL https://raw.githubusercontent.com/toonbr1me/vivid-go-bot/main/install.sh | bash
set -Eeuo pipefail
umask 077

REPO_ARCHIVE="https://github.com/toonbr1me/vivid-go-bot/archive/refs/heads/main.tar.gz"
INSTALL_DIR="/opt/vivid"
HEALTH_URL="http://127.0.0.1:8080/healthz"
SUDO=()
WORK=""

log() { printf '\n==> %s\n' "$*"; }
die() { printf 'Ошибка: %s\n' "$*" >&2; exit 1; }

cleanup() {
  if [[ -n "$WORK" && -d "$WORK" ]]; then
    rm -rf "$WORK"
  fi
}
trap cleanup EXIT

run_root() {
  "${SUDO[@]}" "$@"
}

ask() {
  local prompt="$1"
  local default="${2-}"
  if ! IFS= read -r -p "$prompt" REPLY </dev/tty; then
    die "не удалось прочитать ответ. Запускайте установщик в интерактивном терминале."
  fi
  REPLY="${REPLY%$'\r'}"
  if [[ -z "$REPLY" ]]; then
    REPLY="$default"
  fi
}

ask_required() {
  local prompt="$1"
  while :; do
    ask "$prompt"
    [[ -n "$REPLY" ]] && return
    printf 'Значение не может быть пустым.\n' >/dev/tty
  done
}

ask_secret() {
  local prompt="$1"
  while :; do
    if ! IFS= read -r -s -p "$prompt" REPLY </dev/tty; then
      die "не удалось прочитать секрет. Запускайте установщик в интерактивном терминале."
    fi
    printf '\n' >/dev/tty
    REPLY="${REPLY%$'\r'}"
    [[ -n "$REPLY" ]] && return
    printf 'Значение не может быть пустым.\n' >/dev/tty
  done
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

[[ -r /dev/tty && -w /dev/tty ]] || die "нужен интерактивный терминал (/dev/tty)."

for command_name in curl tar openssl gzip; do
  command -v "$command_name" >/dev/null 2>&1 || die "не найдена команда '$command_name'. Установите её и повторите запуск."
done
command -v docker >/dev/null 2>&1 || die "Docker не найден. Сначала установите Docker Engine и плагин Docker Compose."

if ((EUID != 0)); then
  command -v sudo >/dev/null 2>&1 || die "нужны права root или sudo. Запустите скрипт от root либо установите sudo."
  sudo -v || die "не удалось получить права sudo."
  SUDO=(sudo)
fi

run_root docker version >/dev/null 2>&1 || die "Docker недоступен. Проверьте, что Docker Engine запущен."
run_root docker compose version >/dev/null 2>&1 || die "плагин Docker Compose не найден. Установите docker-compose-plugin."
[[ ! -e "$INSTALL_DIR" ]] || die "$INSTALL_DIR уже существует. Для обновления используйте 'vivid update'; для чистой переустановки сначала удалите старый инстанс."

log "Первоначальная настройка"
ask "Бренд [Vivid]: " "Vivid"
brand="$REPLY"
ask_secret "BOT_TOKEN: "
bot_token="$REPLY"
ask "Домен сайта без https:// (можно оставить пустым): " ""
domain="$REPLY"
site_url=""
if [[ -n "$domain" ]]; then
  domain="${domain#http://}"
  domain="${domain#https://}"
  domain="${domain%/}"
  [[ "$domain" =~ ^[A-Za-z0-9.-]+(:[0-9]+)?$ ]] || die "домен должен иметь вид vpn.example.com, без пути и остальных параметров."
  site_url="https://$domain"
fi
ask_required "Telegram ID администратора (несколько — через запятую): "
admin_ids="${REPLY// /}"
[[ "$admin_ids" =~ ^[0-9]+(,[0-9]+)*$ ]] || die "ADMIN_IDS должен содержать только числа и запятые."

ask "Платёжные провайдеры через запятую: platega,yookassa,wata,stars или нет [нет]: " "нет"
providers_input="${REPLY,,}"
providers_input="${providers_input//,/ }"
providers=()
provider_candidates=()
read -r -a provider_candidates <<< "$providers_input"
declare -A provider_seen=()
for provider in "${provider_candidates[@]}"; do
  case "$provider" in
    нет|no|none)
      ((${#providers[@]} == 0)) || die "'нет' нельзя сочетать с другими провайдерами."
      provider_seen[none]=1
      ;;
    platega|yookassa|wata|stars)
      [[ -z "${provider_seen[none]-}" ]] || die "'нет' нельзя сочетать с другими провайдерами."
      if [[ -z "${provider_seen[$provider]-}" ]]; then
        providers+=("$provider")
        provider_seen[$provider]=1
      fi
      ;;
    *)
      die "неизвестный провайдер '$provider'. Допустимо: platega, yookassa, wata, stars, нет."
      ;;
  esac
done
providers_csv=""
for provider in "${providers[@]}"; do
  providers_csv+="${providers_csv:+,}$provider"
done

wata_token=""
platega_merchant=""
platega_secret=""
yookassa_shop=""
yookassa_secret=""
stars_enabled="false"
for provider in "${providers[@]}"; do
  case "$provider" in
    wata)
      ask_secret "Wata access token: "
      wata_token="$REPLY"
      ;;
    platega)
      ask_required "Platega merchant ID: "
      platega_merchant="$REPLY"
      ask_secret "Platega secret: "
      platega_secret="$REPLY"
      ;;
    yookassa)
      ask_required "YooKassa shop ID: "
      yookassa_shop="$REPLY"
      ask_secret "YooKassa secret key: "
      yookassa_secret="$REPLY"
      ;;
    stars)
      stars_enabled="true"
      ;;
  esac
done

ask_required "Remnawave API base URL (например, https://panel.example.com): "
api_base="${REPLY%/}"
ask_secret "Remnawave API token: "
api_token="$REPLY"

support_username=""
trial_bot_days="7"
trial_web_days="1"
ask "Настроить контакт поддержки и сроки триала сейчас? [y/N]: " "n"
if [[ "${REPLY,,}" =~ ^(y|yes|д|да)$ ]]; then
  ask "Username поддержки без @ (можно оставить пустым): " ""
  support_username="${REPLY#@}"
  ask "Триал в боте, дней [7]: " "7"
  trial_bot_days="$REPLY"
  ask "Триал на сайте, дней [1]: " "1"
  trial_web_days="$REPLY"
  [[ "$trial_bot_days" =~ ^[0-9]+$ ]] || die "срок триала в боте должен быть целым числом."
  [[ "$trial_web_days" =~ ^[0-9]+$ ]] || die "срок триала на сайте должен быть целым числом."
  ((trial_bot_days >= 1 && trial_bot_days <= 365)) || die "срок триала в боте: от 1 до 365 дней."
  ((trial_web_days >= 1 && trial_web_days <= 365)) || die "срок триала на сайте: от 1 до 365 дней."
fi

log "Скачивание исходников main"
WORK="$(mktemp -d)"
mkdir -p "$WORK/src"
curl -fsSL --retry 3 --connect-timeout 15 "$REPO_ARCHIVE" -o "$WORK/source.tar.gz"
tar -xzf "$WORK/source.tar.gz" --strip-components=1 -C "$WORK/src"
[[ -f "$WORK/src/Dockerfile" && -d "$WORK/src/cmd/vivid" ]] || die "архив не похож на исходники Vivid."
[[ -f "$WORK/src/scripts/vivid.sh" ]] || die "в архиве отсутствует scripts/vivid.sh; установка невозможна."

version="install-$(date -u +%Y%m%d-%H%M%S)"
db_password="$(openssl rand -hex 24)"
{
  printf 'BOT_TOKEN=%s\n' "$bot_token"
  printf 'DATABASE_URL=postgres://vivid:%s@db:5432/vivid?sslmode=disable\n' "$db_password"
  printf 'API_BASE_URL=%s\n' "$api_base"
  printf 'API_TOKEN=%s\n' "$api_token"
  printf 'ADMIN_IDS=%s\n' "$admin_ids"
  printf 'BRAND_NAME=%s\n' "$brand"
  printf 'SUPPORT_USERNAME=%s\n' "$support_username"
  printf 'PUBLIC_BASE_URL=%s\n' "$site_url"
  printf 'SITE_BASE_URL=%s\n' "$site_url"
  printf 'SITE_ENABLED=true\nWEBAPP_ENABLED=true\nPREVIEW_ENABLED=true\n'
  printf 'WEBHOOK_HOST=0.0.0.0\nWEBHOOK_PORT=8080\n'
  printf 'PAYMENT_PROVIDERS=%s\n' "$providers_csv"
  printf 'PAYMENT_METHODS=card,sbp\nPAYMENTS_RECURRING_ENABLED=false\n'
  printf 'WATA_ACCESS_TOKEN=%s\n' "$wata_token"
  printf 'WATA_API_BASE_URL=https://api.wata.pro/api/h2h\n'
  printf 'WATA_PUBLIC_KEY_URL=https://api.wata.pro/api/h2h/public-key\n'
  printf 'PLATEGA_MERCHANT_ID=%s\nPLATEGA_SECRET=%s\n' "$platega_merchant" "$platega_secret"
  printf 'PLATEGA_API_BASE_URL=https://app.platega.io\n'
  printf 'YOOKASSA_SHOP_ID=%s\nYOOKASSA_SECRET_KEY=%s\n' "$yookassa_shop" "$yookassa_secret"
  printf 'YOOKASSA_API_BASE_URL=https://api.yookassa.ru/v3\n'
  printf 'TELEGRAM_STARS_ENABLED=%s\nTELEGRAM_STARS_PRICE=1.5\n' "$stars_enabled"
  printf 'TRIAL_BOT_DAYS=%s\nTRIAL_WEB_DAYS=%s\n' "$trial_bot_days" "$trial_web_days"
  printf 'TRIAL_TRAFFIC_LIMIT_BYTES=\nTRIAL_RESET_TRAFFIC_ON_PAID=true\n'
  printf 'DEFAULT_EXPIRE_DAYS=30\nCURRENCY=RUB\nMIN_PAYMENT_AMOUNT=10\n'
  printf 'DEVICE_LIMIT_ENABLED=true\nDEVICE_LIMIT_BASE=5\n'
  printf 'BOT_STYLE=legacy\nRICH_MESSAGES_ENABLED=true\nBOT_CLEAN_CHAT=true\n'
  printf 'SUPPORT_BOT_ENABLED=false\nSUPPORT_LLM_ENABLED=false\nLOG_LEVEL=info\nWEB_DIR=web\n'
} > "$WORK/app.env"
{
  printf 'POSTGRES_USER=vivid\n'
  printf 'POSTGRES_PASSWORD=%s\n' "$db_password"
  printf 'POSTGRES_DB=vivid\n'
} > "$WORK/db.env"

cat > "$WORK/compose.yml" <<EOF
name: vivid
services:
  db:
    image: postgres:17-alpine
    restart: unless-stopped
    env_file:
      - path: db.env
        format: raw
    volumes:
      - db_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U vivid -d vivid"]
      interval: 5s
      timeout: 3s
      retries: 20
    logging:
      options: {max-size: 10m, max-file: '3'}
  app:
    image: vivid-go-bot:$version
    build: ./src
    restart: unless-stopped
    env_file:
      - path: app.env
        format: raw
    environment:
      WEBHOOK_HOST: 0.0.0.0
      WEBHOOK_PORT: 8080
    ports:
      - "127.0.0.1:8080:8080"
    depends_on:
      db:
        condition: service_healthy
    healthcheck:
      test: ["CMD", "wget", "-q", "-O", "/dev/null", "http://127.0.0.1:8080/healthz"]
      interval: 15s
      timeout: 5s
      retries: 4
    logging:
      options: {max-size: 10m, max-file: '3'}
volumes:
  db_data:
EOF

{
  printf 'version=%s\n' "$version"
  printf 'installed_at=%s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  printf 'source=%s\n' "$REPO_ARCHIVE"
} > "$WORK/src/.vivid-version"

log "Установка файлов в $INSTALL_DIR"
run_root mkdir -p "$INSTALL_DIR"
run_root cp -a "$WORK/src" "$INSTALL_DIR/src"
run_root install -m 600 "$WORK/app.env" "$INSTALL_DIR/app.env"
run_root install -m 600 "$WORK/db.env" "$INSTALL_DIR/db.env"
run_root install -m 644 "$WORK/compose.yml" "$INSTALL_DIR/compose.yml"
run_root install -m 755 "$WORK/src/scripts/vivid.sh" /usr/local/bin/vivid
run_root chown -R root:root "$INSTALL_DIR"

log "Сборка образа и запуск"
if ! run_root docker compose --project-directory "$INSTALL_DIR" -f "$INSTALL_DIR/compose.yml" build app; then
  die "сборка Docker-образа не удалась."
fi
if ! run_root docker compose --project-directory "$INSTALL_DIR" -f "$INSTALL_DIR/compose.yml" up -d; then
  die "не удалось запустить Docker Compose-стек."
fi
if ! wait_healthy; then
  run_root docker compose --project-directory "$INSTALL_DIR" -f "$INSTALL_DIR/compose.yml" ps || true
  die "сервис не ответил на $HEALTH_URL в течение 2 минут. Посмотрите 'vivid logs app'."
fi

log "Vivid установлен и отвечает на $HEALTH_URL"
cat <<EOF
Сайт доступен только с loopback-интерфейса. Настройте реверс-прокси вручную.
Автоматической настройки nginx, Caddy или certbot установщик НЕ выполняет.

Пример server-блока nginx (замените домен и настройте HTTPS самостоятельно):

server {
    listen 80;
    server_name ${domain:-vpn.example.com};
    client_max_body_size 20m;

    location /webhooks/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
    }

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
    }
}

Caddy тоже подойдёт (reverse_proxy 127.0.0.1:8080), но его настройка ручная.
Проверка установки: vivid doctor
Управление: vivid status, vivid logs app, vivid backup, vivid update.

Если на этой машине работает remnawave subpage, этот стек его не меняет:
Vivid занимает только 127.0.0.1:8080, а не внешний сетевой интерфейс.
EOF
if [[ -z "$domain" ]]; then
  printf '\nДомен не задан. Позже заполните PUBLIC_BASE_URL и SITE_BASE_URL в /opt/vivid/app.env и выполните vivid restart.\n'
fi
