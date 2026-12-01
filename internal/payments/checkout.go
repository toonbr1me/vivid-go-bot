package payments

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/domain"
)

// Purchase — заказ подписки из бота или с сайта.
type Purchase struct {
	Gift       bool
	RequestID  string
	TelegramID *int64
	AccountID  *int64
	Username   string
	PlanID     string
	Method     string
	Option     string
	PromoCode  string
	ReferrerID *int64
	Web        bool
	FromWebapp bool
	Recurring  bool
}

// Checkout создаёт счёт или выдаёт бесплатный доступ, если промокод закрыл
// цену целиком.
func (s *Service) Checkout(ctx context.Context, purchase Purchase) (domain.Checkout, error) {
	plan, err := s.Plan(ctx, purchase.PlanID)
	if err != nil {
		return domain.Checkout{}, err
	}
	if !plan.IsTrial && !plan.IsActive {
		return domain.Checkout{}, ErrPlanUnavailable
	}
	if purchase.Gift && (plan.IsTrial || !plan.GiftEnabled || purchase.Recurring || purchase.PromoCode != "") {
		return domain.Checkout{}, errors.New("для подарка нужен доступный платный тариф без автопродления и промокода")
	}
	kind := domain.KindSubscription
	if purchase.Gift {
		kind = domain.KindGift
	}
	subject, err := s.subject(ctx, purchase.TelegramID, purchase.AccountID)
	if err != nil {
		return domain.Checkout{}, err
	}
	if plan.IsTrial {
		if purchase.Recurring {
			return domain.Checkout{}, errors.New("пробный доступ не включает автосписания")
		}
		return s.checkoutTrial(ctx, subject, purchase, plan)
	}
	if !s.registry.Enabled() && purchase.PromoCode == "" {
		return domain.Checkout{}, ErrNoProviders
	}

	outcome, err := s.applyPromo(ctx, subject.ID, plan, purchase.PromoCode)
	if err != nil {
		return domain.Checkout{}, err
	}

	deviceAmount := domain.Money(0)
	total := outcome.Amount + deviceAmount
	orderID := s.newOrderID(purchase.TelegramID, purchase.AccountID)

	if total <= 0 {
		if purchase.Recurring {
			return domain.Checkout{}, errors.New("для бесплатной покупки выключите автопродление; способ оплаты не будет сохранён")
		}
		return s.settleFreeOrder(ctx, orderID, subject, purchase, plan, outcome)
	}

	provider, providerName, method, err := s.pickProvider(purchase.Option, purchase.Method, purchase.Web)
	if err != nil {
		return domain.Checkout{}, err
	}
	if purchase.Recurring && !s.RecurringSupported(domain.PaymentOption{Provider: providerName, Method: method}, plan.Days) {
		return domain.Checkout{}, errors.New("автопродление недоступно для этого способа оплаты")
	}

	unlock := s.lockFor(subject.ID)
	defer unlock()
	if existing := s.findLiveOrder(ctx, subject, kind, plan.ID, providerName,
		method, total, purchase.Recurring); existing != nil {
		return domain.Checkout{
			URL:       deref(existing.PaymentURL),
			OrderID:   existing.OrderID,
			Amount:    existing.Amount,
			ExpiresAt: existing.PaymentExpiresAt,
			Reused:    true,
		}, nil
	}

	successURL, failURL := s.returnURLs()
	request := CreateRequest{
		OrderID:     orderID,
		Amount:      total,
		Currency:    s.cfg.Current().Currency,
		Description: "Подписка на цифровой сервис, " + plan.Title,
		ExpiresIn:   time.Duration(s.cfg.Current().LinkTTLMinutes) * time.Minute,
		SuccessURL:  successURL,
		FailURL:     failURL,
		Method:      method,
		Recurring:   purchase.Recurring,
		PlanDays:    plan.Days,
	}
	if subject.TelegramID != nil {
		request.CustomerEmail = fmt.Sprintf("%d@telegram.org", *subject.TelegramID)
	} else if subject.Email != nil {
		request.CustomerEmail = *subject.Email
	}
	if purchase.Recurring && request.CustomerEmail == "" && providerName == "platega" {
		return domain.Checkout{}, errors.New("для подписки Platega нужен email")
	}
	expiry := time.Now().Add(time.Duration(s.cfg.Current().LinkTTLMinutes) * time.Minute)
	expires := &expiry

	order := domain.Order{
		OrderID:          orderID,
		Provider:         providerName,
		TelegramID:       subject.TelegramID,
		AccountID:        accountIDPtr(subject, purchase),
		Username:         ptrOrNil(purchase.Username),
		PlanID:           plan.ID,
		PlanProfile:      s.snapshotPlan(plan),
		Kind:             kind,
		Amount:           total,
		OriginalAmount:   outcome.OriginalAmount + deviceAmount,
		Currency:         s.cfg.Current().Currency,
		PaymentMethod:    ptrOrNil(method),
		Status:           domain.OrderPending,
		PaymentExpiresAt: expires,
		PromoCode:        ptrOrNil(outcome.Code),
		PlanDays:         intPtr(plan.Days),
		PromoBonusDays:   intPtr(outcome.BonusDays),
		ReferrerID:       purchase.ReferrerID,
		PartnerID:        outcome.PartnerID,
		RewardType:       outcome.RewardType,
		RewardValue:      outcome.RewardValue,
		RewardScope:      outcome.RewardScope,
		DeviceCount:      s.planExtraDevices(plan),
	}
	if purchase.Gift && order.DeviceCount == nil {
		order.DeviceCount = new(int)
	}
	if purchase.Recurring {
		order.RecurringAgreementID = &orderID
	}
	link, err := s.createPaymentOrder(ctx, provider, order, request)
	if err != nil {
		return domain.Checkout{}, err
	}
	expires = link.ExpiresAt
	return domain.Checkout{
		URL:       link.URL,
		OrderID:   orderID,
		Amount:    total,
		ExpiresAt: expires,
		Stars:     link.Stars,
	}, nil
}

