package doctor

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func environment(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func TestRunWithoutRequiredEnvironmentFailsWithoutNetwork(t *testing.T) {
	r := &runner{getenv: environment(map[string]string{})}
	var output bytes.Buffer
	if code := run(context.Background(), &output, r); code != 1 {
		t.Fatalf("код выхода = %d, ждали 1", code)
	}
	text := output.String()
	for _, wanted := range []string{
		"[FAIL] Telegram: BOT_TOKEN не задан",
		"[FAIL] PostgreSQL: DATABASE_URL не задан",
		"[SKIP] Remnawave:",
		"[SKIP] Платежи:",
		"[SKIP] Метрики:",
	} {
		if !strings.Contains(text, wanted) {
			t.Errorf("в выводе нет %q:\n%s", wanted, text)
		}
	}
}

func TestExitCodeIgnoresSkip(t *testing.T) {
	if code := exitCode([]result{ok("готово"), skip("не настроено")}); code != 0 {
		t.Fatalf("SKIP не должен влиять на код, получен %d", code)
	}
	if code := exitCode([]result{ok("готово"), fail("ошибка")}); code != 1 {
		t.Fatalf("FAIL должен давать код 1, получен %d", code)
	}
}

func TestPaymentProviderKeys(t *testing.T) {
	tests := []struct {
		name     string
		provider string
		values   map[string]string
		missing  string
	}{
		{name: "wata", provider: "wata", missing: "WATA_ACCESS_TOKEN"},
		{name: "platega", provider: "platega", values: map[string]string{"PLATEGA_MERCHANT_ID": "merchant"}, missing: "PLATEGA_SECRET"},
		{name: "yookassa", provider: "yookassa", values: map[string]string{"YOOKASSA_SECRET_KEY": "secret"}, missing: "YOOKASSA_SHOP_ID"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			values := test.values
			if values == nil {
				values = map[string]string{}
			}
			values["PAYMENT_PROVIDERS"] = test.provider
			results := (&runner{getenv: environment(values)}).checkPayments()
			if len(results) != 1 || results[0].status != statusFail || !strings.Contains(results[0].message, test.missing) {
				t.Fatalf("не найдена недостающая переменная %s: %+v", test.missing, results)
			}
		})
	}

	values := map[string]string{
		"PAYMENT_PROVIDERS":   "wata,platega,yookassa",
		"WATA_ACCESS_TOKEN":   "token",
		"PLATEGA_MERCHANT_ID": "merchant",
		"PLATEGA_SECRET":      "secret",
		"YOOKASSA_SHOP_ID":    "shop",
		"YOOKASSA_SECRET_KEY": "secret",
	}
	if code := exitCode((&runner{getenv: environment(values)}).checkPayments()); code != 0 {
		t.Fatal("заполненные ключи выбранных провайдеров не должны давать FAIL")
	}
}

func TestTelegramGetMe(t *testing.T) {
	const token = "secret-bot-token"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/bot"+token+"/getMe" {
			t.Errorf("неожиданный путь запроса: %s", request.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true,"result":{"username":"vivid_test_bot"}}`)
	}))
	defer server.Close()

	r := &runner{
		getenv:          environment(map[string]string{"BOT_TOKEN": token}),
		telegramHTTP:    server.Client(),
		telegramBaseURL: server.URL,
	}
	result := r.checkTelegram(context.Background())
	if result.status != statusOK || !strings.Contains(result.message, "@vivid_test_bot") {
		t.Fatalf("getMe: %+v", result)
	}
	if strings.Contains(result.message, token) {
		t.Fatal("токен попал в вывод")
	}
}

type failingHTTP struct {
	err error
}

func (f failingHTTP) Do(*http.Request) (*http.Response, error) { return nil, f.err }

func TestNetworkErrorsDoNotLeakSecrets(t *testing.T) {
	const token = "token-that-must-not-leak"
	r := &runner{
		getenv:          environment(map[string]string{"BOT_TOKEN": token}),
		telegramHTTP:    failingHTTP{err: errors.New("request to /bot" + token + "/getMe failed")},
		telegramBaseURL: "https://api.telegram.org",
	}
	result := r.checkTelegram(context.Background())
	if result.status != statusFail {
		t.Fatalf("сетевая ошибка должна давать FAIL: %+v", result)
	}
	if strings.Contains(result.message, token) {
		t.Fatal("ошибка транспорта раскрыла BOT_TOKEN")
	}
}

func TestPublicURLs(t *testing.T) {
	r := &runner{getenv: environment(map[string]string{
		"PUBLIC_BASE_URL": "http://vpn.example.com",
		"SITE_BASE_URL":   "not-a-url",
	})}
	results := r.checkPublicURLs()
	if len(results) != 2 || results[0].status != statusOK || !strings.Contains(results[0].message, "небезопасный http") {
		t.Fatalf("HTTP должен давать предупреждение без FAIL: %+v", results)
	}
	if results[1].status != statusFail || !strings.Contains(results[1].message, "SITE_BASE_URL") {
		t.Fatalf("неверный URL должен давать FAIL: %+v", results)
	}
}
