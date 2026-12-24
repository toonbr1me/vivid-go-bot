package payments

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/config"
	"github.com/toonbr1me/vivid-go-bot/internal/domain"
	"github.com/toonbr1me/vivid-go-bot/internal/remnawave"
	"github.com/toonbr1me/vivid-go-bot/internal/storage"
)

// Отказы, которые обработчики показывают человеку отдельным текстом.
var (
	ErrTrialUsed        = errors.New("пробный период этого вида уже использован")
	ErrTrialWhileActive = errors.New("подписка ещё действует — пробный период не положен")
	ErrPromoRejected    = storage.ErrPromoRejected
	ErrNoProviders      = errors.New("платежи не настроены")
	ErrPlanUnavailable  = errors.New("тариф снят с продажи")
	ErrPackUnavailable  = errors.New("пакет устройств снят с продажи")
	ErrNoSubscription   = errors.New("нет действующей подписки")
)

// Panel — часть панели, которой пользуется выдача.
//
// Отдельный интерфейс вместо concrete-типа: тесты выдачи должны уметь
// проверить, что подписка продлилась ровно один раз, а панели под рукой у
// них нет.
type Panel interface {
	UsersByTelegramID(ctx context.Context, telegramID int64) ([]remnawave.User, error)
	UserByUsername(ctx context.Context, username string) (*remnawave.User, error)
	CreateUser(ctx context.Context, params remnawave.CreateUserParams) (remnawave.User, error)
	UpdateUser(ctx context.Context, params remnawave.UpdateUserParams) (remnawave.User, error)
	UpdateExpireAt(ctx context.Context, userID int64, expireAt time.Time, squads []string) (remnawave.User, error)
	HWIDDevices(ctx context.Context, userID int64) ([]remnawave.HWIDDevice, error)
	DeleteHWIDDevice(ctx context.Context, userID int64, hwid string) (bool, error)
	DeleteAllHWIDDevices(ctx context.Context, userID int64) error
	RevokeSubscription(ctx context.Context, userID int64) error
}

// Service — единственное место, где деньги превращаются в доступ.
type Service struct {
	db       *storage.DB
	panel    Panel
	registry *Registry
	cfg      *config.Settings

	lockMu sync.Mutex
	locks  map[string]*sync.Mutex
}

// New создаёт службу. panel может быть nil: бот и сайт поднимаются и без
// панели, просто покупка не сможет выдать доступ.
func New(db *storage.DB, panel Panel, registry *Registry, cfg *config.Settings) *Service {
	return &Service{
		db:       db,
		panel:    panel,
		registry: registry,
		cfg:      cfg,
		locks:    map[string]*sync.Mutex{},
	}
}

// Registry возвращает шлюзы: витрине нужны способы оплаты и цена в звёздах.
func (s *Service) Registry() *Registry { return s.registry }

// Panel — клиент панели для экранов, которым нужны данные сверх подписки.
func (s *Service) Panel() Panel { return s.panel }

// Plans собирает пробные и платные тарифы.
func (s *Service) Plans(ctx context.Context) (map[string]domain.Plan, error) {
	paid, err := s.db.PaidPlans(ctx)
	if err != nil {
		return nil, err
	}
	return domain.Catalogue(s.cfg.Current().TrialWebDays, s.cfg.Current().TrialBotDays, paid), nil
}

// Plan резолвит тариф, включая снятый с продажи: на него ссылаются уже
// оплаченные заказы и история покупок.
func (s *Service) Plan(ctx context.Context, planID string) (domain.Plan, error) {
	plans, err := s.Plans(ctx)
	if err != nil {
		return domain.Plan{}, err
	}
	plan, ok := plans[planID]
	if !ok {
		return domain.Plan{}, fmt.Errorf("неизвестный тариф %q", planID)
	}
	return plan, nil
}

// SellablePlans — платные тарифы в порядке витрины.
func (s *Service) SellablePlans(ctx context.Context) ([]domain.Plan, error) {
	paid, err := s.db.PaidPlans(ctx)
	if err != nil {
		return nil, err
	}
	return domain.SortedPlans(paid), nil
}

// PaymentOptions — способы оплаты для экрана.
func (s *Service) PaymentOptions(web bool) []domain.PaymentOption {
	return s.registry.Options(web)
}

// Order читает заказ по идентификатору.
func (s *Service) Order(ctx context.Context, orderID string) (domain.Order, error) {
	return s.db.OrderByID(ctx, orderID)
}

// StarsAmount — сколько звёзд стоит сумма. Ноль — звёзды выключены.
func (s *Service) StarsAmount(amount domain.Money) int {
	return s.registry.StarsAmount(amount)
}

func (s *Service) lockFor(subjectID int64) func() {
	key := fmt.Sprintf("subject:%d", subjectID)
	s.lockMu.Lock()
	lock, ok := s.locks[key]
	if !ok {
		lock = &sync.Mutex{}
		s.locks[key] = lock
	}
	s.lockMu.Unlock()
	lock.Lock()
	return lock.Unlock
}

