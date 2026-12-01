package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"
)

// WinbackCandidate — следующий due-шаг цепочки для одного клиента.
type WinbackCandidate struct {
	SubjectID  int64
	TelegramID int64
	OrderID    string
	ExpiredAt  time.Time
	Step       int
}

// WinbackStepStats — количество доставленных касаний и атрибутированных возвратов.
type WinbackStepStats struct {
	Step     int
	Sent     int
	Returned int
}

// WinbackCandidates возвращает не более одного следующего шага на клиента.
// Первый шаг привязан к истечению подписки. Следующие отсчитываются от фактически
// доставленного предыдущего, чтобы после долгого простоя не отправить всю серию сразу.
func (db *DB) WinbackCandidates(ctx context.Context, days []int, now time.Time, limit int) ([]WinbackCandidate, error) {
	if len(days) == 0 || limit <= 0 {
		return nil, nil
	}
	rows, err := db.Pool.Query(ctx, `
		WITH latest AS (
			SELECT DISTINCT ON (a.id)
				a.id AS subject_id, a.telegram_id, o.order_id, o.expire_at
			FROM accounts a
			JOIN orders o ON (o.account_id = a.id OR (o.account_id IS NULL AND o.telegram_id = a.telegram_id))
			WHERE a.telegram_id IS NOT NULL AND a.merged_into IS NULL
			  AND o.kind = 'subscription' AND o.status = 'provisioned'
			  AND o.expire_at IS NOT NULL AND o.expire_at <= $2
			ORDER BY a.id, o.expire_at DESC, o.created_at DESC
		), eligible AS (
			SELECT l.* FROM latest l
			WHERE NOT EXISTS (
				SELECT 1 FROM orders renewed
				WHERE (renewed.account_id = l.subject_id OR renewed.telegram_id = l.telegram_id)
				  AND renewed.order_id <> l.order_id
				  AND renewed.kind = 'subscription'
				  AND renewed.status IN ('paid', 'provisioned')
				  AND COALESCE(renewed.paid_at, renewed.provisioned_at, renewed.created_at) > l.expire_at
			)
		), due AS (
			SELECT e.subject_id, e.telegram_id, e.order_id, e.expire_at, s.ord::int AS step
			FROM eligible e
			CROSS JOIN unnest($1::int[]) WITH ORDINALITY AS s(days, ord)
			LEFT JOIN winback_touches previous
			  ON previous.subject_id = e.subject_id AND previous.expired_at = e.expire_at
			 AND previous.step = s.ord - 1 AND previous.status = 'sent'
			WHERE (
				(s.ord = 1 AND e.expire_at + make_interval(days => s.days) <= $2)
				OR (s.ord > 1 AND previous.id IS NOT NULL
					AND previous.sent_at + make_interval(days => s.days - $1[(s.ord - 1)::int]) <= $2)
			)
			AND NOT EXISTS (
				SELECT 1 FROM winback_touches existing
				WHERE existing.subject_id = e.subject_id AND existing.expired_at = e.expire_at
				  AND existing.step = s.ord
				  AND (existing.status = 'sent' OR COALESCE(existing.lease_until, '-infinity') > now())
			)
		), next_step AS (
			SELECT d.*, row_number() OVER (PARTITION BY d.subject_id ORDER BY d.step) AS position
			FROM due d
		)
		SELECT subject_id, telegram_id, order_id, expire_at, step
		FROM next_step WHERE position = 1
		ORDER BY subject_id LIMIT $3`, days, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WinbackCandidate
	for rows.Next() {
		var candidate WinbackCandidate
		if err := rows.Scan(&candidate.SubjectID, &candidate.TelegramID, &candidate.OrderID, &candidate.ExpiredAt, &candidate.Step); err != nil {
			return nil, err
		}
		out = append(out, candidate)
	}
	return out, rows.Err()
}

// ClaimWinbackTouch резервирует касание. Повторная проверка заказов закрывает
// гонку с оплатой, которая могла произойти после выборки кандидатов.
func (db *DB) ClaimWinbackTouch(ctx context.Context, candidate WinbackCandidate) (string, error) {
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		return "", err
	}
	claim := hex.EncodeToString(token[:])
	tag, err := db.Pool.Exec(ctx, `
		INSERT INTO winback_touches (
			subject_id, telegram_id, step, expired_at, origin_order_id, status, lease_until, claim
		)
		SELECT $1, $2, $3, $4, $6, 'sending', now() + interval '5 minutes', $5
		WHERE NOT EXISTS (
			SELECT 1 FROM orders renewed
			WHERE (renewed.account_id = $1 OR renewed.telegram_id = $2)
			  AND renewed.order_id <> $6
			  AND renewed.kind = 'subscription' AND renewed.status IN ('paid', 'provisioned')
			  AND (renewed.expire_at > $4
			       OR COALESCE(renewed.paid_at, renewed.provisioned_at, renewed.created_at) > $4)
		)
		ON CONFLICT (subject_id, step, expired_at) DO UPDATE SET
			status = 'sending', lease_until = EXCLUDED.lease_until, claim = EXCLUDED.claim
		WHERE winback_touches.status <> 'sent'
		  AND COALESCE(winback_touches.lease_until, '-infinity') <= now()`,
		candidate.SubjectID, candidate.TelegramID, candidate.Step, candidate.ExpiredAt, claim, candidate.OrderID)
	if err != nil || tag.RowsAffected() == 0 {
		return "", err
	}
	return claim, nil
}

