package storage

import "context"

// SalesFunnelStats — число уникальных клиентов на этапах продажи подписки.
// Это срез событий за период, а не когорта: клиенты соседних этапов могут
// не совпадать. Нулевой days означает всю историю.
type SalesFunnelStats struct {
	Registered int64
	Viewed     int64
	Ordered    int64
	Paid       int64
	Renewed    int64
}

// SalesFunnel собирает воронку только из уже существующих таблиц.
//
// Просмотр подписки берётся из customer_journey и покрывает лишь клиенты,
// для которых этот шаг реально записан. Повторная оплата — вторая и далее
// платная подписка клиента за всю историю, попавшая оплатой в выбранный период.
func (db *DB) SalesFunnel(ctx context.Context, days int) (stats SalesFunnelStats, err error) {
	err = db.Pool.QueryRow(ctx, `WITH order_owners AS (
	 SELECT o.id,o.created_at,COALESCE(o.paid_at,o.created_at) AS paid_at,
	        o.status,o.amount,o.provider,
	        COALESCE(o.account_id,(
	          SELECT a.id FROM accounts a
	          WHERE a.telegram_id=o.telegram_id AND a.merged_into IS NULL LIMIT 1
	        )) AS owner
	 FROM orders o
	 WHERE o.kind='subscription' AND o.provider<>'trial'
	), paid_history AS (
	 SELECT id,paid_at,owner FROM order_owners
	 WHERE status IN ('paid','provisioned') AND amount>0 AND owner IS NOT NULL
	), numbered_payments AS (
	 SELECT owner,paid_at,
	        row_number() OVER(PARTITION BY owner ORDER BY paid_at,id) AS payment_number
	 FROM paid_history
	)
	SELECT
	 (SELECT count(*) FROM accounts
	  WHERE merged_into IS NULL
	    AND ($1::int=0 OR created_at>=now()-make_interval(days=>$1))),
	 (SELECT count(DISTINCT subject_id) FROM customer_journey
	  WHERE step='subscription_viewed'
	    AND ($1::int=0 OR day>=(now()-make_interval(days=>$1))::date)),
	 (SELECT count(DISTINCT owner) FROM order_owners
	  WHERE owner IS NOT NULL
	    AND ($1::int=0 OR created_at>=now()-make_interval(days=>$1))),
	 (SELECT count(DISTINCT owner) FROM paid_history
	  WHERE $1::int=0 OR paid_at>=now()-make_interval(days=>$1)),
	 (SELECT count(DISTINCT owner) FROM numbered_payments
	  WHERE payment_number>1
	    AND ($1::int=0 OR paid_at>=now()-make_interval(days=>$1)))`, days).Scan(
		&stats.Registered, &stats.Viewed, &stats.Ordered, &stats.Paid, &stats.Renewed)
	return stats, err
}
