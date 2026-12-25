# Graph Report - vivid-go-bot  (2026-12-26)

## Corpus Check
- 441 files · ~270,301 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 26 file(s) not represented in the graph (top: (none) 7, .woff2 6, .patch 5)

## Summary
- 3487 nodes · 20361 edges · 129 communities (106 shown, 23 thin omitted)
- Extraction: 81% EXTRACTED · 19% INFERRED · 0% AMBIGUOUS · INFERRED: 3912 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `e07355ee`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- vivid/main.go
- Bot
- client.go
- time.Time
- CreateRequest
- DB
- mdhtml.go
- Service
- net/http.Request
- testing.T
- FromRubles
- testServer
- keyboard
- Money
- net/http.ResponseWriter
- time.Time
- checkout-summary.test.cjs
- PromoCode
- config_test.go
- grafana
- backup
- with
- doctor.go
- go_pkg_os
- Server
- app
- .subjectFrom
- context.Context
- newRenderer
- document.go
- botformat/format.go
- .cardAction
- Ядерные пакеты (`internal/`)
- legal_test.go
- Order
- theme.go
- .Current
- app
- .Verify
- steps
- .handleCallback
- scrape_configs
- app
- render.go
- .routes
- .connectPage
- Settings
- StarsProvider
- Event
- with
- transport/rich.go
- mdhtml_test.go
- .Verify
- Список решений и компромиссов
- Assistant
- New
- docker-smoke.py
- QuotePrice
- Разбор по finding с путями, строками, кодом и влиянием на доступность
- Инфраструктура vivid-go-bot
- Обработка покупок и восстановление после сбоев
- Error
- llm.go
- environment
- Переключение Python → Go
- route
- vivid.sh
- go
- legal.go
- github.com/mymmrac/telego/telegoapi.RequestData
- rules
- README.md
- theme_pages.go
- services
- cards.go
- go_pkg_sort
- install.sh
- New
- .panelWebhook
- Поддержка, продажи и эксплуатация
- vivid-go-bot
- База знаний сервиса
- tests
- Установка за 15 минут
- screen-lab.js
- smoke
- Кабинет, подключение и путь клиента
- TestPanelSignatureUsesRawBody
- mdhtml/rich.go
- app
- customer-flow.md
- Темы лендинга и кабинета
- healthcheck
- Исправления пользовательских сценариев
- Совместимость с Python и обновлённая поддержка
- Операции в основном legacy-интерфейсе
- Разделение бота покупок и бота поддержки
- Берлога — резервная тема для сверки
- environment
- Интерфейс бота и пульт оператора
- Development-стенд Go
- Воронка продаж подписки
- Диалог поддержки и юридические страницы
- Встроенные юридические документы
- Winback-цепочка
- TestMiniAppLoginUsesSignedAccountAndPartitionedCookies
- winbackOptionsFromEnv
- static/ticket-live.js
- berloga/ticket-live.js
- server-deploy.sh
- quoteUsername
- theme-new.sh
- Берлога — оформление Python в Go
- backup-db.sh
- python-go-practical-review.md
- update
- backup.sh
- restore-check.sh
- github.com/toonbr1me/vivid-go-bot

## God Nodes (most connected - your core abstractions)
1. `DB` - 317 edges
2. `Bot` - 260 edges
3. `Server` - 156 edges
4. `Open()` - 144 edges
5. `Service` - 114 edges
6. `keyboard()` - 110 edges
7. `button()` - 108 edges
8. `Money` - 106 edges
9. `testServer()` - 70 edges
10. `Subject` - 68 edges

## Surprising Connections (you probably didn't know these)
- `Стек` --references--> `Money`  [INFERRED]
  README.md → internal/domain/money.go
- `Из графа graphify (требуют проверки)` --references--> `Bot`  [INFERRED]
  knowledge/open-questions.md → internal/bot/bot.go
- `6. Проверки сценариев` --references--> `TestLegacyPurchaseConnectionSupportAndRestartJourney()`  [INFERRED]
  docs/customer-flow.md → internal/bot/legacy_lifecycle_test.go
- `Какие риски проверяются` --references--> `TestLegacyPurchaseConnectionSupportAndRestartJourney()`  [INFERRED]
  docs/testing.md → internal/bot/legacy_lifecycle_test.go
- `3. Подсказки по состоянию` --references--> `GuideCustomer()`  [INFERRED]
  docs/customer-experience.md → internal/domain/customer.go

