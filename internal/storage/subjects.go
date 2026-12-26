package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/toonbr1me/vivid-go-bot/internal/domain"
)

// ErrNotFound — строки нет.
var ErrNotFound = errors.New("не найдено")

const subjectColumns = `id, telegram_id, email, name, google_sub, remnawave_username,
	source, ref_code, merged_into, created_at`

func scanSubject(row pgx.Row) (domain.Subject, error) {
	var subject domain.Subject
	err := row.Scan(
		&subject.ID, &subject.TelegramID, &subject.Email, &subject.Name,
		&subject.GoogleSub, &subject.RemnawaveUser, &subject.Source,
		&subject.RefCode, &subject.MergedInto, &subject.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Subject{}, ErrNotFound
	}
	return subject, err
}

// EnsureTelegramSubject возвращает субъекта для Telegram-пользователя,
// создавая его при первом обращении. Субъект — единый владелец подписки,
// заказов и обращений, у веб-аккаунта он тот же самый.
func (db *DB) EnsureTelegramSubject(ctx context.Context, telegramID int64) (domain.Subject, error) {
	row := db.Pool.QueryRow(ctx, `
		INSERT INTO accounts (telegram_id, source, ref_code)
		VALUES ($1, 'telegram', $2)
		ON CONFLICT (telegram_id) DO UPDATE SET telegram_id = EXCLUDED.telegram_id
		RETURNING `+subjectColumns,
		telegramID, newRefCode())
	return scanSubject(row)
}

// SubjectByTelegramID ищет субъекта без создания.
func (db *DB) SubjectByTelegramID(ctx context.Context, telegramID int64) (domain.Subject, error) {
	row := db.Pool.QueryRow(ctx, `SELECT `+subjectColumns+` FROM accounts WHERE telegram_id = $1`, telegramID)
	return scanSubject(row)
}

// SubjectByRefCode ищет пригласившего по реферальному коду.
func (db *DB) SubjectByRefCode(ctx context.Context, code string) (domain.Subject, error) {
	row := db.Pool.QueryRow(ctx, `SELECT `+subjectColumns+` FROM accounts WHERE ref_code = $1`, code)
	return scanSubject(row)
}

// SubjectByID читает субъекта по идентификатору.
func (db *DB) SubjectByID(ctx context.Context, id int64) (domain.Subject, error) {
	return subjectByID(ctx, db.Pool, id)
}

func subjectByID(ctx context.Context, q Querier, id int64) (domain.Subject, error) {
	return subjectByIDWithVisited(ctx, q, id, make(map[int64]bool))
}

func subjectByIDWithVisited(ctx context.Context, q Querier, id int64, visited map[int64]bool) (domain.Subject, error) {
	if visited[id] {
		return domain.Subject{}, errors.New("цикл слияния субъектов: account_id=" + fmt.Sprintf("%d", id))
	}
	visited[id] = true
	row := q.QueryRow(ctx, `SELECT `+subjectColumns+` FROM accounts WHERE id = $1`, id)
	subject, err := scanSubject(row)
	if err != nil {
		return domain.Subject{}, err
	}
	if subject.MergedInto != nil && *subject.MergedInto != id {
		return subjectByIDWithVisited(ctx, q, *subject.MergedInto, visited)
	}
	return subject, nil
}

// SubjectByGoogleSub ищет веб-аккаунт по Google sub, не создавая его.
func (db *DB) SubjectByGoogleSub(ctx context.Context, googleSub string) (domain.Subject, error) {
	row := db.Pool.QueryRow(ctx, `SELECT `+subjectColumns+` FROM accounts WHERE google_sub = $1`, googleSub)
	return scanSubject(row)
}