// checkoutTrial выдаёт бесплатный период без платежа.
func (s *Service) checkoutTrial(ctx context.Context, subject domain.Subject, purchase Purchase, plan domain.Plan) (domain.Checkout, error) {
	expected := "bot"
	if purchase.Web && !purchase.FromWebapp {
		expected = "web"
	}
	if plan.TrialKind != expected {
		return domain.Checkout{}, errors.New("этот пробный период выдаётся в другом канале")
	}
	if plan.TrialKind == "bot" && subject.TelegramID == nil {
		return domain.Checkout{}, errors.New("для пробного периода нужен Telegram")
	}
	username := purchase.Username
	if username == "" {
		username = fallbackUsername(subject)
	}
	if err := s.GrantTrial(ctx, subject, username, plan); err != nil {
		return domain.Checkout{}, err
	}
	return domain.Checkout{
		OrderID: fmt.Sprintf("%s-%d", plan.ID, subject.ID),
		Trial:   true,
		Free:    true,
	}, nil
}

// Webapp — покупка пришла из мини-приложения Telegram. Поле выставляется
// вызывающим, а не угадывается по наличию Telegram: веб-аккаунт тоже может
// быть привязан.
// settleFreeOrder пишет заказ сразу оплаченным: платить нечего, но выдача
// идёт тем же путём, что и у оплаты балансом.
func (s *Service) settleFreeOrder(ctx context.Context, orderID string, subject domain.Subject, purchase Purchase, plan domain.Plan, outcome promoOutcome) (domain.Checkout, error) {
	order := domain.Order{
		OrderID:        orderID,
		Provider:       "promo",
		TelegramID:     subject.TelegramID,
		AccountID:      accountIDPtr(subject, purchase),
		Username:       ptrOrNil(purchase.Username),
		PlanID:         plan.ID,
		PlanProfile:    s.snapshotPlan(plan),
		Kind:           domain.KindSubscription,
		Amount:         0,
		OriginalAmount: outcome.OriginalAmount,
		Currency:       s.cfg.Current().Currency,
		PaymentMethod:  ptrOrNil("promo"),
		Status:         domain.OrderPaid,
		PromoCode:      ptrOrNil(outcome.Code),
		PlanDays:       intPtr(plan.Days),
		PromoBonusDays: intPtr(outcome.BonusDays),
		ReferrerID:     purchase.ReferrerID,
		PartnerID:      outcome.PartnerID,
		RewardType:     outcome.RewardType,
		RewardValue:    outcome.RewardValue,
		RewardScope:    outcome.RewardScope,
		DeviceCount:    s.planExtraDevices(plan),
	}
	created, err := s.db.CreateOrder(ctx, order)
	if err != nil {
		return domain.Checkout{}, err
	}
	if _, err := s.Provision(ctx, created); err != nil {
		// Заказ уже оплачен: фоновый повтор доведёт выдачу, а человеку
		// показываем успех — деньги не списывались.
		return domain.Checkout{OrderID: orderID, Free: true}, nil
	}
	return domain.Checkout{OrderID: orderID, Free: true}, nil
}

// pickProvider выбирает шлюз по паре «шлюз × способ», а без неё — первый.
func (s *Service) pickProvider(option, method string, web bool) (Provider, string, string, error) {
	if option != "" {
		providerName, resolvedMethod, err := s.registry.ResolveOption(option, web)
		if err != nil {
			return nil, "", "", err
		}
		if resolvedMethod != "" {
			method = resolvedMethod
		}
		if providerName != "" {
			provider, ok := s.registry.Get(providerName)
			if !ok {
				return nil, "", "", fmt.Errorf("провайдер %q не подключён", providerName)
			}
			return provider, providerName, method, nil
		}
	}
	provider, ok := s.registry.First(web)
	if !ok {
		return nil, "", "", ErrNoProviders
	}
	return provider, provider.Name(), method, nil
}

// findLiveOrder ищет тот же счёт, чтобы повторное нажатие не открывало
// второй платёж.
func (s *Service) findLiveOrder(ctx context.Context, subject domain.Subject, kind, planID, providerName, method string, amount domain.Money, recurring ...bool) *domain.Order {
	orders, err := s.db.LivePendingOrders(ctx, subject.TelegramID, accountIDPtr(subject, Purchase{}), kind)
	if err != nil {
		return nil
	}
	for i := range orders {
		order := orders[i]
		want := len(recurring) > 0 && recurring[0]
		if (order.RecurringAgreementID != nil) != want {
			continue
		}
		if order.PlanID != planID || order.Provider != providerName || order.Amount != amount {
			continue
		}
		if deref(order.PaymentMethod) != method {
			continue
		}
		return &order
	}
	return nil
}
