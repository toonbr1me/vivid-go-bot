-- Саморегистрация партнёра по ссылке. Владелец выдаёт ссылку с зафиксированными
-- условиями (процент партнёра, скидка его клиентам), а приглашённый сам вводит
-- свои данные: по ним создаются карточка партнёра и его промокод.
CREATE TABLE IF NOT EXISTS partner_signup_invites (
    token TEXT PRIMARY KEY,
    reward_type TEXT NOT NULL DEFAULT 'percent',
    reward_value NUMERIC(12,2) NOT NULL DEFAULT 0,
    reward_scope TEXT NOT NULL DEFAULT 'all',
    discount_percent INT NOT NULL DEFAULT 0 CHECK (discount_percent >= 0 AND discount_percent <= 100),
    note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    partner_id BIGINT REFERENCES partners(id)
);
CREATE INDEX IF NOT EXISTS partner_signup_invites_partner_idx ON partner_signup_invites (partner_id);
