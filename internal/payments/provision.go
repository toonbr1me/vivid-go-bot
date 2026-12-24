package payments

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/domain"
	"github.com/toonbr1me/vivid-go-bot/internal/storage"
)

// GrantTrial выдаёт бесплатный период.
//
// Заявка и заказ сохраняются одной транзакцией до выдачи. После ошибки
// продолжается тот же заказ с теми же днями и абсолютным сроком.
func (s *Service) GrantTrial(ctx context.Context, subject domain.Subject, username string, plan domain.Plan) error {
	kind := plan.TrialKind
	if kind == "" {
		kind = "bot"
	}
	orderID := fmt.Sprintf("trial-%s-%d", kind, subject.ID)
	// Незавершённый триал продолжается даже после ошибки или перезапуска.
	if existing, err := s.db.OrderByID(ctx, orderID); err == nil {
		if existing.ProvisionedAt != nil {
			return ErrTrialUsed
		}
		_, err = s.Provision(ctx, existing)
		return err
	} else if !errors.Is(err, storage.ErrNotFound) {
		return err
	}
	current, err := s.currentExpiry(ctx, subject.TelegramID, username)
	if err != nil && s.panelReady() {
		return err
	}
	if err == nil && current.After(time.Now()) {
		return ErrTrialWhileActive
	}
	order, err := s.db.CreateTrialOrder(ctx, subject, kind, domain.Order{
		OrderID: orderID, Provider: "trial", TelegramID: subject.TelegramID,
		AccountID: &subject.ID, Username: ptrOrNil(username), PlanID: plan.ID,
		Kind: domain.KindSubscription, Currency: s.cfg.Current().Currency, Status: domain.OrderPaid,
		PaymentMethod: ptrOrNil("trial"), PlanDays: intPtr(plan.Days),
	})
	if errors.Is(err, storage.ErrTrialUsed) {
		return ErrTrialUsed
	}
	if err != nil {
		return err
	}
	_, err = s.Provision(ctx, order)
	return err
}

