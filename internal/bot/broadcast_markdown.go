package bot

import (
	"github.com/mymmrac/telego"

	"github.com/toonbr1me/vivid-go-bot/internal/bot/broadcast"
)

func broadcastMarkdown(text string, entities []telego.MessageEntity) string {
	return broadcast.Markdown(text, entities)
}
