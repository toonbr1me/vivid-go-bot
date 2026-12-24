# Результаты проверки rich-UI: партнёры, мини-апп, дополнительные функции

**Репозиторий:** `D:\vivid-go-bot`, коммит `2ca6666`
**Файлы в зоне:** `internal/bot/screens.go`, `internal/bot/partners.go`, `internal/bot/miniapp.go`, `internal/bot/widgets/interface.html`, `internal/bot/messages.go`, `internal/bot/ui.go`
**Статус:** обзорный отчёт. Исходный код **не изменён** — только предложения исправлений.

---

## Массив findings

```json
[
  {
    "component": "internal/bot/screens.go (supportScreen), internal/bot/ui.go (supportKeyboard)",
    "finding_id": "BOT-11",
    "severity": "medium",
    "proposed_fix": "В internal/bot/screens.go:653-661 заменить ручную пересборку клавиатуры через срезы `kb.InlineKeyboard[1:len-1]` и `kb.InlineKeyboard[len-1]` на декларативную сборку: первый ряд — кнопка «Связаться с поддержкой» через helpers `button()`, затем середина клавиатуры `supportKeyboard`, затем навигационныйряд. Убрать зависимость от жёстких индексов (ряд 0 = NewTicket, последний = профиль/меню) — вынести сборку в `supportScreenKeyboard(open, staff)` с проверкой `len(kb.InlineKeyboard) >= 2`, либо явно валидировать длину перед срезами. Единый конструктор `button()` вместо литерала со `Style: \"primary\"` (разнобой между классическим и rich-путями).",
    "evidence": "screens.go:653: `rows := [][]telego.InlineKeyboardButton{{{Text: \"Связаться с поддержкой\", CallbackData: \"support:new\", Style: \"primary\"}}}`; screens.go:654: `rows = append(rows, kb.InlineKeyboard[1:len(kb.InlineKeyboard)-1]...)`; screens.go:661: `rows = append(rows, kb.InlineKeyboard[len(kb.InlineKeyboard)-1])`. `supportKeyboard` — ui.go:343-366 (ряд 0 — `NewTicket`/`support:new`, последний ряд — профиль/меню). Изменение порядка рядов в `supportKeyboard` молча сломает composition supportScreen.",
    "confidence": "high",
    "can_apply_safely": true
  },
  {
    "component": "internal/bot/partners.go (handlePartnerCallback signup/invite, partnerCard), internal/bot/messages.go (deep links)",
    "finding_id": "BOT-12",
    "severity": "medium",
    "proposed_fix": "В internal/bot/partners.go:194 и :219 ссылки собираются только из `SiteBaseURL` (`/partner/join?token=`, `/partner/claim?token=`). Добавить fallback-кейпочка: `SiteBaseURL` → `https://t.me/<BotUsername>?start=partner_join_<token>` → показ raw-токена для ввода в `/start`. В internal/bot/messages.go `handleStart` добавить ветку `partner_join_` (аналог `claimPartnerPromo` для `promo_`). В `partnerCard` (partners.go:125-131) ссылку-приглашение бота показывать всегда, когда задан `BotUsername`, сайт — вторым вариантом; если оба пусты — вывести только код.",
    "evidence": "partners.go:194: `link := b.cfg.Current().SiteBaseURL + \"/partner/join?token=\" + token`; partners.go:219: `link := b.cfg.Current().SiteBaseURL + \"/partner/claim?token=\" + code`. При пустом `SITE_BASE_URL` получается битая относительная ссылка, t.me-fallback отсутствует. partnerCard:126-131 показывает бота только при `botName != \"\"`, сайт только при `site != \"\"` — при отсутствии обоих пригласительная ссылка вообще не выводится.",
    "confidence": "high",
    "can_apply_safely": false
  },
  {
    "component": "internal/bot/partners.go (partnerCard), internal/storage (PartnerCodes, PartnerRewards)",
    "finding_id": "BOT-13",
    "severity": "medium",
    "proposed_fix": "В internal/bot/partners.go `partnerCard`: добавить параметр страницы (`requested ...int`, по аналогии с `historyScreen` screens.go:485-492), заменить `PartnerCodes(ctx, partnerID)` на постраничную версию с `limit/offset`, `PartnerRewards(ctx, partnerID, 5)` — на постраничную без хардкода 5. Добавить пager-ряд (`←`, `N / M`, `→`) как в historyScreen:screens.go:519-521, когда страниц > 1. Предлагаемые storage-сигнатуры: `PartnerCodes(ctx, partnerID, page, size)`, `PartnerRewards(ctx, partnerID, page, size)`. Старые сигнатуры оставить для обратной совместимости.",
    "evidence": "partners.go:69: `codes, _ := b.db.PartnerCodes(ctx, partnerID)` — все коды без limit/offset; partners.go:70: `rewards, _ := b.db.PartnerRewards(ctx, partnerID, 5)` — хардкод 5 записей, нет кнопок/pages. Для сравнения historyScreen:screens.go:491 передаёт `Page`/`Size` в `OrderFilter`, screens.go:519-521 рисует пager-ряд.",
    "confidence": "high",
    "can_apply_safely": true
  },
  {
    "component": "internal/bot/widgets/interface.html, internal/bot/widget_templates.go, internal/bot/card_appearance.go, internal/bot/widgets/subscription.html",
    "finding_id": "BOT-14",
    "severity": "high",
    "proposed_fix": "В internal/bot/widgets/interface.html:28 убрать жёсткую зависимость от `window.TelegramWidget`: `const W = window.TelegramWidget || {}; if (!W.request) { показать fallback \"Откройте мини-апп в Telegram\"; return; } createVividWidget(document, W);` обернуть в try/catch. В internal/bot/widget_templates.go:53 смягчить валидацию — требовать наличие runtime-инициализации, а не точного вызова `createVividWidget(document,window.TelegramWidget)`, чтобы разрешить шаблоны с fallback. Аналогично в `widgets/subscription.html:8` и `card_appearance.go:48` (обрезка хвоста скрипта).",
    "evidence": "interface.html:28: `createVividWidget(document,window.TelegramWidget);` — глобальный объект инжектится только внутри Telegram WebApp SDK. Вне контекста WebApp (предпросмотр, другой хост, ошибка загрузки SDK) JS выбрасывает исключение и мини-апп показывает пустой экран. widget_templates.go:53 требует presenza этой строки в каждом шаблоне, скрепляя проблему на уровне Go-контракта.",
    "confidence": "high",
    "can_apply_safely": false
  },
  {
    "component": "internal/bot/miniapp.go (syncMiniAppMenu, miniAppURL)",
    "finding_id": "BOT-15",
    "severity": "medium",
    "proposed_fix": "В internal/bot/miniapp.go:29-31, когда `target == ""` (сайт выключен или URL некорректен), вместо простого `return nil` явно сбрасывать кнопку меню на стандартную: `b.api.SetChatMenuButton(ctx, &telego.SetChatMenuButtonParams{MenuButton: &telego.MenuButtonDefault{Type: telego.ButtonTypeDefault}})`. telego v1.13.0 имеет тип `MenuButtonDefault` (подтверждено в модульном кэше). Сохранить повторную проверку при включении сайта (уже есть через `maintainMiniAppMenu`).",
    "evidence": "miniapp.go:15-17: `miniAppURL` возвращает `\"\"` при `!cfg.SiteEnabled`; miniapp.go:29-31: `syncMiniAppMenu` при `target == \"\"` возвращает `nil` и не трогает меню — ранее установленная кнопка «Кабинет» → WebApp остаётся в Telegram и ведёт на несуществующий сайт после переключения `SITE_ENABLED=true→false`. miniapp_test.go:44-64 проверяет только ремонт старого домена, а не сброс при выключении сайта.",
    "confidence": "high",
    "can_apply_safely": true
  },
  {
    "component": "(новый экран) internal/bot/screens.go или отдельный файл, internal/bot/texts, internal/storage",
    "finding_id": "BOT-18",
    "severity": "low",
    "proposed_fix": "Добавить экран каталога акций/промокодов partner-программы, например `promotionsScreen(ctx, tgID, requested ...int)`: список активных промокодов с партнёрами (`db.ActivePromos` с пагинацией `Page/Size`), строки «код · скидка · партнёр · до <дата>», кнопка применения/копирования `promo:apply:<code>` и пager-ряд как в historyScreen:screens.go:519-521. Добавить вход в меню «More»/профиль. Пример rich-разметки: `<tg-button-row><tg-button type=\"callback_data\" data=\"promo:apply:VIVID20\">Применить VIVID20 (−20 %)</tg-button></tg-button-row>`. Предлагаемый storage-метод: `ActivePromos(ctx, filter)`.",
    "evidence": "grep по `Акции|catalog|promotions|catalogScreen` по `internal/` не нашёл экрана каталога акций/промокодов. `screen_catalog.go` — это каталог тарифов для предпросмотра, не акций. `partnersScreen` (partners.go:32-61) показывает только список партнёров без их акций. Пользователь не может просмотреть и применить акции партнёров из бота.",
    "confidence": "high",
    "can_apply_safely": true
  }
]
```

---

## Подробный разбор по finding

### BOT-11 — Ручная пересборка клавиатуры в supportScreen

**Описание.** `supportScreen` берёт клавиатуру `supportKeyboard` и пересобирает её вручную: подменяет первый ряд кнопкой «Связаться с поддержкой» (в виде raw-литерала со `Style: \"primary\"`, а не через `button()`), вырезает срезами средние ряды `[1:len-1]` и добавляет последний ряд `len-1`. Если в `supportKeyboard` изменится количество или порядок рядов (добавят/уберут строку очереди для персонала), в supportScreen попадут не те ряды или пропадёт навигация.

