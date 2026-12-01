package web

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toonbr1me/vivid-go-bot/internal/config"
)

func publicTestServer(t *testing.T, cfg *config.Settings) *Server {
	t.Helper()
	if cfg == nil {
		cfg = &config.Settings{}
	}
	r, err := newRenderer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{
		cfg: cfg, render: r, mux: http.NewServeMux(), log: slog.Default(),
		limit: newRateLimiter(), oauth: newOAuthStates(), hub: newLiveHub(),
	}
	s.routes()
	return s
}

func TestLegalDefaultsHaveReferenceStructure(t *testing.T) {
	if err := validateLegalDefaults(); err != nil {
		t.Fatal(err)
	}
}

func TestBuiltinLegalPagesRenderBrandAndSections(t *testing.T) {
	s := publicTestServer(t, &config.Settings{
		BrandName: "Север VPN", LegalEntity: "ООО «Пример»",
		SupportEmail: "help@example.com", SupportUser: "north_support",
		SiteBaseURL: "https://vpn.example.com",
	})
	for _, tc := range []struct {
		path string
		want []string
	}{
		{"/terms", []string{"Север VPN", "ООО «Пример»", "vpn.example.com", "help@example.com", "@north_support", "1. Предмет соглашения и подписка", "4. Продление, автопродление", "5. Ошибочные платежи и возвраты", "8. Ограничение ответственности", "9. Обратная связь"}},
		{"/privacy", []string{"Север VPN", "ООО «Пример»", "vpn.example.com", "1. Какие данные обрабатываются", "2. Цели и основания обработки", "10. Обратная связь", "vivid_session"}},
		{"/cookies", []string{"Север VPN", "vpn.example.com", "1. Какие cookies устанавливает сайт", "vivid_csrf", "3. Обратная связь"}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("код = %d, тело = %s", rec.Code, rec.Body.String())
			}
			body := rec.Body.String()
			for _, want := range tc.want {
				if !strings.Contains(body, want) {
					t.Errorf("на странице нет %q", want)
				}
			}
			for _, unwanted := range []string{"Берлога", "berlogapn", "{{BrandName}}", "Документ ещё не опубликован"} {
				if strings.Contains(body, unwanted) {
					t.Errorf("на странице осталось %q", unwanted)
				}
			}
			for _, link := range []string{`href="/terms"`, `href="/privacy"`, `href="/cookies"`} {
				if !strings.Contains(body, link) {
					t.Errorf("в общем layout нет ссылки %s", link)
				}
			}
		})
	}
}

func TestExternalLegalURLsKeepRedirectBehavior(t *testing.T) {
	s := publicTestServer(t, &config.Settings{
		TermsURL: "https://legal.example/terms", PrivacyURL: "https://legal.example/privacy",
	})
	for path, location := range map[string]string{
		"/terms": "https://legal.example/terms", "/privacy": "https://legal.example/privacy",
	} {
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != location {
			t.Errorf("%s: код = %d, Location = %q", path, rec.Code, rec.Header().Get("Location"))
		}
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/cookies", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Использование cookies") {
		t.Fatalf("локальная страница cookies недоступна: %d", rec.Code)
	}
}

func TestLegacyLegalTextStillOverridesDefaults(t *testing.T) {
	dir := t.TempDir()
	body := `{"terms_text":"Первый абзац.\n\nВторой абзац."}`
	if err := os.WriteFile(filepath.Join(dir, "theme.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	s := publicTestServer(t, &config.Settings{WebDir: dir})
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/terms", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Первый абзац.") || strings.Contains(rec.Body.String(), "1. Предмет соглашения") {
		t.Fatalf("прежний terms_text не сохранён: %s", rec.Body.String())
	}
}

func TestThemeLegalDataOverridesBuiltinDocument(t *testing.T) {
	dir := t.TempDir()
	body := `{"brand":"Тема","terms_text":"Старый текст","data":{"legal":{"terms":{"title":"Особые условия темы","updated":"1 января 2027 года","intro":"Текст из theme.json","sections":[{"id":"custom","title":"Особый раздел","paragraphs":["Условие темы"]}]}}}}`
	if err := os.WriteFile(filepath.Join(dir, "theme.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	s := publicTestServer(t, &config.Settings{WebDir: dir})
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/terms", nil))
	body = rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "Особые условия темы") || !strings.Contains(body, "Условие темы") {
		t.Fatalf("данные темы не применены: %s", body)
	}
	if strings.Contains(body, "1. Предмет соглашения") {
		t.Fatal("встроенный документ перекрыл данные темы")
	}
}

func TestBerlogaLegalRoutesStillRender(t *testing.T) {
	s := publicTestServer(t, &config.Settings{WebDir: filepath.Join("..", "..", "web", "themes", "berloga")})
	for _, path := range []string{"/terms", "/privacy", "/cookies"} {
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Берлога") || !strings.Contains(rec.Body.String(), "vivid_session") && path != "/terms" {
			t.Fatalf("%s: код = %d, фирменный документ не отрисован", path, rec.Code)
		}
		if strings.Contains(rec.Body.String(), "Документ ещё не опубликован") {
			t.Fatalf("%s: отображается заглушка", path)
		}
	}
}