## Import Cycles
- 2-file cycle: `internal/storage/accounts_test.go -> internal/storage/campaigns_test.go -> internal/storage/accounts_test.go`
- 2-file cycle: `internal/storage/accounts_test.go -> internal/storage/customer_experience_test.go -> internal/storage/accounts_test.go`
- 2-file cycle: `internal/storage/accounts_test.go -> internal/storage/customer_regression_test.go -> internal/storage/accounts_test.go`
- 2-file cycle: `internal/storage/accounts_test.go -> internal/storage/legacy_operations_test.go -> internal/storage/accounts_test.go`
- 2-file cycle: `internal/storage/accounts_test.go -> internal/storage/product_operations_test.go -> internal/storage/accounts_test.go`
- 2-file cycle: `internal/storage/accounts_test.go -> internal/storage/recurring_safety_test.go -> internal/storage/accounts_test.go`
- 2-file cycle: `internal/storage/accounts_test.go -> internal/storage/stat_period_test.go -> internal/storage/accounts_test.go`
- 2-file cycle: `internal/storage/accounts_test.go -> internal/storage/storage_test.go -> internal/storage/accounts_test.go`
- 2-file cycle: `internal/storage/accounts_test.go -> internal/testdb/testdb.go -> internal/storage/accounts_test.go`
- 2-file cycle: `internal/storage/campaigns_test.go -> internal/storage/customer_experience_test.go -> internal/storage/campaigns_test.go`
- 2-file cycle: `internal/storage/campaigns_test.go -> internal/storage/customer_regression_test.go -> internal/storage/campaigns_test.go`
- 2-file cycle: `internal/storage/campaigns_test.go -> internal/storage/legacy_operations_test.go -> internal/storage/campaigns_test.go`
- 2-file cycle: `internal/storage/campaigns_test.go -> internal/storage/product_operations_test.go -> internal/storage/campaigns_test.go`
- 2-file cycle: `internal/storage/campaigns_test.go -> internal/storage/recurring_safety_test.go -> internal/storage/campaigns_test.go`
- 2-file cycle: `internal/storage/campaigns_test.go -> internal/storage/stat_period_test.go -> internal/storage/campaigns_test.go`
- 2-file cycle: `internal/storage/campaigns_test.go -> internal/storage/storage_test.go -> internal/storage/campaigns_test.go`
- 2-file cycle: `internal/storage/campaigns_test.go -> internal/testdb/testdb.go -> internal/storage/campaigns_test.go`
- 2-file cycle: `internal/storage/customer_experience_test.go -> internal/storage/customer_regression_test.go -> internal/storage/customer_experience_test.go`
- 2-file cycle: `internal/storage/customer_experience_test.go -> internal/storage/legacy_operations_test.go -> internal/storage/customer_experience_test.go`
- 2-file cycle: `internal/storage/customer_experience_test.go -> internal/storage/product_operations_test.go -> internal/storage/customer_experience_test.go`

## Communities (129 total, 23 thin omitted)

### Community 0 - "vivid/main.go"
Cohesion: 0.15
Nodes (12): deliveryMark, deliveryMarkKey, incomingMessageKey, keepMessageKey, newCardKey, promoPlanKey, ticketRefKey, subjectBackfill (+4 more)

### Community 1 - "Bot"
Cohesion: 0.10
Nodes (10): Bot, ticketListPosition, isFatalTokenError(), TestLegacyFailedScreenPersistenceKeepsCommandAndPreviousInterface(), deepLinkArg(), parsePollOptions(), TestDirectSupportContactDoesNotRequireATopic(), ticketUpdateKeyboard() (+2 more)

### Community 2 - "client.go"
Cohesion: 0.04
Nodes (41): journeyPanel, lifecyclePanel, supportProfilePanel, unavailableDeviceListPanel, widgetSnapshotPanel, serviceSubscriptionURL(), decodeUser(), decodeUsers() (+33 more)

### Community 3 - "time.Time"
Cohesion: 0.07
Nodes (19): grantDeviceSlots(), readStep(), creditPartnerReward(), partnerRewardCount(), recordPromoActivation(), usePromo(), addPendingBonus(), incrementReferralReward() (+11 more)

### Community 4 - "CreateRequest"
Cohesion: 0.22
Nodes (7): errorText(), majorString(), TestStarsPayloadRoundTrip(), StarsPayload(), CreateRequest, Link, safetyGateway

### Community 5 - "DB"
Cohesion: 0.03
Nodes (47): TestExpiryReminderRetriesFailedDelivery(), TestExpiryReminderDescribesAutomaticChargeInsteadOfAnotherPurchase(), TestWebInvoicesAndExpiryUseNewlyLinkedTelegram(), observedEvery(), remindNotConnected(), retentionReminders(), sendEngagement(), every() (+39 more)

### Community 6 - "mdhtml.go"
Cohesion: 0.17
Nodes (26): blockEnd(), codeBlock(), escape(), indentWidth(), inline(), isDivider(), isSpace(), languageClass() (+18 more)

