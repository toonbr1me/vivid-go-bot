package storage

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/toonbr1me/vivid-go-bot/internal/domain"
)

// CreatePartner заводит партнёра программы.
func (db *DB) CreatePartner(ctx context.Context, name, contact, payoutDetails, notes string) (domain.Partner, error) {
	row := db.Pool.QueryRow(ctx, `
		INSERT INTO partners (name, contact, payout_details, notes, status)
		VALUES ($1, $2, $3, $4, 'active')
		RETURNING id, subject_id, name, contact, status, payout_details, notes, created_at`,
		name, contact, payoutDetails, notes)
	return scanPartner(row)
}

// GetPartner читает партнёра; nil — его нет.
func (db *DB) GetPartner(ctx context.Context, partnerID int64) (*domain.Partner, error) {
	return getPartner(ctx, db.Pool, partnerID)
}

func getPartner(ctx context.Context, q Querier, partnerID int64) (*domain.Partner, error) {
	row := q.QueryRow(ctx, `
		SELECT id, subject_id, name, contact, status, payout_details, notes, created_at
		FROM partners WHERE id = $1`, partnerID)
	partner, err := scanPartner(row)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &partner, nil
}

// GetPartnerBySubject ищет партнёра по привязанному аккаунту.
func (db *DB) GetPartnerBySubject(ctx context.Context, subjectID int64) (*domain.Partner, error) {
	row := db.Pool.QueryRow(ctx, `
		SELECT id, subject_id, name, contact, status, payout_details, notes, created_at
		FROM partners WHERE subject_id = $1`, subjectID)
	partner, err := scanPartner(row)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &partner, nil
}

// ListPartners читает список с сводками: сколько кодов, клиентов и начислено.
func (db *DB) ListPartners(ctx context.Context) ([]domain.PartnerSummary, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT p.id, p.subject_id, p.name, p.contact, p.status, p.payout_details,
		       p.notes, p.created_at,
		       (SELECT count(*) FROM promocodes c WHERE c.partner_id = p.id),
		       (SELECT count(*) FROM partner_attributions a WHERE a.partner_id = p.id),
		       COALESCE((SELECT sum(r.amount) FROM partner_rewards r
		                 WHERE r.partner_id = p.id AND r.status <> 'cancelled'), 0),
		       COALESCE((SELECT sum(r.amount) FROM partner_rewards r
		                 WHERE r.partner_id = p.id AND r.status = 'accrued'), 0)
		FROM partners p ORDER BY p.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.PartnerSummary
	for rows.Next() {
		var item domain.PartnerSummary
		var rewarded, accrued int64
		if err := rows.Scan(&item.ID, &item.SubjectID, &item.Name, &item.Contact,
			&item.Status, &item.PayoutDetails, &item.Notes, &item.CreatedAt,
			&item.CodesCount, &item.ClientsCount, &rewarded, &accrued); err != nil {
			return nil, err
		}
		item.Rewarded = domain.Money(rewarded)
		item.Accrued = domain.Money(accrued)
		out = append(out, item)
	}
	return out, rows.Err()
}

// UpdatePartner меняет карточку партнёра. Пустые поля не трогаем.
func (db *DB) UpdatePartner(ctx context.Context, partnerID int64, name, contact, payoutDetails, notes, status string) (*domain.Partner, error) {
	row := db.Pool.QueryRow(ctx, `
		UPDATE partners SET
			name = COALESCE(NULLIF($2, ''), name),
			contact = COALESCE(NULLIF($3, ''), contact),
			payout_details = COALESCE(NULLIF($4, ''), payout_details),
			notes = COALESCE(NULLIF($5, ''), notes),
			status = COALESCE(NULLIF($6, ''), status)
		WHERE id = $1
		RETURNING id, subject_id, name, contact, status, payout_details, notes, created_at`,
		partnerID, name, contact, payoutDetails, notes, status)
	partner, err := scanPartner(row)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &partner, nil
}

