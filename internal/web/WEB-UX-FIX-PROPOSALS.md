# WEB-UX/FIX: предложения по исправлениям (партнёрский кабинет, тикеты, админка)

Контекст: commit 2ca6666, зоны partner/support/admin. Исходный код не правился — это предложение к ревью и применению.
Источники: `internal/web/templates/partner.html`, `internal/web/static/ticket-live.js`, `internal/web/templates/support.html`, `internal/web/templates/ticket.html`, `internal/web/templates/admin_plans.html`.

## Массив findings

```json
[
  {
    "component": "internal/web/templates/partner.html",
    "finding_id": "WEB-4",
    "severity": "medium",
    "proposed_fix": "Заменить Literal-плейсхолдер «КОД» на реальный код партнёра (переменная хендлера, например `.Data.PartnerCode` или первый активный код из `.Data.Codes`), оставив явно помеченный пример только если переменной нет. Добавить кнопку «Копировать ссылку» (Clipboard API) и `aria-label` для блока примеров, чтобы скриноридер не читал нерабочую ссылку как инструкцию.",
    "evidence": "Строки 91–93: `<code>{{.Data.SiteURL}}/?ref=КОД</code>` и `<code>https://t.me/{{.Data.BotUsername}}?start=promo_КОД</code>` — буквально «КОД», который не работает при копировании пользователем.",
    "confidence": "high",
    "can_apply_safely": true
  },
  {
    "component": "internal/web/static/ticket-live.js",
    "finding_id": "WEB-6",
    "severity": "medium",
    "proposed_fix": "Добавить `source.onerror` с экспоненциальным бэкоффом (2 → 4 → 8 с, плафон 30 с), `source.onopen` для сброса бэкоффа, `source.close()` при `pagehide`/`beforeunload`, и флаг `reconnecting`, чтобы при обрывах соединения поток обновлений восстанавливался сам, а не замирал навсегда.",
    "evidence": "Строка 75: `var source = new EventSource(...)` — нет обработчиков `onerror`/`onopen` и логики переподключения.",
    "confidence": "high",
    "can_apply_safely": true
  },
  {
    "component": "internal/web/templates/support.html, internal/web/templates/ticket.html",
    "finding_id": "WEB-7",
    "severity": "medium",
    "proposed_fix": "Добавить `<input type=\"file\" name=\"attachments\" multiple accept=\"image/*,application/pdf,.doc,.docx,.zip\">` в форму создания обращения (support.html строки 18–27 и 30–39) и в форму ответа в тикете (ticket.html строки 29–34), с `enctype=\"multipart/form-data\"` у форм и отображением имён выбранных файлов. Скачивание вложений в `ticket-live.js` уже есть (строки 63–69) — оставить как есть. Обратите внимание: UI-изменение безопасно само по себе, но не работает без бэкенд-поддержки multipart-загрузки.",
    "evidence": "В support.html и ticket.html формы ввода сообщения не содержат file-полей; вложения можно получить только через бота/Telegram.",
    "confidence": "high",
    "can_apply_safely": true
  },
  {
    "component": "internal/web/templates/ticket.html",
    "finding_id": "WEB-11",
    "severity": "low",
    "proposed_fix": "Переименовать кнопку в «Выдать компенсацию: 3 дня подписки», добавить `aria-describedby`, указывающий на поясняющий абзац, и обёртку с `onsubmit`, вызывающей `window.confirm` (или отдельное диалоговое подтверждение). Текст абзаца сделать явным: «Одна компенсация на обращение — 3 дня подписки клиенту. Отменить нельзя.»",
    "evidence": "Строка 11: `<button type=\"submit\" class=\"btn btn-ghost\">Компенсация · 3 дня</button>` — неясно, за что выдают, на какой срок и обратимо ли действие.",
    "confidence": "high",
    "can_apply_safely": true
  },
  {
    "component": "internal/web/templates/ticket.html",
    "finding_id": "WEB-12",
    "severity": "medium",
    "proposed_fix": "В выборе сотрудника использовать внутренний ID сотрудника (`{{.ID}}`) в `value` option, а Telegram ID показывать только в подписи (`{{.DisplayName}} · Telegram {{.TelegramID}}`) или убрать из UI вовсе. Не передавать внутренний идентификатор Telegram в качестве цели переадресации.",
    "evidence": "Строка 1: `<option value=\"{{.TelegramID}}\">{{.DisplayName}} · {{.TelegramID}}</option>` — внутренний Telegram ID попадает в HTML и уходит на сервер при передаче обращения.",
    "confidence": "high",
    "can_apply_safely": true
  },
  {
    "component": "internal/web/templates/admin_plans.html",
    "finding_id": "WEB-13",
    "severity": "low",
    "proposed_fix": "У Цену сделать десятичной: `type=\"number\" min=\"0\" step=\"0.01\"` и значение с двумя знаками (например, `{{printf \"%.2f\" .Price}}` или отдельные поля рубли/копейки). То же самое для полей цены пакетов устройств (строка 4) и форм добавления тарифа/пакета (строки 2–3). Добавить подсказку «рубли.копейки».",
    "evidence": "Строки 2–4: `<input name=\"price\" type=\"number\" min=\"1\" value=\"{{.Price.Rubles}}\" required>` — только целые рубли, нет `step`, дробные цены ввести нельзя.",
    "confidence": "high",
    "can_apply_safely": true
  }
]
```

## Разбор по finding с путями, строками, кодом и влиянием на доступность

### WEB-4 — реферальные ссылки с плейсхолдером КОД (partner.html, строки 91–93)

**Проблема.** Блок «Ссылки для приглашений» отображает буквальный текст `?ref=КОД` и `start=promo_КОД`. Пользователь копирует нерабочую ссылку, переходы не считаются, код не применяется.

**Предложенные изменения.**
1. В `internal/web/templates/partner.html` строки 91–93 заменить `КОД` на переменную хендлера (если `.Data.PartnerCode` не передаётся — добавить её в `partner.go` или использовать первый активный код из `.Data.Codes`):
```html
<p class="muted small" aria-label="Ваши реферальные ссылки для приглашений">Ссылки для приглашений:
  <code>{{.Data.SiteURL}}/?ref={{.Data.PartnerCode}}</code>{{if .Data.BotUsername}} и
  <code>https://t.me/{{.Data.BotUsername}}?start=promo_{{.Data.PartnerCode}}</code>{{end}}
  <button class="btn btn-ghost btn-sm" type="button" onclick="copyRef(this)">Копировать</button>
