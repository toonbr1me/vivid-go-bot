# Graph Report - vivid-go-bot  (2026-12-23)

## Corpus Check
- 433 files · ~258,657 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 21 file(s) not represented in the graph (top: (none) 7, .woff2 6, .page 4)

## Summary
- 3402 nodes · 22227 edges · 146 communities (118 shown, 28 thin omitted)
- Extraction: 81% EXTRACTED · 19% INFERRED · 0% AMBIGUOUS · INFERRED: 4151 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `691c3c1a`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- vivid/main.go
- Bot
- client.go
- time.Time
- Event
- context.Context
- mdhtml.go
- Service
- net/http.Request
- testing.T
- FromRubles
- testServer
- keyboard
- Money
- .flashRedirect
- time.Duration
- checkout-summary.test.cjs
- Subject
- config_test.go
- grafana
- backup
- with
- doctor.go
- go_pkg_os
- Server
- app
- .Current
- Ticket
- newRenderer
- Open
- botformat/format.go
- .cardAction
- RecurringAgreement
- legal_test.go
- Order
- theme.go
- .accessFor
- app
- Partner
- steps
- .showScreen
- scrape_configs
- app
- render.go
- .TicketByID
- .EnsureTelegramSubject
- run
- Registry
- Texts
- with
- transport/rich.go
- .deliverUI
- urlButton
- .SupportAccess
- Assistant
- New
- docker-smoke.py
- Settings
- client_test.go
- .CreateOrder
- TestAdminFunnelTemplateRendersInBuiltinAndBerlogaThemes
- TestPartnerCardShowsCabinetStatsAndRewardHistory
- llm.go
- .SendText
- environment
- Переключение Python → Go
- runWinbackReminders
- TestPythonOrdersMigrateWithoutReissuingOrCountingTrialsAsPurchases
- route
- vivid.sh
- go
- legal.go
- github.com/mymmrac/telego/telegoapi.RequestData
- richscreens_test.go
- rules
- README.md
- theme_pages.go
- services
- go_pkg_regexp
- go_pkg_sort
- install.sh
- New
- cards.go
- .ProcessPanelEvents
- TestMigrationsPreserveInterfaceAndRecurringState
- Поддержка, продажи и эксплуатация
- vivid-go-bot
- База знаний сервиса
- bot/format.go
- tests
- Установка за 15 минут
- screen-lab.js
- smoke
- Кабинет, подключение и путь клиента
- .Progress
- panel_webhook_test.go
- mdhtml/rich_test.go
- Poll
- Open
- app
- customer-flow.md
- Темы лендинга и кабинета
- healthcheck
- Заказы, автопродление и поддержка
- Исправления пользовательских сценариев
- Совместимость с Python и обновлённая поддержка
- Операции в основном legacy-интерфейсе
- Разделение бота покупок и бота поддержки
- Сайт
- Берлога — резервная тема для сверки
- clean_chat.go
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
- .operationHealth
- statusWriter
- berloga/ticket-live.js
- .syncMiniAppMenu
- server-deploy.sh
- quoteUsername
- theme-new.sh
- .SearchOrders
- Берлога — оформление Python в Go
- backup-db.sh
- python-go-practical-review.md
- update
- backup.sh
- restore-check.sh
- github.com/toonbr1me/vivid-go-bot

## God Nodes (most connected - your core abstractions)
1. `DB` - 309 edges
2. `Bot` - 253 edges
3. `Server` - 148 edges
4. `Open()` - 144 edges
5. `Service` - 109 edges
6. `keyboard()` - 108 edges
7. `button()` - 106 edges
8. `Money` - 102 edges
9. `testServer()` - 70 edges
10. `Subject` - 66 edges

## Surprising Connections (you probably didn't know these)
- `6. Проверки сценариев` --references--> `TestLegacyPurchaseConnectionSupportAndRestartJourney()`  [INFERRED]
  docs/customer-flow.md → internal/bot/legacy_lifecycle_test.go
- `Какие риски проверяются` --references--> `TestLegacyPurchaseConnectionSupportAndRestartJourney()`  [INFERRED]
  docs/testing.md → internal/bot/legacy_lifecycle_test.go
- `3. Подсказки по состоянию` --references--> `GuideCustomer()`  [INFERRED]
  docs/customer-experience.md → internal/domain/customer.go
- `Стек` --references--> `Money`  [INFERRED]
  README.md → internal/domain/money.go
- `1. Совместимость исторических статусов — P1` --references--> `status`  [INFERRED]
  docs/history/python-migration-rehearsal.md → internal/doctor/doctor.go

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