// LinkPartnerSubject привязывает аккаунт к партнёрству.
//
// Накопленное до привязки сразу уходит на баланс: партнёр не должен терять
// деньги, которые пришли, пока кабинета ещё не было.
func (db *DB) LinkPartnerSubject(ctx context.Context, partnerID, subjectID int64) (*domain.Partner, error) {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	partner, err := linkPartnerSubject(ctx, tx, partnerID, subjectID)
	if err != nil {
		return nil, err
	}
	return partner, tx.Commit(ctx)
}

func linkPartnerSubject(ctx context.Context, tx pgx.Tx, partnerID, subjectID int64) (*domain.Partner, error) {
	// Привязка делается один раз: UPDATE без WHERE subject_id IS NULL
	// ничего не меняет, если аккаунт уже привязан.
	tag, err := tx.Exec(ctx, `
		UPDATE partners SET subject_id = $2
		WHERE id = $1 AND subject_id IS NULL`, partnerID, subjectID)
	if err != nil {
		return nil, err
	}
	linked := tag.RowsAffected() > 0
	if !linked {
		// Уже привязан: возвращаем как есть, ничего не пересчитываем.
		row := tx.QueryRow(ctx, `
			SELECT id, subject_id, name, contact, status, payout_details, notes, created_at
			FROM partners WHERE id = $1`, partnerID)
		partner, err := scanPartner(row)
		if err != nil {
			return nil, err
		}
		if partner.SubjectID == nil || *partner.SubjectID != subjectID {
			return nil, errors.New("партнёр уже привязан к другому аккаунту")
		}
		return &partner, nil
	}

	var total int64
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(round(sum(amount) * 100)::bigint, 0) FROM partner_rewards
		WHERE partner_id = $1 AND status = 'accrued'`, partnerID).Scan(&total); err != nil {
		return nil, err
	}
	if total > 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO user_balance (subject_id, balance)
			VALUES ($1, $2)
			ON CONFLICT (subject_id) DO UPDATE
			   SET balance = user_balance.balance + EXCLUDED.balance`,
			subjectID, domain.Money(total).String()); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE partner_rewards SET status = 'credited'
			WHERE partner_id = $1 AND status = 'accrued'`, partnerID); err != nil {
			return nil, err
		}
	}
	row := tx.QueryRow(ctx, `
		SELECT id, subject_id, name, contact, status, payout_details, notes, created_at
		FROM partners WHERE id = $1`, partnerID)
	partner, err := scanPartner(row)
	if err != nil {
		return nil, err
	}
	return &partner, nil
}

// PartnerInvite reads an invitation without consuming it.
func (db *DB) PartnerInvite(ctx context.Context, code string) (*domain.Partner, error) {
	row := db.Pool.QueryRow(ctx, `SELECT p.id, p.subject_id, p.name, p.contact, p.status,
		p.payout_details, p.notes, p.created_at FROM partners p
		JOIN partner_invite_codes c ON c.partner_id=p.id
		WHERE c.code=$1 AND c.expires_at>now() AND c.used_at IS NULL`, code)
	partner, err := scanPartner(row)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	return &partner, err
}

// ClaimPartnerInvite consumes and links in one transaction. Failed links leave
// the invitation usable. A repeat by its linked account is idempotent.
func (db *DB) ClaimPartnerInvite(ctx context.Context, code string, subjectID int64) (*domain.Partner, error) {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	var partnerID int64
	var used *time.Time
	err = tx.QueryRow(ctx, `SELECT partner_id, used_at FROM partner_invite_codes
		WHERE code=$1 AND expires_at>now() FOR UPDATE`, code).Scan(&partnerID, &used)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if used != nil {
		var same bool
		if err := tx.QueryRow(ctx, `SELECT subject_id=$2 FROM partners WHERE id=$1`, partnerID, subjectID).Scan(&same); err != nil {
			return nil, err
		}
		if !same {
			return nil, ErrNotFound
		}
	}
	partner, err := linkPartnerSubject(ctx, tx, partnerID, subjectID)
	if err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, `UPDATE partner_invite_codes SET used_at=COALESCE(used_at,now()) WHERE code=$1`, code); err != nil {
		return nil, err
	}
	return partner, tx.Commit(ctx)
}

type PartnerRewardTotals struct{ Accrued, Credited, Cancelled domain.Money }

func (db *DB) PartnerRewardTotals(ctx context.Context, partnerID int64) (PartnerRewardTotals, error) {
	var totals PartnerRewardTotals
	err := db.Pool.QueryRow(ctx, `SELECT
		COALESCE(round(sum(amount) FILTER (WHERE status='accrued')*100)::bigint,0),
		COALESCE(round(sum(amount) FILTER (WHERE status='credited')*100)::bigint,0),
		COALESCE(round(sum(amount) FILTER (WHERE status='cancelled')*100)::bigint,0)
		FROM partner_rewards WHERE partner_id=$1`, partnerID).Scan(&totals.Accrued, &totals.Credited, &totals.Cancelled)
	return totals, err
}

// PartnerCabinetStats — сводка кабинета из существующих таблиц. Отменённые
// начисления не входят в общую сумму и сумму за 30 дней. Баланс общий для
// аккаунта, а ожидающие заявки на выплату ещё не списаны с него.
type PartnerCabinetStats struct {
	Clients            int
	PaidClients        int
	Rewarded           domain.Money
	Rewarded30Days     domain.Money
	Accrued            domain.Money
	Balance            domain.Money
	PendingWithdrawals domain.Money
}

func (db *DB) PartnerCabinetStats(ctx context.Context, partnerID int64) (PartnerCabinetStats, error) {
	var stats PartnerCabinetStats
	var rewarded, rewarded30Days, accrued, balance, pending int64
	err := db.Pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM partner_attributions a WHERE a.partner_id = p.id),
			(SELECT count(*) FROM partner_attributions a
			 JOIN accounts client ON client.id = a.subject_id
			 WHERE a.partner_id = p.id AND EXISTS (
				SELECT 1 FROM orders o
				WHERE (o.account_id = a.subject_id
				       OR (o.account_id IS NULL AND o.telegram_id = client.telegram_id))
				  AND o.kind = 'subscription' AND o.provider <> 'trial'
				  AND o.status IN ('paid', 'provisioned') AND o.amount > 0
			 )),
			COALESCE((SELECT round(sum(r.amount) * 100)::bigint FROM partner_rewards r
			          WHERE r.partner_id = p.id AND r.status <> 'cancelled'), 0),
			COALESCE((SELECT round(sum(r.amount) * 100)::bigint FROM partner_rewards r
			          WHERE r.partner_id = p.id AND r.status <> 'cancelled'
			            AND r.created_at >= now() - interval '30 days'), 0),
			COALESCE((SELECT round(sum(r.amount) * 100)::bigint FROM partner_rewards r
			          WHERE r.partner_id = p.id AND r.status = 'accrued'), 0),
			COALESCE((SELECT round(b.balance * 100)::bigint FROM user_balance b
			          WHERE b.subject_id = p.subject_id), 0),
			COALESCE((SELECT round(sum(w.amount) * 100)::bigint FROM withdrawal_requests w
			          WHERE w.subject_id = p.subject_id AND w.status = 'pending'), 0)
		FROM partners p WHERE p.id = $1`, partnerID).Scan(
		&stats.Clients, &stats.PaidClients, &rewarded, &rewarded30Days, &accrued, &balance, &pending)
	stats.Rewarded = domain.Money(rewarded)
	stats.Rewarded30Days = domain.Money(rewarded30Days)
	stats.Accrued = domain.Money(accrued)
	stats.Balance = domain.Money(balance)
	stats.PendingWithdrawals = domain.Money(pending)
	return stats, err
}

