# Tasarım ve bileşen kaydı

yabidi'nin tasarım dili ve bileşenleri burada tek yerde durur. iOS, Android, web ve admin aynı kaynaktan okur.

## Klasör

| Yol | Ne |
|---|---|
| [`system/`](system/SOURCE.md) | Claude Design'daki tasarım sisteminin birebir kopyası: kurallar, `tokens.json`, 56 bileşenin README ve önizlemesi, logo ve ikon SVG'leri. Elle düzenlenmez. |
| [`registry.json`](registry.json) | 56 bileşenin kaydı: grup, tür, iOS hedef tipi ve dosyası, bugünkü kopyalar, Android adı ve temeli, notlar. Şema: [`registry.schema.json`](registry.schema.json) |
| [`icons.json`](icons.json) | İkon eşlemesi: tasarım adı ↔ SF Symbol ↔ Material Symbols (Android önerisi, doğrulanacak) |
| [`enums.json`](enums.json) | Kategoriler, hesap ve hareket türleri, kaynaklar, bildirimler, bütçe durumları… Anahtarlar API ve veritabanıyla aynı |
| [`screens.json`](screens.json) | 47 ekran: rota, derin bağlantı, sunum biçimi, kullandığı bileşenler, SwiftUI görünümü |
| [`open-questions.md`](open-questions.md) | Tasarım, handoff ve kod arasındaki açık kararlar |
| `tokens.app.json`, `tokens.css`, `scripts/tokens.mjs` | Tasarımda olmayan mühendislik tokenları, web için CSS değişkenleri ve token üretici |
| `yabidi_logo_black.svg`, `yabidi_icon_balck.svg` | Orijinal logo kaynakları |

## Kurallar

- **Kanonik liste tasarım sistemidir.** Yeni bileşen önce Claude Design'da tasarlanır, sonra kayda eklenir.
- **Bir bileşen, bir tip.** iOS'ta her bileşen `YB<Ad>` adlı tek tiptir; Android'de aynı adla `Yb<Ad>` composable olur. Özellik klasörlerinde kopya tutulmaz.
- **Değer yazılmaz, token kullanılır.** Renk, boşluk, köşe ve yazı tipi token adıyla kullanılır.
- **Davranış da kayıtlıdır.** Biçim ve kurallar (para, tarih, vade rozeti, bütçe eşiği, borç planı) [`../spec/`](../spec/) altındaki ortak test örnekleriyle korunur; iOS, Android ve API aynı örnekleri geçer.

## Tasarım değişince

1. Claude'a "tasarım sistemini güncelle" de. `system/` yenilenir ve farklar raporlanır.
2. `node design/scripts/tokens.mjs` renkleri yeniden üretir. `--check` elle yapılmış değişikliği ya da eksik rengi yakalar.
3. Değişen bileşenin kayıttaki durumu ve notları güncellenir; iOS'ta ekran görüntüsü karşılaştırması çalıştırılır (`ios/scripts/snap.sh`, `ios/scripts/snapdiff.py`).

## Bileşenler

✓ hazır · ◐ tekleştirilecek · △ tasarımdan farklı · ⏳ Android'de yapılacak

