package storage_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/testdb"
)

func TestSalesFunnelUsesExistingEventsAndPaymentHistory(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	now := time.Now()

	account := func(telegramID int64, createdAt time.Time) int64 {
		t.Helper()
		var id int64
		if err := db.Pool.QueryRow(ctx, `INSERT INTO accounts(telegram_id,created_at) VALUES($1,$2) RETURNING id`, telegramID, createdAt).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	view := func(subjectID int64, at time.Time, channel string) {
		t.Helper()
		if _, err := db.Pool.Exec(ctx, `INSERT INTO customer_journey(subject_id,step,channel,day,created_at) VALUES($1,'subscription_viewed',$2,$3::date,$3)`, subjectID, channel, at); err != nil {
			t.Fatal(err)
		}
	}
	order := func(id string, subjectID, telegramID int64, kind, provider, status string, amount int, createdAt time.Time, paidAt *time.Time) {
		t.Helper()
		var accountID any
		if subjectID > 0 {
			accountID = subjectID
		}
		if _, err := db.Pool.Exec(ctx, `INSERT INTO orders(
			order_id,provider,telegram_id,account_id,plan_id,kind,amount,currency,status,created_at,updated_at,paid_at
		) VALUES($1,$2,$3,$4,'30d',$5,$6,'RUB',$7,$8,$8,$9)`,
			id, provider, telegramID, accountID, kind, amount, status, createdAt, paidAt); err != nil {
			t.Fatal(err)
		}
	}

	a := account(91001, now.Add(-24*time.Hour))
	b := account(91002, now.AddDate(0, 0, -40))
	c := account(91003, now.AddDate(0, 0, -100))
	view(a, now.Add(-time.Hour), "bot")
	view(a, now.Add(-time.Hour), "web") // один клиент, несмотря на два канала
	view(b, now.AddDate(0, 0, -40), "bot")
	view(c, now.AddDate(0, 0, -100), "bot")

	oldA := now.AddDate(0, 0, -100)
	currentA := now.Add(-2 * time.Hour)
	order("a-first", a, 91001, "subscription", "yookassa", "provisioned", 100, oldA, &oldA)
	order("a-renewal", a, 91001, "subscription", "yookassa", "provisioned", 100, currentA, &currentA)
	// Дополнительный неоплаченный заказ не увеличивает число клиентов с заказом.
	order("a-pending", a, 91001, "subscription", "yookassa", "pending", 100, now, nil)

	oldB := now.AddDate(0, 0, -40)
	currentB := now.Add(-3 * time.Hour)
	order("b-first", b, 91002, "subscription", "platega", "provisioned", 100, oldB, &oldB)
	order("b-renewal", b, 91002, "subscription", "platega", "paid", 100, currentB, &currentB)

	currentC := now.Add(-4 * time.Hour)
	order("c-first", c, 91003, "subscription", "yookassa", "provisioned", 100, currentC, &currentC)

	// Это не этапы продажи подписки.
	order("a-device", a, 91001, "devices", "yookassa", "provisioned", 50, now, &now)
	order("a-trial", a, 91001, "subscription", "trial", "provisioned", 0, now, &now)
	order("anonymous", 0, 99999, "subscription", "yookassa", "paid", 100, now, &now)

	for _, tc := range []struct {
		days                                       int
		registered, viewed, ordered, paid, renewed int64
	}{
		{30, 1, 1, 3, 3, 2},
		{90, 2, 2, 3, 3, 2},
		{0, 3, 3, 3, 3, 2},
	} {
		t.Run(fmt.Sprintf("days=%d", tc.days), func(t *testing.T) {
			stats, err := db.SalesFunnel(ctx, tc.days)
			if err != nil {
				t.Fatal(err)
			}
			if stats.Registered != tc.registered || stats.Viewed != tc.viewed || stats.Ordered != tc.ordered || stats.Paid != tc.paid || stats.Renewed != tc.renewed {
				t.Fatalf("статистика = %+v, ожидалось registered=%d viewed=%d ordered=%d paid=%d renewed=%d",
					stats, tc.registered, tc.viewed, tc.ordered, tc.paid, tc.renewed)
			}
		})
	}
}
