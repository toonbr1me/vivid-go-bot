package web

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/domain"
	"github.com/toonbr1me/vivid-go-bot/internal/storage"
)

// partnerData — кабинет партнёра.
type partnerData struct {
	Partner     *domain.Partner
	Codes       []domain.PromoCode
	Rewards     []domain.PartnerReward
	Balance     domain.Money
	Rewarded    domain.Money
	Accrued     domain.Money
	Credited    domain.Money
	Cancelled   domain.Money
	Invite      *domain.Partner
	InviteToken string
	Join        *domain.PartnerSignupInvite
	JoinToken   string
	SiteURL     string
	BotUsername string
}

// partnerClaim — привязка аккаунта к партнёрству.
//
// Партнёр получает ссылку-приглашение, открывает её и входит тем же
// Google-аккаунтом, которым будет заходить в кабинет. Аккаунт привязывается
// к партнёру один раз, и начисления с этого момента идут на его баланс.
func (s *Server) partnerClaim(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimSpace(r.URL.Query().Get("token"))
	if r.Method == http.MethodPost {
		token = strings.TrimSpace(r.PostFormValue("token"))
	}
	if token == "" {
		s.renderError(w, r, http.StatusNotFound, "Ссылка не найдена",
			"Ссылка-приглашение выглядит как /partner/claim?token=…")
		return
	}
	subject := s.subjectFrom(r)
	if subject == nil {
		next := "/partner/claim?token=" + url.QueryEscape(token)
		http.Redirect(w, r, "/login?next="+url.QueryEscape(next), http.StatusSeeOther)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	if r.Method == http.MethodGet {
		partner, err := s.db.PartnerInvite(ctx, token)
		if err != nil || partner == nil {
			s.flashRedirect(w, r, "/partner", "error", "Приглашение недоступно. Попросите владельца выдать новую ссылку.")
			return
		}
		s.renderPage(w, r, "partner.html", http.StatusOK, pageMeta{Title: "Подтверждение партнёрства"}, partnerData{Invite: partner, InviteToken: token})
		return
	}
	partner, err := s.db.ClaimPartnerInvite(ctx, token, subject.ID)
	if err != nil {
		s.log.Error("партнёр: привязка аккаунта", "err", err)
		s.flashRedirect(w, r, "/partner", "error", "Не удалось привязать аккаунт.")
		return
	}
	if partner == nil {
		s.flashRedirect(w, r, "/partner", "error", "Партнёр не найден.")
		return
	}
	s.flashRedirect(w, r, "/partner", "ok",
		"Партнёрство с «"+partner.Name+"» подтверждено. Начисления будут приходить на баланс.")
}

// partnerJoin — саморегистрация партнёра по ссылке-приглашению.
//
// Ссылку выдаёт владелец человеку, которого ещё нет в сервисе. Приглашённый
// входит своим Google-аккаунтом, сам заполняет имя, контакт и реквизиты —
// и сразу получает карточку партнёра и промокод с условиями из приглашения.
func (s *Server) partnerJoin(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimSpace(r.URL.Query().Get("token"))
	if r.Method == http.MethodPost {
		token = strings.TrimSpace(r.PostFormValue("token"))
	}
	if token == "" {
		s.renderError(w, r, http.StatusNotFound, "Ссылка не найдена",
			"Ссылка-приглашение выглядит как /partner/join?token=…")
		return
	}
	subject := s.subjectFrom(r)
	if subject == nil {
		next := "/partner/join?token=" + url.QueryEscape(token)
		http.Redirect(w, r, "/login?next="+url.QueryEscape(next), http.StatusSeeOther)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	invite, err := s.db.PartnerSignupInviteByToken(ctx, token)
	if err != nil {
		s.log.Error("партнёр: чтение приглашения", "err", err)
		s.renderError(w, r, http.StatusServiceUnavailable, "Приглашение недоступно", "Попробуйте позже.")
		return
	}
	if invite == nil {
		s.flashRedirect(w, r, "/partner", "error",
			"Приглашение недействительно или уже использовано. Попросите владельца выдать новую ссылку.")
		return
	}
	if r.Method == http.MethodGet {
		s.renderPage(w, r, "partner.html", http.StatusOK, pageMeta{Title: "Стать партнёром"},
			partnerData{Join: invite, JoinToken: token, SiteURL: s.siteURL(r)})
		return
	}

	name := strings.TrimSpace(r.PostFormValue("name"))
	if name == "" {
		s.flashRedirect(w, r, "/partner/join?token="+url.QueryEscape(token), "error", "Укажите имя или название.")
		return
	}
	partner, code, err := s.db.ClaimPartnerSignupInvite(ctx, token, subject.ID,
		firstString(name, 100),
		firstString(strings.TrimSpace(r.PostFormValue("contact")), 200),
		firstString(strings.TrimSpace(r.PostFormValue("payout_details")), 500),
		r.PostFormValue("code"))
	if errors.Is(err, storage.ErrPartnerExists) {
		s.flashRedirect(w, r, "/partner", "error", "Этот аккаунт уже привязан к партнёрству.")
		return
	}
	if errors.Is(err, storage.ErrNotFound) {
		s.flashRedirect(w, r, "/partner", "error",
			"Приглашение недействительно или уже использовано. Попросите владельца выдать новую ссылку.")
		return
	}
	if err != nil {
		s.log.Error("партнёр: саморегистрация", "err", err)
		s.flashRedirect(w, r, "/partner", "error", "Не удалось оформить партнёрство. Попробуйте позже.")
		return
	}
	s.flashRedirect(w, r, "/partner", "ok",
		"Партнёрство «"+partner.Name+"» активировано. Ваш промокод: "+code+
			" — клиенты применяют его при покупке, вам начисляется "+invite.RewardText()+" от их оплат.")
}

// firstString обрезает ввод до разумной длины.
func firstString(value string, limit int) string {
	runes := []rune(value)
	if len(runes) > limit {
		return string(runes[:limit])
	}
	return value
}

// partnerCabinet — кабинет партнёра: его коды, клиенты и начисления.
func (s *Server) partnerCabinet(w http.ResponseWriter, r *http.Request) {
	subject, ok := s.requireSubject(w, r, "/partner")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	data := partnerData{SiteURL: s.siteURL(r), BotUsername: s.cfg.Current().BotUsername}
	partner, err := s.db.GetPartnerBySubject(ctx, subject.ID)
	if err != nil {
		s.log.Error("партнёр: кабинет", "err", err)
	}
	if partner != nil {
		data.Partner = partner
		totals, err := s.db.PartnerRewardTotals(ctx, partner.ID)
		if err != nil {
			s.renderError(w, r, http.StatusServiceUnavailable, "Начисления недоступны", "Не удалось получить суммы начислений. Попробуйте позже.")
			return
		}
		data.Rewarded, data.Accrued = totals.Accrued+totals.Credited, totals.Accrued
		data.Credited, data.Cancelled = totals.Credited, totals.Cancelled
		if codes, err := s.db.PartnerCodes(ctx, partner.ID); err == nil {
			data.Codes = codes
		}
		if rewards, err := s.db.PartnerRewards(ctx, partner.ID, 50); err == nil {
			data.Rewards = rewards
		}
	}
	if balance, err := s.db.Balance(ctx, subject.ID); err == nil {
		data.Balance = balance
	}
	s.renderPage(w, r, "partner.html", http.StatusOK, pageMeta{Title: "Партнёрство"}, data)
}