| Grup | Bileşen | iOS | Durum | Android |
|---|---|---|---|---|
| Gezinme | [TabBar](system/components/TabBar/README.md) | `TabView + Tab (MainTabView)` | ✓ | `YbTabBar` ⏳ |
| Gezinme | [NavigationBar](system/components/NavigationBar/README.md) | `YBToolbarAddButton, YBHideAmountsButton` | ◐ tekleştirilecek | `YbTopBar` ⏳ |
| Gezinme | [SegmentedControl](system/components/SegmentedControl/README.md) | `Picker(.segmented)` | ✓ | `YbSegmented` ⏳ |
| Gezinme | [Sheet](system/components/Sheet/README.md) | `.ybSheet(detents:), .ybDiscardGuard, .ybDiscardDialog, .ybKeyboardDone` | ◐ tekleştirilecek | `YbSheet` ⏳ |
| Gezinme | [ContextMenu](system/components/ContextMenu/README.md) | `.contextMenu / Menu` | ✓ | `YbContextMenu` ⏳ |
| Gezinme | [ConfirmDialog](system/components/ConfirmDialog/README.md) | `YBConfirmDialog` (alttan açılan sayfa) | ✓ | `YbConfirmDialog` ⏳ |
| Temel | [Surfaces](system/components/Surfaces/README.md) | `.ybCard, .ybInset, YBList(style:), YBPage, .ybPressable` | ◐ tekleştirilecek | `YbSurface` ⏳ |
| Temel | [Button](system/components/Button/README.md) | `YBButtonStyle (.yb(kind, size:))` | ✓ | `YbButton` ⏳ |
| Temel | [Badge](system/components/Badge/README.md) | `YBBadge, YBDueBadge` | ◐ tekleştirilecek | `YbBadge` ⏳ |
| Temel | [CategoryBadge](system/components/CategoryBadge/README.md) | `YBCategoryBadge, YBIconBadge` | ◐ tekleştirilecek | `YbCategoryBadge` ⏳ |
| Temel | [Amount](system/components/Amount/README.md) | `YBAmount (+ .ybAmountLarge/Medium/Small)` | ◐ tekleştirilecek | `YbAmount` ⏳ |
| Temel | [Progress](system/components/Progress/README.md) | `YBProgressBar, YBRing, YBSegmentedProgress` | ◐ tekleştirilecek | `YbProgress` ⏳ |
| Girdi | [TextField](system/components/TextField/README.md) | `YBTextField, YBFieldBox` | ◐ tekleştirilecek | `YbTextField` ⏳ |
| Girdi | [AmountField](system/components/AmountField/README.md) | `YBAmountField + AmountParser` | ◐ tekleştirilecek | `YbAmountField` ⏳ |
| Girdi | [SearchField](system/components/SearchField/README.md) | `YBSearchField` | ◐ tekleştirilecek | `YbSearchField` ⏳ |
| Girdi | [CurrencyPicker](system/components/CurrencyPicker/README.md) | `YBCurrencyPicker (kapsül + aramalı liste)` | △ tasarımdan farklı | `YbCurrencyPicker` ⏳ |
| Girdi | [DatePicker](system/components/DatePicker/README.md) | `YBDateChips + DatePicker` | ◐ tekleştirilecek | `YbDatePicker` ⏳ |
| Girdi | [InstallmentPicker](system/components/InstallmentPicker/README.md) | `YBInstallmentPicker` | ◐ tekleştirilecek | `YbInstallmentPicker` ⏳ |
| Girdi | [CategoryPicker](system/components/CategoryPicker/README.md) | `YBCategoryPicker` | ◐ tekleştirilecek | `YbCategoryPicker` ⏳ |
| Girdi | [AccountPicker](system/components/AccountPicker/README.md) | `YBAccountPicker (liste)` | △ tasarımdan farklı | `YbAccountPicker` ⏳ |
| Girdi | [Chip](system/components/Chip/README.md) | `YBChip, YBChipLabel, YBAIChip` | ◐ tekleştirilecek | `YbChip` ⏳ |
| Liste | [TransactionRow](system/components/TransactionRow/README.md) | `YBTransactionRow` | ◐ tekleştirilecek | `YbTransactionRow` ⏳ |
| Liste | [AccountRow](system/components/AccountRow/README.md) | `YBAccountRow` | ◐ tekleştirilecek | `YbAccountRow` ⏳ |
| Liste | [CategoryRow](system/components/CategoryRow/README.md) | `YBCategoryRow` | ◐ tekleştirilecek | `YbCategoryRow` ⏳ |
| Liste | [SettingsRow](system/components/SettingsRow/README.md) | `YBSettingsRow (accessory: chevron, value, menu, toggle)` | ◐ tekleştirilecek | `YbSettingsRow` ⏳ |
| Liste | [SectionHeader](system/components/SectionHeader/README.md) | `YBSectionHeader` | ◐ tekleştirilecek | `YbSectionHeader` ⏳ |
| Kart | [AccountCard](system/components/AccountCard/README.md) | `YBAccountCard` | ◐ tekleştirilecek | `YbAccountCard` ⏳ |
| Kart | [NetWorthCard](system/components/NetWorthCard/README.md) | `YBNetWorthCard` | ◐ tekleştirilecek | `YbNetWorthCard` ⏳ |
| Kart | [CashFlowCard](system/components/CashFlowCard/README.md) | `YBCashFlowCard (+ YBBarRow)` | ◐ tekleştirilecek | `YbCashFlowCard` ⏳ |
| Kart | [BudgetCard](system/components/BudgetCard/README.md) | `YBBudgetCard` | ◐ tekleştirilecek | `YbBudgetCard` ⏳ |
| Kart | [GoalCard](system/components/GoalCard/README.md) | `YBGoalCard` | ◐ tekleştirilecek | `YbGoalCard` ⏳ |
| Kart | [DebtCard](system/components/DebtCard/README.md) | `YBDebtCard` | △ tasarımdan farklı | `YbDebtCard` ⏳ |
| Kart | [UpcomingPaymentCard](system/components/UpcomingPaymentCard/README.md) | `YBUpcomingPaymentRow` | ◐ tekleştirilecek | `YbUpcomingPayment` ⏳ |
| Kart | [InsightCard](system/components/InsightCard/README.md) | `YBInsightCard` | ◐ tekleştirilecek | `YbInsightCard` ⏳ |
| Kart | [SuggestionCard](system/components/SuggestionCard/README.md) | `YBSuggestionCard` | ◐ tekleştirilecek | `YbSuggestionCard` ⏳ |
| Kart | [SummaryCard](system/components/SummaryCard/README.md) | `YBSummaryCard` | ◐ tekleştirilecek | `YbSummaryCard` ⏳ |
| Grafik | [CategoryDonut](system/components/CategoryDonut/README.md) | `YBCategoryDonut` | ◐ tekleştirilecek | `YbCategoryDonut` ⏳ |
| Grafik | [IncomeExpenseChart](system/components/IncomeExpenseChart/README.md) | `YBIncomeExpenseChart` | ◐ tekleştirilecek | `YbIncomeExpenseChart` ⏳ |
| Grafik | [TrendChart](system/components/TrendChart/README.md) | `YBTrendChart` | ◐ tekleştirilecek | `YbTrendChart` ⏳ |
| Grafik | [StrategyChart](system/components/StrategyChart/README.md) | `YBStrategyChart (+ YBChartLegend)` | ◐ tekleştirilecek | `YbStrategyChart` ⏳ |
| Grafik | [DebtTimeline](system/components/DebtTimeline/README.md) | `YBDebtTimeline` | ◐ tekleştirilecek | `YbDebtTimeline` ⏳ |
| Sohbet | [ChatBubble](system/components/ChatBubble/README.md) | `YBChatBubble (+ YBTypingIndicator, AssistantAvatar)` | ◐ tekleştirilecek | `YbChatBubble` ⏳ |
| Sohbet | [Composer](system/components/Composer/README.md) | `YBComposer` | ◐ tekleştirilecek | `YbComposer` ⏳ |
| Sohbet | [ConfirmCard](system/components/ConfirmCard/README.md) | `YBConfirmCard (+ YBAICard)` | ◐ tekleştirilecek | `YbConfirmCard` ⏳ |
| Sohbet | [SimulationCard](system/components/SimulationCard/README.md) | `YBSimulationCard` | ◐ tekleştirilecek | `YbSimulationCard` ⏳ |
| Sohbet | [LimitMessage](system/components/LimitMessage/README.md) | `YBLimitMessage` | ◐ tekleştirilecek | `YbLimitMessage` ⏳ |
| Geri bildirim | [Toast](system/components/Toast/README.md) | `YBToast` | ◐ tekleştirilecek | `YbToast` ⏳ |
| Geri bildirim | [EmptyState](system/components/EmptyState/README.md) | `YBEmptyState` | ◐ tekleştirilecek | `YbEmptyState` ⏳ |
| Geri bildirim | [Skeleton](system/components/Skeleton/README.md) | `YBSkeleton` | ◐ tekleştirilecek | `YbSkeleton` ⏳ |
| Geri bildirim | [Celebration](system/components/Celebration/README.md) | `YBCelebration (+ YBCelebrationScaffold)` | ◐ tekleştirilecek | `YbCelebration` ⏳ |
| Şablon | [OnboardingPage](system/components/OnboardingPage/README.md) | `YBOnboardingPage (+ YBPageDots)` | ◐ tekleştirilecek | `YbOnboardingPage` ⏳ |
| Şablon | [PermissionPrimer](system/components/PermissionPrimer/README.md) | `YBPermissionPrimer` | ◐ tekleştirilecek | `YbPermissionPrimer` ⏳ |
| Şablon | [Paywall](system/components/Paywall/README.md) | `PaywallView + YBOptionCard` | ◐ tekleştirilecek | `PaywallScreen` ⏳ |
| Şablon | [SummaryScreen](system/components/SummaryScreen/README.md) | `HomeView` | ✓ | `SummaryScreen` ⏳ |
| Marka | [Logo](system/components/Logo/README.md) | `YBLogo, YBMark` | ✓ | `YbLogo` ⏳ |
| Marka | [AppIcon](system/components/AppIcon/README.md) | `AppIcon (Icon Composer katmanları)` | △ tasarımdan farklı | `ic_launcher` ⏳ |

Tasarımda olmayan yardımcı parçalar (akış düzeni, ok işareti, durum satırı, bant, seçilebilir kart…) `registry.json` › `helpers` altında.
