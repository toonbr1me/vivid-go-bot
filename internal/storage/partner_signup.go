package storage

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/toonbr1me/vivid-go-bot/internal/domain"
)

// ErrPartnerExists — у аккаунта уже есть партнёрство: второе не заводим.
var ErrPartnerExists = errors.New("аккаунт уже привязан к партнёрству")

// CreatePartnerSignupInvite выдаёт ссылку саморегистрации партнёра с
// зафиксированными условиями награды. Возвращает токен ссылки.
func (db *DB) CreatePartnerSignupInvite(
	ctx context.Context, rewardType string, rewardValue domain.Money,
	rewardScope string, discountPercent int, note string, ttl time.Duration,
) (string, error) {
	if rewardScope == "" {
		rewardScope = domain.RewardScopeAll
	}
	token := randomHex(8)
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO partner_signup_invites
			(token, reward_type, reward_value, reward_scope, discount_percent, note, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		token, rewardType, moneyArg(rewardValue), rewardScope, discountPercent, note,
		time.Now().Add(ttl))
	return token, err
}

// PartnerSignupInviteByToken читает действующее приглашение; nil — его нет,
// оно истекло или уже использовано.
func (db *DB) PartnerSignupInviteByToken(ctx context.Context, token string) (*domain.PartnerSignupInvite, error) {
	row := db.Pool.QueryRow(ctx, `
		SELECT token, reward_type, round(reward_value * 100)::bigint, reward_scope,
		       discount_percent, note, created_at, expires_at, used_at, partner_id
		FROM partner_signup_invites
		WHERE token = $1 AND used_at IS NULL AND expires_at > now()`, token)
	invite, err := scanSignupInvite(row)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &invite, nil
}

// ClaimPartnerSignupInvite гасит приглашение: создаёт партнёра с данными,
// которые ввёл сам приглашённый, и его промокод с условиями из приглашения.
// Возвращает партнёра и итоговый промокод.
//
// Всё происходит в одной транзакции: либо партнёр появился целиком, либо
// ссылка остаётся действующей и человек может повторить попытку.
func (db *DB) ClaimPartnerSignupInvite(
	ctx context.Context, token string, subjectID int64,
	name, contact, payout, wantCode string,
) (*domain.Partner, string, error) {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, "", err
	}
	defer tx.Rollback(ctx)

	var invite domain.PartnerSignupInvite
	var rewardValue int64
	err = tx.QueryRow(ctx, `
		SELECT reward_type, round(reward_value * 100)::bigint, reward_scope,
		       discount_percent, used_at, expires_at
		FROM partner_signup_invites WHERE token = $1 FOR UPDATE`, token).Scan(
		&invite.RewardType, &rewardValue, &invite.RewardScope,
		&invite.DiscountPercent, &invite.UsedAt, &invite.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}
	invite.RewardValue = domain.Money(rewardValue)
	if invite.UsedAt != nil || !invite.ExpiresAt.After(time.Now()) {
		return nil, "", ErrNotFound
	}

	// Один аккаунт — одно партнёрство: повторная регистрация по новой ссылке
	// не должна плодить карточки и коды.
	var existing int64
	err = tx.QueryRow(ctx, `SELECT id FROM partners WHERE subject_id = $1`, subjectID).Scan(&existing)
	if err == nil {
		return nil, "", ErrPartnerExists
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, "", err
	}

	row := tx.QueryRow(ctx, `
		INSERT INTO partners (subject_id, name, contact, payout_details, status)
		VALUES ($1, $2, $3, $4, 'active')
		RETURNING id, subject_id, name, contact, status, payout_details, notes, created_at`,
		subjectID, name, contact, payout)
	partner, err := scanPartner(row)
	if err != nil {
		return nil, "", err
	}

	code, err := partnerPromoCode(ctx, tx, wantCode)
	if err != nil {
		return nil, "", err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO promocodes (code, discount_percent, is_active, partner_id,
		                        reward_type, reward_value, reward_scope)
		VALUES ($1, $2, TRUE, $3, $4, $5, $6)`,
		code, invite.DiscountPercent, partner.ID, invite.RewardType,
		moneyArg(invite.RewardValue), invite.RewardScope); err != nil {
		return nil, "", err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE partner_signup_invites SET used_at = now(), partner_id = $2
		WHERE token = $1`, token, partner.ID); err != nil {
		return nil, "", err
	}
	return &partner, code, tx.Commit(ctx)
}

// partnerPromoCode подбирает промокод для нового партнёра: желаемый, если он
// свободен, иначе сгенерированный. Код обязан быть уникальным, иначе клиенты
// попадут не к тому партнёру.
func partnerPromoCode(ctx context.Context, tx pgx.Tx, wantCode string) (string, error) {
	free := func(code string) (bool, error) {
		var taken bool
		err := tx.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM promocodes WHERE code = $1)`, code).Scan(&taken)
		return !taken, err
	}
	if code, valid := domain.NormalizePromoCode(wantCode); valid {
		ok, err := free(code)
		if err != nil {
			return "", err
		}
		if ok {
			return code, nil
		}
	}
	for range 20 {
		code := "REF" + strings.ToUpper(randomHex(3))
		ok, err := free(code)
		if err != nil {
			return "", err
		}
		if ok {
			return code, nil
		}
	}
	return "", errors.New("не удалось подобрать свободный промокод")
}

func scanSignupInvite(row pgx.Row) (domain.PartnerSignupInvite, error) {
	var invite domain.PartnerSignupInvite
	var rewardValue int64
	err := row.Scan(&invite.Token, &invite.RewardType, &rewardValue, &invite.RewardScope,
		&invite.DiscountPercent, &invite.Note, &invite.CreatedAt, &invite.ExpiresAt,
		&invite.UsedAt, &invite.PartnerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.PartnerSignupInvite{}, ErrNotFound
	}
	invite.RewardValue = domain.Money(rewardValue)
	return invite, err
}
