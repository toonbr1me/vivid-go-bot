package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/config"
	"github.com/toonbr1me/vivid-go-bot/internal/storage"
)

func TestFunnelConversions(t *testing.T) {
	steps := buildAdminFunnelSteps(storage.SalesFunnelStats{Registered: 10, Viewed: 5, Ordered: 2, Paid: 1, Renewed: 1})
	want := []string{"", "50.0%", "40.0%", "50.0%", "100.0%"}
	for i := range steps {
		if steps[i].Conversion != want[i] {
			t.Errorf("этап %s: конверсия %q, ожидалось %q", steps[i].Key, steps[i].Conversion, want[i])
		}
	}
	if got := funnelConversion(1, 0); got != "—" {
		t.Errorf("нулевая база: %q", got)
	}
}

func TestWinbackConversions(t *testing.T) {
	steps := buildAdminWinbackSteps([]storage.WinbackStepStats{{Step: 1, Sent: 4, Returned: 1}, {Step: 2}})
	if len(steps) != 2 || steps[0].Conversion != "25.0%" || steps[1].Conversion != "—" {
		t.Fatalf("конверсии winback: %+v", steps)
	}
}

func TestAdminFunnelTemplateRendersInBuiltinAndBerlogaThemes(t *testing.T) {
	for _, dir := range []string{t.TempDir(), filepath.Join("..", "..", "web", "themes", "berloga")} {
		r, err := newRenderer(&config.Settings{WebDir: dir})
		if err != nil {
			t.Fatal(err)
		}
		data := adminFunnelData{
			Period: parseFunnelPeriod("30d"), Periods: funnelPeriods(),
			Steps:   buildAdminFunnelSteps(storage.SalesFunnelStats{Registered: 4, Viewed: 3, Ordered: 2, Paid: 1, Renewed: 1}),
			Winback: buildAdminWinbackSteps([]storage.WinbackStepStats{{Step: 1, Sent: 4, Returned: 1}}),
		}
		rec := httptest.NewRecorder()
		if err := r.render(rec, http.StatusOK, "admin_funnel.html", pageData{Site: r.theme, Staff: adminSession{Owner: true}, Now: time.Now(), Data: data}); err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		body := rec.Body.String()
		for _, want := range []string{
			"Воронка продаж", "accounts.created_at", "subscription_viewed", "Повторная оплата",
			"Возвраты (winback)", "<td>1</td><td>4</td><td>1</td><td>25.0%</td>",
			`href="/admin/funnel?period=30d" aria-current="true"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: нет %q", dir, want)
			}
		}
	}
}

func TestAdminFunnelPageUsesSelectedPeriod(t *testing.T) {
	s, db := testServer(t)
	ctx := context.Background()
	owner, err := db.EnsureTelegramSubject(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	customer, err := db.EnsureTelegramSubject(ctx, 91010)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.RecordJourney(ctx, customer.ID, "subscription_viewed", "bot", ""); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if _, err := db.Pool.Exec(ctx, `INSERT INTO orders(
		order_id,provider,telegram_id,account_id,plan_id,kind,amount,currency,status,created_at,updated_at,paid_at
	) VALUES('funnel-page','yookassa',$1,$2,'30d','subscription',100,'RUB','provisioned',$3,$3,$3)`, customer.TelegramID, customer.ID, now); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Pool.Exec(ctx, `INSERT INTO winback_touches(
		subject_id,telegram_id,step,expired_at,origin_order_id,status,sent_at,returned_at
	) VALUES
		($1,$2,1,$3,'funnel-page','sent',$4,$5),
		($1,$2,1,$6,'funnel-page','sent',$4,NULL)`,
		customer.ID, customer.TelegramID, now.Add(-24*time.Hour), now.Add(-20*time.Hour),
		now.Add(-time.Hour), now.Add(-48*time.Hour)); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/admin/funnel?period=30d", nil)
	req.AddCookie(sessionCookieFor(t, db, owner.ID))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("код = %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		"Воронка продаж", "Старт бота / регистрация", "Создан заказ на подписку",
		"Возвраты (winback)", "<td>1</td><td>2</td><td>1</td><td>50.0%</td>",
		`href="/admin/funnel?period=30d" aria-current="true"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("на странице нет %q", want)
		}
	}

	req = httptest.NewRequest(http.MethodGet, "/admin/funnel?period=unknown", nil)
	req.AddCookie(sessionCookieFor(t, db, owner.ID))
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `href="/admin/funnel?period=7d" aria-current="true"`) {
		t.Fatal("неизвестный период не заменён на 7 дней")
	}
}
