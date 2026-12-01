// Package doctor проверяет окружение и внешние подключения без загрузки
// полной конфигурации и без применения миграций.
package doctor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const checkTimeout = 10 * time.Second

type status string

const (
	statusOK   status = "OK"
	statusFail status = "FAIL"
	statusSkip status = "SKIP"
)

type result struct {
	status  status
	message string
}

type httpDoer interface {
	Do(*http.Request) (*http.Response, error)
}

type database interface {
	Ping(context.Context) error
	QueryRow(context.Context, string, ...any) pgx.Row
	Close(context.Context) error
}

type connectFunc func(context.Context, string) (database, error)

type runner struct {
	getenv          func(string) string
	telegramHTTP    httpDoer
	panelHTTP       httpDoer
	telegramBaseURL string
	connect         connectFunc
}

func newRunner() *runner {
	client := &http.Client{Timeout: checkTimeout}
	return &runner{
		getenv:          os.Getenv,
		telegramHTTP:    client,
		panelHTTP:       client,
		telegramBaseURL: "https://api.telegram.org",
		connect: func(ctx context.Context, databaseURL string) (database, error) {
			return pgx.Connect(ctx, databaseURL)
		},
	}
}

// Run выполняет все проверки и возвращает код выхода процесса.
// Настройки читаются непосредственно из окружения: config.Load здесь нарочно
// не используется, чтобы диагностика работала и на неполной конфигурации.
func Run(ctx context.Context, output io.Writer) int {
	return run(ctx, output, newRunner())
}

func run(ctx context.Context, output io.Writer, r *runner) int {
	fmt.Fprintln(output, "Диагностика vivid")
	results := r.checkAll(ctx)
	for _, item := range results {
		fmt.Fprintf(output, "[%s] %s\n", item.status, item.message)
	}
	if exitCode(results) != 0 {
		fmt.Fprintln(output, "\nИтог: есть ошибки. Исправьте пункты FAIL и запустите doctor повторно.")
		return 1
	}
	fmt.Fprintln(output, "\nИтог: ошибок не найдено. Пункты SKIP не влияют на результат.")
	return 0
}

func exitCode(results []result) int {
	for _, item := range results {
		if item.status == statusFail {
			return 1
		}
	}
	return 0
}

func (r *runner) checkAll(ctx context.Context) []result {
	results := []result{r.checkTelegram(ctx), r.checkDatabase(ctx), r.checkPanel(ctx)}
	results = append(results, r.checkPayments()...)
	results = append(results, r.checkPublicURLs()...)
	return append(results, r.checkMetrics())
}

