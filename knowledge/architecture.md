# Архитектура vivid-go-bot

Подтверждено по коммиту `691c3c1` (ветка `main`). Источники: граф `graphify-out/GRAPH_REPORT.md` (3402 узла, 22227 рёбер, 146 сообществ), исходники `cmd/`, `internal/`, выводы суб-агентов (architect / developer / devops). Исходный код не изменялся.

## Общее назначение
`vivid-go-bot` — один Go-процесс, который одновременно принимает обновления Telegram (long polling через `telego`), отдаёт публичный сайт и вебхуки платёжных шлюзов, а также выполняет фоновые задачи (выдача оплаченного, напоминания, лимит устройств). Отдельного воркера и брокера нет. Обрыв связи с Telegram не роняет сервис: бот переподключается сам.

## Точки входа (`cmd/`)
| Команда | Тип | Назначение |
|---|---|---|
| `cmd/vivid/main.go` | entry point / composition root | Поднимает сервис целиком — хранилище, конфиг, бота (покупки + поддержка), сайт, фоновые задачи, помощник поддержки. Останавливает всё через `errgroup` по `SIGINT`/`SIGTERM`. Есть субкоманда `doctor` (диагностика без `config.Load` и без открытия основного сервиса). |
| `cmd/dbcheck/main.go` | diagnostic command | Открывает базу через `storage.Open`, проверяет миграции, перенос субъектов, целостность заказов/триалов/балансов/тикетов. Работает без `config.Load`. Вывод JSON или текст, коды выхода 0/1/2. |
| `cmd/websmoke/main.go` | smoke-test command | Поднимает веб-сервер на тестовой БД и обходит главные страницы (`/`, `/buy`, `/login`, `/support` и т.д.), проверяя отсутствие 5xx. Требует живой БД, не входит в `go test ./...`. |
| `cmd/screenlab/{main.go,server.go}` | design-review command | Экспортирует HTML-каталог экранов для дизайн-ревью или поднимает локальный пульт на изолированной БД (`VIVID_LAB_DATABASE_URL`, строго `localhost|127.0.0.1:55439/vivid_ui_lab`). Никогда не трогает рабочую `DATABASE_URL`. |

Цепочка запуска `vivid`: `loadDotEnv(".env")` → `storage.Open(ctx, DATABASE_URL)` → `db.AppSettings` → `config.Load(overlay)` → `db.SeedDefaults` → `telego.NewBot` → `bot.New` / `bot.NewSupport` → `payments.BuildRegistry` + `payments.New` → `web.New` → `site.StartLive` → `llm.New` + `support.New` → `errgroup` с `telegramBot.Run`, `supportBot.Run`, `site.Run`, `jobs.RunWithAssistant`.

