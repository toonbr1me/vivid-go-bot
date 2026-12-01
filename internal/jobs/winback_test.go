package jobs

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/domain"
	"github.com/toonbr1me/vivid-go-bot/internal/storage"
	"github.com/toonbr1me/vivid-go-bot/internal/testdb"
)

func testWinbackOptions() winbackOptions {
	return winbackOptions{
		enabled:           true,
		days:              []int{3, 7, 14},
		attributionWindow: 72 * time.Hour,
		texts:             []string{"шаг 1", "шаг 2", "шаг 3"},
	}
}

func paidWinbackOrder(t *testing.T, db *storage.DB, telegramID int64, orderID string, paidAt time.Time) {
	t.Helper()
	ctx := context.Background()
	subject, err := db.SubjectByTelegramID(ctx, telegramID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.CreateOrder(ctx, domain.Order{
		OrderID: orderID, Provider: "yookassa", TelegramID: &telegramID,
		AccountID: &subject.ID, PlanID: "30d", Kind: domain.KindSubscription,
		Amount: domain.FromRubles(300), OriginalAmount: domain.FromRubles(300),
		Currency: "RUB", Status: domain.OrderPending,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.MarkPaid(ctx, orderID, "transaction-"+orderID, paidAt); err != nil {
		t.Fatal(err)
	}
}

func requireWinbackStats(t *testing.T, db *storage.DB, want []storage.WinbackStepStats) {
	t.Helper()
	got, err := db.WinbackStats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("статистика = %+v, ждали %+v", got, want)
	}
}

func TestWinbackOptionsFromEnv(t *testing.T) {
	t.Setenv(winbackEnabledEnv, "true")
	t.Setenv(winbackDaysEnv, "5, 10, 21")
	t.Setenv(winbackAttributionEnv, "4")
	t.Setenv("WINBACK_STEP_1_TEXT", "первый оффер")
	options, err := winbackOptionsFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(options.days) != "[5 10 21]" || options.attributionWindow != 96*time.Hour {
		t.Fatalf("настройки = %+v", options)
	}
	if options.texts[0] != "первый оффер" || options.texts[1] == "" || options.texts[2] == "" {
		t.Fatalf("тексты = %+v", options.texts)
	}

	t.Setenv(winbackEnabledEnv, "off")
	t.Setenv(winbackDaysEnv, "не важно при отключении")
	options, err = winbackOptionsFromEnv()
	if err != nil || options.enabled {
		t.Fatalf("отключение = %+v, %v", options, err)
	}
}

func TestWinbackRejectsUnorderedDays(t *testing.T) {
	if _, err := parseWinbackDays("3,3,14"); err == nil {
		t.Fatal("повторяющиеся дни приняты")
	}
	if _, err := parseWinbackDays("7,3"); err == nil {
		t.Fatal("убывающие дни приняты")
	}
}

func TestWinbackScheduleAndIdempotency(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	provisionedOrder(t, db, 47101, now.Add(-3*24*time.Hour))
	sender := &captureSender{}
	options := testWinbackOptions()

	if err := runWinbackReminders(ctx, db, sender, now.Add(-time.Minute), options); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 0 {
		t.Fatal("касание отправлено до третьего дня")
	}
	if err := runWinbackReminders(ctx, db, sender, now, options); err != nil {
		t.Fatal(err)
	}
	if err := runWinbackReminders(ctx, db, sender, now, options); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 1 || sender.sent[0] != "шаг 1" {
		t.Fatalf("первый шаг = %q", sender.sent)
	}
	// FinishWinbackTouch пишет реальный now() БД, который чуть позже захваченного
	// выше now. Приводим доставку к логическим часам теста перед проверкой границы.
	if _, err := db.Pool.Exec(ctx, `UPDATE winback_touches SET sent_at = $1 WHERE step = 1`, now); err != nil {
		t.Fatal(err)
	}

	if err := runWinbackReminders(ctx, db, sender, now.Add(4*24*time.Hour-time.Minute), options); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 1 {
		t.Fatal("второй шаг отправлен раньше седьмого дня")
	}
	if err := runWinbackReminders(ctx, db, sender, now.Add(4*24*time.Hour), options); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 2 || sender.sent[1] != "шаг 2" {
		t.Fatalf("второй шаг = %q", sender.sent)
	}
	// В тесте now смещён вручную; синхронизируем фактическую дату доставки.
	if _, err := db.Pool.Exec(ctx, `UPDATE winback_touches SET sent_at = $1 WHERE step = 2`, now.Add(4*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := runWinbackReminders(ctx, db, sender, now.Add(11*24*time.Hour-time.Minute), options); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 2 {
		t.Fatal("третий шаг отправлен раньше четырнадцатого дня")
	}
	if err := runWinbackReminders(ctx, db, sender, now.Add(11*24*time.Hour), options); err != nil {
		t.Fatal(err)
	}
	if err := runWinbackReminders(ctx, db, sender, now.Add(30*24*time.Hour), options); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 3 || sender.sent[2] != "шаг 3" {
		t.Fatalf("цепочка = %q", sender.sent)
	}
	requireWinbackStats(t, db, []storage.WinbackStepStats{{Step: 1, Sent: 1}, {Step: 2, Sent: 1}, {Step: 3, Sent: 1}})
}

func TestWinbackLateStartDoesNotCollapseChain(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	provisionedOrder(t, db, 47102, now.Add(-30*24*time.Hour))
	sender := &captureSender{}
	options := testWinbackOptions()
	for _, at := range []time.Time{now, now.Add(time.Hour), now.Add(24 * time.Hour)} {
		if err := runWinbackReminders(ctx, db, sender, at, options); err != nil {
			t.Fatal(err)
		}
	}
	if len(sender.sent) != 1 {
		t.Fatalf("после позднего запуска отправлено %d касаний, ждали 1", len(sender.sent))
	}
}

func TestWinbackSkipsAlreadyReturnedBeforeFirstTouch(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	telegramID := int64(47103)
	provisionedOrder(t, db, telegramID, now.Add(-3*24*time.Hour))
	paidWinbackOrder(t, db, telegramID, "returned-before-touch", now)
	sender := &captureSender{}
	if err := runWinbackReminders(ctx, db, sender, now, testWinbackOptions()); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 0 {
		t.Fatal("касание отправлено после продления")
	}
}

func TestWinbackStopsAfterReturnAndCountsConversion(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	telegramID := int64(47104)
	provisionedOrder(t, db, telegramID, now.Add(-3*24*time.Hour))
	sender := &captureSender{}
	options := testWinbackOptions()
	if err := runWinbackReminders(ctx, db, sender, now, options); err != nil {
		t.Fatal(err)
	}
	paidWinbackOrder(t, db, telegramID, "returned-after-first", now.Add(time.Hour))
	if err := db.AttributeWinbackReturns(ctx, now.Add(2*time.Hour), options.attributionWindow); err != nil {
		t.Fatal(err)
	}
	if err := runWinbackReminders(ctx, db, sender, now.Add(30*24*time.Hour), options); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 1 {
		t.Fatalf("после возврата цепочка продолжилась: %q", sender.sent)
	}
	requireWinbackStats(t, db, []storage.WinbackStepStats{{Step: 1, Sent: 1, Returned: 1}})
}

func TestWinbackAttributesReturnOnlyToLatestTouch(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	telegramID := int64(47105)
	provisionedOrder(t, db, telegramID, now.Add(-3*24*time.Hour))
	sender := &captureSender{}
	options := testWinbackOptions()
	options.days = []int{3, 4, 14}
	if err := runWinbackReminders(ctx, db, sender, now, options); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Pool.Exec(ctx, `UPDATE winback_touches SET sent_at = $1 WHERE step = 1`, now); err != nil {
		t.Fatal(err)
	}
	if err := runWinbackReminders(ctx, db, sender, now.Add(24*time.Hour), options); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 2 {
		t.Fatalf("касаний %d, ждали 2", len(sender.sent))
	}
	if _, err := db.Pool.Exec(ctx, `UPDATE winback_touches SET sent_at = $1 WHERE step = 2`, now.Add(24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	// Продление входит в окна обоих касаний, но засчитывается один раз — шагу 2.
	paidWinbackOrder(t, db, telegramID, "last-touch-return", now.Add(48*time.Hour))
	if err := db.AttributeWinbackReturns(ctx, now.Add(49*time.Hour), options.attributionWindow); err != nil {
		t.Fatal(err)
	}
	if err := db.AttributeWinbackReturns(ctx, now.Add(49*time.Hour), options.attributionWindow); err != nil {
		t.Fatal(err)
	}
	requireWinbackStats(t, db, []storage.WinbackStepStats{{Step: 1, Sent: 1}, {Step: 2, Sent: 1, Returned: 1}})
}

func TestWinbackReturnOutsideWindowIsNotAttributed(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	telegramID := int64(47106)
	provisionedOrder(t, db, telegramID, now.Add(-3*24*time.Hour))
	if err := runWinbackReminders(ctx, db, &captureSender{}, now, testWinbackOptions()); err != nil {
		t.Fatal(err)
	}
	paidWinbackOrder(t, db, telegramID, "late-return", now.Add(4*24*time.Hour))
	if err := db.AttributeWinbackReturns(ctx, now.Add(5*24*time.Hour), 72*time.Hour); err != nil {
		t.Fatal(err)
	}
	requireWinbackStats(t, db, []storage.WinbackStepStats{{Step: 1, Sent: 1}})
}

type countingWinbackSender struct {
	calls int
	err   error
}

func (s *countingWinbackSender) SendText(context.Context, int64, string) error {
	s.calls++
	return s.err
}

func TestWinbackFailedDeliveryDoesNotSpamImmediately(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	provisionedOrder(t, db, 47107, now.Add(-3*24*time.Hour))
	sender := &countingWinbackSender{err: errors.New("Forbidden: bot was blocked by the user")}
	options := testWinbackOptions()
	if err := runWinbackReminders(ctx, db, sender, now, options); err != nil {
		t.Fatal(err)
	}
	if err := runWinbackReminders(ctx, db, sender, now, options); err != nil {
		t.Fatal(err)
	}
	if sender.calls != 1 {
		t.Fatalf("при активном lease попыток %d, ждали 1", sender.calls)
	}
	if _, err := db.Pool.Exec(ctx, `UPDATE winback_touches SET lease_until = now() - interval '1 second'`); err != nil {
		t.Fatal(err)
	}
	sender.err = nil
	if err := runWinbackReminders(ctx, db, sender, now, options); err != nil {
		t.Fatal(err)
	}
	if sender.calls != 2 {
		t.Fatalf("после lease попыток %d, ждали 2", sender.calls)
	}
	requireWinbackStats(t, db, []storage.WinbackStepStats{{Step: 1, Sent: 1}})
}