## Communities (146 total, 28 thin omitted)

### Community 0 - "vivid/main.go"
Cohesion: 0.20
Nodes (8): newCardKey, promoPlanKey, ticketRefKey, subjectBackfill, loginData, noticeData, sessionKey, settingField

### Community 1 - "Bot"
Cohesion: 0.06
Nodes (21): Bot, subscriptionWidgetData, ticketListPosition, isFatalTokenError(), broadcastStatus(), TestBroadcastRejectsInactivePromoAndRevokedSender(), TestLegacyBroadcastWizardAndRestartWorker(), deepLinkArg() (+13 more)

### Community 2 - "client.go"
Cohesion: 0.05
Nodes (29): journeyPanel, lifecyclePanel, supportProfilePanel, unavailableDeviceListPanel, widgetSnapshotPanel, decodeUser(), decodeUsers(), errf() (+21 more)

### Community 3 - "time.Time"
Cohesion: 0.05
Nodes (32): inputState, AccessDevice, PartnerAttribution, PartnerInviteCode, extendExpireAt(), TestExtendExpireAt(), reservedExpiry(), grantDeviceSlots() (+24 more)

### Community 4 - "Event"
Cohesion: 0.06
Nodes (36): TestReconcileProviderConfirmsAmountAndIdentity(), decodeJSON(), errorText(), headerValue(), jsonString(), majorString(), moneyFromMajor(), newAPIClient() (+28 more)

### Community 5 - "context.Context"
Cohesion: 0.06
Nodes (7): sweepDevices(), TestAppSettings(), TestCreateReferralIsOneTime(), TestPromoIntent(), DB, DeviceGrant, RefundCase

### Community 6 - "mdhtml.go"
Cohesion: 0.07
Nodes (58): Document(), Fact(), TestDocumentEscapesEveryUserControlledField(), TestDocumentKeepsConnectionStepsAndWarningsReadable(), TestEmptyDocumentNeverInventsSubscriptionFacts(), blockEnd(), Chunks(), codeBlock() (+50 more)

### Community 7 - "Service"
Cohesion: 0.09
Nodes (17): Checkout, Plan, ProvisionResult, Catalogue(), giftDevices(), daysWord(), accountIDPtr(), deref() (+9 more)

### Community 8 - "net/http.Request"
Cohesion: 0.14
Nodes (5): catalogueID(), parseOrderFilter(), telegramIDOf(), firstString(), adminSession

### Community 9 - "testing.T"
Cohesion: 0.04
Nodes (62): supportCallback(), TestCatalogHasCompleteNavigableScreensWithinTelegramLimits(), TestSupportBotAcceptsOnlySupportCallbacks(), TestSubscriptionWidgetDoesNotClaimInactiveDuringOutage(), TestSubscriptionWidgetFitsTelegramLimits(), TestSubscriptionWidgetQueryRejectsOtherContexts(), TestSubscriptionWidgetRejectsForeignQueryBeforeReadingDatabase(), TestSubscriptionWidgetSendsOnlyPrivateState() (+54 more)

### Community 10 - "FromRubles"
Cohesion: 0.05
Nodes (62): PromoOutcome, FromRubles(), TestMoneyString(), PartnerRewardAmount(), TestPartnerRewardAmountExcludesRenewal(), TestPartnerRewardAmountFixed(), TestPartnerRewardAmountNeverNegative(), TestPartnerRewardAmountPercent() (+54 more)

### Community 11 - "testServer"
Cohesion: 0.08
Nodes (59): TestAppearanceSaveRequiresOwnerCSRFAndValidTokens(), TestExperiencePagesRespectRoles(), TestAdminFunnelPageUsesSelectedPeriod(), sessionCookieFor(), TestAdminFormsRequireCSRF(), TestAdminIsClosedToOrdinaryUsers(), TestAdminIsOpenToOwner(), TestAdminIsOpenToStaffMember() (+51 more)

### Community 12 - "keyboard"
Cohesion: 0.13
Nodes (11): firstRunes(), TestInterfaceCardLimits(), TestUniversalScreenUsesRichDelivery(), escapeHTML(), orDash(), partnerConversion(), ticketStatusLabel(), ticketUpdateKeyboard() (+3 more)

### Community 13 - "Money"
Cohesion: 0.05
Nodes (35): DevicePack, DeviceQuote, DeviceRenewal, Money, PartnerReward, PartnerSignupInvite, PromoResolution, ApplyDiscount() (+27 more)