**Доказательство.** `internal/bot/screens.go:635-663`, строки 653-661:

```go
kb := b.supportKeyboard(open, staff)
// Contact and existing conversations always precede optional self-help.
rows := [][]telego.InlineKeyboardButton{{{Text: "Связаться с поддержкой", CallbackData: "support:new", Style: "primary"}}}
rows = append(rows, kb.InlineKeyboard[1:len(kb.InlineKeyboard)-1]...)
if !b.isSupportBot() {
    rows = append(rows, []telego.InlineKeyboardButton{button("Проверить подписку и устройства", "nav:diagnostics")}, ...)
}
for _, topic := range domain.SupportTopics() {
    rows = append(rows, []telego.InlineKeyboardButton{button(topic.Label, "support:topic:"+topic.Key)})
}
rows = append(rows, kb.InlineKeyboard[len(kb.InlineKeyboard)-1])
```

`supportKeyboard` — `internal/bot/ui.go:343-366`: ряд 0 — `NewTicket` (`support:new`), последний — профиль/меню.

**Предлагаемый код.**

```go
// internal/bot/screens.go — замена блока строк 653-661
kb := b.supportKeyboard(open, staff)
rows := [][]telego.InlineKeyboardButton{
    {button("Связаться с поддержкой", "support:new")},
}
if len(kb.InlineKeyboard) >= 2 {
    rows = append(rows, kb.InlineKeyboard[1:len(kb.InlineKeyboard)-1]...)
}
if !b.isSupportBot() {
    rows = append(rows,
        []telego.InlineKeyboardButton{button("Проверить подписку и устройства", "nav:diagnostics")},
        []telego.InlineKeyboardButton{button("Инструкция подключения", "nav:connect")},
    )
}
for _, topic := range domain.SupportTopics() {
    rows = append(rows, []telego.InlineKeyboardButton{button(topic.Label, "support:topic:"+topic.Key)})
}
if len(kb.InlineKeyboard) >= 1 {
    rows = append(rows, kb.InlineKeyboard[len(kb.InlineKeyboard)-1])
}
return strings.Join(lines, "\n"), keyboard(rows...)
```

