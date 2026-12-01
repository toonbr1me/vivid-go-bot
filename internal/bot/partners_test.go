package bot

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/config"
	"github.com/toonbr1me/vivid-go-bot/internal/domain"
	"github.com/toonbr1me/vivid-go-bot/internal/testdb"
)

func TestPartnerCardShowsCabinetStatsAndRewardHistory(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	partner, err := db.CreatePartner(ctx, "Партнёр", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	code := "CABINET10"
	if err := db.CreatePromo(ctx, domain.PromoCode{
		Code: code, DiscountPercent: 10, IsActive: true, PartnerID: &partner.ID,
		RewardType: domain.RewardTypePercent, RewardValue: 2000, RewardScope: domain.RewardScopeAll,
	}); err != nil {
		t.Fatal(err)
	}
	paidClient, err := db.EnsureTelegramSubject(ctx, 8101)
	if err != nil {
		t.Fatal(err)
	}
	unpaidClient, err := db.EnsureTelegramSubject(ctx, 8102)
	if err != nil {
		t.Fatal(err)
	}
	for _, client := range []domain.Subject{paidClient, unpaidClient} {
		if err := db.CreatePartnerAttribution(ctx, client.ID, partner.ID, code, "bot"); err != nil {
			t.Fatal(err)
		}
	}

	now := time.Now()
	addOrder := func(orderID string, client domain.Subject, status string, at time.Time, withCode bool) {
		t.Helper()
		var promoCode any
		var paidAt any
		if withCode {
			promoCode = code
		}
		if status == domain.OrderPaid || status == domain.OrderProvisioned {
			paidAt = at
		}
		if _, err := db.Pool.Exec(ctx, `INSERT INTO orders(
			order_id,provider,telegram_id,account_id,plan_id,kind,amount,currency,status,promo_code,created_at,paid_at
		) VALUES($1,'yookassa',$2,$3,'30d','subscription',10000,'RUB',$4,$5,$6,$7)`,
			orderID, client.TelegramID, client.ID, status, promoCode, at, paidAt); err != nil {
			t.Fatal(err)
		}
	}
	const recentOrder = "partner-recent-order-123456"
	addOrder(recentOrder, paidClient, domain.OrderPaid, now.Add(-time.Hour), true)
	addOrder("partner-old-order-123456", paidClient, domain.OrderProvisioned, now.Add(-40*24*time.Hour), true)
	addOrder("partner-cancelled-order-123456", paidClient, domain.OrderPaid, now.Add(-2*time.Hour), true)
	addOrder("partner-pending-order-123456", unpaidClient, domain.OrderPending, now.Add(-time.Hour), false)
	for _, reward := range []struct {
		orderID string
		amount  domain.Money
	}{
		{recentOrder, 1000},
		{"partner-old-order-123456", 2000},
		{"partner-cancelled-order-123456", 500},
	} {
		if _, err := db.CreditPartnerReward(ctx, partner.ID, reward.orderID, &paidClient.ID, reward.amount, nil); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Pool.Exec(ctx, `UPDATE partner_rewards SET created_at=$2 WHERE order_id=$1`,
		"partner-old-order-123456", now.Add(-40*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Pool.Exec(ctx, `UPDATE partner_rewards SET status='cancelled' WHERE order_id=$1`,
		"partner-cancelled-order-123456"); err != nil {
		t.Fatal(err)
	}

	stats, err := db.PartnerCabinetStats(ctx, partner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Clients != 2 || stats.PaidClients != 1 {
		t.Errorf("клиенты = %d, оплатили = %d; ждали 2 и 1", stats.Clients, stats.PaidClients)
	}
	if stats.Rewarded != 3000 || stats.Rewarded30Days != 1000 || stats.Accrued != 3000 {
		t.Errorf("неверные суммы: %+v", stats)
	}
	rewards, err := db.PartnerRewards(ctx, partner.ID, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(rewards) != 3 || rewards[0].PromoCode == nil || *rewards[0].PromoCode != code {
		t.Fatalf("в истории нет промокода заказа: %+v", rewards)
	}

	b := &Bot{db: db, cfg: &config.Settings{
		BotStyle: "legacy", Currency: "RUB", BotUsername: "vivid_bot", SiteBaseURL: "https://example.com",
	}}
	text, _ := b.partnerCard(ctx, partner.ID)
	for _, want := range []string{
		"Привлечено клиентов: 2", "Оплатили: 1 (конверсия: 50.0%)",
		"Начислено всего: " + priceText(3000, "RUB"),
		"За последние 30 дней: " + priceText(1000, "RUB"),
		"Доступно к выплате: " + priceText(0, "RUB"),
		"Ожидает зачисления: " + priceText(3000, "RUB"),
		"Последние начисления:", "код <code>CABINET10</code>",
		"заказ <code>" + shortID(recentOrder) + "</code>",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("в карточке нет %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "8101") || strings.Contains(text, recentOrder) {
		t.Errorf("в истории раскрыт клиент или полный заказ: %s", text)
	}

	partnerSubject, err := db.EnsureTelegramSubject(ctx, 8199)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.LinkPartnerSubject(ctx, partner.ID, partnerSubject.ID); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateWithdrawal(ctx, partnerSubject.ID, partnerSubject.TelegramID, "partner", "card", "secret", 500); err != nil {
		t.Fatal(err)
	}
	stats, err = db.PartnerCabinetStats(ctx, partner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Balance != 3000 || stats.PendingWithdrawals != 500 || stats.Accrued != 0 {
		t.Fatalf("баланс и выплаты: %+v", stats)
	}
	text, _ = b.partnerCard(ctx, partner.ID)
	for _, want := range []string{
		"Доступно к выплате: " + priceText(2500, "RUB"),
		"Ожидает зачисления: " + priceText(0, "RUB"),
		"Заявки на выплату ожидают решения: " + priceText(500, "RUB"),
	} {
		if !strings.Contains(text, want) {
			t.Errorf("после привязки в карточке нет %q:\n%s", want, text)
		}
	}
}

func TestPartnerCardEmptyStatePointsToInvitationLinks(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	partner, err := db.CreatePartner(ctx, "Новый партнёр", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CreatePromo(ctx, domain.PromoCode{
		Code: "NEWCODE", DiscountPercent: 10, IsActive: true, PartnerID: &partner.ID,
		RewardType: domain.RewardTypePercent, RewardValue: 2000, RewardScope: domain.RewardScopeAll,
	}); err != nil {
		t.Fatal(err)
	}
	b := &Bot{db: db, cfg: &config.Settings{
		BotStyle: "legacy", Currency: "RUB", BotUsername: "vivid_bot", SiteBaseURL: "https://example.com",
	}}
	text, _ := b.partnerCard(ctx, partner.ID)
	for _, want := range []string{
		"Пока пусто", "Поделитесь ссылкой для приглашений",
		"https://t.me/vivid_bot?start=promo_NEWCODE", "https://example.com/?ref=NEWCODE",
		"Оплатили: 0 (конверсия: —)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("в пустом кабинете нет %q:\n%s", want, text)
		}
	}
}
