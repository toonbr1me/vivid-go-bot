# Инфраструктура vivid-go-bot

Подтверждено по коммиту `691c3c1`. Источники: `go.mod`, `Makefile`, `Dockerfile`, `docker-compose.yml`, `deploy/`, `scripts/`, `.github/workflows`, `graphify-out/GRAPH_REPORT.md`. Секреты не раскрываются.

## Зависимости (`go.mod`)
Модуль `github.com/toonbr1me/vivid-go-bot`, Go 1.27.4.

Прямые:
- `github.com/jackc/pgx/v5 v5.13.0` — PostgreSQL драйвер и пул соединений (`pgxpool`).
- `github.com/mymmrac/telego v1.13.0` — клиент Telegram Bot API (Bot API 10.4, long polling).
- `github.com/skip2/go-qrcode` — генерация QR-кодов.
- `golang.org/x/sync v0.24.0` — `errgroup`/`semaphore` для координации горутин и graceful shutdown.

Косвенные (JSON/HTTP/компрессия для промежуточных библиотек): `bytedance/sonic`, `goccy/go-json`, `valyala/fasthttp`/`fastjson`, `jackc/puddle/v2`, `golang.org/x/sys`, `golang.org/x/text` и др.

## Сборка и локальные цели (`Makefile`)
- `build` — `go build -trimpath -o bin/vivid ./cmd/vivid`
- `run` — `go run ./cmd/vivid`
- `fmt` — `gofmt -w cmd internal`
- `vet` — `go vet ./...`
- `test` — `go test ./...` + `node --test` для JS-тестов виджетов/скриптов кабинета
- `test-db` — `REQUIRE_TEST_DATABASE=true TEST_DATABASE_URL=...` (тесты с базой; без адреса пропускаются, при флаге — падают)
- `test-race` — тесты с базой и `-race`
- `tidy` — `go mod tidy`
- `docker-up` / `docker-down` — `docker compose up/down --build -d`
- `theme-new NAME=...` — новая тема на основе стартера (`scripts/theme-new.sh`)
- `theme-preview NAME=...` — локальный превью темы через `cmd/screenlab`
- `check` — `build` + `vet` + `test` (аналог CI без `race`/`govulncheck`)

Переменные: `PORT` (по умолчанию 8080), `TEST_DB`.

## Контейнеры (`Dockerfile`, `docker-compose.yml`)
- `Dockerfile`: мультистадийная сборка на `golang:1.27.4-alpine` (этап `build`, `CGO_ENABLED=0`, флаги `-s -w`), ранний этап `run` на `alpine:3.22` (`ca-certificates`, `tzdata`, пользователь `vivid` uid 10001), `EXPOSE 8080`, `ENTRYPOINT ["vivid"]`. В образ не попадают компилятор и исходники; шаблоны и стили вшиты через `go:embed` (каталог `web` нужен только для переопределений).
- `docker-compose.yml` (корень): сервисы `db` (`postgres:17-alpine`, `POSTGRES_USER/PASSWORD/DB = vivid`, volume `pgdata`, healthcheck `pg_isready`, `restart unless-stopped`) и `app` (`build: .`, `env_file: .env`, порты `${DOCKER_WEB_PORT:-8080}:8080`, volume `./web:/app/web:ro`, `WEBHOOK_HOST=0.0.0.0`, `WEBHOOK_PORT=8080`). `app` зависит от `db` (`condition: service_healthy`).