Ещё чище — вынести в `supportScreenKeyboard(open, staff)` с явным контрактом рядов.

**Пример rich-разметки.**

```html
<tg-button-row>
  <tg-button type="callback_data" style="primary" data="support:new">Связаться с поддержкой</tg-button>
</tg-button-row>
```

**Риск регресса.** Низкий — локальная замена, паттерн `button()` + `keyboard()` используется во всех экранах. Достоверность высокая.

**Безопасное применение:** да.

---

### BOT-12 — Партнёрская ссылка без fallback на t.me

**Описание.** Ссылки на регистрацию партнёра и приглашение собираются только из `SiteBaseURL`. Если сайт выключен или `SITE_BASE_URL` не задан, получается битая относительная ссылка (`/partner/join?token=...`), и альтернативы через `t.me` нет. В `partnerCard` приглашение бота показывается только если задан `BotUsername`, сайт — только если задан `SiteBaseURL`; при отсутствии обоих пользователь не видит никакой рабочей ссылки.

**Доказательство.** `internal/bot/partners.go:194`:

```go
link := b.cfg.Current().SiteBaseURL + "/partner/join?token=" + token
```

`:219`:

```go
link := b.cfg.Current().SiteBaseURL + "/partner/claim?token=" + code
```

`partners.go:125-131` — бота показывают при `botName != ""`, сайт при `site != ""`.

