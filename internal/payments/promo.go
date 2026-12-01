package payments

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/domain"
	"github.com/toonbr1me/vivid-go-bot/internal/storage"
)

// promoOutcome — замороженная скидка и вознаграждение партнёра.
type promoOutcome struct {
	Amount         domain.Money
	OriginalAmount domain.Money
	Code           string
	BonusDays      int
	PartnerID      *int64
	RewardType     *string
	RewardValue    domain.Money
	RewardScope    *string
}

// applyPromo считает цену со скидкой и запоминает параметры вознаграждения.
func (s *Service) applyPromo(ctx context.Context, subjectID int64, plan domain.Plan, code string) (promoOutcome, error) {
	out := promoOutcome{Amount: plan.Price, OriginalAmount: plan.Price}
	if strings.TrimSpace(code) == "" {
		return out, nil
	}
	resolution, reject := s.resolvePromo(ctx, subjectID, code, plan)
	if reject != nil {
		return promoOutcome{}, reject
	}
	out.Code = resolution.Code
	out.Amount = domain.QuotePrice(plan.Price, resolution.DiscountPercent,
		resolution.DiscountFixed, s.cfg.Current().MinPaymentAmount)
	out.BonusDays = resolution.BonusDays
	out.PartnerID = resolution.PartnerID
	if resolution.RewardType != "" {
		out.RewardType = &resolution.RewardType
	}
	out.RewardValue = resolution.RewardValue
	if resolution.RewardScope != "" {
		out.RewardScope = &resolution.RewardScope
	}
	return out, nil
}

// resolvePromo проверяет код до создания счёта: после отправки суммы шлюзу
// поменять её уже нельзя.
func (s *Service) resolvePromo(ctx context.Context, subjectID int64, raw string, plan domain.Plan) (domain.PromoResolution, error) {
	code, ok := domain.NormalizePromoCode(raw)
	if !ok {
		return domain.PromoResolution{}, fmt.Errorf("%w: неверный формат", ErrPromoRejected)
	}
	promo, err := s.db.PromoCode(ctx, code)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return domain.PromoResolution{}, fmt.Errorf("%w: код не найден", ErrPromoRejected)
		}
		return domain.PromoResolution{}, err
	}
	now := time.Now()
	if !promo.IsActive || !promo.Live(now) || promo.Exhausted() {
		return domain.PromoResolution{}, fmt.Errorf("%w: код неактивен или истёк", ErrPromoRejected)
	}
	if !promo.AppliesToPlan(plan.ID) {
		return domain.PromoResolution{}, fmt.Errorf("%w: не действует на этот тариф", ErrPromoRejected)
	}
	uses, err := s.db.PromoActivationsForCode(ctx, subjectID, code)
	if err != nil {
		return domain.PromoResolution{}, err
	}
	if promo.PerUserLimit > 0 && uses >= promo.PerUserLimit {
		return domain.PromoResolution{}, fmt.Errorf("%w: лимит применений исчерпан", ErrPromoRejected)
	}
	if s.cfg.Current().PromoMaxCodesPerUser > 0 && uses == 0 {
		distinct, err := s.db.DistinctPromoCount(ctx, subjectID)
		if err != nil {
			return domain.PromoResolution{}, err
		}
		if distinct >= s.cfg.Current().PromoMaxCodesPerUser {
			return domain.PromoResolution{}, fmt.Errorf("%w: превышен общий лимит кодов", ErrPromoRejected)
		}
	}

	percent := promo.DiscountPercent
	fixed := promo.DiscountFixed
	if uses > 0 {
		percent = promo.RepeatDiscountPct
		fixed = promo.RepeatDiscountFixed
		if percent == 0 && fixed == 0 {
			return domain.PromoResolution{}, fmt.Errorf("%w: код уже использован", ErrPromoRejected)
		}
	}
	if percent == 0 && fixed == 0 && promo.BonusDays == 0 {
		return domain.PromoResolution{}, fmt.Errorf("%w: код не даёт скидки", ErrPromoRejected)
	}
	return domain.PromoResolution{
		Code:            code,
		DiscountPercent: percent,
		DiscountFixed:   fixed,
		BonusDays:       promo.BonusDays,
		PartnerID:       promo.PartnerID,
		RewardType:      promo.RewardType,
		RewardValue:     promo.RewardValue,
		RewardScope:     promo.RewardScope,
	}, nil
}

// RedeemGiftPromo выдаёт дни по коду без покупки.
func (s *Service) RedeemGiftPromo(ctx context.Context, subject domain.Subject, raw string) (int, error) {
	code, ok := domain.NormalizePromoCode(raw)
	if !ok {
		return 0, fmt.Errorf("%w: неверный формат", ErrPromoRejected)
	}
	// Повтор после сбоя продолжает уже зарезервированную выдачу.
	orders, err := s.db.OrderHistoryForSubject(ctx, subject, 100)
	if err != nil {
		return 0, err
	}
	for _, order := range orders {
		if order.Provider == "promo_gift" && deref(order.PromoCode) == code && order.Status == domain.OrderPaid {
			if _, err := s.Provision(ctx, order); err != nil {
				return 0, err
			}
			return *order.PlanDays, nil
		}
	}
	promo, err := s.db.PromoCode(ctx, code)
	if err != nil {
		return 0, fmt.Errorf("%w: код не найден", ErrPromoRejected)
	}
	if !promo.IsGiftPromo() {
		return 0, fmt.Errorf("%w: это не подарочный код", ErrPromoRejected)
	}
	if !promo.IsActive || !promo.Live(time.Now()) {
		return 0, fmt.Errorf("%w: код неактивен или истёк", ErrPromoRejected)
	}
	if promo.Exhausted() {
		return 0, fmt.Errorf("%w: код исчерпан", ErrPromoRejected)
	}

	// Подарок не должен выдаваться дважды одному человеку.
	uses, err := s.db.PromoActivationsForCode(ctx, subject.ID, code)
	if err != nil {
		return 0, err
	}
	if promo.PerUserLimit > 0 {
		if uses >= promo.PerUserLimit {
			return 0, fmt.Errorf("%w: лимит применений исчерпан", ErrPromoRejected)
		}
	} else if uses > 0 {
		// Без своего лимита подарок остаётся одноразовым: повторной ставки у
		// него нет, и второй раз он не даёт ничего.
		return 0, fmt.Errorf("%w: промокод уже был использован", ErrPromoRejected)
	}
	if s.cfg.Current().PromoMaxCodesPerUser > 0 {
		distinct, err := s.db.DistinctPromoCount(ctx, subject.ID)
		if err != nil {
			return 0, err
		}
		if distinct >= s.cfg.Current().PromoMaxCodesPerUser {
			return 0, fmt.Errorf("%w: превышен общий лимит кодов", ErrPromoRejected)
		}
	}

	username := fallbackUsername(subject)
	order, err := s.db.CreateOrder(ctx, domain.Order{
		OrderID: s.newOrderID(subject.TelegramID, &subject.ID), Provider: "promo_gift",
		TelegramID: subject.TelegramID, AccountID: &subject.ID, Username: &username,
		PlanID: "gift", Kind: domain.KindSubscription, Currency: s.cfg.Current().Currency,
		Status: domain.OrderPaid, PromoCode: &code, PlanDays: intPtr(promo.GrantDays),
	})
	if err != nil {
		return 0, err
	}
	if _, err := s.Provision(ctx, order); err != nil {
		return 0, err
	}
	return promo.GrantDays, nil
}
