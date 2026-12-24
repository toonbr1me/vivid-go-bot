package payments

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/domain"
	"github.com/toonbr1me/vivid-go-bot/internal/remnawave"
	"github.com/toonbr1me/vivid-go-bot/internal/storage"
)

// EnsureUserExpire продлевает подписку, создавая пользователя панели при
// необходимости. Возвращает новый срок окончания.
func (s *Service) EnsureUserExpire(ctx context.Context, telegramID *int64, username string, days int, profile domain.ProvisioningProfile) (time.Time, error) {
	current, err := s.currentExpiry(ctx, telegramID, username)
	if err != nil {
		return time.Time{}, err
	}
	return s.ensureUserExpireAt(ctx, telegramID, username, extendExpireAt(current, days), profile)
}

// currentExpiry — срок подписки в панели. Нулевое время: пользователя там нет.
func (s *Service) currentExpiry(ctx context.Context, telegramID *int64, username string) (time.Time, error) {
	if !s.panelReady() {
		return time.Time{}, errors.New("панель управления не настроена")
	}
	users, err := s.findPanelUsers(ctx, telegramID, username)
	if err != nil {
		return time.Time{}, err
	}
	user := remnawave.PickUser(users)
	if user == nil {
		return time.Time{}, nil
	}
	return user.ExpireAt.Time, nil
}

// ensureUserExpireAt ставит абсолютный срок подписки.
//
// Срок передаётся, а не вычисляется здесь: повтор выдачи с тем же сроком
// ничего не меняет, поэтому панель не продлевается второй раз.
func (s *Service) ensureUserExpireAt(ctx context.Context, telegramID *int64, username string, target time.Time, profile domain.ProvisioningProfile) (time.Time, error) {
	if !s.panelReady() {
		return time.Time{}, errors.New("панель управления не настроена")
	}
	canonical := username
	if telegramID != nil {
		canonical = fmt.Sprintf("tg_%d", *telegramID)
	}
	users, err := s.findPanelUsers(ctx, telegramID, username)
	if err != nil {
		return time.Time{}, err
	}
	if len(users) > 0 {
		user := remnawave.PickUser(users)
		if user == nil {
			return time.Time{}, errors.New("панель вернула пустого пользователя")
		}
		if user.ID == 0 {
			return time.Time{}, errors.New("у пользователя панели нет идентификатора")
		}
		limitMatches := profile.TrafficLimitBytes == nil || user.TrafficLimitBytes != nil && *user.TrafficLimitBytes == *profile.TrafficLimitBytes || user.TrafficLimitBytes == nil && profile.TrafficLimitBytes != nil && *profile.TrafficLimitBytes == 0
		groupsMatch := len(profile.InternalSquadUUIDs) == 0 || slices.Equal(user.ActiveInternalSquads, profile.InternalSquadUUIDs)
		externalMatches := profile.ExternalSquadUUID == "" || (user.Raw["externalSquadUuid"] != nil && fmt.Sprintf("%v", user.Raw["externalSquadUuid"]) == profile.ExternalSquadUUID)
		if !user.ExpireAt.Time.Before(target) && limitMatches && groupsMatch && externalMatches {
			return user.ExpireAt.Time, nil
		}
		if user.ExpireAt.Time.After(target) {
			target = user.ExpireAt.Time
		}
		params := remnawave.UpdateUserParams{UserID: user.ID, ExpireAt: &target, InternalSquads: squadsPtr(profile)}
		// A configured limit is an absolute value, so retrying is safe.
		if profile.TrafficLimitBytes != nil {
			params.TrafficLimitBytes = &profile.TrafficLimitBytes
		}
		if profile.ExternalSquadUUID != "" && user.Raw["externalSquadUuid"] == nil {
			params.ExternalSquadUUID = &profile.ExternalSquadUUID
		}
		if _, err := s.panel.UpdateUser(ctx, params); err != nil {
			return time.Time{}, err
		}
		return target, nil
	}

	type createAttempt struct {
		username string
		squad    string
	}
	attempts := []createAttempt{{username, profile.ExternalSquadUUID}}
	if profile.ExternalSquadUUID != "" {
		attempts = append(attempts, createAttempt{username, ""})
	}
	if canonical != "" && canonical != username {
		attempts = append(attempts, createAttempt{canonical, profile.ExternalSquadUUID})
		if profile.ExternalSquadUUID != "" {
			attempts = append(attempts, createAttempt{canonical, ""})
		}
	}

	var lastErr error
	for _, attempt := range attempts {
		if attempt.username == "" {
			continue
		}
		created, err := s.panel.CreateUser(ctx, remnawave.CreateUserParams{
			Username:          attempt.username,
			TelegramID:        telegramID,
			ExpireAt:          target,
			TrafficLimitBytes: profile.TrafficLimitBytes,
			ExternalSquadUUID: attempt.squad,
			InternalSquads:    profile.InternalSquadUUIDs,
			HWIDDeviceLimit:   profile.DeviceLimit,
		})
		if err != nil {
			lastErr = err
			continue
		}
		if attempt.squad == "" && profile.ExternalSquadUUID != "" && created.ID != 0 {
			if _, err := s.panel.UpdateUser(ctx, remnawave.UpdateUserParams{
				UserID:            created.ID,
				ExternalSquadUUID: &profile.ExternalSquadUUID,
				InternalSquads:    squadsPtr(profile),
			}); err == nil {
				return target, nil
			}
		}
		return target, nil
	}

	// После таймаута create мог уже выполниться. Одно стабильное имя
	// позволяет подобрать запись и не плодить дубликаты.
	if recovered, err := s.panel.UserByUsername(ctx, canonical); err == nil && recovered != nil {
		if recovered.ID != 0 {
			if _, err := s.panel.UpdateExpireAt(ctx, recovered.ID, target, profile.InternalSquadUUIDs); err == nil {
				return target, nil
			}
		}
	}
	if lastErr != nil {
		return time.Time{}, lastErr
	}
	return time.Time{}, errors.New("не удалось создать пользователя панели")
}