**Предлагаемый код.** Цепочка fallback:

```go
// internal/bot/partners.go — внутри case "signup" и case "invite"
link := b.cfg.Current().SiteBaseURL + "/partner/join?token=" + token
if b.cfg.Current().SiteBaseURL == "" && b.cfg.Current().BotUsername != "" {
    link = "https://t.me/" + b.cfg.Current().BotUsername + "?start=partner_join_" + token
}
```

В `internal/bot/messages.go` `handleStart` добавить ветку (аналог `claimPartnerPromo`):

```go
if code, ok := deepLinkArg(message.Text, "partner_join_"); ok {
    b.handlePartnerJoin(ctx, telego.ChatID{ID: message.Chat.ID}, tgID, code)
    return nil
}
```

**Пример rich-разметки** (кнопка URL в rich-сообщении):

```html
<tg-button type="url" url="https://t.me/vivid_bot?start=partner_join_ABc123">Пригласить партнёра</tg-button>
```

Фallback при отсутствии бота и сайта — raw-код: `<code>ABc123</code>` с подсказкой ввести в `/start`.

**Риск регресса.** Средний — требует нового deep-link обработчика и проверки конфига; меняет точки входа `/start`.

**Безопасное применение:** нет (требует координации с обработчиком deep link).

---

### BOT-13 — Коды и начисления без пагинации

**Описание.** В `partnerCard` выгружаются все промокоды партнёра и до 5 последних начислений без параметров страницы. При большом числе кодов/начислений сообщение раздуется, и нет навигации `← / N / M / →`.

**Доказательство.** `internal/bot/partners.go:69-70`:

```go
codes, _ := b.db.PartnerCodes(ctx, partnerID)
rewards, _ := b.db.PartnerRewards(ctx, partnerID, 5)
```

Для сравнения `historyScreen` (`screens.go:491`) передаёт `Page`/`Size` в `OrderFilter`, а `screens.go:519-521` рисует пager-ряд.

**Предлагаемый код.**

```go
// internal/bot/partners.go — partnerCard, добавить requested ...int
codes, _ := b.db.PartnerCodes(ctx, partnerID, page, size)   // 제안 storage-метод
rewards, _ := b.db.PartnerRewards(ctx, partnerID, page, size) // без хардкода 5
// ... вывод среза для страницы ...
if totalPages > 1 {
    rows = append(rows, []telego.InlineKeyboardButton{
        button("←", fmt.Sprintf("pc:%d", max(0, page-1))),
        button(fmt.Sprintf("%d / %d", page+1, totalPages), fmt.Sprintf("pc:%d", page)),
        button("→", fmt.Sprintf("pc:%d", min(totalPages-1, page+1))),
    })
}
```

`page` вычислять из `requested` как в `historyScreen:screens.go:487-490`.

**Пример rich-разметки.**

```html
<tg-button-row>
  <tg-button type="callback_data" data="pc:0">←</tg-button>
  <tg-button type="callback_data" data="pc:1">2 / 5</tg-button>
  <tg-button type="callback_data" data="pc:2">→</tg-button>
</tg-button-row>
<tg-button type="callback_data" data="promo:apply:VIVID20">Применить VIVID20 (−20 %)</tg-button>
```

