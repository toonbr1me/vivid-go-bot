package bot

import (
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/bot/botformat"
	"github.com/toonbr1me/vivid-go-bot/internal/domain"
)

const nbsp = botformat.NBSP

func grouped(value int64) string {
	return botformat.Grouped(value)
}

func priceText(amount domain.Money, currency string) string {
	return botformat.PriceText(amount, currency)
}

func currencySymbol(currency string) string {
	return botformat.CurrencySymbol(currency)
}

func daysWord(days int) string {
	return botformat.DaysWord(days)
}

func plural(n int, one, few, many string) string {
	return botformat.Plural(n, one, few, many)
}

func devicesWord(n int) string {
	return botformat.DevicesWord(n)
}

func dateText(t time.Time) string {
	return botformat.DateText(t)
}

func dateTimeText(t time.Time) string {
	return botformat.DateTimeText(t)
}

func daysLeft(expire *time.Time, now time.Time) (int, bool) {
	return botformat.DaysLeft(expire, now)
}

func bytesText(value int64) string {
	return botformat.BytesText(value)
}

func trafficBar(used, limit int64, width int) string {
	return botformat.TrafficBar(used, limit, width)
}

func expiryBar(days int) string {
	return botformat.ExpiryBar(days)
}

func orderStatusLabel(status string) string {
	return botformat.OrderStatusLabel(status)
}

func orderKindLabel(kind string) string {
	return botformat.OrderKindLabel(kind)
}

func methodLabel(method string) string {
	return botformat.MethodLabel(method)
}

func escapeHTML(text string) string {
	return botformat.EscapeHTML(text)
}

func shortID(id string) string {
	return botformat.ShortID(id)
}
