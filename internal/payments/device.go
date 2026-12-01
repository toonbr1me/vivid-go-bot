package payments

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/domain"
)

// Отказы на экране устройств.
var (
	ErrDevicesDisabled    = errors.New("учёт устройств выключен")
	ErrDeviceTermTooShort = errors.New("для докупки устройств нужен хотя бы день подписки")
	ErrGrantNotRenewable  = errors.New("это начисление нельзя продлить")
	ErrGrantNotOwned      = errors.New("начисление принадлежит другому аккаунту")
	ErrUnknownDevicePack  = errors.New("пакет устройств не найден")
)

// devicePurchaseMinRemaining — меньше суток остатка не считаем: пакет
// докупается только к заметному сроку подписки.
const devicePurchaseMinRemaining = 24 * time.Hour

// unknownPaymentLinkLifetime — сколько живёт ссылка, если шлюз не сказал.
const unknownPaymentLinkLifetime = 30 * time.Minute

// DevicePurchase — докупка пакета из бота или с сайта.
type DevicePurchase struct {
	TelegramID   *int64
	AccountID    *int64
	Username     string
	PackID       string
	Option       string
	Method       string
	GrantOrderID string
	Web          bool
}

// DeviceQuotes считает пакеты для действующей подписки. Пусто — либо срок
// меньше суток, либо продавать нечего.
func (s *Service) DeviceQuotes(ctx context.Context, expiresAt *time.Time, now time.Time) ([]domain.DeviceQuote, error) {
	if !s.cfg.Current().DeviceLimitEnabled || expiresAt == nil {
		return nil, nil
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if expiresAt.Sub(now) < devicePurchaseMinRemaining {
		return nil, nil
	}
	packs, err := s.db.DevicePacks(ctx)
	if err != nil {
		return nil, err
	}
	sellable := domain.SortedDevicePacks(packs)
	out := make([]domain.DeviceQuote, 0, len(sellable))
	for _, pack := range sellable {
		quote, err := s.quoteDevicePack(pack, *expiresAt, nil, now)
		if err != nil {
			continue
		}
		out = append(out, quote)
	}
	return out, nil
}

// quoteDevicePack считает цену пакета за непокрытый остаток подписки.
//
// Цена каталога — цена за 30 суток. Итог округляется вверх до целого рубля,
// чтобы на витрине и у шлюза всегда была одна и та же сумма. Для продления
// уже оплаченный промежуток (coveredUntil) второй раз не оплачивается.
func (s *Service) quoteDevicePack(
	pack domain.DevicePack, expiresAt time.Time, coveredUntil *time.Time, now time.Time,
) (domain.DeviceQuote, error) {
	start := now
	if coveredUntil != nil && coveredUntil.After(start) {
		start = *coveredUntil
	}
	seconds := expiresAt.Sub(start).Seconds()
	if seconds <= 0 {
		return domain.DeviceQuote{}, errors.New("слоты уже покрывают срок подписки")
	}
	billedDays := int(math.Ceil(seconds / 86400))
	if billedDays < 1 {
		billedDays = 1
	}
	rubles := math.Ceil(float64(pack.Price) / 100 * seconds / (30 * 86400))
	amount := domain.Money(int64(rubles) * 100)
	if amount < s.cfg.Current().MinPaymentAmount {
		amount = s.cfg.Current().MinPaymentAmount
	}
	return domain.DeviceQuote{
		Pack:       pack,
		Amount:     amount,
		ExpiresAt:  expiresAt.UTC(),
		BilledDays: billedDays,
	}, nil
}

// DeviceSlots — перечень начислений субъекта для экрана.
func (s *Service) DeviceSlots(ctx context.Context, subjectID int64, subscriptionExpiresAt *time.Time) ([]domain.DeviceSlotView, error) {
	grants, err := s.db.ListDeviceGrants(ctx, subjectID)
	if err != nil {
		return nil, err
	}
	if len(grants) == 0 {
		return nil, nil
	}
	packs, err := s.db.DevicePacks(ctx)
	if err != nil {
		return nil, err
	}
	packByID := make(map[string]domain.DevicePack, len(packs))
	for _, pack := range packs {
		packByID[pack.ID] = pack
	}
	plans, err := s.Plans(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	views := make([]domain.DeviceSlotView, 0, len(grants))
	for _, grant := range grants {
		view := domain.DeviceSlotView{
			OrderID:    grant.OrderID,
			Devices:    grant.Devices,
			ExpiresAt:  grant.ExpiresAt,
			IsPlanSlot: grant.PlanID != nil,
		}
		packID := deref(grant.PackID)
		pack, hasPack := packByID[packID]
		switch {
		case grant.PlanID != nil:
			title := deref(grant.PlanID)
			if plan, ok := plans[title]; ok && plan.Title != "" {
				title = plan.Title
			}
			view.Title = "Тариф «" + title + "»"
			view.PackID = packID
		case hasPack:
			view.Title = pack.Title
			view.PackID = pack.ID
		default:
			view.Title = fmt.Sprintf("+%d устройств", grant.Devices)
			view.PackID = packID
		}
		view.Price = pack.Price
		view.Renewable = grant.ExpiresAt != nil && hasPack && pack.IsActive
		if view.Renewable && subscriptionExpiresAt != nil {
			if !grant.ExpiresAt.Before(*subscriptionExpiresAt) {
				view.Renewable = false
			} else if quote, err := s.quoteDevicePack(pack, *subscriptionExpiresAt, grant.ExpiresAt, now); err == nil {
				view.Price = quote.Amount
			}
		}
		views = append(views, view)
	}
	return views, nil
}

// lookupUsername выбирает имя пользователя панели для поиска.
func (s *Service) lookupUsername(explicit string, telegramID, accountID *int64) string {
	if telegramID != nil {
		return ""
	}
	if strings.TrimSpace(explicit) != "" {
		return explicit
	}
	if accountID != nil {
		return fmt.Sprintf("web_%d", *accountID)
	}
	return ""
}