### Community 14 - ".flashRedirect"
Cohesion: 0.08
Nodes (14): TestCompensationPanelFailureKeepsQuotaAndResumesSameOrder(), orderStatusText(), deviceError(), importDeepLink(), customerOrderNext(), safeSupportField(), supportChecks(), isHTTPURL() (+6 more)

### Community 15 - "time.Duration"
Cohesion: 0.10
Nodes (33): Права сотрудников, deliveryResult(), parseBroadcast(), TestCampaignWorkerSkipsChangedRecipientsAndSurvivesRestart(), TestBroadcastTextAndDeliveryClassification(), every(), TestBackgroundTaskSurvivesFailureAndStopsOnCancellation(), minDuration() (+25 more)

### Community 16 - "checkout-summary.test.cjs"
Cohesion: 0.05
Nodes (31): assert, fs, initial, source, {test}, vm, assert, code (+23 more)

### Community 17 - "Subject"
Cohesion: 0.07
Nodes (18): PartnerSummary, PromoCode, Subject, NormalizePromoCode(), TestPromoLifecycle(), TestExpiredTelegramLinkCannotBindOrConsumeAnotherAccount(), scanPromo(), TestPromoPerUserLimitIsCounted() (+10 more)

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
Cohesion: 0.13
Nodes (24): connectFunc, database, failingHTTP, httpDoer, result, runner, status, boolean() (+16 more)

### Community 23 - "go_pkg_os"
Cohesion: 0.10
Nodes (24): TestExpiredMenuUsesInactiveLayout(), containsString(), menuState(), TestMenuButtonMayPointOutside(), TestMenuFollowsConfiguredLayout(), TestMenuHidesButtonsWhoseConditionFails(), TestMenuPacksRows(), Default() (+16 more)

### Community 24 - "Server"
Cohesion: 0.09
Nodes (9): PlanDevicesTotal(), constantTimeEqual(), hashToken(), normalizeCode(), randomBytes(), randomToken(), clientIP(), localPath() (+1 more)

### Community 25 - "app"
Cohesion: 0.07
Nodes (37): depends_on, env_file, healthcheck, image, logging, ports, restart, volumes (+29 more)

### Community 26 - ".Current"
Cohesion: 0.16
Nodes (10): PlanQuote, dateText(), dateTimeText(), daysWord(), devicesWord(), priceText(), promoError(), planList() (+2 more)

### Community 27 - "Ticket"
Cohesion: 0.08
Nodes (26): ticketConversation, ticketThreadPage, DeviceSlotView, SupportTopic, supportTopicKey(), TestEmptyTicketPageHasNoInvalidArrows(), ticketListPager(), TestTicketChatPagesExposeHistoryBeyond500AndOldAttachments() (+18 more)

### Community 28 - "newRenderer"
Cohesion: 0.09
Nodes (34): ConnectionPlatform, ConnectionPlatformFor(), ConnectionPlatforms(), TestAdminClarityBothBrands(), TestBerlogaLegalDocumentsDiscloseActualData(), TestBerlogaThemeRendersRealPageContracts(), TestBrokenBlocksFailStart(), TestRenderLandingWithCustomBlocks() (+26 more)

### Community 29 - "Open"
Cohesion: 0.07
Nodes (33): ptrBotID(), TestTicketCardRejectsForeignOwnerAndKeepsLongHistory(), TestLegacyFailedScreenPersistenceKeepsCommandAndPreviousInterface(), TestPartnerCardEmptyStatePointsToInvitationLinks(), TestDirectSupportContactDoesNotRequireATopic(), TestSupportContactAndAllTopicsRemainReachable(), TestTicketListsReachEveryPageAndRememberReturn(), TestTicketReplyPromptIsCompactAndFullHistoryRemainsExplicit() (+25 more)

### Community 30 - "botformat/format.go"
Cohesion: 0.07
Nodes (33): BytesText(), CurrencySymbol(), DateText(), DateTimeText(), DaysLeft(), DaysWord(), DevicesWord(), EscapeHTML() (+25 more)

### Community 31 - ".cardAction"
Cohesion: 0.15
Nodes (17): cardState, connectPlatform, PreviewScreen, connectionPlatform(), TestClassicConnectionJourneyKeepsNativeTransport(), TestConnectionJourneyShowsOnlySelectedPlatform(), nativeCardScreen(), cardWithButtons() (+9 more)