### Community 7 - "Service"
Cohesion: 0.06
Nodes (27): Checkout, Plan, PromoResolution, ProvisioningProfile, ProvisionResult, Subject, Catalogue(), giftDevices() (+19 more)

### Community 8 - "net/http.Request"
Cohesion: 0.14
Nodes (5): parseOrderFilter(), firstString(), OrderFilter, OrderPage, RefundCase

### Community 9 - "testing.T"
Cohesion: 0.03
Nodes (122): TestConfiguredStyleOverridesPreviousUserPreference(), supportCallback(), TestCardDoesNotLoseLongSingleLineMessages(), ptrBotID(), TestTicketCardRejectsForeignOwnerAndKeepsLongHistory(), TestSupportBotAcceptsOnlySupportCallbacks(), TestTicketExpandableTranscriptKeepsAnOrdinaryConversationTogether(), cardHTML() (+114 more)

### Community 10 - "FromRubles"
Cohesion: 0.04
Nodes (73): PromoOutcome, PriceText(), TestPriceText(), TestPriceTextKeepsAmountTogether(), FromRubles(), TestMoneyString(), PartnerRewardAmount(), TestPartnerRewardAmountExcludesRenewal() (+65 more)

### Community 11 - "testServer"
Cohesion: 0.07
Nodes (67): TestPartnerPromoDeepLinkCountsVisitAndClient(), RewardValueFromInput(), TestRewardValueFromInput(), TestAppearanceSaveRequiresOwnerCSRFAndValidTokens(), TestExperiencePagesRespectRoles(), TestUnpaidOrderCannotBeRetried(), TestAdminFunnelPageUsesSelectedPeriod(), sessionCookieFor() (+59 more)

### Community 12 - "keyboard"
Cohesion: 0.06
Nodes (46): BOT-11 — Ручная пересборка клавиатуры в supportScreen, menuConditions, ticketConversation, ticketThreadPage, firstRunes(), TestCopyHandoffKeepsTheActiveCardAndUsesUnprotectedMessage(), TestPrivateLocalActionsAreSplitWithoutLosingPayloads(), nativeCardScreen() (+38 more)

### Community 13 - "Money"
Cohesion: 0.04
Nodes (36): DeviceRenewal, Money, Partner, PartnerReward, PartnerSignupInvite, parseMoney(), TestMoneyRubles(), RewardValueText() (+28 more)

### Community 14 - "net/http.ResponseWriter"
Cohesion: 0.11
Nodes (9): deviceError(), normalizeCode(), randomBytes(), randomToken(), panelUsername(), purchaseError(), trialError(), localPath() (+1 more)

### Community 15 - "time.Time"
Cohesion: 0.06
Nodes (26): inputState, AccessDevice, DevicePack, DeviceQuote, DeviceSlotView, PartnerAttribution, PartnerInviteCode, SortedDevicePacks() (+18 more)

### Community 16 - "checkout-summary.test.cjs"
Cohesion: 0.05
Nodes (31): assert, fs, initial, source, {test}, vm, assert, code (+23 more)

### Community 17 - "PromoCode"
Cohesion: 0.15
Nodes (7): PartnerSummary, PromoCode, NormalizePromoCode(), scanPromo(), promoError(), adminPartners, adminPromos

### Community 18 - "config_test.go"
Cohesion: 0.10
Nodes (32): Source, TestBotStyleAndRecurringDefaults(), TestHTMLTemplateCannotEscapeItsDirectory(), contains(), fallback(), Load(), NewSource(), ParseBytes() (+24 more)

### Community 19 - "grafana"
Cohesion: 0.05
Nodes (43): command, container_name, image, mem_limit, mem_reservation, network_mode, restart, volumes (+35 more)

### Community 20 - "backup"
Cohesion: 0.05
Nodes (42): command, depends_on, env_file, environment, healthcheck, image, restart, volumes (+34 more)

### Community 21 - "with"
Cohesion: 0.05
Nodes (41): concurrency, cancel-in-progress, group, CGO_ENABLED, DATABASE_URL, POSTGRES_DB, POSTGRES_PASSWORD, POSTGRES_USER (+33 more)

### Community 22 - "doctor.go"
Cohesion: 0.12
Nodes (25): 1. Совместимость исторических статусов — P1, connectFunc, database, failingHTTP, httpDoer, result, runner, status (+17 more)

### Community 23 - "go_pkg_os"
Cohesion: 0.07
Nodes (45): textsPtr(), TestExpiredMenuUsesInactiveLayout(), containsString(), menuState(), Default(), Load(), mergeMenu(), DefaultMenuButtons() (+37 more)

### Community 24 - "Server"
Cohesion: 0.08
Nodes (9): constantTimeEqual(), hashToken(), newLiveHub(), parseTrustedProxies(), JobHealth, googleIdentity, liveHub, operationHealth (+1 more)

