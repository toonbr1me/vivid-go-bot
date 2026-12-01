package payments

import (
	"context"
	"errors"
	"strconv"

	"github.com/toonbr1me/vivid-go-bot/internal/remnawave"
	"github.com/toonbr1me/vivid-go-bot/internal/storage"
)

// ManagedDeviceLimit — сколько устройств мы назначаем: база плюс докупленное.
// Это не то же самое, что действующий лимит: администратор мог поднять его
// вручную прямо в панели.
func (s *Service) ManagedDeviceLimit(ctx context.Context, subjectID int64) (int, error) {
	if !s.cfg.Current().DeviceLimitEnabled {
		return 0, nil
	}
	return s.db.SubjectDeviceLimit(ctx, subjectID, s.cfg.Current().DeviceLimitBase)
}

// SyncDeviceLimit выставляет в панели расчётный лимит и возвращает
// действующий. Ошибку панели не глотаем: вызывающий сам решает, срывать ли
// из-за неё выдачу заказа (не срывать — подписка уже оплачена) или повторять
// позже.
//
// allowLower=false (умолчание, выдача заказа) — только поднимает. Человеку
// могли выдать больше вручную, и отнимать это мы не вправе.
// allowLower=true (сметатель) — понижает лишь значение, которое бот сам
// последний раз записал: ручную правку даже внутри диапазона не трогаем.
func (s *Service) SyncDeviceLimit(ctx context.Context, subjectID int64, user remnawave.User, allowLower bool) (int, error) {
	if !s.cfg.Current().DeviceLimitEnabled || user.ID == 0 {
		return 0, nil
	}
	managed, err := s.ManagedDeviceLimit(ctx, subjectID)
	if err != nil {
		return 0, err
	}
	current := panelDeviceLimit(user)
	if current >= managed {
		if !allowLower {
			return current, nil
		}
		if current == managed {
			return current, nil
		}
		panelUserID, lastLimit, ok, err := s.db.DeviceLimitSyncState(ctx, subjectID)
		if err != nil {
			return current, err
		}
		if !ok || panelUserID != strconv.FormatInt(user.ID, 10) || lastLimit != current {
			return current, nil
		}
	}
	limit := managed
	limitPtr := &limit
	if _, err := s.panel.UpdateUser(ctx, remnawave.UpdateUserParams{
		UserID:          user.ID,
		HWIDDeviceLimit: &limitPtr,
	}); err != nil {
		return current, err
	}
	if err := s.db.SaveDeviceLimitSyncState(ctx, subjectID, strconv.FormatInt(user.ID, 10), managed); err != nil {
		return managed, err
	}
	return managed, nil
}

// SyncDeviceLimitForSubject находит пользователя панели по субъекту и
// выставляет ему лимит. nil — пользователя там нет.
func (s *Service) SyncDeviceLimitForSubject(ctx context.Context, subjectID int64) (*int, error) {
	if !s.cfg.Current().DeviceLimitEnabled {
		return nil, nil
	}
	subject, err := s.db.SubjectByID(ctx, subjectID)
	if err != nil {
		return nil, err
	}
	username := fallbackUsername(subject)
	user, err := s.panelUser(ctx, subject.TelegramID, username)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	limit, err := s.SyncDeviceLimit(ctx, subjectID, *user, true)
	if err != nil {
		return nil, err
	}
	return &limit, nil
}

// panelDeviceLimit — значение, которое панель реально применяет. Ноль или
// отсутствие значения означает «панель возьмёт своё умолчание», и назвать
// число мы не можем.
func panelDeviceLimit(user remnawave.User) int {
	if user.HWIDDeviceLimit == nil || *user.HWIDDeviceLimit <= 0 {
		return 0
	}
	return *user.HWIDDeviceLimit
}
