BIN := bin/vivid
PORT ?= 8080

# Тестовая база: тесты с базой пропускаются, если адрес не задан.
TEST_DB ?= postgres://postgres@localhost:5432/vivid_test?sslmode=disable

.PHONY: build run fmt vet test test-db test-race tidy check docker-up docker-down theme-new theme-preview

# Новая тема на основе starter: make theme-new NAME=mybrand
theme-new:
	@bash scripts/theme-new.sh "$(NAME)"

# Живой сайт с демо-данными в изолированной БД, без Telegram и production-настроек.
theme-preview:
	@if [ -z "$(NAME)" ]; then \
		echo "Укажите тему: make theme-preview NAME=mybrand PORT=8080" >&2; \
		exit 2; \
	fi
	@if [ ! -d "web/themes/$(NAME)" ]; then \
		echo "Тема не найдена: web/themes/$(NAME). Создайте её: make theme-new NAME=$(NAME)" >&2; \
		exit 1; \
	fi
	@if [ -z "$$VIVID_LAB_DATABASE_URL" ]; then \
		echo "Нужна изолированная локальная PostgreSQL-база vivid_ui_lab на порту 55439." >&2; \
		echo "Пример: export VIVID_LAB_DATABASE_URL='postgres://user:password@127.0.0.1:55439/vivid_ui_lab?sslmode=disable'" >&2; \
		exit 2; \
	fi
	@echo "Превью темы web/themes/$(NAME): http://127.0.0.1:$(PORT)/"
	@echo "После изменения theme.json или шаблонов перезапустите команду; CSS обновляется перезагрузкой страницы."
	@echo "Остановка: Ctrl+C. Админка с демо-сессией: http://127.0.0.1:$(PORT)/admin"
	@go run ./cmd/screenlab -serve -port "$(PORT)" -theme "web/themes/$(NAME)"

# Полная локальная проверка перед пушем: то же, что CI (без race и govulncheck).
check: build vet test

build:
	go build -trimpath -o $(BIN) ./cmd/vivid

run:
	go run ./cmd/vivid

fmt:
	gofmt -w cmd internal

vet:
	go vet ./...

test:
	go test ./...
	node --test internal/bot/widgets/interface.test.cjs internal/web/static/*.test.cjs

# Тесты с настоящей базой: схемы, миграции, выдача заказов.
test-db:
	REQUIRE_TEST_DATABASE=true TEST_DATABASE_URL="$(TEST_DB)" go test ./...
	node --test internal/bot/widgets/interface.test.cjs internal/web/static/*.test.cjs

test-race:
	REQUIRE_TEST_DATABASE=true TEST_DATABASE_URL="$(TEST_DB)" go test -race ./...

tidy:
	go mod tidy

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down