### Community 25 - "app"
Cohesion: 0.07
Nodes (37): depends_on, env_file, healthcheck, image, logging, ports, restart, volumes (+29 more)

### Community 26 - ".subjectFrom"
Cohesion: 0.12
Nodes (10): PlanDevicesTotal(), customerOrderNext(), safeSupportField(), supportChecks(), orderBelongsTo(), firstRunes(), newRateLimiter(), stateFrom() (+2 more)

### Community 27 - "context.Context"
Cohesion: 0.03
Nodes (43): SupportTopic, broadcastStatus(), deliveryResult(), parseBroadcast(), shortID(), TestBroadcastRejectsInactivePromoAndRevokedSender(), TestBroadcastTextAndDeliveryClassification(), TestLegacyBroadcastWizardAndRestartWorker() (+35 more)

### Community 28 - "newRenderer"
Cohesion: 0.07
Nodes (39): TestSalesFunnelUsesExistingEventsAndPaymentHistory(), ParseStatsPeriod(), StatsPeriods(), TestStatsPeriodSelection(), TestAdminClarityBothBrands(), buildAdminFunnelSteps(), buildAdminWinbackSteps(), funnelConversion() (+31 more)

### Community 29 - "document.go"
Cohesion: 0.14
Nodes (15): BOT-12 — Партнёрская ссылка без fallback на t.me, BOT-13 — Коды и начисления без пагинации, BOT-14 — Мини-апп зависит от window.TelegramWidget, BOT-18 — Нет экрана каталога акций, Summary, Массив findings, Подробный разбор по finding, Результаты проверки rich-UI: партнёры, мини-апп, дополнительные функции (+7 more)

### Community 30 - "botformat/format.go"
Cohesion: 0.07
Nodes (30): BytesText(), CurrencySymbol(), DateText(), DateTimeText(), DaysLeft(), DaysWord(), DevicesWord(), EscapeHTML() (+22 more)

### Community 31 - ".cardAction"
Cohesion: 0.06
Nodes (35): cardState, connectPlatform, PreviewScreen, disabledPreview(), ignoreNotModified(), isMarkupError(), connectionPlatform(), TestClassicConnectionJourneyKeepsNativeTransport() (+27 more)

### Community 32 - "Ядерные пакеты (`internal/`)"
Cohesion: 0.05
Nodes (23): 1. Состояние заказа, OrderProgress, PaymentOption, PlanProfile, RecurringAgreement, GuideCustomer(), TestCustomerGuidancePrioritizesPaidIssuanceOverAnotherPurchase(), TestCustomerGuidanceStates() (+15 more)

### Community 33 - "legal_test.go"
Cohesion: 0.18
Nodes (11): newOAuthStates(), TestThemeCustomPageRequiresLogin(), publicTestServer(), TestBerlogaLegalRoutesStillRender(), TestBuiltinLegalPagesRenderBrandAndSections(), TestExternalLegalURLsKeepRedirectBehavior(), TestLegacyLegalTextStillOverridesDefaults(), TestThemeLegalDataOverridesBuiltinDocument() (+3 more)

### Community 34 - "Order"
Cohesion: 0.10
Nodes (11): Баланс и доступ, Order, TestExpiryReminderUsesLatestSubscription(), TestCompensationPanelFailureKeepsQuotaAndResumesSameOrder(), nullStringPtr(), TestOperationsFindsOldPaidOrdersOutsideRecentPage(), createOrder(), scanOrder() (+3 more)

### Community 35 - "theme.go"
Cohesion: 0.17
Nodes (17): Theme, WidgetPreviewAssets, export(), main(), contrast(), Default(), Load(), Parse() (+9 more)

### Community 36 - ".Current"
Cohesion: 0.07
Nodes (24): subscriptionWidgetData, Access, CustomerGuidance, PlanQuote, calendarDate(), bytesText(), dateText(), daysLeft() (+16 more)

### Community 37 - "app"
Cohesion: 0.08
Nodes (31): depends_on, env_file, healthcheck, image, logging, ports, restart, volumes (+23 more)

### Community 38 - ".Verify"
Cohesion: 0.21
Nodes (13): decodeJSON(), jsonString(), moneyFromMajor(), parseISOTime(), parseMajorCents(), TestJSONStringKeepsDecimals(), TestMoneyFromMajorKeepsCents(), TestParseMajorCents() (+5 more)

### Community 39 - "steps"
Cohesion: 0.06
Nodes (31): concurrency, cancel-in-progress, group, env, if, runs-on, steps, timeout-minutes (+23 more)

### Community 40 - ".handleCallback"
Cohesion: 0.15
Nodes (5): checkoutError(), deviceError(), supportTicketOwned(), ticketListPage(), isWidgetUnsupported()