### Community 32 - "RecurringAgreement"
Cohesion: 0.10
Nodes (7): RecurringAgreement, TestOperationsDropsSupersededRecurringWarning(), TestRecurringStopReasonSurvivesCallbacksAndMigrations(), TestOnlyOneEnabledRecurringAgreementPerSubject(), TestRecurringTransactionCannotBeReboundToAnotherOrder(), scanAgreement(), adminOrdersData

### Community 33 - "legal_test.go"
Cohesion: 0.10
Nodes (18): serveLab(), TestRuntimeSnapshotsArePublishedWhole(), newOAuthStates(), TestThemeCustomPageRequiresLogin(), publicTestServer(), TestBerlogaLegalRoutesStillRender(), TestBuiltinLegalPagesRenderBrandAndSections(), TestExternalLegalURLsKeepRedirectBehavior() (+10 more)

### Community 34 - "Order"
Cohesion: 0.10
Nodes (12): Баланс и доступ, Обработка покупок и восстановление после сбоев, Проверки, Уведомления и поддержка, Шлюзы, Order, PlanProfile, nullStringPtr() (+4 more)

### Community 35 - "theme.go"
Cohesion: 0.13
Nodes (19): Theme, WidgetPreviewAssets, export(), main(), contrast(), Default(), Load(), Parse() (+11 more)

### Community 36 - ".accessFor"
Cohesion: 0.14
Nodes (10): Access, CustomerGuidance, calendarDate(), bytesText(), daysLeft(), customerGuidanceAction(), plainLine(), primaryCustomerAction() (+2 more)

### Community 37 - "app"
Cohesion: 0.08
Nodes (31): depends_on, env_file, healthcheck, image, logging, ports, restart, volumes (+23 more)

### Community 38 - "Partner"
Cohesion: 0.10
Nodes (13): Partner, TestPartnerClaimAndIncomingRewardsPreserveEveryCredit(), TestPartnerInviteClaimRollbackAndConcurrentRepeat(), TestPartnerTotalsUseEntireHistoryAndKeepCancelledSeparate(), moneyArg(), partnerPromoCode(), getPartner(), linkPartnerSubject() (+5 more)

### Community 39 - "steps"
Cohesion: 0.06
Nodes (31): concurrency, cancel-in-progress, group, env, if, runs-on, steps, timeout-minutes (+23 more)

### Community 40 - ".showScreen"
Cohesion: 0.11
Nodes (13): disabledPreview(), ignoreNotModified(), isMarkupError(), TestConfiguredStyleOverridesPreviousUserPreference(), markDelivered(), forceNewCard(), TestSendDoesNotRetryOnSuccess(), TestSendFallsBackToPlainText() (+5 more)

### Community 41 - "scrape_configs"
Cohesion: 0.07
Nodes (29): alerting, alertmanagers, static_configs, credentials, type, password, username, monitor (+21 more)

### Community 42 - "app"
Cohesion: 0.07
Nodes (29): build, depends_on, env_file, environment, ports, restart, volumes, condition (+21 more)

### Community 43 - "render.go"
Cohesion: 0.11
Nodes (23): buildBlocks(), bytesText(), cssVariables(), dateText(), datetimeText(), daysWord(), firstLines(), monthlyPrice() (+15 more)

### Community 44 - ".TicketByID"
Cohesion: 0.13
Nodes (6): TestLegacyPurchaseConnectionSupportAndRestartJourney(), TestStaffAndAudit(), TestLegacyTelegramTicketCanBeReadRepliedAndResolved(), TestSupportReadResolutionAndStaleReplies(), ticketOwned(), StaffMember

### Community 45 - ".EnsureTelegramSubject"
Cohesion: 0.08
Nodes (11): TestBalanceAddAndDeduct(), TestDeductBalanceWithoutRow(), TestLinkCodesAreOneTime(), TestPendingReferralBonus(), TestReferralMode(), TestTrialIsIssuedOnce(), TestBroadcastAudienceSnapshotConfirmationAndRecovery(), TestBroadcastExpiredEmptyCancelledAndConcurrentClaims() (+3 more)

### Community 46 - "run"
Cohesion: 0.11
Nodes (20): InvoiceLinker, role, loadDotEnv(), TestLoadDotEnv(), TestLoadDotEnvMissingFile(), ignoreCancel(), main(), newLogger() (+12 more)

### Community 47 - "Registry"
Cohesion: 0.11
Nodes (9): PaymentOption, TestGiftInvoiceExistsBeforeProviderAndIsNotClaimableBeforePayment(), TestStarsAmount(), methodLabel(), providerLabel(), Provider, Registry, buyData (+1 more)