// CreatePartnerInviteCode выдаёт код привязки партнёра к кабинету.
func (db *DB) CreatePartnerInviteCode(ctx context.Context, partnerID int64, ttl time.Duration) (string, error) {
	code := randomHex(6)
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO partner_invite_codes (code, partner_id, expires_at)
		VALUES ($1, $2, $3)`, code, partnerID, time.Now().Add(ttl))
	return code, err
}

// ConsumePartnerInviteCode забирает код привязки. nil — кода нет или он истёк.
func (db *DB) ConsumePartnerInviteCode(ctx context.Context, code string) (*int64, error) {
	var partnerID int64
	err := db.Pool.QueryRow(ctx, `
		UPDATE partner_invite_codes SET used_at = now()
		WHERE code = $1 AND used_at IS NULL AND expires_at > now()
		RETURNING partner_id`, code).Scan(&partnerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &partnerID, nil
}

// CreatePartnerAttribution запоминает, от кого пришёл клиент.
//
// ON CONFLICT DO NOTHING: клиент привязан к одному партнёру, и счётчик
// партнёра не должен расти от повторных переходов по ссылке.
func (db *DB) CreatePartnerAttribution(ctx context.Context, subjectID, partnerID int64, code, source string) error {
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO partner_attributions (subject_id, partner_id, code, source)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (subject_id) DO NOTHING`, subjectID, partnerID, nullString(code), source)
	return err
}

