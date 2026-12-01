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

// HandleEvent применяет уведомление шлюза. Возвращает false, если событие не
// изменило заказ: повторный вебхук не должен выдавать второй период.
func (s *Service) HandleEvent(ctx context.Context, providerName string, event Event) (bool, error) {
	if event.OrderID == "" {
		return false, nil
	}
	order, err := s.db.OrderByID(ctx, event.OrderID)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	if providerName != "" && order.Provider != providerName {
		return false, fmt.Errorf("заказ %s принадлежит шлюзу %s", order.OrderID, order.Provider)
	}
	// A one-off invoice must be settled by its own transaction. Recurring
	// subscriptions have distinct checkout/debit IDs and are linked separately.
	if event.Status == StatusPaid && providerName == "platega" {
		if event.Amount == nil || *event.Amount <= 0 || event.Currency == "" || event.TransactionID == "" {
			return false, fmt.Errorf("%w: неполное подтверждение Platega", ErrVerification)
		}
		if order.RecurringAgreementID == nil && (deref(order.PaymentLinkID) == "" || event.TransactionID != *order.PaymentLinkID) {
			return false, fmt.Errorf("%w: транзакция Platega не принадлежит счёту", ErrVerification)
		}
	}
	if event.Amount != nil && *event.Amount != order.Amount {
		return false, fmt.Errorf("сумма %s не совпала с заказом %s", event.Amount.String(), order.Amount.String())
	}
	if event.Currency != "" && !strings.EqualFold(event.Currency, order.Currency) {
		return false, fmt.Errorf("валюта %s не совпала с заказом %s", event.Currency, order.Currency)
	}
	if event.Status == StatusPaid && providerName == "yookassa" && order.RecurringAgreementID != nil && event.SavedMethodID != "" {
		if err := s.db.SetRecurringExternal(ctx, *order.RecurringAgreementID, event.SavedMethodID, true); err != nil {
			return false, err
		}
	}
	switch event.Status {
	case StatusPaid:
		paidAt := time.Now()
		if event.PaidAt != nil {
			paidAt = *event.PaidAt
		}
		updated, err := s.db.MarkPaid(ctx, order.OrderID, event.TransactionID, paidAt)
		if err != nil {
			return false, err
		}
		if order.ProvisionedAt != nil {
			// Заказ уже выдан: повторный вебхук ничего не меняет.
			return false, nil
		}
		if !updated && order.Status != domain.OrderPaid {
			return false, nil
		}
		if _, err := s.Provision(ctx, order); err != nil {
			return true, err
		}
		return true, nil
	case StatusFailed, StatusCancelled:
		if order.Status == domain.OrderPending {
			if err := s.db.MarkOrderStatus(ctx, order.OrderID, domain.OrderFailed); err != nil {
				return false, err
			}
			return true, nil
		}
	}
	return false, nil
}
