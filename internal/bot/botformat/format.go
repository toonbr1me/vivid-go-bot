// Package botformat formats values displayed by the Telegram bot.
package botformat

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/domain"
)

// NBSP — неразрывный пробел. Telegram переносит строку по обычному пробелу,
// и «1 200 ₽» разваливалось бы между разрядом и валютой.
const NBSP = "\u00a0"

// Grouped разделяет разряды: 1290 → 1 290.
func Grouped(value int64) string {
	sign := ""
	if value < 0 {
		sign = "-"
		value = -value
	}
	digits := strconv.FormatInt(value, 10)
	var out strings.Builder
	out.WriteString(sign)
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			out.WriteString(NBSP)
		}
		out.WriteRune(r)
	}
	return out.String()
}

// PriceText печатает сумму так, как её увидят на витрине: целые рубли без
// хвоста «.00», а копейки — полностью. Именно эта сумма уходит в счёт,
// поэтому округлять её нельзя.
func PriceText(amount domain.Money, currency string) string {
	text := amount.String()
	if strings.HasSuffix(text, ".00") {
		text = strings.TrimSuffix(text, ".00")
	}
	if currency == "" {
		return text
	}
	return text + NBSP + CurrencySymbol(currency)
}

func CurrencySymbol(currency string) string {
	switch strings.ToUpper(currency) {
	case "RUB":
		return "₽"
	case "USD":
		return "$"
	case "EUR":
		return "€"
	case "XTR":
		return "★"
	default:
		return strings.ToUpper(currency)
	}
}

// DaysWord согласует «день» с числом: 1 день, 2 дня, 5 дней.
func DaysWord(days int) string {
	if days < 0 {
		days = -days
	}
	if 11 <= days%100 && days%100 <= 14 {
		return "дней"
	}
	switch days % 10 {
	case 1:
		return "день"
	case 2, 3, 4:
		return "дня"
	default:
		return "дней"
	}
}

// Plural — общее правило для «устройство/устройства/устройств».
func Plural(n int, one, few, many string) string {
	if n < 0 {
		n = -n
	}
	if 11 <= n%100 && n%100 <= 14 {
		return many
	}
	switch n % 10 {
	case 1:
		return one
	case 2, 3, 4:
		return few
	default:
		return many
	}
}

func DevicesWord(n int) string {
	return Plural(n, "устройство", "устройства", "устройств")
}

func DateText(t time.Time) string { return t.In(time.Local).Format("02.01.2006") }

func DateTimeText(t time.Time) string { return t.In(time.Local).Format("02.01.2006 15:04") }

// DaysLeft считает полные сутки до срока. Отрицательное значение — срок
// прошёл, ноль — истекает сегодня.
func DaysLeft(expire *time.Time, now time.Time) (int, bool) {
	if expire == nil || expire.IsZero() {
		return 0, false
	}
	return int(expire.Sub(now).Hours() / 24), true
}

func BytesText(value int64) string {
	switch {
	case value < 1024:
		return fmt.Sprintf("%d Б", value)
	case value < 1<<20:
		return fmt.Sprintf("%.1f КБ", float64(value)/1024)
	case value < 1<<30:
		return fmt.Sprintf("%.1f МБ", float64(value)/(1<<20))
	case value < 1<<40:
		return fmt.Sprintf("%.2f ГБ", float64(value)/(1<<30))
	default:
		return fmt.Sprintf("%.2f ТБ", float64(value)/(1<<40))
	}
}

// TrafficBar рисует заполненность лимита. Цвет меняется по мере приближения
// к потолку: зелёный → жёлтый → красный.
func TrafficBar(used, limit int64, width int) string {
	if width <= 0 {
		width = 14
	}
	if limit <= 0 {
		return strings.Repeat("▫", width)
	}
	ratio := float64(used) / float64(limit)
	if ratio > 1 {
		ratio = 1
	}
	filled := int(math.Round(ratio * float64(width)))
	empty := width - filled
	block := "🟩"
	if ratio >= 0.8 {
		block = "🟥"
	} else if ratio >= 0.5 {
		block = "🟨"
	}
	return strings.Repeat(block, filled) + strings.Repeat("▫", empty)
}

// ExpiryBar показывает, сколько срока осталось: свежая подписка — зелёная,
// последние дни — красные. Горизонт фиксированный, чтобы 180-дневный тариф
// не выглядел «почти истёкшим» сразу после покупки.
func ExpiryBar(days int) string {
	const horizon = 30
	if days < 0 {
		days = 0
	}
	used := horizon - days
	if used < 0 {
		used = 0
	}
	return TrafficBar(int64(used), horizon, 14)
}

func OrderStatusLabel(status string) string {
	switch status {
	case domain.OrderPending:
		return "⏳ ожидает оплаты"
	case domain.OrderPaid:
		return "💰 оплачен"
	case domain.OrderProvisioned:
		return "✅ выдан"
	case domain.OrderFailed:
		return "⚠️ ошибка"
	case domain.OrderCancelled:
		return "✖️ отменён"
	case domain.OrderRefunded:
		return "↩️ возврат"
	default:
		return status
	}
}

func OrderKindLabel(kind string) string {
	switch kind {
	case domain.KindSubscription:
		return "Подписка"
	case domain.KindDevices:
		return "Устройства"
	case domain.KindGift:
		return "Подарок"
	case domain.KindBalance:
		return "Баланс"
	default:
		return kind
	}
}

// MethodLabel — подпись способа оплаты в истории заказов.
func MethodLabel(method string) string {
	switch method {
	case "card":
		return "💳 Карта"
	case "sbp":
		return "📱 СБП"
	case "tpay":
		return "⚡ T-Pay"
	case "sberpay":
		return "🏦 SberPay"
	case "stars":
		return "⭐ Звёзды"
	case "balance":
		return "💰 Баланс"
	case "promo", "promo_gift":
		return "🏷️ Промокод"
	case "manual_grant":
		return "🎁 Выдача"
	case "":
		return ""
	default:
		return method
	}
}

// EscapeHTML защищает пользовательский текст (имя тикета, ошибку шлюза) от
// того, чтобы он стал разметкой сообщения.
func EscapeHTML(text string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return replacer.Replace(text)
}

// ShortID укорачивает длинный номер заказа для подписи кнопки.
func ShortID(id string) string {
	if len(id) <= 12 {
		return id
	}
	return id[:12] + "…"
}