### Community 41 - "scrape_configs"
Cohesion: 0.07
Nodes (29): alerting, alertmanagers, static_configs, credentials, type, password, username, monitor (+21 more)

### Community 42 - "app"
Cohesion: 0.07
Nodes (29): build, depends_on, env_file, environment, ports, restart, volumes, condition (+21 more)

### Community 43 - "render.go"
Cohesion: 0.08
Nodes (30): TestBrokenBlocksFailStart(), TestThemeBlocksReplaceBuiltIn(), TestThemeBuildsDefaultBlocks(), TestExampleFilesAreValid(), iconSVG(), buildBlocks(), bytesText(), cssVariables() (+22 more)

### Community 44 - ".routes"
Cohesion: 0.22
Nodes (4): catalogueID(), telegramIDOf(), ticketOwned(), adminSession

### Community 45 - ".connectPage"
Cohesion: 0.21
Nodes (9): ConnectionPlatform, ConnectionPlatformFor(), ConnectionPlatforms(), importDeepLink(), connectionImportURL(), exportExperiencePreview(), TestCustomerExperienceTemplates(), isHTTPURL() (+1 more)

### Community 46 - "Settings"
Cohesion: 0.05
Nodes (44): BOT-15 — Старая кнопка меню при SiteEnabled=false, InvoiceLinker, role, main(), serveLab(), loadDotEnv(), TestLoadDotEnv(), TestLoadDotEnvMissingFile() (+36 more)

### Community 47 - "StarsProvider"
Cohesion: 0.09
Nodes (4): TestGiftInvoiceExistsBeforeProviderAndIsNotClaimableBeforePayment(), StarsProvider, storedOrderProvider, YooKassaProvider

### Community 48 - "Event"
Cohesion: 0.26
Nodes (5): TestReconcileProviderConfirmsAmountAndIdentity(), headerValue(), Event, paymentChecker, Status

### Community 49 - "with"
Cohesion: 0.08
Nodes (23): runs-on, steps, timeout-minutes, jobs, docker, name, on, push (+15 more)

### Community 50 - "transport/rich.go"
Cohesion: 0.21
Nodes (13): IsNotModified(), IsUnsupported(), messagePayload(), New(), newServer(), TestEditIgnoresNotModified(), TestEditPutsMessageID(), TestSendPutsRichMessage() (+5 more)

### Community 51 - "mdhtml_test.go"
Cohesion: 0.24
Nodes (13): Chunks(), Render(), balanced(), TestChunksEmpty(), TestChunksRespectLimit(), TestChunksSplitSingleLine(), TestPlain(), TestRenderBlocks() (+5 more)

### Community 52 - ".Verify"
Cohesion: 0.24
Nodes (9): newAPIClient(), NewPlategaProvider(), TestPlategaPaidCallbackRequiresCompletePaymentFacts(), TestPlategaSubscriptionActivationAloneDoesNotGrantPaidAccess(), TestPlategaChecksCredentials(), TestPlategaWithoutHeadersFails(), TestPlategaSubscriptionUsesDedicatedMethodAndCustomer(), apiClient (+1 more)

### Community 53 - "Список решений и компромиссов"
Cohesion: 0.17
Nodes (11): 10. Изоляция тестов, 1. Один процесс делает всё, 2. Деньги только в минорных единицах, 3. SQL пишется вручную, sqlc — заготовка, 4. Конфигурация: окружение плюс переопределения из БД, 6. Терпимый парсинг панели Remnawave, 7. Богатые сообщения Telegram с отказом на HTML, 8. Сессии и безопасность веб-интерфейса (+3 more)

### Community 54 - "Assistant"
Cohesion: 0.09
Nodes (13): New(), TestNotifyUserRendersMarkdown(), TestNotifyUserSplitsLongAnswer(), TestAssistantRejectsSensitiveHistoryBeforeCallingModel(), TestAssistantSendsRulesAsSystemMessage(), captureSender, countingWinbackSender, AITicket (+5 more)

### Community 55 - "New"
Cohesion: 0.07
Nodes (49): richRequest, TestBerlogaLegacyUsesBrandedRichMainAndSubscription(), New(), TestCheckoutToggleFiltersUnsupportedMethods(), TestSupportKeepsIncomingMessageAndConfirmsWithoutEchoingHistory(), TestCampaignWorkerSkipsChangedRecipientsAndSurvivesRestart(), TestDeviceDetailsReturnToTheirOriginalPage(), prepareCard() (+41 more)

### Community 56 - "docker-smoke.py"
Cohesion: 0.18
Nodes (6): account(), Browser, browser(), main(), NoRedirect, sql()