**Риск регресса.** Низкий — новые storage-методы добавляются параллельно со старыми сигнатурами.

**Безопасное применение:** да.

---

### BOT-14 — Мини-апп зависит от window.TelegramWidget

**Описание.** `interface.html` вызывает `createVividWidget(document,window.TelegramWidget)` без проверки наличия объекта. `window.TelegramWidget` инжектится только внутри Telegram WebApp; вне этого контекста (предпросмотр, другой хост, ошибка загрузки SDK) скрипт падает и пользователь видит пустой экран. Go-контракт в `widget_templates.go:53` требует точно этой строки в каждом шаблоне, закрепляя жёсткую зависимость.

**Доказательство.** `internal/bot/widgets/interface.html:28`:

```html
createVividWidget(document,window.TelegramWidget);
```

`internal/bot/widget_templates.go:53`:

```go
if !strings.Contains(source, "createVividWidget(document,window.TelegramWidget)") {
    return "", fmt.Errorf("в шаблоне отсутствует runtime TelegramWidget")
}
```

Аналогично `widgets/subscription.html:8` и `card_appearance.go:48` (обрезка хвоста скрипта по этой же строке).

**Предлагаемый код.** Защитная инициализация в шаблоне:

```html
<script>
const W = window.TelegramWidget || {};
if (!W.request || !W.onEvent) {
  document.getElementById('fallback').style.display = 'block';
  return;
}
try { createVividWidget(document, W); } catch (e) {
  document.getElementById('notice').textContent = 'Откройте мини-апп внутри Telegram';
}
</script>
<div id="fallback" style="display:none">Откройте мини-апп внутри Telegram</div>
```

И смягчить валидацию в `widget_templates.go:53` — требовать наличия функции инициализации runtime, а не точного вызова с `window.TelegramWidget`.

**Пример rich-разметки.** Не применимо (это JS-рантайм виджета, не Telegram rich-разметка).

**Риск регресса.** Средний — изменение JS-шаблонов и контракта `widget_templates.go` требует синхронной правки всех шаблонов и тестов (`widget_test.go`, `interface.test.cjs`); при неаккуратном рефакторинге мини-апп останется пустым.

**Безопасное применение:** нет.

---

### BOT-15 — Старая кнопка меню при SiteEnabled=false

**Описание.** Когда сайт отключают (`SITE_ENABLED=false`), `miniAppURL` возвращает `""`, и `syncMiniAppMenu` выходит рано без изменений. Кнопка меню «Кабинет» → WebApp, установленная ранее, остаётся в Telegram и ведёт на несуществующий адрес.

**Доказательство.** `internal/bot/miniapp.go:14-31`:

```go
func miniAppURL(cfg *config.Settings) string {
    if !cfg.SiteEnabled { return "" }
    ...
}

func (b *Bot) syncMiniAppMenu(ctx context.Context) error {
    target := miniAppURL(b.cfg.Current())
    if target == "" { return nil }   // меню не сбрасывается
    ...
}
```

**Предлагаемый код.** `internal/bot/miniapp.go:29-38`:

```go
func (b *Bot) syncMiniAppMenu(ctx context.Context) error {
    target := miniAppURL(b.cfg.Current())
    if target == "" {
        return b.api.SetChatMenuButton(ctx, &telego.SetChatMenuButtonParams{
            MenuButton: &telego.MenuButtonDefault{Type: telego.ButtonTypeDefault},
        })
    }
    current, err := b.api.GetChatMenuButton(ctx, &telego.GetChatMenuButtonParams{})
    ...
}
```

telego v1.13.0 — тип `telego.MenuButtonDefault` с полем `Type` (проверено в модульном кэше).

**Пример rich-разметки.** Не применимо (кнопка меню бота, API Telegram Bot API).

**Риск регресса.** Низкий — один идемпотентный вызов API; существует тип в текущей версии telego.

**Безопасное применение:** да.

---

### BOT-18 — Нет экрана каталога акций

**Описание.** В боте нет экрана, где пользователь мог бы посмотреть активные акции/промокоды партнёров и применить их. Есть только список партнёров (`partnersScreen`) и каталог тарифов (`screen_catalog.go` — для предпросмотра, не акции).

