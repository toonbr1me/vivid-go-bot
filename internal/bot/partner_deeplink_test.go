package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/mymmrac/telego"
	"github.com/mymmrac/telego/telegohandler"
	"github.com/toonbr1me/vivid-go-bot/internal/config"
	"github.com/toonbr1me/vivid-go-bot/internal/domain"
	"github.com/toonbr1me/vivid-go-bot/internal/payments"
	"github.com/toonbr1me/vivid-go-bot/internal/storage"
	"github.com/toonbr1me/vivid-go-bot/internal/testdb"
)

// Партнёрская tg-ссылка ?start=promo_КОД: переход считается, новый человек
// записывается в привлечённые, повторный клик не дублирует запись.
func TestPartnerPromoDeepLinkCountsVisitAndClient(t *testing.T) {
	db := testdb.Open(t)
	base := context.Background()
	caller := &scriptedCaller{}
	api, _ := telego.NewBot("123456789:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", telego.WithAPICaller(caller))
	cfg := &config.Settings{BrandName: "Vivid", BotStyle: "legacy", BotCleanChat: true}
	registry, _ := payments.BuildRegistry(cfg, nil)
	b := New(api, db, cfg, payments.New(db, journeyPanel{}, registry, cfg))

	partner, err := db.CreatePartner(base, "Виталик", "", "", "")
	if err != nil {
		t.Fatalf("партнёр: %v", err)
	}
	promo := domain.PromoCode{
		Code: "VITALIK10", DiscountPercent: 10, IsActive: true,
		PartnerID: &partner.ID, RewardType: domain.RewardTypePercent,
		RewardValue: domain.RewardValueFromInput(domain.RewardTypePercent, "20"),
		RewardScope: domain.RewardScopeAll,
	}
	if err := db.CreatePromo(base, promo); err != nil {
		t.Fatalf("промокод: %v", err)
	}

	ctx := (&telegohandler.Context{}).WithContext(base)
	start := func(tgID int64) {
		chat := telego.Chat{ID: tgID, Type: "private"}
		_ = b.cleanCommand(b.handleStart)(ctx, telego.Message{
			MessageID: 99, From: &telego.User{ID: tgID}, Chat: chat,
			Text: "/start promo_VITALIK10",
		})
	}
	start(733)
	subject, err := db.SubjectByTelegramID(base, 733)
	if err != nil {
		t.Fatalf("субъект: %v", err)
	}
	attribution, err := db.PartnerAttribution(base, subject.ID)
	if err != nil || attribution == nil {
		t.Fatalf("привлечённый клиент не записан: %+v, %v", attribution, err)
	}
	if attribution.PartnerID != partner.ID || attribution.Source != "bot" {
		t.Errorf("атрибуция = партнёр %d источник %q", attribution.PartnerID, attribution.Source)
	}
	// Повторный клик: визит считается снова, клиент — нет.
	start(733)
	if count, err := db.PartnerClientsCount(base, partner.ID); err != nil || count != 1 {
		t.Errorf("клиентов = %d, ждали 1 без дублей: %v", count, err)
	}
	stored, err := db.PromoCode(base, "VITALIK10")
	if err != nil || stored.VisitCount != 2 {
		t.Errorf("переходов = %d, ждали 2: %v", stored.VisitCount, err)
	}

	// Старый клиент по ссылке не засчитывается как привлечённый.
	old, err := db.EnsureTelegramSubject(base, 744)
	if err != nil {
		t.Fatalf("старый субъект: %v", err)
	}
	start(744)
	if attribution, err := db.PartnerAttribution(base, old.ID); err != nil || attribution != nil {
		t.Errorf("старый клиент не должен считаться привлечённым: %+v, %v", attribution, err)
	}

	// Недействительная ссылка ведёт в обычное меню без ошибок.
	before := strings.Join(caller.methods, ",")
	_ = b.cleanCommand(b.handleStart)(ctx, telego.Message{
		MessageID: 100, From: &telego.User{ID: 755},
		Chat: telego.Chat{ID: 755, Type: "private"}, Text: "/start promo_NOSUCHCODE",
	})
	after := strings.Join(caller.methods, ",")
	if after == before {
		t.Fatal("на недействительную ссылку бот молчит")
	}
	if _, err := db.PartnerClientsCount(base, partner.ID); err != nil {
		t.Fatal(err)
	}
	if stored, _ := db.PromoCode(base, "VITALIK10"); stored.VisitCount != 2 {
		t.Errorf("недействительный код не должен менять счётчик: %d", stored.VisitCount)
	}
	_ = storage.ErrNotFound
}