### Community 48 - "Texts"
Cohesion: 0.16
Nodes (24): ButtonTexts, BuyTexts, CommonTexts, ConnectTexts, DevicesTexts, HelpTexts, HistoryTexts, InfoTexts (+16 more)

### Community 49 - "with"
Cohesion: 0.08
Nodes (23): runs-on, steps, timeout-minutes, jobs, docker, name, on, push (+15 more)

### Community 50 - "transport/rich.go"
Cohesion: 0.19
Nodes (13): IsNotModified(), IsUnsupported(), messagePayload(), New(), newServer(), TestEditIgnoresNotModified(), TestEditPutsMessageID(), TestSendPutsRichMessage() (+5 more)

### Community 51 - ".deliverUI"
Cohesion: 0.22
Nodes (15): TestCopyHandoffKeepsTheActiveCardAndUsesUnprotectedMessage(), TestDeviceDetailsReturnToTheirOriginalPage(), TestOldWidgetCodeIsReplacedOnce(), prepareCard(), TestCardDoesNotLoseLongSingleLineMessages(), TestInterfaceRejectsReplayedHiddenAndForeignActions(), TestInterfaceUpdatesSameMessageAfterRestart(), textCard() (+7 more)

### Community 52 - "urlButton"
Cohesion: 0.14
Nodes (14): menuConditions, TestPrivateLocalActionsAreSplitWithoutLosingPayloads(), TestRichButtonRows(), actionStyle(), copyButton(), telegramURL(), TestKeyboardDropsEmptyRows(), TestKeyboardDropsUnusableURL() (+6 more)

### Community 53 - ".SupportAccess"
Cohesion: 0.14
Nodes (12): ProvisioningProfile, TestExistingUserReceivesConfiguredTrafficLimitEvenWithSameExpiry(), TestPanelIdentityConflictIsNotSilentlyMerged(), panelDeviceLimit(), squadsPtr(), newFakePanel(), serviceSubscriptionURL(), PickUser() (+4 more)

### Community 54 - "Assistant"
Cohesion: 0.16
Nodes (7): TestNotifyUserRendersMarkdown(), TestNotifyUserSplitsLongAnswer(), TestAssistantRejectsSensitiveHistoryBeforeCallingModel(), AITicket, Assistant, FactsProvider, privacyTestFacts

### Community 55 - "New"
Cohesion: 0.21
Nodes (20): TestBerlogaLegacyUsesBrandedRichMainAndSubscription(), New(), TestCheckoutToggleFiltersUnsupportedMethods(), TestSupportKeepsIncomingMessageAndConfirmsWithoutEchoingHistory(), TestOrdinaryMainUsesDesignedRichDocumentAndNoWidget(), TestConnectionSurvivesDeviceListFailure(), TestLegacyConfiguredStartDoesNotCallWidgetAPI(), TestSupportWriteFailureDoesNotDeleteIncomingText() (+12 more)

### Community 56 - "docker-smoke.py"
Cohesion: 0.18
Nodes (6): account(), Browser, browser(), main(), NoRedirect, sql()

### Community 57 - "Settings"
Cohesion: 0.22
Nodes (12): runtimeSettings, Settings, observedEvery(), remindNotConnected(), retentionReminders(), sendEngagement(), remindUnpaid(), Run() (+4 more)

### Community 58 - "client_test.go"
Cohesion: 0.19
Nodes (16): connectedState(), TestConnectionReminderRequiresAnExplicitPanelFact(), New(), ptr(), TestClientRejectsGarbage(), TestClientReportsPanelError(), TestCreateUserSendsBody(), TestDeleteUserHandlesMissing() (+8 more)

### Community 59 - ".CreateOrder"
Cohesion: 0.18
Nodes (15): TestExpiryReminderRetriesFailedDelivery(), TestExpiryReminderUsesLatestSubscription(), TestExpiryReminderDescribesAutomaticChargeInsteadOfAnotherPurchase(), TestWebInvoicesAndExpiryUseNewlyLinkedTelegram(), remindExpiry(), provisionedOrder(), TestReminderSurvivesDeliveryError(), TestRemindExpiryIgnoresFarExpiry() (+7 more)

### Community 60 - "TestAdminFunnelTemplateRendersInBuiltinAndBerlogaThemes"
Cohesion: 0.15
Nodes (18): TestSalesFunnelUsesExistingEventsAndPaymentHistory(), ParseStatsPeriod(), StatsPeriods(), TestStatsPeriodSelection(), buildAdminFunnelSteps(), buildAdminWinbackSteps(), funnelConversion(), funnelPeriods() (+10 more)

