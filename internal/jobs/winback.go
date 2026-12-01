package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/storage"
)

const (
	winbackEnabledEnv     = "WINBACK_ENABLED"
	winbackDaysEnv        = "WINBACK_DAYS"
	winbackAttributionEnv = "WINBACK_ATTRIBUTION_DAYS"
)

var defaultWinbackTexts = []string{
	"💙 <b>Вернём доступ за пару минут</b>\n\nПродлите прежний тариф через /buy — настройки подключения сохранятся.",
	"🔄 <b>Можно выбрать другой вариант</b>\n\nЕсли прежний тариф не подошёл, в /buy доступны другие сроки и количество устройств. Подключение заново настраивать не придётся.",
	"✨ <b>Подписку ещё можно восстановить</b>\n\nВыберите подходящий тариф через /buy. Если нужна помощь с выбором или подключением, напишите в /support.",
}

type winbackOptions struct {
	enabled           bool
	days              []int
	attributionWindow time.Duration
	texts             []string
}

func winbackOptionsFromEnv() (winbackOptions, error) {
	options := winbackOptions{enabled: true, days: []int{3, 7, 14}, attributionWindow: 72 * time.Hour}
	if raw, ok := os.LookupEnv(winbackEnabledEnv); ok && strings.TrimSpace(raw) != "" {
		enabled, err := parseWinbackBool(raw)
		if err != nil {
			return options, fmt.Errorf("%s: %w", winbackEnabledEnv, err)
		}
		options.enabled = enabled
	}
	if !options.enabled {
		return options, nil
	}
	if raw, ok := os.LookupEnv(winbackDaysEnv); ok {
		days, err := parseWinbackDays(raw)
		if err != nil {
			return options, fmt.Errorf("%s: %w", winbackDaysEnv, err)
		}
		options.days = days
	}
	if raw, ok := os.LookupEnv(winbackAttributionEnv); ok && strings.TrimSpace(raw) != "" {
		days, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil || days <= 0 {
			return options, fmt.Errorf("%s: ожидалось целое число дней больше нуля", winbackAttributionEnv)
		}
		options.attributionWindow = time.Duration(days) * 24 * time.Hour
	}
	options.texts = make([]string, len(options.days))
	for i := range options.days {
		name := fmt.Sprintf("WINBACK_STEP_%d_TEXT", i+1)
		if raw, ok := os.LookupEnv(name); ok {
			if strings.TrimSpace(raw) == "" {
				return options, fmt.Errorf("%s: текст не должен быть пустым", name)
			}
			options.texts[i] = raw
			continue
		}
		if i < len(defaultWinbackTexts) {
			options.texts[i] = defaultWinbackTexts[i]
		} else {
			options.texts[i] = "💙 <b>Можно вернуться к подписке</b>\n\nДоступные тарифы — в /buy. Настройки подключения сохранятся."
		}
	}
	return options, nil
}

func parseWinbackBool(raw string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true, nil
	case "0", "false", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf("ожидалось true/false, получено %q", raw)
	}
}

func parseWinbackDays(raw string) ([]int, error) {
	parts := strings.Split(raw, ",")
	if len(parts) == 0 {
		return nil, fmt.Errorf("задайте хотя бы один день")
	}
	days := make([]int, 0, len(parts))
	previous := 0
	for _, part := range parts {
		day, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || day <= 0 {
			return nil, fmt.Errorf("ожидались положительные целые дни через запятую")
		}
		if day <= previous {
			return nil, fmt.Errorf("дни должны строго возрастать")
		}
		days = append(days, day)
		previous = day
	}
	return days, nil
}

func winbackReminders(ctx context.Context, db *storage.DB, sender Sender) error {
	options, err := winbackOptionsFromEnv()
	if err != nil {
		return err
	}
	return runWinbackReminders(ctx, db, sender, time.Now().UTC(), options)
}

func runWinbackReminders(ctx context.Context, db *storage.DB, sender Sender, now time.Time, options winbackOptions) error {
	if !options.enabled {
		return nil
	}
	candidates, err := db.WinbackCandidates(ctx, options.days, now, 100)
	if err != nil {
		return err
	}
	for _, candidate := range candidates {
		preferences, err := db.NotificationSettingsFor(ctx, candidate.TelegramID)
		if err != nil {
			return err
		}
		if !preferences.Activity {
			continue
		}
		if agreement, err := db.LatestRecurringForSubject(ctx, candidate.SubjectID); err == nil && agreement.Enabled {
			continue
		} else if err != nil && err != storage.ErrNotFound {
			return err
		}
		claim, err := db.ClaimWinbackTouch(ctx, candidate)
		if err != nil {
			return err
		}
		if claim == "" {
			continue
		}
		text := options.texts[candidate.Step-1]
		sendErr := sender.SendText(ctx, candidate.TelegramID, text)
		if err := db.FinishWinbackTouch(ctx, claim, sendErr == nil); err != nil {
			return err
		}
		if sendErr != nil {
			slog.Warn("winback-касание не доставлено", "telegram_id", candidate.TelegramID, "step", candidate.Step, "err", sendErr)
		}
	}
	return db.AttributeWinbackReturns(ctx, now, options.attributionWindow)
}
