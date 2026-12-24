package payments

import (
	"context"

	"github.com/toonbr1me/vivid-go-bot/internal/domain"
)

// Provision выдаёт оплаченный заказ: подписку, устройства или продление.
func (s *Service) Provision(ctx context.Context, order domain.Order) (domain.ProvisionResult, error) {
	switch order.Kind {
	case domain.KindGift:
		return domain.ProvisionResult{}, s.db.MarkGiftAwaitingClaim(ctx, order.OrderID)
	case domain.KindDevices:
		if order.RenewGrantID != nil && *order.RenewGrantID != "" {
			return s.provisionDeviceRenewal(ctx, order)
		}
		return s.provisionDevices(ctx, order)
	default:
		return s.provisionSubscription(ctx, order)
	}
}

// ProvisionPending доводит оплаченные, но не выданные заказы. Фоновая задача
// зовёт его после сбоя панели: человек уже заплатил.
func (s *Service) ProvisionPending(ctx context.Context, limit int) (int, error) {
	orders, err := s.db.PendingProvisioning(ctx, limit)
	if err != nil {
		return 0, err
	}
	done := 0
	for _, order := range orders {
		if _, err := s.Provision(ctx, order); err != nil {
			_ = s.db.ScheduleProvisionRetry(ctx, order.OrderID, err.Error())
			continue
		}
		done++
	}
	return done, nil
}