### Community 57 - "QuotePrice"
Cohesion: 0.20
Nodes (10): ApplyDiscount(), QuotePrice(), TestApplyDiscount(), TestQuotePrice(), 1. Бизнес-логика (высокий риск), 2. Веб-UX/UI (сайт), 5. Безопасность, Аудит vivid-go-bot: недостатки, ошибки и предложения по улучшению (+2 more)

### Community 58 - "Разбор по finding с путями, строками, кодом и влиянием на доступность"
Cohesion: 0.18
Nodes (10): Summary, WEB-11 — двусмысленная кнопка компенсации (ticket.html, строка 11), WEB-12 — Telegram ID в выборе сотрудника (ticket.html, строка 1), WEB-13 — цены тарифов только целыми рублями (admin_plans.html, строки 2–4), WEB-4 — реферальные ссылки с плейсхолдером КОД (partner.html, строки 91–93), WEB-6 — EventSource без переподключения (ticket-live.js, строка 75), WEB-7 — нет вложений в веб-поддержке (support.html строки 18–27, 30–39; ticket.html строки 29–34), WEB-UX/FIX: предложения по исправлениям (партнёрский кабинет, тикеты, админка) (+2 more)

### Community 59 - "Инфраструктура vivid-go-bot"
Cohesion: 0.20
Nodes (9): CI/CD (`.github/workflows/`), Зависимости (`go.mod`), Инфраструктура vivid-go-bot, Контейнеры (`Dockerfile`, `docker-compose.yml`), Конфигурация (`.env.example`), Наблюдаемость (`deploy/monitoring`), Окружения развёртывания (`deploy/`), Проверка (+1 more)

### Community 60 - "Обработка покупок и восстановление после сбоев"
Cohesion: 0.40
Nodes (4): Обработка покупок и восстановление после сбоев, Проверки, Уведомления и поддержка, Шлюзы

### Community 62 - "llm.go"
Cohesion: 0.23
Nodes (11): chatEndpoint(), errorText(), New(), TestChatEndpointBuildsOpenAICompatibleURL(), TestChatReportsModelError(), TestChatSendsRequestAndReadsAnswer(), TestClientDisabledWithoutModel(), chatRequest (+3 more)

### Community 64 - "environment"
Cohesion: 0.13
Nodes (15): environment, ADMIN_IDS, BOT_STYLE, BOT_TOKEN, BOT_USERNAME, BRAND_NAME, DATABASE_URL, METRICS_TOKEN (+7 more)

### Community 65 - "Переключение Python → Go"
Cohesion: 0.11
Nodes (17): Исправления совместимости, Объединённая Remnawave-панель, Откат, Оформление Берлоги, Переключение Python → Go, Порядок переключения, Размещение, Фактический результат (+9 more)

### Community 68 - "route"
Cohesion: 0.14
Nodes (13): global, resolve_timeout, receivers, name, telegram_configs, route, group_interval, group_wait (+5 more)

### Community 69 - "vivid.sh"
Cohesion: 0.41
Nodes (13): compose(), confirm(), create_backup(), die(), log(), rollback_update(), running_container(), vivid.sh script (+5 more)

### Community 70 - "go"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, emit_interface, emit_json_tags, out, package, sql_package, sql (+5 more)

### Community 71 - "legal.go"
Cohesion: 0.21
Nodes (10): legalDomain(), replaceLegalTokens(), TestLegalDefaultsHaveReferenceStructure(), themeLegalDocument(), validateLegalDefaults(), documentData, legalCookie, legalDoc (+2 more)

### Community 72 - "github.com/mymmrac/telego/telegoapi.RequestData"
Cohesion: 0.26
Nodes (5): failureCaller, miniAppCaller, refusedWidgetCaller, scriptedCaller, viewCaller

### Community 74 - "rules"
Cohesion: 0.17
Nodes (11): description, summary, groups, name, rules, severity, alert, annotations (+3 more)

### Community 75 - "README.md"
Cohesion: 0.22
Nodes (5): Platega, Автопродление, ЮKassa, Telegram Mini App, HTML-карточки Vivid

### Community 77 - "services"
Cohesion: 0.18
Nodes (10): env_file, image, volumes, internal, networks, default, services, db (+2 more)

### Community 78 - "cards.go"
Cohesion: 0.16
Nodes (8): cardButton, cardPage, cardStat, Screen(), splitScreenBlocks(), TestUniversalScreenPreservesCodeNewlines(), MascotAsset(), previewMascot()

### Community 79 - "go_pkg_sort"
Cohesion: 0.36
Nodes (6): broadcastEntityMarkdown(), broadcastMarkdown(), escapeBroadcastMarkdown(), Markdown(), TestBroadcastMarkdownPreservesTelegramEntities(), utf16Positions()