### Community 61 - "TestPartnerCardShowsCabinetStatsAndRewardHistory"
Cohesion: 0.12
Nodes (5): TestPartnerCardShowsCabinetStatsAndRewardHistory(), TestWithdrawalLifecycle(), TestStaffWorkflowKeepsNotesPrivateAndChecksHolder(), nullString(), TestTicketMessageKeepsAttachmentBot()

### Community 62 - "llm.go"
Cohesion: 0.21
Nodes (11): chatEndpoint(), errorText(), New(), TestChatEndpointBuildsOpenAICompatibleURL(), TestChatReportsModelError(), TestChatSendsRequestAndReadsAnswer(), TestClientDisabledWithoutModel(), chatRequest (+3 more)

### Community 63 - ".SendText"
Cohesion: 0.15
Nodes (6): captureSender, countingWinbackSender, captureNotifier, Notifier, attachmentNotifier, supportFileReader

### Community 64 - "environment"
Cohesion: 0.13
Nodes (15): environment, ADMIN_IDS, BOT_STYLE, BOT_TOKEN, BOT_USERNAME, BRAND_NAME, DATABASE_URL, METRICS_TOKEN (+7 more)

### Community 65 - "Переключение Python → Go"
Cohesion: 0.13
Nodes (13): Исправления совместимости, Объединённая Remnawave-панель, Откат, Оформление Берлоги, Переключение Python → Go, Порядок переключения, Размещение, Фактический результат (+5 more)

### Community 66 - "runWinbackReminders"
Cohesion: 0.30
Nodes (13): runWinbackReminders(), paidWinbackOrder(), requireWinbackStats(), TestWinbackAttributesReturnOnlyToLatestTouch(), TestWinbackFailedDeliveryDoesNotSpamImmediately(), TestWinbackLateStartDoesNotCollapseChain(), testWinbackOptions(), TestWinbackReturnOutsideWindowIsNotAttributed() (+5 more)

### Community 67 - "TestPythonOrdersMigrateWithoutReissuingOrCountingTrialsAsPurchases"
Cohesion: 0.15
Nodes (8): TestPythonOrdersMigrateWithoutReissuingOrCountingTrialsAsPurchases(), TestStatsHistoryPeriods(), ExperienceStats, FunnelRow, Operations, StatsSummary, WebSupportRequest, adminDashboard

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
Cohesion: 0.27
Nodes (10): legalDomain(), replaceLegalTokens(), TestLegalDefaultsHaveReferenceStructure(), themeLegalDocument(), validateLegalDefaults(), documentData, legalCookie, legalDoc (+2 more)

### Community 72 - "github.com/mymmrac/telego/telegoapi.RequestData"
Cohesion: 0.26
Nodes (5): failureCaller, miniAppCaller, refusedWidgetCaller, scriptedCaller, viewCaller

### Community 73 - "richscreens_test.go"
Cohesion: 0.24
Nodes (11): richRequest, TestUniversalScreenFallsBackWhenRichUnsupported(), richAttr(), richButton(), richButtonRows(), richTestBot(), TestDeliverRichEmbedsKeyboard(), TestDeliverRichFallsBackToReplyMarkup() (+3 more)

### Community 74 - "rules"
Cohesion: 0.17
Nodes (11): description, summary, groups, name, rules, severity, alert, annotations (+3 more)

### Community 75 - "README.md"
Cohesion: 0.23
Nodes (5): Platega, Автопродление, ЮKassa, Telegram Mini App, HTML-карточки Vivid

### Community 77 - "services"
Cohesion: 0.18
Nodes (10): env_file, image, volumes, internal, networks, default, services, db (+2 more)

### Community 78 - "go_pkg_regexp"
Cohesion: 0.24
Nodes (6): Screen(), splitScreenBlocks(), TestUniversalScreenPreservesCodeNewlines(), screenRichHTML(), cardHTML(), TestCardRejectsOversizeContent()

### Community 79 - "go_pkg_sort"
Cohesion: 0.31
Nodes (6): broadcastEntityMarkdown(), broadcastMarkdown(), escapeBroadcastMarkdown(), Markdown(), TestBroadcastMarkdownPreservesTelegramEntities(), utf16Positions()

### Community 80 - "install.sh"
Cohesion: 0.36
Nodes (9): ask(), ask_required(), ask_secret(), die(), log(), provider_seen, run_root(), install.sh script (+1 more)