// PartnerAttribution читает привязку клиента.
func (db *DB) PartnerAttribution(ctx context.Context, subjectID int64) (*domain.PartnerAttribution, error) {
	var item domain.PartnerAttribution
	err := db.Pool.QueryRow(ctx, `
		SELECT subject_id, partner_id, code, source, created_at
		FROM partner_attributions WHERE subject_id = $1`, subjectID).Scan(
		&item.SubjectID, &item.PartnerID, &item.Code, &item.Source, &item.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// PartnerClientsCount — сколько людей зарегистрировалось по ссылкам партнёра.
func (db *DB) PartnerClientsCount(ctx context.Context, partnerID int64) (int, error) {
	var count int
	err := db.Pool.QueryRow(ctx, `
		SELECT count(*) FROM partner_attributions WHERE partner_id = $1`, partnerID).Scan(&count)
	return count, err
}

// PartnerRewardCount — сколько начислений партнёру по этому клиенту.
func (db *DB) PartnerRewardCount(ctx context.Context, partnerID, subjectID int64) (int, error) {
	return partnerRewardCount(ctx, db.Pool, partnerID, subjectID)
}

func partnerRewardCount(ctx context.Context, q Querier, partnerID, subjectID int64) (int, error) {
	var count int
	err := q.QueryRow(ctx, `
		SELECT count(*) FROM partner_rewards
		WHERE partner_id = $1 AND subject_id = $2 AND status <> 'cancelled'`,
		partnerID, subjectID).Scan(&count)
	return count, err
}

// CreditPartnerReward начисляет партнёру вознаграждение за заказ.
//
// Начисление по заказу может быть только одно: UNIQUE(order_id) и
// ON CONFLICT DO NOTHING не дают задвоить при повторном вебхуке. Если у
// партнёра есть аккаунт, сумма сразу уходит на баланс.
func (db *DB) CreditPartnerReward(
	ctx context.Context, partnerID int64, orderID string, subjectID *int64,
	amount domain.Money, partnerSubjectID *int64,
) (*domain.PartnerReward, error) {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	reward, err := creditPartnerReward(ctx, tx, partnerID, orderID, subjectID, amount, partnerSubjectID)
	if err != nil {
		return nil, err
	}
	return reward, tx.Commit(ctx)
}

func creditPartnerReward(
	ctx context.Context, q Querier, partnerID int64, orderID string, subjectID *int64,
	amount domain.Money, partnerSubjectID *int64,
) (*domain.PartnerReward, error) {
	// Serialize with invitation claims, then use the current linked account.
	// Otherwise a reward arriving between the transfer's SUM and UPDATE could
	// be marked credited without being included in the transferred balance.
	if err := q.QueryRow(ctx, `SELECT subject_id FROM partners WHERE id=$1 FOR UPDATE`, partnerID).Scan(&partnerSubjectID); err != nil {
		return nil, err
	}
	var reward domain.PartnerReward
	err := q.QueryRow(ctx, `
		INSERT INTO partner_rewards (partner_id, order_id, subject_id, amount, status)
		VALUES ($1, $2, $3, $4, 'accrued')
		ON CONFLICT (order_id) DO NOTHING
		RETURNING id, partner_id, order_id, subject_id, round(amount * 100)::bigint, status, created_at`,
		partnerID, orderID, subjectID, amount.String()).Scan(
		&reward.ID, &reward.PartnerID, &reward.OrderID, &reward.SubjectID,
		&reward.Amount, &reward.Status, &reward.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		// Заказ уже оплачен партнёру: повторное начисление не нужно.
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if partnerSubjectID != nil {
		if _, err := q.Exec(ctx, `
			INSERT INTO user_balance (subject_id, balance)
			VALUES ($1, $2)
			ON CONFLICT (subject_id) DO UPDATE
			   SET balance = user_balance.balance + EXCLUDED.balance`,
			*partnerSubjectID, amount.String()); err != nil {
			return nil, err
		}
		if err := q.QueryRow(ctx, `
			UPDATE partner_rewards SET status = 'credited' WHERE id = $1
			RETURNING id, partner_id, order_id, subject_id, round(amount * 100)::bigint, status, created_at`,
			reward.ID).Scan(&reward.ID, &reward.PartnerID, &reward.OrderID, &reward.SubjectID,
			&reward.Amount, &reward.Status, &reward.CreatedAt); err != nil {
			return nil, err
		}
	}
	return &reward, nil
}

// PartnerRewards — начисления партнёра, новые сверху. Промокод берётся из
// заказа; для старых записей без заказа или кода он остаётся пустым.
func (db *DB) PartnerRewards(ctx context.Context, partnerID int64, limit int) ([]domain.PartnerReward, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT r.id, r.partner_id, r.order_id, r.subject_id, o.promo_code,
		       round(r.amount * 100)::bigint, r.status, r.created_at
		FROM partner_rewards r
		LEFT JOIN orders o ON o.order_id = r.order_id
		WHERE r.partner_id = $1
		ORDER BY r.created_at DESC, r.id DESC LIMIT $2`, partnerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.PartnerReward
	for rows.Next() {
		var item domain.PartnerReward
		if err := rows.Scan(&item.ID, &item.PartnerID, &item.OrderID, &item.SubjectID,
			&item.PromoCode, &item.Amount, &item.Status, &item.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// PartnerCodes — промокоды партнёра.
func (db *DB) PartnerCodes(ctx context.Context, partnerID int64) ([]domain.PromoCode, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT `+promoColumns+` FROM promocodes WHERE partner_id = $1 ORDER BY created_at DESC`, partnerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.PromoCode
	for rows.Next() {
		promo, err := scanPromo(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, promo)
	}
	return out, rows.Err()
}

// DeactivatePartnerCodes выключает промокоды партнёра — на паузе партнёр не
// должен приводить людей.
func (db *DB) DeactivatePartnerCodes(ctx context.Context, partnerID int64) (int, error) {
	tag, err := db.Pool.Exec(ctx, `
		UPDATE promocodes SET is_active = FALSE, updated_at = now()
		WHERE partner_id = $1 AND is_active`, partnerID)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

func scanPartner(row pgx.Row) (domain.Partner, error) {
	var partner domain.Partner
	err := row.Scan(&partner.ID, &partner.SubjectID, &partner.Name, &partner.Contact,
		&partner.Status, &partner.PayoutDetails, &partner.Notes, &partner.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Partner{}, ErrNotFound
	}
	return partner, err
}