// provisionSubscription продлевает доступ по оплаченному заказу.
//
// Выдача идёт по шагам журнала: каждый шаг выполняется один раз, а панели
// передаётся абсолютный срок, посчитанный на первом проходе. Повторный вебхук
// или фоновая попытка не выдают второй период, не активируют промокод
// дважды и не начисляют реферальную награду дважды.
func (s *Service) provisionSubscription(ctx context.Context, order domain.Order) (domain.ProvisionResult, error) {
	plan, err := s.Plan(ctx, order.PlanID)
	if order.PlanID == "gift" && order.PlanDays != nil {
		plan = domain.Plan{ID: "gift", Days: *order.PlanDays}
		err = nil
	}
	if err != nil {
		return domain.ProvisionResult{}, err
	}
	if plan.IsTrial && order.Provider != "trial" {
		return domain.ProvisionResult{}, errors.New("пробный период не выдаётся через оплату")
	}
	subject, err := s.subject(ctx, order.TelegramID, order.AccountID)
	if err != nil {
		return domain.ProvisionResult{}, err
	}
	unlock, err := s.db.LockSubject(ctx, subject.ID)
	if err != nil {
		return domain.ProvisionResult{}, err
	}
	defer unlock()
	// Перечитываем после блокировки: другой обработчик мог закончить выдачу.
	order, err = s.db.OrderByID(ctx, order.OrderID)
	if err != nil {
		return domain.ProvisionResult{}, err
	}
	if order.ProvisionedAt != nil {
		return domain.ProvisionResult{ExpireAt: order.ExpireAt}, nil
	}
	if order.Status != domain.OrderPaid {
		return domain.ProvisionResult{}, errors.New("заказ не оплачен")
	}
	username := deref(order.Username)
	if username == "" || subject.RemnawaveUser != nil {
		username = fallbackUsername(subject)
	}
	journal := s.db.Journal(order.OrderID)

	days, err := s.reserveDays(ctx, journal, order, plan, subject)
	if err != nil {
		return domain.ProvisionResult{}, err
	}
	target, err := s.reserveTarget(ctx, journal, order, subject, username, days)
	if err != nil {
		return domain.ProvisionResult{}, err
	}
	profile := s.paidProfile()
	if order.PlanProfile != nil {
		if order.PlanProfile.TrafficLimitBytes != nil {
			profile.TrafficLimitBytes = order.PlanProfile.TrafficLimitBytes
		}
		if order.PlanProfile.InternalSquads != nil {
			profile.InternalSquadUUIDs = order.PlanProfile.InternalSquads
		}
		if order.PlanProfile.ExternalSquadUUID != nil {
			profile.ExternalSquadUUID = *order.PlanProfile.ExternalSquadUUID
		}
	}
	upgrade := false
	if order.Provider == "trial" {
		profile = s.trialProfile(plan.TrialKind)
	} else if order.PlanID != "gift" {
		raw, err := journal.Once(ctx, "trial_upgrade", func(ctx context.Context, tx storage.Tx) (any, error) {
			return tx.TrialUpgradeNeeded(ctx, subject, order.OrderID)
		})
		if err != nil {
			return domain.ProvisionResult{}, err
		}
		if err := json.Unmarshal(raw, &upgrade); err != nil {
			return domain.ProvisionResult{}, err
		}
		if upgrade && profile.TrafficLimitBytes == nil {
			profile.TrafficLimitBytes = new(int64)
		}
	}
	if s.cfg.Current().DeviceLimitEnabled {
		managed, e := s.ManagedDeviceLimit(ctx, subject.ID)
		if e != nil {
			return domain.ProvisionResult{}, e
		}
		profile.DeviceLimit = &managed
	}
	expireAt, err := s.ensureUserExpireAt(ctx, order.TelegramID, username, target, profile)
	if err != nil {
		return domain.ProvisionResult{}, err
	}
	// Списываем реферальные бонусные дни только после успешного обновления панели,
	// чтобы при сбое выдачи дни пригласившего не терялись.
	if order.Provider != "trial" && order.PlanID != "gift" {
		_, err := journal.Once(ctx, "referral_bonus_taken", func(ctx context.Context, tx storage.Tx) (any, error) {
			spent, err := tx.TakePendingBonus(ctx, subject.ID)
			if err != nil {
				return nil, err
			}
			return spent, nil
		})
		if err != nil {
			return domain.ProvisionResult{}, err
		}
	}
	if upgrade && s.cfg.Current().TrialResetOnPaid {
		if err := s.resetTrialTraffic(ctx, journal, subject, username); err != nil {
			return domain.ProvisionResult{}, err
		}
	}
	if order.AccountID != nil {
		_ = s.db.SetRemnawaveUsername(ctx, *order.AccountID, username)
	}
	added, err := s.grantPlanDevices(ctx, journal, order, subject, target)
	if err != nil {
		return domain.ProvisionResult{}, err
	}
	if err := s.activatePromo(ctx, journal, order, subject); err != nil {
		return domain.ProvisionResult{}, err
	}
	var deviceLimit *int
	if s.cfg.Current().DeviceLimitEnabled {
		if user, err := s.panelUser(ctx, order.TelegramID, username); err == nil {
			if limit, err := s.SyncDeviceLimit(ctx, subject.ID, *user, false); err == nil {
				deviceLimit = &limit
			}
		}
	}
	// Не держим блокировку покупателя при работе с пригласившим:
	// взаимные приглашения иначе образовали бы цикл блокировок.
	unlock()
	var reward referralReward
	if order.Provider != "trial" && order.PlanID != "gift" && order.Provider != "gift_claim" {
		reward, err = s.rewardReferrer(ctx, journal, order, subject)
		if err != nil {
			return domain.ProvisionResult{}, err
		}
		if err := s.creditPartner(ctx, journal, order, subject); err != nil {
			return domain.ProvisionResult{}, err
		}
	}
	if err := s.db.MarkProvisioned(ctx, order.OrderID, &expireAt, &days); err != nil {
		return domain.ProvisionResult{}, err
	}
	result := domain.ProvisionResult{
		ExpireAt:           &expireAt,
		ReferralBonusGiven: reward.given,
		ReferrerID:         reward.referrerID,
		BonusDays:          reward.days,
		RefBalanceAmount:   reward.balance,
		DevicesAdded:       added,
		DeviceLimit:        deviceLimit,
		IsRenewal:          order.RenewGrantID != nil,
	}
	if user, err := s.panelUser(ctx, order.TelegramID, username); err == nil {
		current := s.cfg.Current()
		if url := serviceSubscriptionURL(current.APIBaseURL, current.SubscriptionBaseURL, *user); url != "" {
			result.SubscriptionURL = &url
		}
		result.DevicesRenewed = len(order.DeviceRenewals)
	}
	return result, nil
}

func (s *Service) resetTrialTraffic(ctx context.Context, journal *storage.Journal, subject domain.Subject, username string) error {
	resetter, ok := s.panel.(interface {
		ResetTraffic(context.Context, int64) error
	})
	if !ok {
		return errors.New("панель не поддерживает сброс пробного трафика")
	}
	user, err := s.panelUser(ctx, subject.TelegramID, username)
	if err != nil {
		return err
	}
	claimed, err := journal.ClaimTrialTrafficReset(ctx, subject)
	if err != nil || !claimed {
		return err
	}
	resetErr := resetter.ResetTraffic(ctx, user.ID)
	// ResetTraffic has no idempotency key. A timeout is recorded for review;
	// repeating it could erase traffic already used after the paid upgrade.
	result := "done"
	if resetErr != nil {
		result = "review"
		slog.Warn("сброс пробного трафика требует проверки; повтор отключён", "subject", subject.ID, "err", resetErr)
	}
	_, err = journal.Once(ctx, "trial_traffic_reset_result", func(context.Context, storage.Tx) (any, error) { return result, nil })
	return err
}