// UpsertGoogleSubject создаёт или обновляет веб-аккаунт по Google sub.
func (db *DB) UpsertGoogleSubject(ctx context.Context, googleSub, email, name string) (domain.Subject, error) {
	row := db.Pool.QueryRow(ctx, `
		INSERT INTO accounts (google_sub, email, name, source, ref_code, last_login_at)
		VALUES ($1, $2, $3, 'web', $4, now())
		ON CONFLICT (google_sub) DO UPDATE
		   SET email = EXCLUDED.email, name = EXCLUDED.name, last_login_at = now()
		RETURNING `+subjectColumns,
		googleSub, email, name, newRefCode())
	return scanSubject(row)
}

// AttachTelegram привязывает Telegram к веб-аккаунту.
func (db *DB) AttachTelegram(ctx context.Context, subjectID, telegramID int64) error {
	tag, err := db.Pool.Exec(ctx, `
		UPDATE accounts SET telegram_id = $2,
		remnawave_username=COALESCE(NULLIF(remnawave_username,''),'web_'||id)
		WHERE id = $1 AND telegram_id IS NULL`,
		subjectID, telegramID)
	if err == nil && tag.RowsAffected() != 1 {
		return ErrNotFound
	}
	return err
}

// AttachTelegramByCode locks the live invitation and binds it atomically.
func (db *DB) AttachTelegramByCode(ctx context.Context, code string, subjectID, telegramID int64) error {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := claimBinding(ctx, tx, code, subjectID); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `UPDATE accounts SET telegram_id=$2,
		remnawave_username=COALESCE(NULLIF(remnawave_username,''),'web_'||id)
		WHERE id=$1 AND telegram_id IS NULL AND merged_into IS NULL AND google_sub IS NOT NULL`, subjectID, telegramID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrNotFound
	}
	return tx.Commit(ctx)
}

// Lock in issuance order. A failed attachment or review rolls back consumption.
func claimBinding(ctx context.Context, tx pgx.Tx, code string, target int64) error {
	var id int64
	if err := tx.QueryRow(ctx, `SELECT id FROM accounts WHERE id=$1 AND google_sub IS NOT NULL
		AND telegram_id IS NULL AND merged_into IS NULL FOR UPDATE`, target).Scan(&id); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `UPDATE telegram_link_codes SET used_at=clock_timestamp()
		WHERE code=$1 AND code LIKE 'bind-%' AND account_id=$2
		  AND used_at IS NULL AND expires_at>clock_timestamp()`, code, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrNotFound
	}
	return nil
}

// SetRemnawaveUsername запоминает имя подписки в панели.
func (db *DB) SetRemnawaveUsername(ctx context.Context, subjectID int64, username string) error {
	_, err := db.Pool.Exec(ctx,
		`UPDATE accounts SET remnawave_username = $2 WHERE id = $1`, subjectID, username)
	return err
}

// CreateWebSession сохраняет только хеш токена.
func (db *DB) CreateWebSession(ctx context.Context, tokenHash string, subjectID int64, ttl time.Duration) error {
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO web_sessions (token_hash, account_id, expires_at)
		VALUES ($1, $2, $3)`, tokenHash, subjectID, time.Now().Add(ttl))
	return err
}

// SubjectBySession ищет владельца живой сессии.
//
// Колонки указаны с таблицей: у accounts и web_sessions есть одинаковые
// created_at, и без уточнения Postgres отвечает «неоднозначно».
func (db *DB) SubjectBySession(ctx context.Context, tokenHash string) (domain.Subject, error) {
	row := db.Pool.QueryRow(ctx, `
		SELECT a.id, a.telegram_id, a.email, a.name, a.google_sub, a.remnawave_username,
		       a.source, a.ref_code, a.merged_into, a.created_at
		FROM accounts a
		 JOIN web_sessions s ON s.account_id = a.id
		WHERE s.token_hash = $1 AND s.expires_at > now()`, tokenHash)
	return scanSubject(row)
}

// DeleteWebSessionsForSubject удаляет все веб-сессии субъекта (ротация при входе).
func (db *DB) DeleteWebSessionsForSubject(ctx context.Context, subjectID int64) error {
	_, err := db.Pool.Exec(ctx, `DELETE FROM web_sessions WHERE account_id = $1`, subjectID)
	return err
}

// CountWebSessionsForSubject возвращает количество активных сессий субъекта.
func (db *DB) CountWebSessionsForSubject(ctx context.Context, subjectID int64) (int, error) {
	var n int
	err := db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM web_sessions WHERE account_id = $1 AND expires_at > now()`, subjectID).Scan(&n)
	return n, err
}