</p>
```
2. Добавить скрипт `copyRef` (Clipboard API с фолбэком на `execCommand`).
3. Если реального кода нет, оставить пример, но пометить: `<span class="example" aria-hidden="true">?ref=КОД — замените КОД на свой промокод</span>`.

**Влияние на доступность.** Скриноридеры перестанут озвучивать нерабочий пример как инструкцию; кнопка копирования снижает ошибку ручного ввода (достижение WCAG 2.1 — help avoid mistakes).

### WEB-6 — EventSource без переподключения (ticket-live.js, строка 75)

**Проблема.** `new EventSource(...)` без обработки обрыва: при потере соединения (wi-fi, спящий режим, рестарт сервера) живая переписка замирает навсегда — новые сообщения не приходят до ручной перезагрузки страницы.

**Предложенные изменения.** В `internal/web/static/ticket-live.js` после строки 75 добавить:
```js
var reconnectDelay = 2000, reconnectTimer = null, source = null;
function openSource() {
  if (source) source.close();
  source = new EventSource('/support/tickets/' + ticketID + '/updates');
  source.onopen = function () { reconnectDelay = 2000; };
  source.onmessage = function (event) { /* существующая логика */ };
  source.onerror = function () {
    source.close();
    reconnectTimer = setTimeout(openSource, reconnectDelay);
    reconnectDelay = Math.min(reconnectDelay * 2, 30000);
  };
}
openSource();
document.addEventListener('visibilitychange', function () {
  if (document.visibilityState === 'hidden' && source) source.close();
});
window.addEventListener('beforeunload', function () { if (source) source.close(); });
```
Существующий блок `source.onmessage` (строки 76–87) переносится внутрь `onopen`-конфигурации.

**Влияние на доступность.** Надёжная доставка обновлений в реальном времени — критично для пользователей с ограниченной моторикой, которым трудно повторять действия перезагрузки страницы.

### WEB-7 — нет вложений в веб-поддержке (support.html строки 18–27, 30–39; ticket.html строки 29–34)

**Проблема.** Формы создания обращения и ответа в тикете не позволяют прикрепить скриншот, чек или PDF — пользователя вынуждают переходить в бота/Telegram.

**Предложенные изменения.**
1. `internal/web/templates/support.html`, строки 18–27 (форма для авторизованных) и 30–39 (форма без входа): добавить перед кнопкой «Отправить»:
```html
<label for="attachments">Вложения (скриншот, чек, PDF, до 10 МБ)</label>
<input id="attachments" name="attachments" type="file" multiple accept="image/*,application/pdf,.doc,.docx,.zip">
<p id="attachment-list" class="muted small"></p>
```
и `enctype="multipart/form-data"` у `<form>`.
2. `internal/web/templates/ticket.html`, строки 29–34 (форма ответа): то же поле вложений.
3. Добавить небольшой скрипт, отображающий имена выбранных файлов в `#attachment-list`.
Скачивание вложений в `ticket-live.js` (строки 63–69) уже реализовано — оставить без изменений.

**Оговорка.** Без бэкенд-поддержки `multipart/form-data` на endpoints `/support` и `/support/tickets/:id` поля будут проигнорированы. UI-редактирование безопасно, функциональность требует согласования с бэкендом.