func (r *runner) checkTelegram(ctx context.Context) result {
	token := strings.TrimSpace(r.getenv("BOT_TOKEN"))
	if token == "" {
		return fail("Telegram: BOT_TOKEN не задан. Создайте бота через @BotFather и добавьте токен в окружение или .env.")
	}

	requestCtx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	// Токен является частью URL Telegram Bot API. Ошибки транспорта и ответы
	// Telegram не выводим дословно, чтобы секрет не попал в терминал или логи.
	endpoint := strings.TrimRight(r.telegramBaseURL, "/") + "/bot" + token + "/getMe"
	request, err := http.NewRequestWithContext(requestCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fail("Telegram: не удалось подготовить запрос getMe. Проверьте BOT_TOKEN и доступность api.telegram.org.")
	}
	response, err := r.telegramHTTP.Do(request)
	if err != nil {
		return fail("Telegram: getMe не выполнен (сеть, DNS или таймаут 10 с). Проверьте доступ к api.telegram.org; если сеть доступна, перевыпустите и проверьте BOT_TOKEN.")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fail(fmt.Sprintf("Telegram: getMe вернул HTTP %d. Проверьте BOT_TOKEN; при HTTP 401/404 перевыпустите токен через @BotFather.", response.StatusCode))
	}

	var payload struct {
		OK     bool `json:"ok"`
		Result struct {
			Username string `json:"username"`
		} `json:"result"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&payload); err != nil || !payload.OK {
		return fail("Telegram: getMe вернул неожиданный ответ. Проверьте BOT_TOKEN и что запрос идёт к официальному Bot API.")
	}
	if payload.Result.Username == "" {
		return ok("Telegram: BOT_TOKEN принят, getMe выполнен (username бота не возвращён).")
	}
	return ok("Telegram: BOT_TOKEN принят, бот @" + payload.Result.Username + " доступен.")
}

func (r *runner) checkDatabase(ctx context.Context) result {
	databaseURL := strings.TrimSpace(r.getenv("DATABASE_URL"))
	if databaseURL == "" {
		return fail("PostgreSQL: DATABASE_URL не задан. Укажите строку подключения, например postgres://user:password@host:5432/vivid?sslmode=disable.")
	}

	requestCtx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	// Ошибки pgx могут содержать части строки подключения, поэтому наружу
	// выводим только безопасное описание действия, а не исходную ошибку.
	connection, err := r.connect(requestCtx, databaseURL)
	if err != nil {
		return fail("PostgreSQL: подключение не установлено. Проверьте формат DATABASE_URL, учётные данные, TLS, DNS и доступность сервера.")
	}
	defer connection.Close(context.Background())
	if err := connection.Ping(requestCtx); err != nil {
		return fail("PostgreSQL: ping не прошёл. Проверьте учётные данные и права пользователя из DATABASE_URL.")
	}
	var table *string
	if err := connection.QueryRow(requestCtx, "SELECT to_regclass('accounts')::text").Scan(&table); err != nil {
		return fail("PostgreSQL: не удалось проверить схему. Убедитесь, что пользователю из DATABASE_URL разрешено читать системный каталог.")
	}
	if table == nil || *table == "" {
		return fail("PostgreSQL: соединение работает, но таблица accounts отсутствует. Запустите vivid с этой DATABASE_URL, чтобы применить встроенные миграции.")
	}
	return ok("PostgreSQL: подключение и ping успешны, ключевая таблица accounts найдена.")
}

func (r *runner) checkPanel(ctx context.Context) result {
	baseURL := strings.TrimSpace(r.getenv("API_BASE_URL"))
	token := strings.TrimSpace(r.getenv("API_TOKEN"))
	if baseURL == "" && token == "" {
		return skip("Remnawave: API_BASE_URL и API_TOKEN не заданы; проверка панели пропущена. Для выдачи VPN-подписок заполните обе переменные.")
	}
	if baseURL == "" {
		return fail("Remnawave: задан API_TOKEN, но не задан API_BASE_URL. Укажите адрес панели, например https://panel.example.com.")
	}
	if token == "" {
		return fail("Remnawave: задан API_BASE_URL, но не задан API_TOKEN. Добавьте API-токен панели.")
	}

	requestCtx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	endpoint := strings.TrimRight(baseURL, "/") + "/api/external-squads"
	request, err := http.NewRequestWithContext(requestCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fail("Remnawave: API_BASE_URL имеет неверный формат. Укажите абсолютный HTTP(S)-адрес панели без учётных данных.")
	}
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Accept", "application/json")
	response, err := r.panelHTTP.Do(request)
	if err != nil {
		return fail("Remnawave: API недоступен (сеть, DNS, TLS или таймаут 10 с). Проверьте API_BASE_URL и доступность панели с этого сервера.")
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusOK:
		return ok("Remnawave: API доступен, запрос с API_TOKEN вернул HTTP 200.")
	case http.StatusUnauthorized:
		return ok("Remnawave: API доступен (HTTP 401). Соединение работает, но при ошибках выдачи подписок проверьте API_TOKEN.")
	default:
		return fail(fmt.Sprintf("Remnawave: API вернул HTTP %d. Проверьте API_BASE_URL (нужен корень панели без /api) и API_TOKEN.", response.StatusCode))
	}
}

func (r *runner) checkPayments() []result {
	providers := splitList(r.getenv("PAYMENT_PROVIDERS"))
	if boolean(r.getenv("TELEGRAM_STARS_ENABLED")) && !contains(providers, "stars") {
		providers = append(providers, "stars")
	}
	if len(providers) == 0 {
		return []result{skip("Платежи: PAYMENT_PROVIDERS пуст, платежи отключены. Для приёма оплат укажите wata, platega, yookassa или stars и их настройки.")}
	}

	results := make([]result, 0, len(providers))
	for _, provider := range providers {
		var required []string
		switch provider {
		case "wata":
			required = []string{"WATA_ACCESS_TOKEN"}
		case "platega":
			required = []string{"PLATEGA_MERCHANT_ID", "PLATEGA_SECRET"}
		case "yookassa":
			required = []string{"YOOKASSA_SHOP_ID", "YOOKASSA_SECRET_KEY"}
		case "stars":
			results = append(results, ok("Платежи: Telegram Stars выбраны, дополнительные ключи не требуются."))
			continue
		default:
			results = append(results, skip(fmt.Sprintf("Платежи: для провайдера %q проверка ключей не предусмотрена.", provider)))
			continue
		}
		missing := make([]string, 0, len(required))
		for _, name := range required {
			if strings.TrimSpace(r.getenv(name)) == "" {
				missing = append(missing, name)
			}
		}
		if len(missing) > 0 {
			results = append(results, fail(fmt.Sprintf("Платежи (%s): не заданы %s. Заполните переменные или удалите провайдера из PAYMENT_PROVIDERS.", provider, strings.Join(missing, ", "))))
			continue
		}
		results = append(results, ok(fmt.Sprintf("Платежи (%s): обязательные ключи заполнены (%s).", provider, strings.Join(required, ", "))))
	}
	return results
}

func (r *runner) checkPublicURLs() []result {
	results := make([]result, 0, 2)
	for _, name := range []string{"PUBLIC_BASE_URL", "SITE_BASE_URL"} {
		value := strings.TrimSpace(r.getenv(name))
		if value == "" {
			results = append(results, skip(name+": не задан. Для публичного сайта и корректных ссылок укажите https://ваш-домен."))
			continue
		}
		parsed, err := url.ParseRequestURI(value)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
			results = append(results, fail(name+": неверный формат URL. Укажите абсолютный адрес вида https://vpn.example.com без пробелов."))
			continue
		}
		if parsed.Scheme == "http" {
			results = append(results, ok(name+": URL синтаксически корректен, но используется небезопасный http; для рабочей установки перейдите на https."))
			continue
		}
		results = append(results, ok(name+": задан корректный HTTPS-адрес."))
	}
	return results
}

func (r *runner) checkMetrics() result {
	if strings.TrimSpace(r.getenv("METRICS_TOKEN")) == "" {
		return skip("Метрики: METRICS_TOKEN не задан, доступ к /metrics отключён. Задайте токен, если нужен Prometheus.")
	}
	return ok("Метрики: METRICS_TOKEN задан, /metrics защищён Bearer-токеном.")
}

func splitList(value string) []string {
	parts := strings.FieldsFunc(value, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n'
	})
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if item := strings.TrimSpace(part); item != "" {
			result = append(result, item)
		}
	}
	return result
}

func boolean(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func contains(items []string, wanted string) bool {
	for _, item := range items {
		if item == wanted {
			return true
		}
	}
	return false
}

func ok(message string) result   { return result{status: statusOK, message: message} }
func fail(message string) result { return result{status: statusFail, message: message} }
func skip(message string) result { return result{status: statusSkip, message: message} }