### Community 81 - "New"
Cohesion: 0.38
Nodes (7): New(), TestAssistantSendsRulesAsSystemMessage(), LoadKnowledge(), TestKnowledgeAppendsToPrompt(), TestKnowledgeEmptyWithoutFiles(), TestKnowledgeReadsMainAndExtraFiles(), Knowledge

### Community 82 - "cards.go"
Cohesion: 0.27
Nodes (7): cardButton, cardPage, cardStat, bytePrefix(), privateCardQuery(), TestSubscriptionWidgetRefreshPersistsPrivateState(), privateSubscriptionWidgetQuery()

### Community 83 - ".ProcessPanelEvents"
Cohesion: 0.29
Nodes (4): TestPanelWorkerKeepsActiveLegacyScreenAndDeduplicates(), TestCustomerJourneyRetriesDoNotInflateFunnel(), TestPanelEventsDeduplicateAndKeepCooldownAcrossClaims(), PanelEvent

### Community 85 - "Поддержка, продажи и эксплуатация"
Cohesion: 0.20
Nodes (9): Автоматические кампании, Доступ и настройки, Каталог, заказы и финансовые операции, Мониторинг и резервное копирование, Подарки, Поддержка, Поддержка, продажи и эксплуатация, Проверки (+1 more)

### Community 86 - "vivid-go-bot"
Cohesion: 0.20
Nodes (10): vivid-go-bot, Бот, Быстрый старт, Обязательные настройки, Отличия от Python-версии, Оформление и шаблоны, Переход с Python-версии, Разработка (+2 more)

### Community 87 - "База знаний сервиса"
Cohesion: 0.20
Nodes (9): База знаний сервиса, Возврат, Как подключиться, Ограничения, Оплата, Приглашения, Пробный период, Устройства (+1 more)

### Community 88 - "bot/format.go"
Cohesion: 0.31
Nodes (5): expiryBar(), orderKindLabel(), orderStatusLabel(), shortID(), trafficBar()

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

### Community 94 - ".Progress"
Cohesion: 0.25
Nodes (7): 1. Состояние заказа, 1. Совместимость исторических статусов — P1, 2. Проверка Platega callback — P1, 3. Старые неоплаченные счета — P2, 4. Диагностика миграции — P2, Обязательные правки перед переключением, OrderProgress

### Community 95 - "panel_webhook_test.go"
Cohesion: 0.32
Nodes (6): panelEvent(), signPanel(), TestPanelEventParsingIsDefensive(), TestPanelSignatureUsesRawBody(), TestPanelWebhookAuthenticationAndDurableReplay(), verifyPanelSignature()

### Community 96 - "mdhtml/rich_test.go"
Cohesion: 0.39
Nodes (7): Rich(), RichPlain(), TestRichBlocks(), TestRichButtons(), TestRichInlineButton(), TestRichPlain(), TestRichTable()

### Community 97 - "Poll"
Cohesion: 0.36
Nodes (3): scanPoll(), Poll, PollCounts

### Community 98 - "Open"
Cohesion: 0.33
Nodes (5): main(), main(), Open(), TestMigrateSubjectsFillsMissingLinks(), TestMigrateSubjectsIsIdempotent()

### Community 99 - "app"
Cohesion: 0.33
Nodes (7): build, image, volumes, context, dockerfile, app, build

### Community 100 - "customer-flow.md"
Cohesion: 0.29
Nodes (4): Linux / macOS и дополнительные режимы, Запуск на Windows, Какие риски проверяются, Проверки проекта

### Community 101 - "Темы лендинга и кабинета"
Cohesion: 0.29
Nodes (7): Локальное превью, Настройки темы, Общие компоненты и произвольные блоки, Создать свою тему за минуту, Страницы и каркасы, Темы лендинга и кабинета, Цвета и иконки

### Community 102 - "healthcheck"
Cohesion: 0.53
Nodes (6): healthcheck, healthcheck, interval, retries, test, timeout

### Community 103 - "Заказы, автопродление и поддержка"
Cohesion: 0.33
Nodes (6): 2. Управление автопродлением, 3. Очередь проблем, 4. CI, 5. Обращения, 6. Проверки сценариев, Заказы, автопродление и поддержка

### Community 104 - "Исправления пользовательских сценариев"
Cohesion: 0.33
Nodes (6): Исправления пользовательских сценариев, Кабинет и оплата, Ограничение сброса трафика, Поддержка и следующие действия, Подписки и переход между каналами, Проверки

### Community 105 - "Совместимость с Python и обновлённая поддержка"
Cohesion: 0.33
Nodes (5): Telegram-поддержка, Платежи, Проверки, Совместимость с Python и обновлённая поддержка, Существующая база

