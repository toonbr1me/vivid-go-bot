package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/toonbr1me/vivid-go-bot/internal/domain"
)

// Партнёрская ссылка ?ref=КОД: регистрация по ней записывает, что человек
// пришёл от партнёра, — владельцу видно, сколько людей тот привёл.
func TestPartnerAttributionRecordedOnSignup(t *testing.T) {
	server, db := testServer(t)
	ctx := context.Background()

	partner, err := db.CreatePartner(ctx, "Виталик", "", "", "")
	if err != nil {
		t.Fatalf("партнёр: %v", err)
	}
	promo := domain.PromoCode{
		Code: "VITALIK10", DiscountPercent: 10, IsActive: true,
		PartnerID: &partner.ID, RewardType: domain.RewardTypePercent,
		RewardValue: domain.RewardValueFromInput(domain.RewardTypePercent, "20"),
		RewardScope: domain.RewardScopeAll,
	}
	if err := db.CreatePromo(ctx, promo); err != nil {
		t.Fatalf("промокод: %v", err)
	}
	subject, err := db.EnsureTelegramSubject(ctx, 893)
	if err != nil {
		t.Fatalf("субъект: %v", err)
	}
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(&http.Cookie{Name: refCookie, Value: "vitalik10"})

	server.recordReferral(request, subject)
	server.recordReferral(request, subject) // повторный заход не должен дублировать запись

	attribution, err := db.PartnerAttribution(ctx, subject.ID)
	if err != nil || attribution == nil {
		t.Fatalf("привлечённый клиент не записан: %+v, %v", attribution, err)
	}
	if attribution.PartnerID != partner.ID {
		t.Errorf("партнёр = %d, ждали %d", attribution.PartnerID, partner.ID)
	}
	if count, err := db.PartnerClientsCount(ctx, partner.ID); err != nil || count != 1 {
		t.Errorf("клиентов = %d, ждали 1 (без дублей): %v", count, err)
	}
}

// Код из партнёрской ссылки подставляется на странице покупки сам; код
// обычной реферальной программы — нет, он не даёт скидки.
func TestPartnerPromoFromRef(t *testing.T) {
	server, db := testServer(t)
	ctx := context.Background()

	partner, err := db.CreatePartner(ctx, "Партнёр", "", "", "")
	if err != nil {
		t.Fatalf("партнёр: %v", err)
	}
	partnerPromo := domain.PromoCode{
		Code: "PARTNER20", DiscountPercent: 10, IsActive: true,
		PartnerID: &partner.ID, RewardType: domain.RewardTypePercent,
		RewardValue: domain.RewardValueFromInput(domain.RewardTypePercent, "20"),
		RewardScope: domain.RewardScopeAll,
	}
	if err := db.CreatePromo(ctx, partnerPromo); err != nil {
		t.Fatalf("партнёрский код: %v", err)
	}
	plain := domain.PromoCode{Code: "JUSTSALE", DiscountPercent: 5, IsActive: true}
	if err := db.CreatePromo(ctx, plain); err != nil {
		t.Fatalf("обычный код: %v", err)
	}

	withCookie := func(value string) *http.Request {
		request := httptest.NewRequest(http.MethodGet, "/buy", nil)
		if value != "" {
			request.AddCookie(&http.Cookie{Name: refCookie, Value: value})
		}
		return request
	}
	if got := server.partnerPromoFromRef(withCookie("partner20")); got != "PARTNER20" {
		t.Errorf("партнёрский код = %q, ждали PARTNER20", got)
	}
	if got := server.partnerPromoFromRef(withCookie("JUSTSALE")); got != "" {
		t.Errorf("непартнёрский код не должен подставляться, получили %q", got)
	}
	if got := server.partnerPromoFromRef(withCookie("мусор!")); got != "" {
		t.Errorf("мусор в cookie должен игнорироваться, получили %q", got)
	}
	if got := server.partnerPromoFromRef(withCookie("")); got != "" {
		t.Errorf("без cookie код не берётся, получили %q", got)
	}
}