## Окружения развёртывания (`deploy/`)
| Окружение | Содержимое | Порты / адреса |
|---|---|---|
| `deploy/development` | `compose.yml`, `app.env.example` | приложение `127.0.0.1:28080`, субстраница Remnawave `:33010`, БД `vivid_dev`, бренд «Берлога · development» |
| `deploy/production` | `compose.yml`, `backup.compose.yml` | приложение `127.0.0.1:38080`, резервный бот `127.0.0.1:38081`, образы с фиксированными тегами (`vivid-go-bot:production-20261116-support-fix`) |
| `deploy/monitoring` | `docker-compose.yml`, `prometheus.yml`, `alertmanager.yml`, `rules.yml` | Prometheus `v3.1.0`, Alertmanager `v0.28.1`, Node-exporter `v1.9.1`, Grafana `11.4.0` — все `network_mode: host`; алерты `BotDown`, `NodeDown`, `DiskSpaceLow`, `PaidOrdersStuck`, `PaymentInboxBacklog` |
| `deploy/verification` | `compose.yml`, `Dockerfile`, `db.env`, `init.sql` | изолированная сеть, БД `vivid_test` (`init.sql: CREATE DATABASE vivid_test`), профили `test` (`tests`, `smoke`) |

Сценарии (`scripts/`):
- `vivid.sh` — управление автономной установкой в `/opt/vivid` (status/logs/restart/doctor/backup/update/version); требует root/sudo, работает только с `docker compose`.
- `backup.sh` — циклический `pg_dump` в контейнере (интервал по умолчанию 21600 с, sha256, хранение 14 дней).
- `restore-check.sh` — изоляция проверки восстановления (`pg_restore` в `vivid_restore_test` + сверка `orders`/`accounts`).
- `docker-smoke.py` — дымовой тест HTTP API приложения только в `deploy/verification` (заказы, подарки, билеты, кампании, админ-RBAC).
- `theme-new.sh` — создание новой темы (копирование `web/themes/starter`).
- `test.ps1` — PowerShell обёртка для тестов (Integration/Coverage/Race).

## Конфигурация (`.env.example`)
162 строки. Обязательные: `BOT_TOKEN`, `DATABASE_URL`, `API_BASE_URL`, `API_TOKEN`, `PUBLIC_BASE_URL`, `REMNAWAVE_USER_TAG`, `ADMIN_IDS`.
Опциональные: платёжные шлюзы (yookassa/platega/wata), `SUPPORT_BOT_*`, LLM-помощник (`SUPPORT_LLM_*`), `METRICS_TOKEN`, `TRIAL_*`, `DEVICE_LIMIT_*`, `GOOGLE_CLIENT_*`, `BOT_STYLE`, `RICH_MESSAGES_ENABLED`, `REMIND_*`.
Чтение: из `.env` рядом с программой; уже заданные переменные окружения не перезаписываются. `.env` в `.gitignore` (хранится только `.env.example`).

## CI/CD (`.github/workflows/`)
| Workflow | Триггер | Назначение |
|---|---|---|
| `test.yml` | push, pull_request, workflow_dispatch | Тесты в изолированном Postgres (`postgres:17-alpine`, `vivid_test`): `go test -race`, `go vet`, `govulncheck@v1.9.0`, JS-тесты, артефакт покрытия |
| `docker.yml` | push на `main`, workflow_dispatch | Публикация образа в `ghcr.io` (`main` и `:sha-${{github.sha}}`) для самостоятельных установок (`docker compose pull && up -d`) |
| `deploy.yml` | `workflow_run` после `test.yml` на `main`, workflow_dispatch | Автодеплой на сервер `65.109.188.8` через `deploy/server-deploy.sh` с rollback по `healthz`; секрет `DEPLOY_SSH_KEY`; промежуточного/staging деплоя нет |

## Наблюдаемость (`deploy/monitoring`)
Сбор метрик с `:38080` (Берлога) и `:38081` (Vivid) под `METRICS_TOKEN`; алерты приходят только владельцу в Telegram из `ADMIN_IDS`. Плейсхолдеры секретов (`__GRAFANA_ADMIN_PASSWORD__`, `__HAPROXY_BASIC_AUTH_PASSWORD__`, `__METRICS_TOKEN__`, `__BOT_TOKEN__`, `__ADMIN_CHAT_ID__`) подставляются на сервере, не в репозитории.

## Проверка
`go build ./...` — exit 0. `graphify update .` собрал граф без LLM (3402 узла, 22227 рёбер, 146 сообществ). Граф может быть устаревшим relative к текущему HEAD — требуется сверка `git rev-parse HEAD` vs `691c3c1a` после изменений кода.