// accessRunning — есть ли у человека неистёкший доступ в панели.
func (s *Service) accessRunning(ctx context.Context, telegramID int64) bool {
	if !s.panelReady() {
		return false
	}
	users, err := s.panel.UsersByTelegramID(ctx, telegramID)
	if err != nil {
		return false
	}
	for _, user := range users {
		if user.IsActive() {
			return true
		}
	}
	return false
}

func (s *Service) findPanelUsers(ctx context.Context, telegramID *int64, lookupUsername string) ([]remnawave.User, error) {
	if !s.panelReady() {
		return nil, errors.New("панель управления не настроена")
	}
	var users []remnawave.User
	if telegramID != nil {
		var err error
		users, err = s.panel.UsersByTelegramID(ctx, *telegramID)
		if err != nil {
			return nil, err
		}
		if linked := remnawave.PickUser(users); linked != nil && (lookupUsername == "" || lookupUsername == fmt.Sprintf("tg_%d", *telegramID) || lookupUsername == linked.Username) {
			return users, nil
		}
	}
	if lookupUsername != "" {
		user, err := s.panel.UserByUsername(ctx, lookupUsername)
		if err != nil {
			return nil, err
		}
		if user != nil {
			if telegramID != nil && user.TelegramID != nil && *user.TelegramID != *telegramID {
				return nil, errors.New("подписка привязана к другому Telegram")
			}
			if linked := remnawave.PickUser(users); linked != nil && linked.ID != user.ID {
				return nil, errors.New("обнаружены разные подписки веб-аккаунта и Telegram: обратитесь в поддержку")
			}
			return []remnawave.User{*user}, nil
		}
	}
	if telegramID == nil && lookupUsername == "" {
		return nil, errors.New("нужно имя пользователя панели")
	}
	return users, nil
}

func (s *Service) panelUser(ctx context.Context, telegramID *int64, username string) (*remnawave.User, error) {
	users, err := s.findPanelUsers(ctx, telegramID, username)
	if err != nil {
		return nil, err
	}
	user := remnawave.PickUser(users)
	if user == nil {
		return nil, storage.ErrNotFound
	}
	return user, nil
}

// extendExpireAt — срок продления: остаток не сгорает, истёкший срок не
// тянется в прошлое.
func extendExpireAt(current time.Time, days int) time.Time {
	now := time.Now().UTC()
	base := now
	if !current.IsZero() && current.After(now) {
		base = current.UTC()
	}
	return base.AddDate(0, 0, days)
}

func squadsPtr(profile domain.ProvisioningProfile) *[]string {
	if len(profile.InternalSquadUUIDs) == 0 {
		return nil
	}
	squads := append([]string(nil), profile.InternalSquadUUIDs...)
	return &squads
}
