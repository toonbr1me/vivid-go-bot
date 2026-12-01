package payments

import (
	"context"
	"errors"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/domain"
)

// provisionDevices начисляет купленные слоты и поднимает лимит в панели.
func (s *Service) provisionDevices(ctx context.Context, order domain.Order) (domain.ProvisionResult, error) {
	devices := 0
	if order.DeviceCount != nil {
		devices = *order.DeviceCount
	}
	if devices <= 0 {
		return domain.ProvisionResult{}, errors.New("в заказе нет числа устройств")
	}
	subject, err := s.subject(ctx, order.TelegramID, order.AccountID)
	if err != nil {
		return domain.ProvisionResult{}, err
	}
	var expiresAt *time.Time
	if order.DeviceExpiresAt != nil {
		expiresAt = order.DeviceExpiresAt
	} else if order.DeviceDays != nil && *order.DeviceDays > 0 {
		until := time.Now().UTC().AddDate(0, 0, *order.DeviceDays)
		expiresAt = &until
	}

	granted, err := s.db.GrantDeviceSlots(ctx, order.OrderID, subject.ID, devices,
		&order.PlanID, nil, expiresAt)
	if err != nil {
		return domain.ProvisionResult{}, err
	}
	// Перечитываем начисление: на повторном вебхуке срок нельзя считать
	// заново от текущего момента — он должен совпасть с сохранённым.
	deviceExpiresAt := expiresAt
	if grant, err := s.db.DeviceGrantByOrder(ctx, order.OrderID); err == nil && grant != nil {
		deviceExpiresAt = grant.ExpiresAt
	}

	result := domain.ProvisionResult{DeviceExpiresAt: deviceExpiresAt}
	if granted {
		result.DevicesAdded = devices
	}
	if limit, err := s.syncLimitForOrder(ctx, subject, order); err == nil && limit != nil {
		result.DeviceLimit = limit
	}
	if err := s.db.MarkProvisioned(ctx, order.OrderID, nil, nil); err != nil {
		return result, err
	}
	return result, nil
}

// provisionDeviceRenewal сдвигает срок существующего начисления.
func (s *Service) provisionDeviceRenewal(ctx context.Context, order domain.Order) (domain.ProvisionResult, error) {
	grantOrderID := deref(order.RenewGrantID)
	if grantOrderID == "" {
		return domain.ProvisionResult{}, errors.New("в заказе нет продлеваемого начисления")
	}
	subject, err := s.subject(ctx, order.TelegramID, order.AccountID)
	if err != nil {
		return domain.ProvisionResult{}, err
	}
	days := 0
	if order.DeviceDays != nil {
		days = *order.DeviceDays
	}
	if days < 1 {
		days = 1
	}

	grant, err := s.db.DeviceGrantByOrder(ctx, grantOrderID)
	if err != nil {
		return domain.ProvisionResult{}, err
	}
	if grant == nil {
		return domain.ProvisionResult{}, ErrGrantNotRenewable
	}
	target := order.DeviceExpiresAt
	if target == nil {
		base := time.Now().UTC()
		if grant.ExpiresAt != nil && grant.ExpiresAt.After(base) {
			base = *grant.ExpiresAt
		}
		until := base.AddDate(0, 0, days)
		target = &until
	}
	if _, err := s.db.RenewDeviceUntil(ctx, order.OrderID, grantOrderID, *target, days); err != nil {
		return domain.ProvisionResult{}, err
	}

	result := domain.ProvisionResult{DeviceRenewedUntil: target}
	if renewed, err := s.db.DeviceGrantByOrder(ctx, grantOrderID); err == nil && renewed != nil {
		result.DeviceRenewedUntil = renewed.ExpiresAt
	}
	if limit, err := s.syncLimitForOrder(ctx, subject, order); err == nil && limit != nil {
		result.DeviceLimit = limit
	}
	if err := s.db.MarkProvisioned(ctx, order.OrderID, nil, nil); err != nil {
		return result, err
	}
	return result, nil
}

// syncLimitForOrder выставляет лимит найденному пользователю панели. nil —
// пользователя ещё нет; слоты копятся, лимит применится при первой покупке
// подписки, и терять из-за этого оплаченное нельзя.
func (s *Service) syncLimitForOrder(ctx context.Context, subject domain.Subject, order domain.Order) (*int, error) {
	if !s.cfg.Current().DeviceLimitEnabled {
		return nil, nil
	}
	username := deref(order.Username)
	if username == "" || subject.RemnawaveUser != nil {
		username = fallbackUsername(subject)
	}
	user, err := s.panelUser(ctx, order.TelegramID, username)
	if err != nil {
		return nil, err
	}
	limit, err := s.SyncDeviceLimit(ctx, subject.ID, *user, false)
	if err != nil {
		return nil, err
	}
	return &limit, nil
}