## Ядерные пакеты (`internal/`)
| Пакет | Тип | Назначение | Границы / отношения |
|---|---|---|---|
| `internal/storage` | data-access layer / repository | Единственный слой SQL. `DB{Pool *pgxpool.Pool}` (MaxConns=16, MinConns=1, MaxConnLifetime=1h). `Open` парсит DSN, создаёт пул, применяет встроенные миграции (`migrations/*.sql` через `embed`), затем `MigrateSubjects` (перенос `telegram_id` → `subject_id`). Репозитории возвращают доменные типы, суммы в копейках (`NUMERIC` не=float). | God node `DB` — 309 рёбер (high betweenness 0.053), `Open()` — 144 рёбер. Зависимость почти всех пакетов (`bot`, `payments`, `web`, `jobs`, `doctor`, `testdb`). `Pool` экспортирован и используется напрямую извне (`dbcheck: db.Pool.QueryRow`). |
| `internal/domain` | domain model | Чистые деньги и правила. `Money` (int64 копеек), `FromRubles`, `ApplyDiscount`, `QuotePrice`; `Order` со статусами `pending/paid/provisioned/failed/cancelled/refunded` и видами `subscription/devices/gift/balance`; `PlanProfile`, `PaymentOption`, `CustomerGuidance` (чистая функция `GuideCustomer`), `Partner`, `Promo`, `RecurringAgreement`. | Не импортирует ни один внутренний пакет — фундамент. Используется повсеместно (storage возвращает `domain.*`). |
| `internal/payments` | business-logic / billing | Граница денег: сумма заказа → выдача доступа через `Panel`. `Service` — оформление, скидки, промокоды, награды партнёров, устройства. `Panel` — интерфейс над `remnawave` (UsersByTelegramID, CreateUser, UpdateExpireAt, DeleteHWIDDevice, RevokeSubscription и т.д.), подменяется в тестах. `Registry` собирает шлюзы (`wata`, `platega`, `yookassa`, `stars`). Пер-субъектные блокировки `lockFor(subjectID)`. | Зависит от `storage`, `domain`, `config`, `remnawave`. Потребители: `bot`, `web`, `jobs`. |
| `internal/bot` | interface / presentation (Telegram) | Telegram-интерфейс: экраны, оплата, поддержка, администрирование, рассылки, мини-приложение, партнёры. Комментарий пакета: «бизнес-логика живёт в `payments`, здесь только разговоры». `Bot` держит `api`, `db`, `cfg`, `pay`, `texts`, `rich`; роль commerce/support определяется `New` vs `NewSupport`. `Run(groupCtx)` — цикл обновлений с backoff; параллельные обновления защищены `sync.Mutex`. | God node `Bot` — 253 рёбер, связность сообщества 0.059 (очень низкая — кандидат на расщепление). Запускается в `cmd/vivid` как горутина в `errgroup`. |
| `internal/web` | interface / presentation (HTTP) | Публичный сайт: витрина, кабинет, поддержка, вебхуки шлюзов. Тонкий слой — только собирает данные из `payments`/`storage` и рендерит шаблоны. Денежных решений нет. `Server` — ~60 маршрутов, middleware-цепочка (сессия, security headers/CSP, логирование с `statusWriter`, recovery), graceful shutdown 15 с. `Notifier` — интерфейс `SendText(ctx, telegramID, text) error`, бот реализует его. | God node `Server` — 148 рёбер. Зависит от `storage`, `payments`, `config`, `domain`. |
| `internal/jobs` | background processing | Фоновые задачи: кампании, контроль операционной очереди, напоминания (не подключился, удержание, срок истекает, неоплаченный счёт), лимит устройств, выдача заказов (`ReconcilePayments` → `ProcessPaymentInbox` → `ProvisionPending` → `ProcessRecurring`), рассылки, события панели, помощник поддержки. `Sender` интерфейс (`SendText`). | Запускается в `cmd/vivid` как отдельная горутина в `errgroup`. Зависит от `storage`, `payments`, `config`, `domain`, `support`. |
| `internal/remnawave` | external client | Клиент панели управления подписками. `NewTagged`, `NewScoped` для отдельных профилей. Ответы не зафиксированы контрактом — поля в двух формах разбираются терпимо (молчаливая потеря лучше явной ошибки). | Используется `payments.Panel` и напрямую в `cmd/vivid` (`ResolveExternalSquadUUID`, `NewScoped`). |
| `internal/llm` | external client (AI) | Один говорящий API `/v1/chat/completions` (OpenAI, Ollama, OpenRouter). `Client` с `Enabled()` — пустая модель/адрес отключает Assistanta, запросы идут живому сотруднику. | Только `net/http`. Потребители: `support`, `cmd/vivid`. |
| `internal/support` | feature (support AI) | Помощник поддержки с LLM и эскалацией. Отвечает на типовые вопросы по сервису; не повторяет личные данные; передаёт сотруднику при срочности/чувствительных данных/непрофильном вопросе. `FactsProvider`, `Notifier`, `richNotifier` интерфейсы; база знаний `Knowledge`; regex-фильтры эскалации/чувствительных данных. | Зависит от `storage`, `llm`, `mdhtml`, `config`. |
| `internal/mdhtml` | utility (presentation) | Markdown → HTML для Telegram (заголовки, списки, кодовые блоки). `Chunks` режет по блокам, не ломая теги; `Plain` — fallback без разметки. `DefaultLimit 3500` (запас от 4096). | Используется `bot`, `support`. Автономная утилита. |
| `internal/appearance` | presentation theme | Валидированные токены оформления бота из `bot-theme.json` (название, акцент, скругление, отступы, высота кнопки, заголовок, навигация). `Validate`/`Parse`/`Load` с жёсткой валидацией (#RRGGBB, диапазоны px, перечисления). Генерация CSS-переменных. | Автономный (только стандартная библиотека). Общий для бота и превью/редактора темы. |
| `internal/doctor` | diagnostic | Диагностика окружения и внешних подключений без загрузки полной конфигурации и без применения миграций. Проверяет Telegram API, базу, панель, платежи, публичные URL, метрики. Читает env напрямую, чтобы работала на неполной конфигурации. Интерфейсы `httpDoer` и `database` для подмены в тестах. | Почти автономен (`jackc/pgx` только). Вызывается из `cmd/vivid` при флаге `doctor`. |
| `internal/testdb` | test harness | Изолированная тестовая БД на пакет. `Open(t) *storage.DB`; тесты против отдельной `TEST_DATABASE_URL`; схема = имя пакета + `_test`; пересоздаётся один раз за прогон, таблицы очищаются между тестами; при отсутствии `TEST_DATABASE_URL` тесты пропускаются. | Используется тестами `storage`/`payments`/`web`/`bot`/`jobs`/`support`. |
| `internal/botui/legacy` | legacy UI transport | Устаревший транспорт богатых UI-сообщений (`sendRichMessage` / `sendWidget`). Импортируется `bot` как `richmsg`. | Фактически устаревший слой передовых экранов; граница с `mdhtml` неясна (два пакета для богатых сообщений). |

## God nodes (самые связанные абстракции)
1. `DB` — 309 рёбер (high betweenness 0.053), перекрёстный мост между сообществами.
2. `Bot` — 253 рёбер (high betweenness 0.051).
3. `Server` — 148 рёбер (high betweenness 0.037).
4. `Open()` — 144 рёбер.
5. `Service` — 109 рёбер.
6. `keyboard()` — 108 рёбер.
7. `button()` — 106 рёбер.
8. `Money` — 102 рёбер.
9. `Subject` — 66 рёбер.

## Критичные функции и контракты (сводка developer-а)
| Компонент | Функция / контракт | Где вызывается | Тесты |
|---|---|---|---|
| `cmd/vivid/main.go` | `run()` — композиция всего сервиса; ветка `doctor` | точка входа | нет unit-тестов для `cmd/*` (покрытие только ручным запуском/дымом) |
| `internal/storage` | `Open(ctx, DSN) (*DB, error)` — пул pgx (16/1 коннектов) + миграции + `MigrateSubjects` | `cmd/vivid`, `cmd/dbcheck`, `cmd/websmoke`, `cmd/screenlab` | `storage_test` (схема `storage_test`, требует `TEST_DATABASE_URL`) |
| `internal/storage` | `EnsureTelegramSubject(tgID) (Subject, error)` — единый владелец (upsert аккаунта + `ref_code`) | `payments.Service`, `web.Server.withSession`, `cmd/screenlab` | `storage_test.go` |
| `internal/bot` | `Bot` struct / `bot.New(api, db, cfg, pay) *Bot` / `NewSupport` | `cmd/vivid` | `business_flow_test`, `card_journey_test` и др. (схема `bot_test`, через `testdb`) |
| `internal/web` | `Server` / `web.New(db, pay, cfg, logger, Notifier) (*Server, error)` — ~60 маршрутов, middleware, graceful shutdown | `cmd/vivid`, `cmd/websmoke`, `cmd/screenlab` | `web_test` (схема `web_test`), `smoke_test.go` (httptest без БД) |
| `internal/payments` | `Service`, `Panel`, `Registry`, `BuildRegistry` | `bot`, `web`, `jobs` | `service_test` (схема `payments_test`, требует `TEST_DATABASE_URL`), `provision_db_test.go` |
| `internal/domain` | `Money`, `FromRubles`, `ApplyDiscount`, `GuideCustomer` | `payments`, `bot`, `web` | `money_test`, `customer_test` (без БД) |
| `internal/config` | `Load`, `NewSource`, `ParseBytes` | все пакеты | `config_test` (без БД) |

JS-тесты: `internal/bot/widgets/interface.test.cjs`, `internal/web/static/*.test.cjs` — запускаются `make test` / `make test-db` после `go test ./...`.

## Архитектурные риски и спорные решения
1. Жирный `*storage.DB` без репозиторных интерфейсов — `payments.Service`, `bot.Bot`, `web.Server` принимают конкретный `*storage.DB`; unit-тестирование без реальной БД затруднено.
2. Бот не разделён на покупки и поддержку — `NewSupport` создаёт тот же тип `Bot` с другим `role`; всё в одном пакете (связность 0.06). Документы планируют разделение, код ещё не отражает.
3. Циклы импортов в тестах `internal/storage` (`accounts_test.go` ↔ `campaigns_test.go` и др.) — тестовая проблема, не боевого кода.
4. `config.Settings` — монолитная структура (>70 полей) со смешанными проблемами; `EnableRuntime()` вызывается в двух точках (`main` и `web.New`); граница «только окружение vs переопределения из БД» не документирована.
5. Два пакета богатых сообщений — `mdhtml` и `botui/legacy/transport` оба генерируют UI-разметку; граница неясна.
6. Терпимый парсинг ответов Remnawave — неизвестные поля молча отбрасываются; изменения API панели могут просачиваться без ошибок.
7. `screenlab` жёстко завязан на порт 55439 и БД `vivid_ui_lab` — параметры неконфигурируемы.
8. `doctor` дублирует чтение env вместо использования `config.Load` — осознанно (работа на неполной конфигурации), но логика не共享ется, риск расхождения проверок.

## Критерий готовности карты
`go build ./...` — exit 0. Граф собран через `graphify update .` (без LLM, локально), свежий на коммит `691c3c1`.