// FinishWinbackTouch фиксирует только реальную доставку. После ошибки запись
// остаётся pending с коротким lease, как и остальные напоминания.
func (db *DB) FinishWinbackTouch(ctx context.Context, claim string, delivered bool) error {
	status := "pending"
	if delivered {
		status = "sent"
	}
	_, err := db.Pool.Exec(ctx, `
		UPDATE winback_touches SET status = $2,
			sent_at = CASE WHEN $2 = 'sent' THEN now() ELSE sent_at END,
			lease_until = now() + interval '1 minute'
		WHERE claim = $1 AND status = 'sending'`, claim, status)
	return err
}

// AttributeWinbackReturns приписывает продление последнему доставленному
// касанию перед оплатой в пределах окна. Одно продление не засчитывается дважды.
func (db *DB) AttributeWinbackReturns(ctx context.Context, now time.Time, window time.Duration) error {
	seconds := window.Seconds()
	if seconds <= 0 {
		return nil
	}
	_, err := db.Pool.Exec(ctx, `
		WITH attributed AS (
			SELECT t.id, renewal.order_id, renewal.event_at
			FROM winback_touches t
			JOIN LATERAL (
				SELECT o.order_id, o.id,
					COALESCE(o.paid_at, o.provisioned_at, o.created_at) AS event_at
				FROM orders o
				WHERE (o.account_id = t.subject_id OR o.telegram_id = t.telegram_id)
				  AND (t.origin_order_id IS NULL OR o.order_id <> t.origin_order_id)
				  AND o.kind = 'subscription' AND o.status IN ('paid', 'provisioned')
				  AND COALESCE(o.paid_at, o.provisioned_at, o.created_at) >= t.sent_at
				  AND COALESCE(o.paid_at, o.provisioned_at, o.created_at) <= LEAST($1, t.sent_at + make_interval(secs => $2))
				ORDER BY event_at, o.id LIMIT 1
			) renewal ON true
			WHERE t.status = 'sent' AND t.returned_at IS NULL
			  AND NOT EXISTS (
				SELECT 1 FROM winback_touches completed
				WHERE completed.subject_id = t.subject_id AND completed.expired_at = t.expired_at
				  AND completed.returned_at IS NOT NULL
			  )
			  AND NOT EXISTS (
				SELECT 1 FROM winback_touches later
				WHERE later.subject_id = t.subject_id AND later.expired_at = t.expired_at
				  AND later.status = 'sent' AND later.sent_at > t.sent_at
				  AND later.sent_at <= renewal.event_at
				  AND renewal.event_at <= later.sent_at + make_interval(secs => $2)
			  )
			ORDER BY t.id
		)
		UPDATE winback_touches target
		SET returned_at = attributed.event_at, return_order_id = attributed.order_id
		FROM attributed WHERE target.id = attributed.id`, now, seconds)
	return err
}

// WinbackStats агрегирует эффективность по номеру шага цепочки.
func (db *DB) WinbackStats(ctx context.Context) ([]WinbackStepStats, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT step, count(*) AS sent, count(returned_at) AS returned
		FROM winback_touches WHERE status = 'sent'
		GROUP BY step ORDER BY step`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WinbackStepStats
	for rows.Next() {
		var stat WinbackStepStats
		if err := rows.Scan(&stat.Step, &stat.Sent, &stat.Returned); err != nil {
			return nil, err
		}
		out = append(out, stat)
	}
	return out, rows.Err()
}
