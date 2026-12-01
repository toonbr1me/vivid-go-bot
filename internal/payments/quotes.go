package payments

import (
	"context"
	"errors"
	"fmt"

	"github.com/toonbr1me/vivid-go-bot/internal/domain"
)

// QuotePlans показывает цены с учётом промокода, ничего не записывая.
func (s *Service) QuotePlans(ctx context.Context, subjectID int64, promoCode string) ([]domain.PlanQuote, error) {
	plans, err := s.SellablePlans(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.PlanQuote, 0, len(plans))
	for _, plan := range plans {
		quote := domain.PlanQuote{Plan: plan, Price: plan.Price, Amount: plan.Price}
		if promoCode != "" {
			resolution, reject := s.resolvePromo(ctx, subjectID, promoCode, plan)
			if reject != nil {
				if !errors.Is(reject, ErrPromoRejected) {
					return nil, fmt.Errorf("расчёт промокода: %w", reject)
				}
				quote.Rejection = reject.Error()
			} else {
				quote.BonusDays = resolution.BonusDays
				quote.Amount = domain.QuotePrice(plan.Price, resolution.DiscountPercent,
					resolution.DiscountFixed, s.cfg.Current().MinPaymentAmount)
			}
		}
		out = append(out, quote)
	}
	return out, nil
}