### Community 106 - "Операции в основном legacy-интерфейсе"
Cohesion: 0.33
Nodes (5): Вебхук Remnawave, Компенсация поддержки, Операции в основном legacy-интерфейсе, Рассылки, Что перенесено из Python

### Community 107 - "Разделение бота покупок и бота поддержки"
Cohesion: 0.33
Nodes (5): Разделение бота покупок и бота поддержки, Совместимость и миграция, Условия запуска этапа 2, Цель, Этап 1 — подготовка границ

### Community 108 - "Сайт"
Cohesion: 0.33
Nodes (6): Админка, Партнёрская программа, Переезд на другой сервис, Помощник поддержки, Разметка в сообщениях, Сайт

### Community 109 - "Берлога — резервная тема для сверки"
Cohesion: 0.33
Nodes (5): Берлога — резервная тема для сверки, Исходное описание, Локальный просмотр, Подключение, Файлы

### Community 110 - "clean_chat.go"
Cohesion: 0.40
Nodes (4): deliveryMark, deliveryMarkKey, incomingMessageKey, keepMessageKey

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
Cohesion: 0.60
Nodes (4): miniAppValues(), signMiniApp(), TestMiniAppLoginUsesSignedAccountAndPartitionedCookies(), TestMiniAppSignatureAndFreshness()

### Community 119 - "winbackOptionsFromEnv"
Cohesion: 0.40
Nodes (5): parseWinbackBool(), parseWinbackDays(), TestWinbackOptionsFromEnv(), TestWinbackRejectsUnorderedDays(), winbackOptionsFromEnv()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/toonbr1me/vivid-go-bot`, `provider_seen`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 545 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **28 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `DB` connect `context.Context` to `vivid/main.go`, `Bot`, `time.Time`, `Event`, `Service`, `net/http.Request`, `testing.T`, `FromRubles`, `testServer`, `Money`, `.flashRedirect`, `time.Duration`, `Subject`, `Server`, `.Current`, `Ticket`, `Open`, `RecurringAgreement`, `legal_test.go`, `Order`, `theme.go`, `Partner`, `.TicketByID`, `.EnsureTelegramSubject`, `run`, `.deliverUI`, `.SupportAccess`, `Assistant`, `New`, `Settings`, `.CreateOrder`, `TestAdminFunnelTemplateRendersInBuiltinAndBerlogaThemes`, `TestPartnerCardShowsCabinetStatsAndRewardHistory`, `runWinbackReminders`, `TestPythonOrdersMigrateWithoutReissuingOrCountingTrialsAsPurchases`, `New`, `.ProcessPanelEvents`, `TestMigrationsPreserveInterfaceAndRecurringState`, `Poll`, `Open`, `.operationHealth`, `.SearchOrders`?**
  _High betweenness centrality (0.053) - this node is a cross-community bridge._
- **What connects `github.com/toonbr1me/vivid-go-bot`, `provider_seen` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Bot` be split into smaller, more focused modules?**
  _Cohesion score 0.058803725732241054 - nodes in this community are weakly interconnected._
- **Why does `Bot` connect `Bot` to `vivid/main.go`, `time.Time`, `context.Context`, `Service`, `keyboard`, `time.Duration`, `.Current`, `Ticket`, `.cardAction`, `legal_test.go`, `theme.go`, `.accessFor`, `.showScreen`, `run`, `Texts`, `transport/rich.go`, `.deliverUI`, `urlButton`, `New`, `Settings`, `.SendText`, `richscreens_test.go`, `cards.go`, `.ProcessPanelEvents`, `TestMigrationsPreserveInterfaceAndRecurringState`, `bot/format.go`, `.syncMiniAppMenu`?**
  _High betweenness centrality (0.051) - this node is a cross-community bridge._
- **Should `client.go` be split into smaller, more focused modules?**
  _Cohesion score 0.05343993267410057 - nodes in this community are weakly interconnected._
- **Why does `Server` connect `Server` to `vivid/main.go`, `time.Time`, `context.Context`, `Service`, `net/http.Request`, `testServer`, `.flashRedirect`, `Subject`, `.Current`, `legal_test.go`, `.TicketByID`, `run`, `Settings`, `legal.go`, `theme_pages.go`, `.operationHealth`?**
  _High betweenness centrality (0.037) - this node is a cross-community bridge._
- **Should `time.Time` be split into smaller, more focused modules?**
  _Cohesion score 0.04936936936936937 - nodes in this community are weakly interconnected._