### Community 80 - "install.sh"
Cohesion: 0.36
Nodes (9): ask(), ask_required(), ask_secret(), die(), log(), provider_seen, run_root(), install.sh script (+1 more)

### Community 81 - "New"
Cohesion: 0.50
Nodes (5): LoadKnowledge(), TestKnowledgeAppendsToPrompt(), TestKnowledgeEmptyWithoutFiles(), TestKnowledgeReadsMainAndExtraFiles(), Knowledge

### Community 83 - ".panelWebhook"
Cohesion: 0.50
Nodes (3): panelEvent(), TestPanelEventParsingIsDefensive(), PanelEvent

### Community 85 - "Поддержка, продажи и эксплуатация"
Cohesion: 0.20
Nodes (9): Автоматические кампании, Доступ и настройки, Каталог, заказы и финансовые операции, Мониторинг и резервное копирование, Подарки, Поддержка, Поддержка, продажи и эксплуатация, Проверки (+1 more)

### Community 86 - "vivid-go-bot"
Cohesion: 0.12
Nodes (16): vivid-go-bot, Админка, Бот, Быстрый старт, Обязательные настройки, Отличия от Python-версии, Оформление и шаблоны, Партнёрская программа (+8 more)

### Community 87 - "База знаний сервиса"
Cohesion: 0.20
Nodes (9): База знаний сервиса, Возврат, Как подключиться, Ограничения, Оплата, Приглашения, Пробный период, Устройства (+1 more)

### Community 89 - "tests"
Cohesion: 0.22
Nodes (9): depends_on, condition, db, TEST_DATABASE_URL, tests, depends_on, environment, image (+1 more)

### Community 90 - "Установка за 15 минут"
Cohesion: 0.22
Nodes (8): Бэкапы, Обновления, Одна команда, Реверс-прокси, Требования, Удаление, Управление, Установка за 15 минут

### Community 91 - "screen-lab.js"
Cohesion: 0.44
Nodes (8): actionTarget(), choose(), colorVars(), feedback(), remember(), render(), selectedModel(), themeCSS()

### Community 92 - "smoke"
Cohesion: 0.25
Nodes (8): condition, app, smoke, command, depends_on, image, profiles, volumes

### Community 93 - "Кабинет, подключение и путь клиента"
Cohesion: 0.25
Nodes (8): 1. Кабинет, 2. Подключение, 3. Подсказки по состоянию, 4. Оплата, 5. Помощь, 6. Аналитика, Кабинет, подключение и путь клиента, Проверка

### Community 95 - "TestPanelSignatureUsesRawBody"
Cohesion: 0.50
Nodes (4): signPanel(), TestPanelSignatureUsesRawBody(), TestPanelWebhookAuthenticationAndDurableReplay(), verifyPanelSignature()

### Community 96 - "mdhtml/rich.go"
Cohesion: 0.15
Nodes (19): FuzzSupportPaginationPreservesText(), escapeAttr(), inlineMode(), insideWord(), headingLevel(), isButtonLine(), Rich(), richBlocks() (+11 more)

### Community 99 - "app"
Cohesion: 0.33
Nodes (7): build, image, volumes, context, dockerfile, app, build

### Community 100 - "customer-flow.md"
Cohesion: 0.15
Nodes (10): 2. Управление автопродлением, 3. Очередь проблем, 4. CI, 5. Обращения, 6. Проверки сценариев, Заказы, автопродление и поддержка, Linux / macOS и дополнительные режимы, Запуск на Windows (+2 more)

### Community 101 - "Темы лендинга и кабинета"
Cohesion: 0.29
Nodes (7): Локальное превью, Настройки темы, Общие компоненты и произвольные блоки, Создать свою тему за минуту, Страницы и каркасы, Темы лендинга и кабинета, Цвета и иконки

### Community 102 - "healthcheck"
Cohesion: 0.53
Nodes (6): healthcheck, healthcheck, interval, retries, test, timeout

### Community 104 - "Исправления пользовательских сценариев"
Cohesion: 0.20
Nodes (10): Исправления пользовательских сценариев, Кабинет и оплата, Ограничение сброса трафика, Поддержка и следующие действия, Подписки и переход между каналами, Права сотрудников, Проверки, TestStaffPermissionsFailClosed() (+2 more)

### Community 105 - "Совместимость с Python и обновлённая поддержка"
Cohesion: 0.33
Nodes (5): Telegram-поддержка, Платежи, Проверки, Совместимость с Python и обновлённая поддержка, Существующая база

### Community 106 - "Операции в основном legacy-интерфейсе"
Cohesion: 0.40
Nodes (5): Вебхук Remnawave, Компенсация поддержки, Операции в основном legacy-интерфейсе, Рассылки, Что перенесено из Python

