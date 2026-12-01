-- Многошаговые winback-касания и атрибуция последующего продления.
CREATE TABLE IF NOT EXISTS winback_touches (
    id BIGSERIAL PRIMARY KEY,
    subject_id BIGINT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    telegram_id BIGINT NOT NULL,
    step INTEGER NOT NULL CHECK (step > 0),
    expired_at TIMESTAMPTZ NOT NULL,
    origin_order_id TEXT,
    status TEXT NOT NULL DEFAULT 'sending',
    lease_until TIMESTAMPTZ,
    claim TEXT,
    sent_at TIMESTAMPTZ,
    returned_at TIMESTAMPTZ,
    return_order_id TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (subject_id, step, expired_at)
);
CREATE INDEX IF NOT EXISTS winback_touches_delivery_idx
    ON winback_touches (status, lease_until);
CREATE INDEX IF NOT EXISTS winback_touches_attribution_idx
    ON winback_touches (subject_id, expired_at, sent_at)
    WHERE status = 'sent';
CREATE INDEX IF NOT EXISTS winback_touches_stats_idx
    ON winback_touches (step, status);

-- Прежнее одиночное сообщение считается первым касанием: обновление не должно
-- повторно писать тем, кто уже получил winback до появления цепочки.
INSERT INTO winback_touches (subject_id, telegram_id, step, expired_at, status, sent_at)
SELECT a.id, r.telegram_id, 1, r.target_at, 'sent', r.sent_at
FROM reminder_log r
JOIN accounts a ON a.telegram_id = r.telegram_id
WHERE r.kind = 'expired_winback' AND r.status = 'sent'
ON CONFLICT (subject_id, step, expired_at) DO NOTHING;