// subject разрешает владельца заказа.
func (s *Service) subject(ctx context.Context, telegramID, accountID *int64) (domain.Subject, error) {
	if telegramID != nil {
		return s.db.EnsureTelegramSubject(ctx, *telegramID)
	}
	if accountID != nil {
		return s.db.SubjectByID(ctx, *accountID)
	}
	return domain.Subject{}, errors.New("нужен telegram_id или account_id")
}

// EnsureSubject — публичная обёртка для обработчиков.
func (s *Service) EnsureSubject(ctx context.Context, telegramID *int64, accountID *int64) (domain.Subject, error) {
	return s.subject(ctx, telegramID, accountID)
}

func (s *Service) newOrderID(telegramID *int64, accountID *int64) string {
	if telegramID != nil {
		return fmt.Sprintf("tg-%d-%s", *telegramID, randomHex(6))
	}
	if accountID != nil {
		return fmt.Sprintf("web-%d-%s", *accountID, randomHex(6))
	}
	return fmt.Sprintf("ord-%s", randomHex(8))
}

func (s *Service) returnURLs() (string, string) {
	base := strings.TrimRight(s.cfg.Current().SiteBaseURL, "/")
	if !s.cfg.Current().SiteEnabled || !strings.HasPrefix(base, "https://") {
		base = ""
	}
	success := s.cfg.Current().SuccessRedirect
	if success == "" && base != "" {
		success = base + "/pay/success"
	}
	fail := s.cfg.Current().FailRedirect
	if fail == "" && base != "" {
		fail = base + "/pay/fail"
	}
	return success, fail
}

// ReturnURLs нужен веб-слою для собственных страниц успеха.
func (s *Service) ReturnURLs() (string, string) { return s.returnURLs() }

func (s *Service) paidProfile() domain.ProvisioningProfile {
	return domain.ProvisioningProfile{
		ExternalSquadUUID:  s.cfg.Current().ExternalSquadUUID,
		InternalSquadUUIDs: s.cfg.Current().InternalSquads,
		TrafficLimitBytes:  s.cfg.Current().TrafficLimitBytes,
	}
}

func (s *Service) trialProfile(kind string) domain.ProvisioningProfile {
	profile := s.paidProfile()
	squads := s.cfg.Current().TrialWebSquads
	if kind == "bot" {
		squads = s.cfg.Current().TrialBotSquads
	}
	if len(squads) > 0 {
		profile.InternalSquadUUIDs = squads
	}
	if s.cfg.Current().TrialTrafficBytes != nil {
		profile.TrafficLimitBytes = s.cfg.Current().TrialTrafficBytes
	}
	return profile
}

func (s *Service) planExtraDevices(plan domain.Plan) *int {
	if !s.cfg.Current().DeviceLimitEnabled || plan.Devices <= 0 {
		return nil
	}
	extra := plan.Devices - s.cfg.Current().DeviceLimitBase
	if extra < 0 {
		extra = 0
	}
	return &extra
}

func fallbackUsername(subject domain.Subject) string {
	if subject.RemnawaveUser != nil && strings.TrimSpace(*subject.RemnawaveUser) != "" {
		return *subject.RemnawaveUser
	}
	if subject.TelegramID != nil {
		return fmt.Sprintf("tg_%d", *subject.TelegramID)
	}
	return fmt.Sprintf("web_%d", subject.ID)
}

func accountIDPtr(subject domain.Subject, purchase Purchase) *int64 {
	if purchase.Gift {
		id := subject.ID
		return &id
	}
	if purchase.AccountID != nil {
		return purchase.AccountID
	}
	if subject.TelegramID == nil {
		id := subject.ID
		return &id
	}
	return nil
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func ptrOrNil(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func intPtr(value int) *int { return &value }

func randomHex(size int) string {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

func minDuration(left, right time.Duration) time.Duration {
	if left < right {
		return left
	}
	return right
}

// RevokeAccessForRefund отзывает доступ в панели по завершённому возврату.
// Если панели нет или пользователь не найден — возвращает nil (возврат уже
// зафиксирован в БД, отзыв доступа можно повторить вручную).
func (s *Service) RevokeAccessForRefund(ctx context.Context, orderID string) error {
	order, err := s.db.OrderByID(ctx, orderID)
	if err != nil {
		return err
	}
	if order.AccountID == nil {
		return nil
	}
	subject, err := s.db.SubjectByID(ctx, *order.AccountID)
	if err != nil {
		return err
	}
	if subject.RemnawaveUser == nil || *subject.RemnawaveUser == "" {
		return nil
	}
	user, err := s.panel.UserByUsername(ctx, *subject.RemnawaveUser)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return nil
		}
		return err
	}
	if user.ID == 0 {
		return nil
	}
	return s.panel.RevokeSubscription(ctx, user.ID)
}