// DeleteWebSession завершает сессию.
func (db *DB) DeleteWebSession(ctx context.Context, tokenHash string) error {
	_, err := db.Pool.Exec(ctx, `DELETE FROM web_sessions WHERE token_hash = $1`, tokenHash)
	return err
}

// PurgeExpiredSessions удаляет истёкшие веб-сессии. Вызывается при старте
// и периодически в фоновом режиме, чтобы таблица не росла бесконечно.
func (db *DB) PurgeExpiredSessions(ctx context.Context) (int64, error) {
	tag, err := db.Pool.Exec(ctx, `DELETE FROM web_sessions WHERE expires_at < now()`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// CreateLinkCode выдаёт одноразовый код привязки Telegram. Старые коды
// субъекта удаляются: одновременно живым должен быть ровно один.
func (db *DB) CreateLinkCode(ctx context.Context, subjectID int64) (string, error) {
	return db.issueCode(ctx, subjectID, false)
}

func (db *DB) CreateLoginCode(ctx context.Context, subjectID int64) (string, error) {
	return db.issueCode(ctx, subjectID, true)
}

func (db *DB) issueCode(ctx context.Context, subjectID int64, login bool) (string, error) {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	// Serialize replacement so concurrent requests cannot leave two live codes.
	var id int64
	if err := tx.QueryRow(ctx, `SELECT id FROM accounts WHERE id=$1 AND merged_into IS NULL
		AND (telegram_id IS NOT NULL)=$2 AND ($2 OR google_sub IS NOT NULL) FOR UPDATE`, subjectID, login).Scan(&id); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM telegram_link_codes WHERE account_id=$1`, id); err != nil {
		return "", err
	}
	prefix := "bind-"
	if login {
		prefix = "login"
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", err
	}
	code := prefix + hex.EncodeToString(nonce[:])
	if _, err := tx.Exec(ctx, `INSERT INTO telegram_link_codes(code,account_id,expires_at) VALUES($1,$2,now()+interval '30 minutes')`, code, id); err != nil {
		return "", err
	}
	return code, tx.Commit(ctx)
}

// PeekLinkCode ищет живой код, не помечая его использованным. Нужен, чтобы
// проверить привязку до того, как код сгорит.
func (db *DB) PeekLinkCode(ctx context.Context, code string) (*int64, error) {
	var accountID int64
	err := db.Pool.QueryRow(ctx, `
		SELECT account_id FROM telegram_link_codes
		WHERE code = $1 AND used_at IS NULL AND expires_at > now()`, code).Scan(&accountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &accountID, nil
}

// ConsumeLinkCode забирает код; nil — код не найден или истёк.
func (db *DB) ConsumeLinkCode(ctx context.Context, code string) (*int64, error) {
	var accountID int64
	err := db.Pool.QueryRow(ctx, `
		UPDATE telegram_link_codes SET used_at = now()
		WHERE code = $1 AND code LIKE 'login%' AND used_at IS NULL AND expires_at > clock_timestamp()
		  AND EXISTS (SELECT 1 FROM accounts WHERE id=account_id AND telegram_id IS NOT NULL AND merged_into IS NULL)
		RETURNING account_id`, code).Scan(&accountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &accountID, nil
}

func newRefCode() string {
	return randomHex(5)
}

func randomHex(bytes int) string {
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return "ref" + time.Now().Format("150405")
	}
	return hex.EncodeToString(buf)
}
