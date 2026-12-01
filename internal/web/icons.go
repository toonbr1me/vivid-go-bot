package web

import (
	"html/template"
	"strings"
)

// Набор встроенных SVG-иконок (стиль: обводка, 24×24). В theme.json и
// блоках витрины в поле icon можно указывать либо имя иконки из этого
// набора, либо привычный эмодзи — он будет заменён на вектор. Неизвестное
// значение выводится как текст, как раньше.
var iconPaths = map[string]string{
	"bolt":   `<polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/>`,
	"lock":   `<rect x="3" y="11" width="18" height="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/>`,
	"phone":  `<rect x="5" y="2" width="14" height="20" rx="2" ry="2"/><path d="M12 18h.01"/>`,
	"chat":   `<path d="M21 11.5a8.38 8.38 0 0 1-.9 3.8 8.5 8.5 0 0 1-7.6 4.7 8.38 8.38 0 0 1-3.8-.9L3 21l1.9-5.7a8.38 8.38 0 0 1-.9-3.8 8.5 8.5 0 0 1 4.7-7.6 8.38 8.38 0 0 1 3.8-.9h.5a8.48 8.48 0 0 1 8 8v.5z"/>`,
	"shield": `<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/>`,
	"globe":  `<circle cx="12" cy="12" r="10"/><path d="M2 12h20"/><path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z"/>`,
	"gift":   `<rect x="3" y="8" width="18" height="4" rx="1"/><path d="M12 8v13"/><path d="M19 12v7a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2v-7"/><path d="M7.5 8a2.5 2.5 0 0 1 0-5C11 3 12 8 12 8s1-5 4.5-5a2.5 2.5 0 0 1 0 5"/>`,
	"key":    `<path d="M21 2l-2 2m-7.61 7.61a5.5 5.5 0 1 1-7.778 7.778 5.5 5.5 0 0 1 7.777-7.777zm0 0L15.5 7.5m0 0 3 3L22 7l-3-3m-3.5 3.5L19 4"/>`,
	"wallet": `<path d="M21 12V7H5a2 2 0 0 1 0-4h14v4"/><path d="M3 5v14a2 2 0 0 0 2 2h16v-5"/><path d="M18 12a2 2 0 0 0 0 4h4v-4Z"/>`,
	"star":   `<polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/>`,
	"rocket": `<path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09z"/><path d="M12 15l-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6 11a22.35 22.35 0 0 1-4 2z"/><path d="M9 12H4s.55-3.03 2-4c1.62-1.08 5 0 5 0"/><path d="M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5"/>`,
	"speed":  `<polyline points="22 12 18 12 15 21 9 3 6 12 2 12"/>`,
	"check":  `<polyline points="20 6 9 17 4 12"/>`,
	"server": `<rect x="2" y="2" width="20" height="8" rx="2" ry="2"/><rect x="2" y="14" width="20" height="8" rx="2" ry="2"/><path d="M6 6h.01"/><path d="M6 18h.01"/>`,
}

// iconAliases связывает эмодзи и синонимы с именами иконок набора.
var iconAliases = map[string]string{
	"⚡": "bolt", "⚡️": "bolt", "zap": "bolt", "fast": "bolt",
	"🔒": "lock", "🔐": "lock", "lock": "lock", "privacy": "lock",
	"📱": "phone", "💻": "phone", "devices": "phone", "device": "phone",
	"💬": "chat", "🗨": "chat", "support": "chat", "message": "chat",
	"🛡": "shield", "🛡️": "shield", "security": "shield",
	"🌍": "globe", "🌐": "globe", "🌎": "globe", "world": "globe",
	"🎁": "gift", "present": "gift",
	"🔑": "key", "🗝": "key", "access": "key",
	"👛": "wallet", "💳": "wallet", "pay": "wallet", "payment": "wallet",
	"⭐": "star", "🌟": "star", "best": "star",
	"🚀": "rocket", "start": "rocket",
	"📶": "speed", "speedometer": "speed", "traffic": "speed",
	"✅": "check", "✔": "check", "✔️": "check",
	"🖥": "server", "🗄": "server",
}

// iconSVG возвращает inline-SVG для имени или эмодзи. Неизвестные значения
// отдаются текстом — обратная совместимость с существующими theme.json.
func iconSVG(icon string) template.HTML {
	name := strings.TrimSpace(icon)
	if alias, ok := iconAliases[name]; ok {
		name = alias
	}
	path, ok := iconPaths[name]
	if !ok {
		return template.HTML(template.HTMLEscapeString(icon))
	}
	return template.HTML(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">` + path + `</svg>`)
}