**Доказательство.** Поиск `Акции|catalog|promotions|catalogScreen` по `internal/` не нашёл экрана каталога акций. `partners.go:32-61` — только список партнёров, без их акций и промокодов в каталоге.

**Предлагаемый код.** Новый экран (предложение размещения — `internal/bot/screens.go` или отдельный `internal/bot/promos.go`):

```go
func (b *Bot) promotionsScreen(ctx context.Context, tgID int64, requested ...int) (string, *telego.InlineKeyboardMarkup) {
    page := 0
    if len(requested) > 0 { page = requested[0] }
    promos, err := b.db.ActivePromos(ctx, storage.PromoFilter{Page: page, Size: 10}) // 제안
    // ... строки: «код · скидка · партнёр · до <date>», кнопка promo:apply:<code>
    if result.Pages > 1 {
        rows = append(rows, []telego.InlineKeyboardButton{
            button("←", fmt.Sprintf("promos:%d", max(0, page-1))),
            button(fmt.Sprintf("%d / %d", page+1, result.Pages), fmt.Sprintf("promos:%d", page)),
            button("→", fmt.Sprintf("promos:%d", min(result.Pages-1, page+1))),
        })
    }
}
```

Вход в главное меню «More» / профиль.

**Пример rich-разметки.**

```html
<tg-button-row>
  <tg-button type="callback_data" data="promo:apply:VIVID20">Применить VIVID20 (−20 %)</tg-button>
</tg-button-row>
```

**Риск регресса.** Низкий — новый экран, существующие экраны не затрагиваются.

**Безопасное применение:** да.

---

## Summary

**Что сделано.** Прочитаны все 5 целевых файла (`screens.go`, `partners.go`, `miniapp.go`, `widgets/interface.html`, `messages.go`) плюс смежные (`ui.go`, `menu.go`, `screen_catalog.go`, `widget_templates.go`, `richscreens.go`) и тесты (`miniapp_test.go`, `partners_test.go`); версия `telego v1.13.0` сверена с модульным кэшем (тип `MenuButtonDefault` существует).

**Что найдено.** 6 finding:
| ID | Severity | Компонент | Суть | Безопасно применять |
|---|---|---|---|---|
| BOT-11 | medium | `screens.go` `supportScreen` + `ui.go` `supportKeyboard` | Ручная пересборка клавиатуры через срезы `kb.InlineKeyboard[1:len-1]` / `len-1`, хрупкая при изменении `supportKeyboard` | Да |
| BOT-12 | medium | `partners.go` + `messages.go` | Партнёрские ссылки только из `SiteBaseURL`, нет fallback на `t.me` (`partner_join_` deep link) | Нет |
| BOT-13 | medium | `partners.go` `partnerCard` + storage | Коды и начисления без пагинации (хардкод 5 записей, нет пager-ряда) | Да |
| BOT-14 | high | `widgets/interface.html` + `widget_templates.go` | Жёсткая зависимость от `window.TelegramWidget`; без WebApp — пустой экран мини-аппа | Нет |
| BOT-15 | medium | `miniapp.go` `syncMiniAppMenu` | При `SiteEnabled=false` кнопка меню «Кабинет» не сбрасывается и ведёт на мёртвый сайт | Да |
| BOT-18 | low | (новый экран) | Нет каталога акций/промокодов partner-программы | Да |

**Файлы созданы.** `D:\vivid-go-bot\BOT-11-18-rich-ui-findings.md` — полный отчёт с JSON-массивом findings, подробным описанием, предложенным кодом с путями и строками, примерами rich-разметки и рисками регресса для каждого finding.

**Проблемы.** ripgrep не имеет прав на выполнение в этой среде — поиск по коду выполнен через `grep` в MSYS bash и `read_file`; все номера строк сведены с реальными чтениями файлов. Исходный код не менялся по требованию задачи.

**Следующие шаги.** Применить безопасные исправления (BOT-11, BOT-13, BOT-15, BOT-18) после согласования; для BOT-12 и BOT-14 уточнить требования к deep-link обработчику `partner_join_` и контракту шаблонов виджета перед правкой.