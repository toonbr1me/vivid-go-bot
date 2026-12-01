package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/domain"
)

// Саморегистрация партнёра: без входа ссылка ведёт на авторизацию.
func TestPartnerJoinRequiresLogin(t *testing.T) {
	server, db := testServer(t)
	ctx := context.Background()

	token, err := db.CreatePartnerSignupInvite(ctx, domain.RewardTypePercent,
		domain.RewardValueFromInput(domain.RewardTypePercent, "20"),
		domain.RewardScopeAll, 10, "", time.Hour)
	if err != nil {
		t.Fatalf("приглашение: %v", err)
	}
	request := httptest.NewRequest(http.MethodGet, "/partner/join?token="+token, nil)
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, request)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("код = %d, ждали 303: без входа — на /login", rec.Code)
	}
	if location := rec.Header().Get("Location"); !strings.HasPrefix(location, "/login") {
		t.Errorf("редирект = %q, ждали /login", location)
	}
}

// Приглашённый вводит свои данные и получает партнёрство и промокод с
// условиями из приглашения.
func TestPartnerJoinRegistersPartner(t *testing.T) {
	server, db := testServer(t)
	ctx := context.Background()

	token, err := db.CreatePartnerSignupInvite(ctx, domain.RewardTypePercent,
		domain.RewardValueFromInput(domain.RewardTypePercent, "20"),
		domain.RewardScopeAll, 10, "", time.Hour)
	if err != nil {
		t.Fatalf("приглашение: %v", err)
	}
	subject, err := db.EnsureTelegramSubject(ctx, 889)
	if err != nil {
		t.Fatalf("субъект: %v", err)
	}
	sessionCookie := sessionCookieFor(t, db, subject.ID)

	request := httptest.NewRequest(http.MethodGet, "/partner/join?token="+token, nil)
	request.AddCookie(sessionCookie)
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, request)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Стать партнёром") {
		t.Fatalf("форма status = %d: %s", rec.Code, rec.Body.String()[:min(len(rec.Body.String()), 300)])
	}
	if !strings.Contains(rec.Body.String(), "20 %") {
		t.Errorf("в форме нет условий награды: %s", rec.Body.String()[:min(len(rec.Body.String()), 300)])
	}
	if linked, err := db.GetPartnerBySubject(ctx, subject.ID); err != nil || linked != nil {
		t.Fatal("партнёр не должен появиться до отправки формы", linked, err)
	}

	csrfToken, cookies := csrfFrom(t, server.Handler())
	cookies = append(cookies, sessionCookie)
	rec = postForm(t, server.Handler(), "/partner/join", url.Values{
		"csrf":    {csrfToken},
		"token":   {token},
		"name":    {"Новый Партнёр"},
		"contact": {"@partner"},
		"code":    {"mypartner"},
	}, cookies)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST status = %d: %s", rec.Code, rec.Body.String())
	}

	partner, err := db.GetPartnerBySubject(ctx, subject.ID)
	if err != nil {
		t.Fatalf("чтение партнёра: %v", err)
	}
	if partner == nil || partner.Name != "Новый Партнёр" || partner.Contact != "@partner" {
		t.Fatalf("партнёр не создан с данными приглашённого: %+v", partner)
	}
	codes, err := db.PartnerCodes(ctx, partner.ID)
	if err != nil || len(codes) != 1 {
		t.Fatalf("коды партнёра: %v, %v", codes, err)
	}
	promo := codes[0]
	if promo.Code != "MYPARTNER" {
		t.Errorf("код = %q, ждали нормализованный желаемый MYPARTNER", promo.Code)
	}
	if promo.RewardType != domain.RewardTypePercent || promo.RewardValue != 2000 || promo.RewardScope != domain.RewardScopeAll {
		t.Errorf("награда = %s %d %s, ждали percent 2000 all", promo.RewardType, promo.RewardValue, promo.RewardScope)
	}
	if promo.DiscountPercent != 10 || !promo.IsActive {
		t.Errorf("скидка клиентам = %d, активен = %v", promo.DiscountPercent, promo.IsActive)
	}
	if invite, err := db.PartnerSignupInviteByToken(ctx, token); err != nil || invite != nil {
		t.Errorf("использованное приглашение должно гаснуть: %+v, %v", invite, err)
	}
}

// Повторное использование ссылки не создаёт второго партнёра.
func TestPartnerJoinRejectsSecondUse(t *testing.T) {
	_, db := testServer(t)
	ctx := context.Background()

	token, err := db.CreatePartnerSignupInvite(ctx, domain.RewardTypePercent,
		domain.RewardValueFromInput(domain.RewardTypePercent, "20"),
		domain.RewardScopeAll, 10, "", time.Hour)
	if err != nil {
		t.Fatalf("приглашение: %v", err)
	}
	first, err := db.EnsureTelegramSubject(ctx, 890)
	if err != nil {
		t.Fatalf("первый субъект: %v", err)
	}
	second, err := db.EnsureTelegramSubject(ctx, 891)
	if err != nil {
		t.Fatalf("второй субъект: %v", err)
	}
	if _, _, err := db.ClaimPartnerSignupInvite(ctx, token, first.ID, "Первый", "", "", ""); err != nil {
		t.Fatalf("первое погашение: %v", err)
	}
	if _, _, err := db.ClaimPartnerSignupInvite(ctx, token, second.ID, "Второй", "", "", ""); err == nil {
		t.Fatal("второе погашение той же ссылки должно быть отклонено")
	}
	if partner, err := db.GetPartnerBySubject(ctx, second.ID); err != nil || partner != nil {
		t.Errorf("второй партнёр не должен был появиться: %+v, %v", partner, err)
	}
}

// Аккаунт, у которого уже есть партнёрство, не регистрируется повторно.
func TestPartnerJoinRejectsExistingPartner(t *testing.T) {
	server, db := testServer(t)
	ctx := context.Background()

	subject, err := db.EnsureTelegramSubject(ctx, 892)
	if err != nil {
		t.Fatalf("субъект: %v", err)
	}
	partner, err := db.CreatePartner(ctx, "Уже партнёр", "", "", "")
	if err != nil {
		t.Fatalf("партнёр: %v", err)
	}
	if _, err := db.LinkPartnerSubject(ctx, partner.ID, subject.ID); err != nil {
		t.Fatalf("привязка: %v", err)
	}
	token, err := db.CreatePartnerSignupInvite(ctx, domain.RewardTypePercent,
		domain.RewardValueFromInput(domain.RewardTypePercent, "20"),
		domain.RewardScopeAll, 10, "", time.Hour)
	if err != nil {
		t.Fatalf("приглашение: %v", err)
	}
	csrfToken, cookies := csrfFrom(t, server.Handler())
	cookies = append(cookies, sessionCookieFor(t, db, subject.ID))
	rec := postForm(t, server.Handler(), "/partner/join", url.Values{
		"csrf": {csrfToken}, "token": {token}, "name": {"Ещё раз"},
	}, cookies)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST status = %d", rec.Code)
	}
	// Ссылка не потрачена: владелец может передать её другому человеку.
	if invite, err := db.PartnerSignupInviteByToken(ctx, token); err != nil || invite == nil {
		t.Errorf("приглашение должно остаться действующим: %+v, %v", invite, err)
	}
}
