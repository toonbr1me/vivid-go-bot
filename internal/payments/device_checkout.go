package payments

import (
	"context"
	"fmt"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/domain"
	"github.com/toonbr1me/vivid-go-bot/internal/storage"
)

// CheckoutDevices создаёт счёт на пакет устройств или на продление слота.
func (s *Service) CheckoutDevices(ctx context.Context, purchase DevicePurchase) (domain.Checkout, error) {
	if !s.cfg.Current().DeviceLimitEnabled {
		return domain.Checkout{}, ErrDevicesDisabled
	}
	subject, err := s.subject(ctx, purchase.TelegramID, purchase.AccountID)
	if err != nil {
		return domain.Checkout{}, err
	}

	var grant *storage.DeviceGrant
	if purchase.GrantOrderID != "" {
		grant, err = s.db.DeviceGrantByOrder(ctx, purchase.GrantOrderID)
		if err != nil {
			return domain.Checkout{}, err
		}
		if grant == nil || grant.ExpiresAt == nil {
			return domain.Checkout{}, ErrGrantNotRenewable
		}
		if grant.SubjectID != subject.ID {
			return domain.Checkout{}, ErrGrantNotOwned
		}
	}

	// Пакет для продления берём из начисления: кнопка «продлить» знает
	// только начисление, а не каталог.
	packID := purchase.PackID
	if packID == "" && grant != nil {
		packID = deref(grant.PackID)
	}
	if packID == "" {
		return domain.Checkout{}, ErrUnknownDevicePack
	}
	pack, err := s.db.DevicePack(ctx, packID)
	if err != nil {
		return domain.Checkout{}, ErrUnknownDevicePack
	}
	if !pack.IsActive {
		return domain.Checkout{}, ErrPackUnavailable
	}
	if grant != nil && deref(grant.PackID) != pack.ID {
		return domain.Checkout{}, ErrGrantNotRenewable
	}

	if !s.registry.Enabled() {
		return domain.Checkout{}, ErrNoProviders
	}
	user, err := s.panelUser(ctx, subject.TelegramID, fallbackUsername(subject))
	if err != nil {
		return domain.Checkout{}, fmt.Errorf("%w: %v", ErrNoSubscription, err)
	}
	subscriptionExpiresAt := user.ExpireAt.Time
	now := time.Now().UTC()
	if subscriptionExpiresAt.IsZero() || subscriptionExpiresAt.Sub(now) < devicePurchaseMinRemaining {
		return domain.Checkout{}, ErrDeviceTermTooShort
	}

	var coveredUntil *time.Time
	if grant != nil {
		coveredUntil = grant.ExpiresAt
	}
	quote, err := s.quoteDevicePack(pack, subscriptionExpiresAt, coveredUntil, now)
	if err != nil {
		return domain.Checkout{}, err
	}

	provider, providerName, method, err := s.pickProvider(purchase.Option, purchase.Method, purchase.Web)
	if err != nil {
		return domain.Checkout{}, err
	}

	unlock := s.lockFor(subject.ID)
	defer unlock()
	if existing := s.findLiveDeviceOrder(ctx, subject, pack.ID, purchase.GrantOrderID, providerName, method, quote); existing != nil {
		return domain.Checkout{
			URL:        deref(existing.PaymentURL),
			OrderID:    existing.OrderID,
			Amount:     existing.Amount,
			ExpiresAt:  existing.PaymentExpiresAt,
			DeviceFrom: existing.DeviceExpiresAt,
			Reused:     true,
		}, nil
	}

	orderID := s.newOrderID(purchase.TelegramID, purchase.AccountID)
	ttlMinutes := s.cfg.Current().LinkTTLMinutes
	if remaining := int(quote.ExpiresAt.Sub(now).Minutes()); remaining < ttlMinutes {
		ttlMinutes = remaining
	}
	if ttlMinutes < 1 {
		ttlMinutes = 1
	}
	successURL, failURL := s.returnURLs()
	request := CreateRequest{
		OrderID:     orderID,
		Amount:      quote.Amount,
		Currency:    s.cfg.Current().Currency,
		Description: "Дополнительные устройства, " + pack.Title,
		ExpiresIn:   time.Duration(ttlMinutes) * time.Minute,
		SuccessURL:  successURL,
		FailURL:     failURL,
		Method:      method,
	}
	expiry := now.Add(time.Duration(ttlMinutes) * time.Minute)
	expires := &expiry
	devices := pack.Devices
	if grant != nil {
		devices = grant.Devices
	}
	order := domain.Order{
		OrderID:          orderID,
		Provider:         providerName,
		TelegramID:       subject.TelegramID,
		AccountID:        accountIDPtr(subject, Purchase{AccountID: purchase.AccountID}),
		Username:         ptrOrNil(purchase.Username),
		PlanID:           pack.ID,
		Kind:             domain.KindDevices,
		Amount:           quote.Amount,
		OriginalAmount:   quote.Amount,
		Currency:         s.cfg.Current().Currency,
		PaymentMethod:    ptrOrNil(method),
		Status:           domain.OrderPending,
		PaymentExpiresAt: expires,
		DeviceCount:      intPtr(devices),
		DeviceDays:       intPtr(quote.BilledDays),
		DeviceExpiresAt:  &quote.ExpiresAt,
		RenewGrantID:     ptrOrNil(purchase.GrantOrderID),
	}
	link, err := s.createPaymentOrder(ctx, provider, order, request)
	if err != nil {
		return domain.Checkout{}, err
	}
	expires = link.ExpiresAt
	from := now
	if coveredUntil != nil && coveredUntil.After(from) {
		from = *coveredUntil
	}
	return domain.Checkout{
		URL:        link.URL,
		OrderID:    orderID,
		Amount:     quote.Amount,
		ExpiresAt:  expires,
		Stars:      link.Stars,
		DeviceFrom: &from,
	}, nil
}

// findLiveDeviceOrder ищет тот же счёт, чтобы повторное нажатие продолжало
// оплату, а не открывало вторую.
func (s *Service) findLiveDeviceOrder(
	ctx context.Context, subject domain.Subject, packID, grantOrderID, providerName, method string, quote domain.DeviceQuote,
) *domain.Order {
	orders, err := s.db.LivePendingOrders(ctx, subject.TelegramID,
		accountIDPtr(subject, Purchase{}), domain.KindDevices)
	if err != nil {
		return nil
	}
	for i := range orders {
		order := orders[i]
		if order.PlanID != packID || order.Provider != providerName || order.Amount != quote.Amount {
			continue
		}
		if deref(order.RenewGrantID) != grantOrderID || deref(order.PaymentMethod) != method {
			continue
		}
		if order.DeviceExpiresAt == nil || !order.DeviceExpiresAt.Equal(quote.ExpiresAt) {
			continue
		}
		return &order
	}
	return nil
}
