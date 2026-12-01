package payments

import (
	"context"
	"encoding/json"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/domain"
	"github.com/toonbr1me/vivid-go-bot/internal/remnawave"
	"github.com/toonbr1me/vivid-go-bot/internal/storage"
)

// creditPartner начисляет партнёру программы вознаграждение за заказ.
//
// Правила задаёт промокод партнёра: процент от тарифа или фиксированная
// сумма, необязательно — только за первую покупку клиента. Начисление
// привязано к заказу, поэтому повторный вебхук не задваивает его.
func (s *Service) creditPartner(ctx context.Context, journal *storage.Journal, order domain.Order, buyer domain.Subject) error {
	if order.PartnerID == nil || *order.PartnerID == 0 {
		return nil
	}
	unlock, err := s.db.LockSubject(ctx, buyer.ID)
	if err != nil {
		return err
	}
	defer unlock()
	_, err = journal.Once(ctx, "partner_credit", func(ctx context.Context, tx storage.Tx) (any, error) {
		partnerID := *order.PartnerID
		rewardType := deref(order.RewardType)
		rewardValue := order.RewardValue
		scope := deref(order.RewardScope)

		if scope == domain.RewardScopeFirst {
			count, err := tx.PartnerRewardCount(ctx, partnerID, buyer.ID)
			if err != nil {
				return nil, err
			}
			if count > 0 {
				return false, nil
			}
		}
		amount := domain.PartnerRewardAmount(rewardType, rewardValue, order.Amount, order.RenewalAmount)
		if amount <= 0 {
			return false, nil
		}
		partner, err := tx.GetPartner(ctx, partnerID)
		if err != nil {
			return nil, err
		}
		if partner == nil {
			return false, nil
		}
		if _, err := tx.CreditPartnerReward(ctx, partnerID, order.OrderID,
			&buyer.ID, amount, partner.SubjectID); err != nil {
			return nil, err
		}
		return true, nil
	})
	return err
}

// referralReward — что получил пригласивший.
type referralReward struct {
	given      bool
	referrerID *int64
	days       int
	balance    domain.Money
}

// referralTarget — замороженная реферальная награда.
type referralTarget struct {
	SubjectID  int64        `json:"subject_id"`
	TelegramID *int64       `json:"telegram_id"`
	Days       int          `json:"days"`
	Amount     domain.Money `json:"amount"`
	UserID     int64        `json:"user_id"`
	ExpireAt   *time.Time   `json:"expire_at"`
}

// rewardReferrer начисляет вознаграждение за покупку приглашённого.
//
// Дни получает панель пригласившего, а если у него ещё нет подписки — копилка
// отложенных дней. Деньги идут на баланс только при выбранном режиме: два
// вознаграждения сразу человек не выбирал.
//
// Сумма и абсолютный срок считаются один раз и лежат в журнале: повтор
// выдачи не продлит пригласившего второй раз и не начислит награду дважды.
func (s *Service) rewardReferrer(
	ctx context.Context, journal *storage.Journal, order domain.Order, buyer domain.Subject,
) (referralReward, error) {
	reward := referralReward{}
	ref, err := s.db.ReferralByReferred(ctx, buyer.ID)
	if err != nil {
		return reward, err
	}
	if ref != nil && ref.ReferrerSubjectID != 0 {
		unlock, err := s.db.LockSubject(ctx, ref.ReferrerSubjectID)
		if err != nil {
			return reward, err
		}
		defer unlock()
	}
	raw, err := journal.Once(ctx, "referral_target", func(ctx context.Context, tx storage.Tx) (any, error) {
		ref, err := tx.ReferralByReferred(ctx, buyer.ID)
		if err != nil {
			return nil, err
		}
		if ref == nil || ref.ReferrerSubjectID == 0 {
			return nil, nil
		}
		referrer, err := tx.SubjectByID(ctx, ref.ReferrerSubjectID)
		if err != nil {
			return nil, err
		}
		mode, err := tx.ReferralMode(ctx, referrer.ID)
		if err != nil {
			return nil, err
		}
		if mode == "" {
			mode = s.cfg.Current().ReferralMode
		}
		target := referralTarget{SubjectID: referrer.ID, TelegramID: referrer.TelegramID}
		if mode == "days" || mode == "both" {
			switch ref.RewardCount {
			case 0:
				target.Days = 7
			case 1:
				target.Days = 3
			}
		}
		if (mode == "balance" || mode == "both") && s.cfg.Current().RefBalancePercent > 0 {
			base := order.Amount - order.RenewalAmount
			if base > 0 {
				target.Amount = domain.Money(int64(base) * int64(s.cfg.Current().RefBalancePercent) / 100)
			}
		}
		if target.Days > 0 && referrer.TelegramID != nil {
			users, err := s.findPanelUsers(ctx, referrer.TelegramID, "")
			if err == nil {
				if user := remnawave.PickUser(users); user != nil {
					target.UserID = user.ID
					base := user.ExpireAt.Time
					reserved, err := tx.ReservedExpiry(ctx, referrer)
					if err != nil {
						return nil, err
					}
					if reserved.After(base) {
						base = reserved
					}
					expire := extendExpireAt(base, target.Days)
					target.ExpireAt = &expire
				}
			}
		}
		return target, nil
	})
	if err != nil {
		return reward, err
	}
	var target referralTarget
	if err := json.Unmarshal(raw, &target); err != nil {
		return reward, err
	}
	if target.SubjectID == 0 {
		if order.ReferrerID != nil {
			reward.referrerID = order.ReferrerID
		}
		return reward, nil
	}
	reward.referrerID = target.TelegramID
	reward.days = target.Days
	done, err := journal.Completed(ctx, "referral_credit")
	if err != nil {
		return reward, err
	}
	if done {
		reward.balance = target.Amount
		reward.given = target.Days > 0 || target.Amount > 0
		return reward, nil
	}

	// Панель пригласившего: абсолютный срок, повтор ничего не меняет.
	if target.Days > 0 && target.UserID != 0 && target.ExpireAt != nil && s.panelReady() {
		users, err := s.findPanelUsers(ctx, target.TelegramID, "")
		if err == nil {
			if user := remnawave.PickUser(users); user != nil && user.ID == target.UserID {
				final := *target.ExpireAt
				if user.ExpireAt.Time.After(final) {
					final = user.ExpireAt.Time
				}
				if _, err := s.panel.UpdateExpireAt(ctx, target.UserID, final,
					s.paidProfile().InternalSquadUUIDs); err == nil {
					reward.given = true
				}
			}
		}
	}

	// Начисление в базе — один раз на заказ.
	if _, err := journal.Once(ctx, "referral_credit", func(ctx context.Context, tx storage.Tx) (any, error) {
		if target.Days > 0 {
			if !reward.given {
				// Панель не ответила — дни копятся и уйдут при первой
				// покупке пригласившего.
				if err := tx.AddPendingBonus(ctx, target.SubjectID, target.Days); err != nil {
					return nil, err
				}
			}
			if err := tx.IncrementReferralReward(ctx, buyer.ID); err != nil {
				return nil, err
			}
		}
		if target.Amount > 0 {
			if _, err := tx.AddBalance(ctx, target.SubjectID, target.Amount); err != nil {
				return nil, err
			}
		}
		return true, nil
	}); err != nil {
		return reward, err
	}
	if target.Days > 0 {
		reward.given = true
	}
	if target.Amount > 0 {
		reward.balance = target.Amount
		reward.given = true
	}
	return reward, nil
}