### Community 107 - "Разделение бота покупок и бота поддержки"
Cohesion: 0.33
Nodes (5): Разделение бота покупок и бота поддержки, Совместимость и миграция, Условия запуска этапа 2, Цель, Этап 1 — подготовка границ

### Community 109 - "Берлога — резервная тема для сверки"
Cohesion: 0.33
Nodes (5): Берлога — резервная тема для сверки, Исходное описание, Локальный просмотр, Подключение, Файлы

### Community 111 - "environment"
Cohesion: 0.40
Nodes (5): PGDATABASE, PGHOST, PGPASSWORD, PGUSER, environment

### Community 112 - "Интерфейс бота и пульт оператора"
Cohesion: 0.40
Nodes (5): Интерфейс бота и пульт оператора, Каталог и локальный обзор, Копирование и проверка, Оформление, Пульт и быстрые действия

### Community 113 - "Development-стенд Go"
Cohesion: 0.40
Nodes (4): Development-стенд Go, Изоляция, Проверки, Эксплуатация

### Community 114 - "Воронка продаж подписки"
Cohesion: 0.40
Nodes (4): Воронка продаж подписки, Конверсия, Ограничения данных, Этапы и источники

### Community 115 - "Диалог поддержки и юридические страницы"
Cohesion: 0.40
Nodes (4): Production-проверка, Telegram, ToS, Privacy и cookies, Диалог поддержки и юридические страницы

### Community 116 - "Встроенные юридические документы"
Cohesion: 0.40
Nodes (4): Встроенные юридические документы, Маршруты, Подстановки, Приоритет переопределений

### Community 117 - "Winback-цепочка"
Cohesion: 0.40
Nodes (4): Winback-цепочка, Доставка и идемпотентность, Метрики и атрибуция, Настройки

### Community 118 - "TestMiniAppLoginUsesSignedAccountAndPartitionedCookies"
Cohesion: 0.38
Nodes (6): miniAppValues(), signMiniApp(), TestMiniAppLoginUsesSignedAccountAndPartitionedCookies(), TestMiniAppSignatureAndFreshness(), validateMiniAppData(), miniAppUser

### Community 119 - "winbackOptionsFromEnv"
Cohesion: 0.40
Nodes (5): parseWinbackBool(), parseWinbackDays(), TestWinbackOptionsFromEnv(), TestWinbackRejectsUnorderedDays(), winbackOptionsFromEnv()

### Community 120 - "static/ticket-live.js"
Cohesion: 0.60
Nodes (5): connect(), formatTime(), markRead(), render(), setStatus()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/toonbr1me/vivid-go-bot`, `provider_seen`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 587 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **23 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `DB` connect `DB` to `vivid/main.go`, `Bot`, `time.Time`, `Service`, `net/http.Request`, `testing.T`, `FromRubles`, `testServer`, `keyboard`, `Money`, `net/http.ResponseWriter`, `time.Time`, `PromoCode`, `Server`, `.subjectFrom`, `context.Context`, `newRenderer`, `.cardAction`, `Ядерные пакеты (`internal/`)`, `Order`, `theme.go`, `.Current`, `.handleCallback`, `.routes`, `Settings`, `StarsProvider`, `Список решений и компромиссов`, `Assistant`, `New`, `.panelWebhook`?**
  _High betweenness centrality (0.071) - this node is a cross-community bridge._
- **Are the 4 inferred relationships involving `DB` (e.g. with `God nodes (самые связанные абстракции)` and `Ядерные пакеты (`internal/`)`) actually correct?**
  _`DB` has 4 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/toonbr1me/vivid-go-bot`, `provider_seen` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `vivid/main.go` be split into smaller, more focused modules?**
  _Cohesion score 0.1475946275946276 - nodes in this community are weakly interconnected._
- **Why does `Server` connect `Server` to `vivid/main.go`, `DB`, `Service`, `net/http.Request`, `testServer`, `keyboard`, `net/http.ResponseWriter`, `time.Time`, `PromoCode`, `config_test.go`, `.subjectFrom`, `context.Context`, `Ядерные пакеты (`internal/`)`, `legal_test.go`, `.routes`, `.connectPage`, `Settings`, `legal.go`, `theme_pages.go`, `.panelWebhook`?**
  _High betweenness centrality (0.047) - this node is a cross-community bridge._
- **Are the 7 inferred relationships involving `Bot` (e.g. with `God nodes (самые связанные абстракции)` and `Архитектурные риски и спорные решения`) actually correct?**
  _`Bot` has 7 INFERRED edges - model-reasoned connections that need verification._
- **Should `Bot` be split into smaller, more focused modules?**
  _Cohesion score 0.09649122807017543 - nodes in this community are weakly interconnected._