**Влияние на доступность.** Пользователи с нарушениями зрения или моторики часто скриншотят экран — возможность прикрепить файл в вебе убирает обязательный переход в сторонний мессенджер.

### WEB-11 — двусмысленная кнопка компенсации (ticket.html, строка 11)

**Проблема.** Кнопка «Компенсация · 3 дня» не говорит: за что выдают, что именно получает клиент, обратимо ли действие. Риск случайного нажатия и ошибочной выдачи.

**Предложенные изменения.** `internal/web/templates/ticket.html`, строка 11:
```html
<form method="post" action="/support/tickets/{{.Data.Ticket.ID}}/compensate"
      onsubmit="return confirm('Выдать одну компенсацию: 3 дня подписки клиенту. Отменить нельзя. Продолжить?')">
  <input type="hidden" name="csrf" value="{{.CSRF}}">
  <button type="submit" class="btn btn-ghost btn-compensate"
          aria-describedby="compensate-desc">Выдать компенсацию: 3 дня подписки</button>
  <p id="compensate-desc" class="muted small">Одна компенсация на обращение — 3 дня подписки клиенту. Отменить нельзя.</p>
</form>
```
Визуально выделить кнопку (например, `.btn-compensate` с иным оттенком), чтобы не сливалась с призрачными действиями.

**Влияние на доступность.** `aria-describedby` связывает кнопку с пояснением; диалог подтверждения снижает вероятность ошибки (WCAG —防止 ошибок при действиях с последствиями).

### WEB-12 — Telegram ID в выборе сотрудника (ticket.html, строка 1)

**Проблема.** В выпадающем списке сотрудников `value` option — `{{.TelegramID}}`, и идентификатор отображается в подписи. Внутренний идентификатор мессенджера попадает в HTML клиента и уходит на сервер при передаче обращения — лишняя экспозиция персональных данных.

**Предложенные изменения.** `internal/web/templates/ticket.html`, строка 1:
```html
<label>Передать сотруднику
  <select name="target">
    {{range .Data.StaffMembers}}
    <option value="{{.ID}}">{{.DisplayName}}{{if .TelegramID}} · Telegram {{.TelegramID}}{{end}}</option>
    {{end}}
  </select>
</label>
```
При условии, что хендлер `/support/tickets/:id/staff` принимает внутренний `.ID` вместо Telegram ID (иначе нужно синхронизировать контракт с бэкендом).

**Влияние на доступность.** Минимизация персональных данных в DOM — косвенно защиту пользователей (сотрудников) от сбора данных через страницу поддержки.

### WEB-13 — цены тарифов только целыми рублями (admin_plans.html, строки 2–4)

**Проблема.** Поле цены: `type="number" min="1"` без `step` и значение `{{.Price.Rubles}}` (целое). Цена вроде 299,50 ₽ ввести нельзя — только целые рубли.

**Предложенные изменения.** `internal/web/templates/admin_plans.html`:
- Строка 2 (редактирование тарифа): `<input name="price" type="number" min="0" step="0.01" value="{{printf "%.2f" .Price}}" required>` — plus hint `placeholder="0.00"`.
- Строка 4 (пакеты устройств): аналогично `<input name="price" type="number" min="0" step="0.01" ...>`.
- Строки 2–3 (формы добавления тарифа и пакета): то же самое для `<input name="price" ... placeholder="Рублей">`.
- Добавить `<small class="muted">в рублях, копейки через точку</small>` после поля цены.

Предполагается, что бэкенд примет десятичную строку; если хендлер ожидает только整数 рублей — согласовать изменение контракта.

**Влияние на доступность.** Корректное ввод дробных сумм без ручных обходных путей; `step="0.01"` удобен для клавиатурного управления и скриноридеров.

## Summary

| Finding | Component | Severity | Уверенность | Безопасно применять | Требует бэкенда |
|---------|-----------|----------|-------------|---------------------|-----------------|
| WEB-4 | partner.html:91–93 | medium | high | да | да (переменная кода в хендлере) |
| WEB-6 | ticket-live.js:75 | medium | high | да | нет |
| WEB-7 | support.html:18–40, ticket.html:29–34 | medium | high | да (UI) | да (multipart endpoints) |
| WEB-11 | ticket.html:11 | low | high | да | нет |
| WEB-12 | ticket.html:1 | medium | high | да | да (contrat staff ID) |
| WEB-13 | admin_plans.html:2–4 | low | high | да | желательно (десятичные цены) |

Итого: 6 finding (2 medium + 2 medium + 2 low). Все изменения локальны (шаблоны + один JS-файл), откат тривиальен (git revert по файлам). Критичных блокеров нет; приоритет реализации — WEB-6 и WEB-4 (разрывают 핵심ные сценарии: живая поддержка и реферальная программа), затем WEB-7, WEB-12, WEB-11, WEB-13.