// reserveDays — сколько дней начисляем.
//
// Срок тарифа берётся из заказа: тариф могли переписать, а купленное
// останется прежним. Накопленные дни пригласившего забираются здесь же и
// только один раз — повтор выдачи не должен съедать копилку дважды.
func (s *Service) reserveDays(
	ctx context.Context, journal *storage.Journal, order domain.Order,
	plan domain.Plan, subject domain.Subject,
) (int, error) {
	raw, err := journal.Once(ctx, "subscription_days", func(ctx context.Context, tx storage.Tx) (any, error) {
		pending, err := tx.PeekPendingBonus(ctx, subject.ID)
		if err != nil {
			return nil, err
		}
		days := plan.Days
		if order.PlanDays != nil && *order.PlanDays > 0 {
			days = *order.PlanDays
		}
		if order.PromoBonusDays != nil && *order.PromoBonusDays > 0 {
			days += *order.PromoBonusDays
		}
		days += pending
		if days <= 0 {
			return nil, errors.New("у заказа нет срока подписки")
		}
		return days, nil
	})
	if err != nil {
		return 0, err
	}
	var days int
	if err := json.Unmarshal(raw, &days); err != nil {
		return 0, err
	}
	if days <= 0 {
		return 0, errors.New("у заказа нет срока подписки")
	}
	return days, nil
}

// reserveTarget — абсолютный срок подписки.
//
// Он считается один раз: повтор берёт тот же срок и не продлевает панель
// второй раз.
func (s *Service) reserveTarget(
	ctx context.Context, journal *storage.Journal, order domain.Order, subject domain.Subject, username string, days int,
) (time.Time, error) {
	raw, err := journal.Once(ctx, "subscription_target", func(ctx context.Context, tx storage.Tx) (any, error) {
		current, err := s.currentExpiry(ctx, order.TelegramID, username)
		if err != nil {
			return nil, err
		}
		reserved, err := tx.ReservedExpiry(ctx, subject)
		if err != nil {
			return nil, err
		}
		if reserved.After(current) {
			current = reserved
		}
		return extendExpireAt(current, days), nil
	})
	if err != nil {
		return time.Time{}, err
	}
	var target time.Time
	// Python journals store {target, prior}; Go stores the timestamp itself.
	// Reuse either representation so recovery never allocates another period.
	if len(raw) > 0 && raw[0] == '{' {
		var legacy struct {
			Target time.Time `json:"target"`
		}
		if err := json.Unmarshal(raw, &legacy); err != nil {
			return time.Time{}, err
		}
		target = legacy.Target
	} else {
		if err := json.Unmarshal(raw, &target); err != nil {
			return time.Time{}, err
		}
	}
	if target.IsZero() {
		return time.Time{}, errors.New("не удалось посчитать срок подписки")
	}
	return target, nil
}

// grantPlanDevices — слоты, пришедшие вместе с тарифом.
func (s *Service) grantPlanDevices(
	ctx context.Context, journal *storage.Journal, order domain.Order,
	subject domain.Subject, target time.Time,
) (int, error) {
	if order.DeviceCount == nil || *order.DeviceCount <= 0 {
		return 0, nil
	}
	raw, err := journal.Once(ctx, "plan_device_slots", func(ctx context.Context, tx storage.Tx) (any, error) {
		granted, err := tx.GrantDeviceSlots(ctx, order.OrderID, subject.ID,
			*order.DeviceCount, nil, &order.PlanID, &target)
		if err != nil {
			return nil, err
		}
		return granted, nil
	})
	if err != nil {
		return 0, err
	}
	var granted bool
	if err := json.Unmarshal(raw, &granted); err != nil {
		return 0, err
	}
	if !granted {
		return 0, nil
	}
	return *order.DeviceCount, nil
}

// activatePromo — учёт применения промокода.
//
// Счётчик применений и журнал меняются один раз, даже если выдача
// повторяется: иначе промокод «сгорает» быстрее, чем человек его использует.
func (s *Service) activatePromo(
	ctx context.Context, journal *storage.Journal, order domain.Order, subject domain.Subject,
) error {
	_, err := journal.Once(ctx, "promo_activation", func(ctx context.Context, tx storage.Tx) (any, error) {
		if order.PromoCode == nil || *order.PromoCode == "" {
			return false, nil
		}
		if err := tx.UsePromo(ctx, *order.PromoCode); err != nil {
			return nil, err
		}
		if err := tx.RecordPromoActivation(ctx, subject.ID, *order.PromoCode); err != nil {
			return nil, err
		}
		if err := tx.ConsumePromoReservation(ctx, order.OrderID); err != nil {
			return nil, err
		}
		return true, nil
	})
	return err
}
