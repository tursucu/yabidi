// Bu dosya üretilir; elle değiştirme. Kaynak: i18n/strings.json, araç: i18n/tools/to_xcstrings.py.
// Her metin Localizable.xcstrings'teki anahtarına bağlanır; varsayılan değer İngilizcedir (katalog yoksa, ör.
// SwiftPM model testlerinde, bu görünür). Kullanım: Text(.txAddTitle), String(localized: .txSplitCount(people: 3)).

import Foundation

nonisolated extension LocalizedStringResource {
    /// Add transaction
    static var accountAddTransaction: LocalizedStringResource {
        LocalizedStringResource("account.addTransaction", defaultValue: "Add transaction", locale: L10n.locale, bundle: .main)
    }

    /// Archive
    static var accountArchive: LocalizedStringResource {
        LocalizedStringResource("account.archive", defaultValue: "Archive", locale: L10n.locale, bundle: .main)
    }

    /// It’ll be removed from your lists. Your past transactions won’t be deleted.
    static var accountArchiveDialogMessage: LocalizedStringResource {
        LocalizedStringResource("account.archiveDialog.message", defaultValue: "It’ll be removed from your lists. Your past transactions won’t be deleted.", locale: L10n.locale, bundle: .main)
    }

    /// It’ll be removed from your payoff plan and lists, and your net worth and plan will update to match. Your past transactions won’t be deleted.
    static var accountArchiveDialogMessageDebt: LocalizedStringResource {
        LocalizedStringResource("account.archiveDialog.messageDebt", defaultValue: "It’ll be removed from your payoff plan and lists, and your net worth and plan will update to match. Your past transactions won’t be deleted.", locale: L10n.locale, bundle: .main)
    }

    /// Archive “%@”?
    static func accountArchiveDialogTitle(accountName: String) -> LocalizedStringResource {
        LocalizedStringResource("account.archiveDialog.title", defaultValue: "Archive “\(accountName)”?", locale: L10n.locale, bundle: .main)
    }

    /// Checking
    static var accountBankTypeChecking: LocalizedStringResource {
        LocalizedStringResource("account.bankType.checking", defaultValue: "Checking", locale: L10n.locale, bundle: .main)
    }

    /// Foreign currency
    static var accountBankTypeForeignCurrency: LocalizedStringResource {
        LocalizedStringResource("account.bankType.foreignCurrency", defaultValue: "Foreign currency", locale: L10n.locale, bundle: .main)
    }

    /// Savings
    static var accountBankTypeSavings: LocalizedStringResource {
        LocalizedStringResource("account.bankType.savings", defaultValue: "Savings", locale: L10n.locale, bundle: .main)
    }

    /// Brokerage
    static var accountBrokerageInstitution: LocalizedStringResource {
        LocalizedStringResource("account.brokerageInstitution", defaultValue: "Brokerage", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ · %2$@ this month
    static func accountChangeWithAmount(percentChange: String, amountChange: String) -> LocalizedStringResource {
        LocalizedStringResource("account.change.withAmount", defaultValue: "\(percentChange) · \(amountChange) this month", locale: L10n.locale, bundle: .main)
    }

    /// Edit account
    static var accountEditTitleAccount: LocalizedStringResource {
        LocalizedStringResource("account.edit.title.account", defaultValue: "Edit account", locale: L10n.locale, bundle: .main)
    }

    /// Edit card
    static var accountEditTitleCard: LocalizedStringResource {
        LocalizedStringResource("account.edit.title.card", defaultValue: "Edit card", locale: L10n.locale, bundle: .main)
    }

    /// Edit debt
    static var accountEditTitleDebt: LocalizedStringResource {
        LocalizedStringResource("account.edit.title.debt", defaultValue: "Edit debt", locale: L10n.locale, bundle: .main)
    }

    /// Edit loan
    static var accountEditTitleLoan: LocalizedStringResource {
        LocalizedStringResource("account.edit.title.loan", defaultValue: "Edit loan", locale: L10n.locale, bundle: .main)
    }

    /// Adjust balance
    static var accountFixBalance: LocalizedStringResource {
        LocalizedStringResource("account.fixBalance", defaultValue: "Adjust balance", locale: L10n.locale, bundle: .main)
    }

    /// Copy IBAN
    static var accountHeaderCopyIban: LocalizedStringResource {
        LocalizedStringResource("account.header.copyIban", defaultValue: "Copy IBAN", locale: L10n.locale, bundle: .main)
    }

    /// IBAN ending in %@
    static func accountHeaderIbanA11y(lastFour: String) -> LocalizedStringResource {
        LocalizedStringResource("account.header.ibanA11y", defaultValue: "IBAN ending in \(lastFour)", locale: L10n.locale, bundle: .main)
    }

    /// Investment
    static var accountHeaderInvestmentFallback: LocalizedStringResource {
        LocalizedStringResource("account.header.investmentFallback", defaultValue: "Investment", locale: L10n.locale, bundle: .main)
    }

    /// Account ending in %@
    static func accountHeaderLastFourA11y(lastFour: String) -> LocalizedStringResource {
        LocalizedStringResource("account.header.lastFourA11y", defaultValue: "Account ending in \(lastFour)", locale: L10n.locale, bundle: .main)
    }

    /// Last updated %@
    static func accountHeaderLastUpdatedA11y(time: String) -> LocalizedStringResource {
        LocalizedStringResource("account.header.lastUpdatedA11y", defaultValue: "Last updated \(time)", locale: L10n.locale, bundle: .main)
    }

    /// owed
    static var accountLiabilityCaption: LocalizedStringResource {
        LocalizedStringResource("account.liabilityCaption", defaultValue: "owed", locale: L10n.locale, bundle: .main)
    }

    /// Updated manually
    static var accountManualNote: LocalizedStringResource {
        LocalizedStringResource("account.manualNote", defaultValue: "Updated manually", locale: L10n.locale, bundle: .main)
    }

    /// More
    static var accountMenuMoreA11y: LocalizedStringResource {
        LocalizedStringResource("account.menu.moreA11y", defaultValue: "More", locale: L10n.locale, bundle: .main)
    }

    /// Money in
    static var accountMonthMoneyIn: LocalizedStringResource {
        LocalizedStringResource("account.month.moneyIn", defaultValue: "Money in", locale: L10n.locale, bundle: .main)
    }

    /// Money out
    static var accountMonthMoneyOut: LocalizedStringResource {
        LocalizedStringResource("account.month.moneyOut", defaultValue: "Money out", locale: L10n.locale, bundle: .main)
    }

    /// This account may have been archived or deleted.
    static var accountNotFoundMessage: LocalizedStringResource {
        LocalizedStringResource("account.notFound.message", defaultValue: "This account may have been archived or deleted.", locale: L10n.locale, bundle: .main)
    }

    /// Account not found
    static var accountNotFoundTitle: LocalizedStringResource {
        LocalizedStringResource("account.notFound.title", defaultValue: "Account not found", locale: L10n.locale, bundle: .main)
    }

    /// no date
    static var accountPersonNoDate: LocalizedStringResource {
        LocalizedStringResource("account.personNoDate", defaultValue: "no date", locale: L10n.locale, bundle: .main)
    }

    /// Interest-free · %@
    static func accountPersonNote(note: String) -> LocalizedStringResource {
        LocalizedStringResource("account.personNote", defaultValue: "Interest-free · \(note)", locale: L10n.locale, bundle: .main)
    }

    /// Amount
    static var accountPromptAmountPlaceholder: LocalizedStringResource {
        LocalizedStringResource("account.prompt.amountPlaceholder", defaultValue: "Amount", locale: L10n.locale, bundle: .main)
    }

    /// Enter the current balance. The difference won’t be added as a transaction.
    static var accountPromptFixBalanceMessage: LocalizedStringResource {
        LocalizedStringResource("account.prompt.fixBalanceMessage", defaultValue: "Enter the current balance. The difference won’t be added as a transaction.", locale: L10n.locale, bundle: .main)
    }

    /// Enter how much cash is in your wallet now.
    static var accountPromptUpdateBalanceMessage: LocalizedStringResource {
        LocalizedStringResource("account.prompt.updateBalanceMessage", defaultValue: "Enter how much cash is in your wallet now.", locale: L10n.locale, bundle: .main)
    }

    /// Enter your investment’s total value today.
    static var accountPromptUpdateValueMessage: LocalizedStringResource {
        LocalizedStringResource("account.prompt.updateValueMessage", defaultValue: "Enter your investment’s total value today.", locale: L10n.locale, bundle: .main)
    }

    /// Add the first transaction to this account, or upload a statement.
    static var accountRecentEmptyMessage: LocalizedStringResource {
        LocalizedStringResource("account.recent.empty.message", defaultValue: "Add the first transaction to this account, or upload a statement.", locale: L10n.locale, bundle: .main)
    }

    /// No transactions yet
    static var accountRecentEmptyTitle: LocalizedStringResource {
        LocalizedStringResource("account.recent.empty.title", defaultValue: "No transactions yet", locale: L10n.locale, bundle: .main)
    }

    /// See all
    static var accountRecentSeeAll: LocalizedStringResource {
        LocalizedStringResource("account.recent.seeAll", defaultValue: "See all", locale: L10n.locale, bundle: .main)
    }

    /// Recent transactions
    static var accountRecentTitle: LocalizedStringResource {
        LocalizedStringResource("account.recent.title", defaultValue: "Recent transactions", locale: L10n.locale, bundle: .main)
    }

    /// Account archived
    static var accountToastAccountArchived: LocalizedStringResource {
        LocalizedStringResource("account.toast.accountArchived", defaultValue: "Account archived", locale: L10n.locale, bundle: .main)
    }

    /// Account updated
    static var accountToastAccountUpdated: LocalizedStringResource {
        LocalizedStringResource("account.toast.accountUpdated", defaultValue: "Account updated", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t read that amount. Try again.
    static var accountToastAmountUnreadable: LocalizedStringResource {
        LocalizedStringResource("account.toast.amountUnreadable", defaultValue: "Couldn’t read that amount. Try again.", locale: L10n.locale, bundle: .main)
    }

    /// Balance updated
    static var accountToastBalanceUpdated: LocalizedStringResource {
        LocalizedStringResource("account.toast.balanceUpdated", defaultValue: "Balance updated", locale: L10n.locale, bundle: .main)
    }

    /// Card updated
    static var accountToastCardUpdated: LocalizedStringResource {
        LocalizedStringResource("account.toast.cardUpdated", defaultValue: "Card updated", locale: L10n.locale, bundle: .main)
    }

    /// Debt archived
    static var accountToastDebtArchived: LocalizedStringResource {
        LocalizedStringResource("account.toast.debtArchived", defaultValue: "Debt archived", locale: L10n.locale, bundle: .main)
    }

    /// Debt updated
    static var accountToastDebtUpdated: LocalizedStringResource {
        LocalizedStringResource("account.toast.debtUpdated", defaultValue: "Debt updated", locale: L10n.locale, bundle: .main)
    }

    /// IBAN copied
    static var accountToastIbanCopied: LocalizedStringResource {
        LocalizedStringResource("account.toast.ibanCopied", defaultValue: "IBAN copied", locale: L10n.locale, bundle: .main)
    }

    /// Loan updated
    static var accountToastLoanUpdated: LocalizedStringResource {
        LocalizedStringResource("account.toast.loanUpdated", defaultValue: "Loan updated", locale: L10n.locale, bundle: .main)
    }

    /// Unarchived
    static var accountToastUnarchived: LocalizedStringResource {
        LocalizedStringResource("account.toast.unarchived", defaultValue: "Unarchived", locale: L10n.locale, bundle: .main)
    }

    /// Value updated
    static var accountToastValueUpdated: LocalizedStringResource {
        LocalizedStringResource("account.toast.valueUpdated", defaultValue: "Value updated", locale: L10n.locale, bundle: .main)
    }

    /// For tracking only, not advice.
    static var accountTrackingOnlyNote: LocalizedStringResource {
        LocalizedStringResource("account.trackingOnlyNote", defaultValue: "For tracking only, not advice.", locale: L10n.locale, bundle: .main)
    }

    /// Unarchive
    static var accountUnarchive: LocalizedStringResource {
        LocalizedStringResource("account.unarchive", defaultValue: "Unarchive", locale: L10n.locale, bundle: .main)
    }

    /// Update balance
    static var accountUpdateBalance: LocalizedStringResource {
        LocalizedStringResource("account.updateBalance", defaultValue: "Update balance", locale: L10n.locale, bundle: .main)
    }

    /// Update value
    static var accountUpdateValue: LocalizedStringResource {
        LocalizedStringResource("account.updateValue", defaultValue: "Update value", locale: L10n.locale, bundle: .main)
    }

    /// Upload statement
    static var accountUploadStatement: LocalizedStringResource {
        LocalizedStringResource("account.uploadStatement", defaultValue: "Upload statement", locale: L10n.locale, bundle: .main)
    }

    /// Investment value fell from %1$@ in %2$@ to %3$@ in %4$@.
    static func accountValueHistorySummaryFalling(startValue: String, startMonth: String, endValue: String, endMonth: String) -> LocalizedStringResource {
        LocalizedStringResource("account.valueHistory.summaryFalling", defaultValue: "Investment value fell from \(startValue) in \(startMonth) to \(endValue) in \(endMonth).", locale: L10n.locale, bundle: .main)
    }

    /// Investment value rose from %1$@ in %2$@ to %3$@ in %4$@.
    static func accountValueHistorySummaryRising(startValue: String, startMonth: String, endValue: String, endMonth: String) -> LocalizedStringResource {
        LocalizedStringResource("account.valueHistory.summaryRising", defaultValue: "Investment value rose from \(startValue) in \(startMonth) to \(endValue) in \(endMonth).", locale: L10n.locale, bundle: .main)
    }

    /// Value history
    static var accountValueHistoryTitle: LocalizedStringResource {
        LocalizedStringResource("account.valueHistory.title", defaultValue: "Value history", locale: L10n.locale, bundle: .main)
    }

    /// Add account
    static var accountsAddAccount: LocalizedStringResource {
        LocalizedStringResource("accounts.addAccount", defaultValue: "Add account", locale: L10n.locale, bundle: .main)
    }

    /// Connecting
    static var accountsBannerConnectingA11y: LocalizedStringResource {
        LocalizedStringResource("accounts.banner.connectingA11y", defaultValue: "Connecting", locale: L10n.locale, bundle: .main)
    }

    /// Your %@ connection stopped working.
    static func accountsBannerDisconnected(institution: String) -> LocalizedStringResource {
        LocalizedStringResource("accounts.banner.disconnected", defaultValue: "Your \(institution) connection stopped working.", locale: L10n.locale, bundle: .main)
    }

    /// Reconnect
    static var accountsBannerReconnect: LocalizedStringResource {
        LocalizedStringResource("accounts.banner.reconnect", defaultValue: "Reconnect", locale: L10n.locale, bundle: .main)
    }

    /// Reconnecting to %@…
    static func accountsBannerReconnecting(institution: String) -> LocalizedStringResource {
        LocalizedStringResource("accounts.banner.reconnecting", defaultValue: "Reconnecting to \(institution)…", locale: L10n.locale, bundle: .main)
    }

    /// %@ this month
    static func accountsChangeThisMonth(signedChange: String) -> LocalizedStringResource {
        LocalizedStringResource("accounts.change.thisMonth", defaultValue: "\(signedChange) this month", locale: L10n.locale, bundle: .main)
    }

    /// %1$@%2$@M
    static func accountsChartAxisMillions(currencySymbol: String, scaledAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("accounts.chart.axisMillions", defaultValue: "\(currencySymbol)\(scaledAmount)M", locale: L10n.locale, bundle: .main)
    }

    /// Month
    static var accountsChartAxisMonth: LocalizedStringResource {
        LocalizedStringResource("accounts.chart.axisMonth", defaultValue: "Month", locale: L10n.locale, bundle: .main)
    }

    /// %1$@%2$@K
    static func accountsChartAxisThousands(currencySymbol: String, scaledAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("accounts.chart.axisThousands", defaultValue: "\(currencySymbol)\(scaledAmount)K", locale: L10n.locale, bundle: .main)
    }

    /// Value
    static var accountsChartAxisValue: LocalizedStringResource {
        LocalizedStringResource("accounts.chart.axisValue", defaultValue: "Value", locale: L10n.locale, bundle: .main)
    }

    /// Chart, amounts hidden.
    static var accountsChartHiddenA11y: LocalizedStringResource {
        LocalizedStringResource("accounts.chart.hiddenA11y", defaultValue: "Chart, amounts hidden.", locale: L10n.locale, bundle: .main)
    }

    /// Net worth fell from %1$@ in %2$@ to %3$@ in %4$@.
    static func accountsChartSummaryFalling(startValue: String, startMonth: String, endValue: String, endMonth: String) -> LocalizedStringResource {
        LocalizedStringResource("accounts.chart.summaryFalling", defaultValue: "Net worth fell from \(startValue) in \(startMonth) to \(endValue) in \(endMonth).", locale: L10n.locale, bundle: .main)
    }

    /// Net worth, %@
    static func accountsChartSummaryNoHistory(netWorth: String) -> LocalizedStringResource {
        LocalizedStringResource("accounts.chart.summaryNoHistory", defaultValue: "Net worth, \(netWorth)", locale: L10n.locale, bundle: .main)
    }

    /// Net worth rose from %1$@ in %2$@ to %3$@ in %4$@.
    static func accountsChartSummaryRising(startValue: String, startMonth: String, endValue: String, endMonth: String) -> LocalizedStringResource {
        LocalizedStringResource("accounts.chart.summaryRising", defaultValue: "Net worth rose from \(startValue) in \(startMonth) to \(endValue) in \(endMonth).", locale: L10n.locale, bundle: .main)
    }

    /// Zero
    static var accountsChartZeroLine: LocalizedStringResource {
        LocalizedStringResource("accounts.chart.zeroLine", defaultValue: "Zero", locale: L10n.locale, bundle: .main)
    }

    /// Add a bank account, card, or cash to see your net worth here.
    static var accountsEmptyMessage: LocalizedStringResource {
        LocalizedStringResource("accounts.empty.message", defaultValue: "Add a bank account, card, or cash to see your net worth here.", locale: L10n.locale, bundle: .main)
    }

    /// No accounts yet
    static var accountsEmptyTitle: LocalizedStringResource {
        LocalizedStringResource("accounts.empty.title", defaultValue: "No accounts yet", locale: L10n.locale, bundle: .main)
    }

    /// %@ owed
    static func accountsGroupOwedTotal(groupTotal: String) -> LocalizedStringResource {
        LocalizedStringResource("accounts.group.owedTotal", defaultValue: "\(groupTotal) owed", locale: L10n.locale, bundle: .main)
    }

    /// Assets
    static var accountsNetWorthAssets: LocalizedStringResource {
        LocalizedStringResource("accounts.netWorth.assets", defaultValue: "Assets", locale: L10n.locale, bundle: .main)
    }

    /// Debts
    static var accountsNetWorthDebts: LocalizedStringResource {
        LocalizedStringResource("accounts.netWorth.debts", defaultValue: "Debts", locale: L10n.locale, bundle: .main)
    }

    /// Net worth
    static var accountsNetWorthTitle: LocalizedStringResource {
        LocalizedStringResource("accounts.netWorth.title", defaultValue: "Net worth", locale: L10n.locale, bundle: .main)
    }

    /// Payment due %@
    static func accountsRowCardDueDate(dueDate: String) -> LocalizedStringResource {
        LocalizedStringResource("accounts.row.cardDueDate", defaultValue: "Payment due \(dueDate)", locale: L10n.locale, bundle: .main)
    }

    /// Payment due
    static var accountsRowCardDueLabel: LocalizedStringResource {
        LocalizedStringResource("accounts.row.cardDueLabel", defaultValue: "Payment due", locale: L10n.locale, bundle: .main)
    }

    /// Disconnected
    static var accountsRowDisconnectedBadge: LocalizedStringResource {
        LocalizedStringResource("accounts.row.disconnectedBadge", defaultValue: "Disconnected", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ · value as of %2$@
    static func accountsRowInvestmentValuedAt(noteOrInstitution: String, valuationTime: String) -> LocalizedStringResource {
        LocalizedStringResource("accounts.row.investmentValuedAt", defaultValue: "\(noteOrInstitution) · value as of \(valuationTime)", locale: L10n.locale, bundle: .main)
    }

    /// Payment due %@
    static func accountsRowLoanPaymentDate(paymentDate: String) -> LocalizedStringResource {
        LocalizedStringResource("accounts.row.loanPaymentDate", defaultValue: "Payment due \(paymentDate)", locale: L10n.locale, bundle: .main)
    }

    /// Payment due
    static var accountsRowLoanPaymentLabel: LocalizedStringResource {
        LocalizedStringResource("accounts.row.loanPaymentLabel", defaultValue: "Payment due", locale: L10n.locale, bundle: .main)
    }

    /// Overdue
    static var accountsRowPastDue: LocalizedStringResource {
        LocalizedStringResource("accounts.row.pastDue", defaultValue: "Overdue", locale: L10n.locale, bundle: .main)
    }

    /// Accounts
    static var accountsTitle: LocalizedStringResource {
        LocalizedStringResource("accounts.title", defaultValue: "Accounts", locale: L10n.locale, bundle: .main)
    }

    /// Reconnected to %@
    static func accountsToastReconnected(institution: String) -> LocalizedStringResource {
        LocalizedStringResource("accounts.toast.reconnected", defaultValue: "Reconnected to \(institution)", locale: L10n.locale, bundle: .main)
    }

    /// Back
    static var addAccountBackA11y: LocalizedStringResource {
        LocalizedStringResource("addAccount.backA11y", defaultValue: "Back", locale: L10n.locale, bundle: .main)
    }

    /// Returns to account types.
    static var addAccountBackHint: LocalizedStringResource {
        LocalizedStringResource("addAccount.backHint", defaultValue: "Returns to account types.", locale: L10n.locale, bundle: .main)
    }

    /// Choose an account type
    static var addAccountChooserChooseType: LocalizedStringResource {
        LocalizedStringResource("addAccount.chooser.chooseType", defaultValue: "Choose an account type", locale: L10n.locale, bundle: .main)
    }

    /// Or choose an account type
    static var addAccountChooserOrChooseType: LocalizedStringResource {
        LocalizedStringResource("addAccount.chooser.orChooseType", defaultValue: "Or choose an account type", locale: L10n.locale, bundle: .main)
    }

    /// yabidi never asks for your bank password.
    static var addAccountChooserPrivacyNote: LocalizedStringResource {
        LocalizedStringResource("addAccount.chooser.privacyNote", defaultValue: "yabidi never asks for your bank password.", locale: L10n.locale, bundle: .main)
    }

    /// Send me a statement, and I’ll pull out the account and its transactions.
    static var addAccountDocumentMessage: LocalizedStringResource {
        LocalizedStringResource("addAccount.document.message", defaultValue: "Send me a statement, and I’ll pull out the account and its transactions.", locale: L10n.locale, bundle: .main)
    }

    /// Add from a document
    static var addAccountDocumentTitle: LocalizedStringResource {
        LocalizedStringResource("addAccount.document.title", defaultValue: "Add from a document", locale: L10n.locale, bundle: .main)
    }

    /// Give the account a name.
    static var addAccountErrorAccountName: LocalizedStringResource {
        LocalizedStringResource("addAccount.error.accountName", defaultValue: "Give the account a name.", locale: L10n.locale, bundle: .main)
    }

    /// Enter how much you owe.
    static var addAccountErrorAmountOwed: LocalizedStringResource {
        LocalizedStringResource("addAccount.error.amountOwed", defaultValue: "Enter how much you owe.", locale: L10n.locale, bundle: .main)
    }

    /// Enter a rate between 0 and 240.
    static var addAccountErrorAnnualInterestRange: LocalizedStringResource {
        LocalizedStringResource("addAccount.error.annualInterestRange", defaultValue: "Enter a rate between 0 and 240.", locale: L10n.locale, bundle: .main)
    }

    /// Enter the bank name.
    static var addAccountErrorBankName: LocalizedStringResource {
        LocalizedStringResource("addAccount.error.bankName", defaultValue: "Enter the bank name.", locale: L10n.locale, bundle: .main)
    }

    /// Enter the current balance, or 0 if it’s paid off.
    static var addAccountErrorCardBalance: LocalizedStringResource {
        LocalizedStringResource("addAccount.error.cardBalance", defaultValue: "Enter the current balance, or 0 if it’s paid off.", locale: L10n.locale, bundle: .main)
    }

    /// Enter your credit limit.
    static var addAccountErrorCreditLimit: LocalizedStringResource {
        LocalizedStringResource("addAccount.error.creditLimit", defaultValue: "Enter your credit limit.", locale: L10n.locale, bundle: .main)
    }

    /// Enter a rate between 0 and 20.
    static var addAccountErrorInterestRange: LocalizedStringResource {
        LocalizedStringResource("addAccount.error.interestRange", defaultValue: "Enter a rate between 0 and 20.", locale: L10n.locale, bundle: .main)
    }

    /// Enter a valid amount.
    static var addAccountErrorInvalidAmount: LocalizedStringResource {
        LocalizedStringResource("addAccount.error.invalidAmount", defaultValue: "Enter a valid amount.", locale: L10n.locale, bundle: .main)
    }

    /// Enter exactly 4 digits.
    static var addAccountErrorLastFour: LocalizedStringResource {
        LocalizedStringResource("addAccount.error.lastFour", defaultValue: "Enter exactly 4 digits.", locale: L10n.locale, bundle: .main)
    }

    /// Enter a rate between 1 and 100.
    static var addAccountErrorMinimumPaymentRange: LocalizedStringResource {
        LocalizedStringResource("addAccount.error.minimumPaymentRange", defaultValue: "Enter a rate between 1 and 100.", locale: L10n.locale, bundle: .main)
    }

    /// Enter the monthly payment.
    static var addAccountErrorMonthlyPayment: LocalizedStringResource {
        LocalizedStringResource("addAccount.error.monthlyPayment", defaultValue: "Enter the monthly payment.", locale: L10n.locale, bundle: .main)
    }

    /// The amount can’t be negative.
    static var addAccountErrorNegativeAmount: LocalizedStringResource {
        LocalizedStringResource("addAccount.error.negativeAmount", defaultValue: "The amount can’t be negative.", locale: L10n.locale, bundle: .main)
    }

    /// The balance can’t be negative.
    static var addAccountErrorNegativeBalance: LocalizedStringResource {
        LocalizedStringResource("addAccount.error.negativeBalance", defaultValue: "The balance can’t be negative.", locale: L10n.locale, bundle: .main)
    }

    /// The balance can’t be more than the credit limit.
    static var addAccountErrorOverLimit: LocalizedStringResource {
        LocalizedStringResource("addAccount.error.overLimit", defaultValue: "The balance can’t be more than the credit limit.", locale: L10n.locale, bundle: .main)
    }

    /// Enter the number of payments left.
    static var addAccountErrorPaymentsLeft: LocalizedStringResource {
        LocalizedStringResource("addAccount.error.paymentsLeft", defaultValue: "Enter the number of payments left.", locale: L10n.locale, bundle: .main)
    }

    /// Enter the person’s name.
    static var addAccountErrorPersonName: LocalizedStringResource {
        LocalizedStringResource("addAccount.error.personName", defaultValue: "Enter the person’s name.", locale: L10n.locale, bundle: .main)
    }

    /// Enter the remaining balance.
    static var addAccountErrorRemainingBalance: LocalizedStringResource {
        LocalizedStringResource("addAccount.error.remainingBalance", defaultValue: "Enter the remaining balance.", locale: L10n.locale, bundle: .main)
    }

    /// Account name
    static var addAccountFormAccountName: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.accountName", defaultValue: "Account name", locale: L10n.locale, bundle: .main)
    }

    /// Main checking
    static var addAccountFormAccountNamePlaceholder: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.accountNamePlaceholder", defaultValue: "Main checking", locale: L10n.locale, bundle: .main)
    }

    /// Amount owed
    static var addAccountFormAmountOwed: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.amountOwed", defaultValue: "Amount owed", locale: L10n.locale, bundle: .main)
    }

    /// How much you owe this person.
    static var addAccountFormAmountOwedHelp: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.amountOwedHelp", defaultValue: "How much you owe this person.", locale: L10n.locale, bundle: .main)
    }

    /// 0.00
    static var addAccountFormAmountPlaceholder: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.amountPlaceholder", defaultValue: "0.00", locale: L10n.locale, bundle: .main)
    }

    /// APR (%)
    static var addAccountFormAnnualInterest: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.annualInterest", defaultValue: "APR (%)", locale: L10n.locale, bundle: .main)
    }

    /// 22.15
    static var addAccountFormAnnualInterestPlaceholder: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.annualInterestPlaceholder", defaultValue: "22.15", locale: L10n.locale, bundle: .main)
    }

    /// Balance
    static var addAccountFormBalance: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.balance", defaultValue: "Balance", locale: L10n.locale, bundle: .main)
    }

    /// Bank
    static var addAccountFormBank: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.bank", defaultValue: "Bank", locale: L10n.locale, bundle: .main)
    }

    /// yabidi never asks for your bank password.
    static var addAccountFormBankPasswordNote: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.bankPasswordNote", defaultValue: "yabidi never asks for your bank password.", locale: L10n.locale, bundle: .main)
    }

    /// Chase
    static var addAccountFormBankPlaceholder: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.bankPlaceholder", defaultValue: "Chase", locale: L10n.locale, bundle: .main)
    }

    /// Brokerage
    static var addAccountFormBrokerage: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.brokerage", defaultValue: "Brokerage", locale: L10n.locale, bundle: .main)
    }

    /// Brokerage name
    static var addAccountFormBrokeragePlaceholder: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.brokeragePlaceholder", defaultValue: "Brokerage name", locale: L10n.locale, bundle: .main)
    }

    /// Current balance
    static var addAccountFormCardBalance: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.cardBalance", defaultValue: "Current balance", locale: L10n.locale, bundle: .main)
    }

    /// Chase
    static var addAccountFormCardBankPlaceholder: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.cardBankPlaceholder", defaultValue: "Chase", locale: L10n.locale, bundle: .main)
    }

    /// yabidi never asks for your full card number, CVV, or expiration date.
    static var addAccountFormCardDataNote: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.cardDataNote", defaultValue: "yabidi never asks for your full card number, CVV, or expiration date.", locale: L10n.locale, bundle: .main)
    }

    /// Card name
    static var addAccountFormCardName: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.cardName", defaultValue: "Card name", locale: L10n.locale, bundle: .main)
    }

    /// Chase Freedom
    static var addAccountFormCardNamePlaceholder: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.cardNamePlaceholder", defaultValue: "Chase Freedom", locale: L10n.locale, bundle: .main)
    }

    /// Wallet
    static var addAccountFormCashNamePlaceholder: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.cashNamePlaceholder", defaultValue: "Wallet", locale: L10n.locale, bundle: .main)
    }

    /// Credit limit
    static var addAccountFormCreditLimit: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.creditLimit", defaultValue: "Credit limit", locale: L10n.locale, bundle: .main)
    }

    /// 5,000.00
    static var addAccountFormCreditLimitPlaceholder: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.creditLimitPlaceholder", defaultValue: "5,000.00", locale: L10n.locale, bundle: .main)
    }

    /// Currency
    static var addAccountFormCurrency: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.currency", defaultValue: "Currency", locale: L10n.locale, bundle: .main)
    }

    /// Current value
    static var addAccountFormCurrentValue: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.currentValue", defaultValue: "Current value", locale: L10n.locale, bundle: .main)
    }

    /// Day %@
    static func addAccountFormDayOfMonth(day: String) -> LocalizedStringResource {
        LocalizedStringResource("addAccount.form.dayOfMonth", defaultValue: "Day \(day)", locale: L10n.locale, bundle: .main)
    }

    /// Due date
    static var addAccountFormDueDay: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.dueDay", defaultValue: "Due date", locale: L10n.locale, bundle: .main)
    }

    /// Holdings
    static var addAccountFormHoldings: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.holdings", defaultValue: "Holdings", locale: L10n.locale, bundle: .main)
    }

    /// Stocks, funds, bonds
    static var addAccountFormHoldingsPlaceholder: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.holdingsPlaceholder", defaultValue: "Stocks, funds, bonds", locale: L10n.locale, bundle: .main)
    }

    /// Brokerage account
    static var addAccountFormInvestmentNamePlaceholder: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.investmentNamePlaceholder", defaultValue: "Brokerage account", locale: L10n.locale, bundle: .main)
    }

    /// Last 4 digits
    static var addAccountFormLastFour: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.lastFour", defaultValue: "Last 4 digits", locale: L10n.locale, bundle: .main)
    }

    /// Update when you get a new card
    static var addAccountFormLastFourHelpRenewed: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.lastFourHelpRenewed", defaultValue: "Update when you get a new card", locale: L10n.locale, bundle: .main)
    }

    /// Wells Fargo
    static var addAccountFormLoanBankPlaceholder: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.loanBankPlaceholder", defaultValue: "Wells Fargo", locale: L10n.locale, bundle: .main)
    }

    /// Due date
    static var addAccountFormLoanDueDay: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.loanDueDay", defaultValue: "Due date", locale: L10n.locale, bundle: .main)
    }

    /// Loan name
    static var addAccountFormLoanName: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.loanName", defaultValue: "Loan name", locale: L10n.locale, bundle: .main)
    }

    /// Personal loan
    static var addAccountFormLoanNamePlaceholder: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.loanNamePlaceholder", defaultValue: "Personal loan", locale: L10n.locale, bundle: .main)
    }

    /// Minimum payment (%)
    static var addAccountFormMinimumPayment: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.minimumPayment", defaultValue: "Minimum payment (%)", locale: L10n.locale, bundle: .main)
    }

    /// Automatic
    static var addAccountFormMinimumPaymentAuto: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.minimumPaymentAuto", defaultValue: "Automatic", locale: L10n.locale, bundle: .main)
    }

    /// The rate on your statement
    static var addAccountFormMinimumPaymentHelp: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.minimumPaymentHelp", defaultValue: "The rate on your statement", locale: L10n.locale, bundle: .main)
    }

    /// The rate on your statement. If empty, we use the usual rule.
    static var addAccountFormMinimumPaymentHelpAuto: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.minimumPaymentHelpAuto", defaultValue: "The rate on your statement. If empty, we use the usual rule.", locale: L10n.locale, bundle: .main)
    }

    /// Monthly interest (%)
    static var addAccountFormMonthlyInterest: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.monthlyInterest", defaultValue: "Monthly interest (%)", locale: L10n.locale, bundle: .main)
    }

    /// Your payoff plan uses this rate.
    static var addAccountFormMonthlyInterestHelp: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.monthlyInterestHelp", defaultValue: "Your payoff plan uses this rate.", locale: L10n.locale, bundle: .main)
    }

    /// 1.99
    static var addAccountFormMonthlyInterestPlaceholder: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.monthlyInterestPlaceholder", defaultValue: "1.99", locale: L10n.locale, bundle: .main)
    }

    /// Monthly payment
    static var addAccountFormMonthlyPayment: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.monthlyPayment", defaultValue: "Monthly payment", locale: L10n.locale, bundle: .main)
    }

    /// 450.00
    static var addAccountFormMonthlyPaymentPlaceholder: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.monthlyPaymentPlaceholder", defaultValue: "450.00", locale: L10n.locale, bundle: .main)
    }

    /// Name
    static var addAccountFormName: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.name", defaultValue: "Name", locale: L10n.locale, bundle: .main)
    }

    /// Note
    static var addAccountFormNote: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.note", defaultValue: "Note", locale: L10n.locale, bundle: .main)
    }

    /// E.g., by the end of summer
    static var addAccountFormNotePlaceholder: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.notePlaceholder", defaultValue: "E.g., by the end of summer", locale: L10n.locale, bundle: .main)
    }

    /// Optional
    static var addAccountFormOptional: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.optional", defaultValue: "Optional", locale: L10n.locale, bundle: .main)
    }

    /// Payments left
    static var addAccountFormPaymentsLeft: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.paymentsLeft", defaultValue: "Payments left", locale: L10n.locale, bundle: .main)
    }

    /// Money you owe people is tracked interest-free, so your payoff plan doesn’t add interest.
    static var addAccountFormPersonInterestNote: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.personInterestNote", defaultValue: "Money you owe people is tracked interest-free, so your payoff plan doesn’t add interest.", locale: L10n.locale, bundle: .main)
    }

    /// Who you owe
    static var addAccountFormPersonName: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.personName", defaultValue: "Who you owe", locale: L10n.locale, bundle: .main)
    }

    /// My sister
    static var addAccountFormPersonNamePlaceholder: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.personNamePlaceholder", defaultValue: "My sister", locale: L10n.locale, bundle: .main)
    }

    /// Remaining balance
    static var addAccountFormRemainingBalance: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.remainingBalance", defaultValue: "Remaining balance", locale: L10n.locale, bundle: .main)
    }

    /// Statement date
    static var addAccountFormStatementDay: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.statementDay", defaultValue: "Statement date", locale: L10n.locale, bundle: .main)
    }

    /// Add account
    static var addAccountFormSubmit: LocalizedStringResource {
        LocalizedStringResource("addAccount.form.submit", defaultValue: "Add account", locale: L10n.locale, bundle: .main)
    }

    /// Add account
    static var addAccountTitle: LocalizedStringResource {
        LocalizedStringResource("addAccount.title", defaultValue: "Add account", locale: L10n.locale, bundle: .main)
    }

    /// Account added
    static var addAccountToastAdded: LocalizedStringResource {
        LocalizedStringResource("addAccount.toast.added", defaultValue: "Account added", locale: L10n.locale, bundle: .main)
    }

    /// Checking, savings, foreign currency
    static var addAccountTypeBankSubtitle: LocalizedStringResource {
        LocalizedStringResource("addAccount.type.bank.subtitle", defaultValue: "Checking, savings, foreign currency", locale: L10n.locale, bundle: .main)
    }

    /// Bank account
    static var addAccountTypeBankTitle: LocalizedStringResource {
        LocalizedStringResource("addAccount.type.bank.title", defaultValue: "Bank account", locale: L10n.locale, bundle: .main)
    }

    /// Wallet, cash at home
    static var addAccountTypeCashSubtitle: LocalizedStringResource {
        LocalizedStringResource("addAccount.type.cash.subtitle", defaultValue: "Wallet, cash at home", locale: L10n.locale, bundle: .main)
    }

    /// Cash
    static var addAccountTypeCashTitle: LocalizedStringResource {
        LocalizedStringResource("addAccount.type.cash.title", defaultValue: "Cash", locale: L10n.locale, bundle: .main)
    }

    /// Credit limit, statement date, and due date
    static var addAccountTypeCreditCardSubtitle: LocalizedStringResource {
        LocalizedStringResource("addAccount.type.creditCard.subtitle", defaultValue: "Credit limit, statement date, and due date", locale: L10n.locale, bundle: .main)
    }

    /// Credit card
    static var addAccountTypeCreditCardTitle: LocalizedStringResource {
        LocalizedStringResource("addAccount.type.creditCard.title", defaultValue: "Credit card", locale: L10n.locale, bundle: .main)
    }

    /// Brokerage, 401(k), IRA · value updated manually or from a statement
    static var addAccountTypeInvestmentSubtitle: LocalizedStringResource {
        LocalizedStringResource("addAccount.type.investment.subtitle", defaultValue: "Brokerage, 401(k), IRA · value updated manually or from a statement", locale: L10n.locale, bundle: .main)
    }

    /// Investment account
    static var addAccountTypeInvestmentTitle: LocalizedStringResource {
        LocalizedStringResource("addAccount.type.investment.title", defaultValue: "Investment account", locale: L10n.locale, bundle: .main)
    }

    /// Payments left and monthly payment
    static var addAccountTypeLoanSubtitle: LocalizedStringResource {
        LocalizedStringResource("addAccount.type.loan.subtitle", defaultValue: "Payments left and monthly payment", locale: L10n.locale, bundle: .main)
    }

    /// Loan
    static var addAccountTypeLoanTitle: LocalizedStringResource {
        LocalizedStringResource("addAccount.type.loan.title", defaultValue: "Loan", locale: L10n.locale, bundle: .main)
    }

    /// Friends or family · can be interest-free
    static var addAccountTypePersonSubtitle: LocalizedStringResource {
        LocalizedStringResource("addAccount.type.person.subtitle", defaultValue: "Friends or family · can be interest-free", locale: L10n.locale, bundle: .main)
    }

    /// Money you owe someone
    static var addAccountTypePersonTitle: LocalizedStringResource {
        LocalizedStringResource("addAccount.type.person.title", defaultValue: "Money you owe someone", locale: L10n.locale, bundle: .main)
    }

    /// Dark
    static var appAppearanceDark: LocalizedStringResource {
        LocalizedStringResource("app.appearance.dark", defaultValue: "Dark", locale: L10n.locale, bundle: .main)
    }

    /// Light
    static var appAppearanceLight: LocalizedStringResource {
        LocalizedStringResource("app.appearance.light", defaultValue: "Light", locale: L10n.locale, bundle: .main)
    }

    /// System
    static var appAppearanceSystem: LocalizedStringResource {
        LocalizedStringResource("app.appearance.system", defaultValue: "System", locale: L10n.locale, bundle: .main)
    }

    /// yabidi
    static var appBrandName: LocalizedStringResource {
        LocalizedStringResource("app.brandName", defaultValue: "yabidi", locale: L10n.locale, bundle: .main)
    }

    /// Enter manually
    static var assistantActionEnterManually: LocalizedStringResource {
        LocalizedStringResource("assistant.action.enterManually", defaultValue: "Enter manually", locale: L10n.locale, bundle: .main)
    }

    /// Open payoff plan
    static var assistantActionOpenPayoffPlan: LocalizedStringResource {
        LocalizedStringResource("assistant.action.openPayoffPlan", defaultValue: "Open payoff plan", locale: L10n.locale, bundle: .main)
    }

    /// Take photo
    static var assistantActionTakePhoto: LocalizedStringResource {
        LocalizedStringResource("assistant.action.takePhoto", defaultValue: "Take photo", locale: L10n.locale, bundle: .main)
    }

    /// Confirmation card
    static var assistantAnnounceConfirmCard: LocalizedStringResource {
        LocalizedStringResource("assistant.announce.confirmCard", defaultValue: "Confirmation card", locale: L10n.locale, bundle: .main)
    }

    /// Simulation card
    static var assistantAnnounceSimulationCard: LocalizedStringResource {
        LocalizedStringResource("assistant.announce.simulationCard", defaultValue: "Simulation card", locale: L10n.locale, bundle: .main)
    }

    /// Budget suggestion card
    static var assistantAnnounceSuggestionCard: LocalizedStringResource {
        LocalizedStringResource("assistant.announce.suggestionCard", defaultValue: "Budget suggestion card", locale: L10n.locale, bundle: .main)
    }

    /// Spending summary card
    static var assistantAnnounceSummaryCard: LocalizedStringResource {
        LocalizedStringResource("assistant.announce.summaryCard", defaultValue: "Spending summary card", locale: L10n.locale, bundle: .main)
    }

    /// Add attachment
    static var assistantAttachA11yLabel: LocalizedStringResource {
        LocalizedStringResource("assistant.attach.a11yLabel", defaultValue: "Add attachment", locale: L10n.locale, bundle: .main)
    }

    /// Choose file
    static var assistantAttachChooseFile: LocalizedStringResource {
        LocalizedStringResource("assistant.attach.chooseFile", defaultValue: "Choose file", locale: L10n.locale, bundle: .main)
    }

    /// PDF bill or statement
    static var assistantAttachChooseFileSubtitle: LocalizedStringResource {
        LocalizedStringResource("assistant.attach.chooseFileSubtitle", defaultValue: "PDF bill or statement", locale: L10n.locale, bundle: .main)
    }

    /// Choose photo
    static var assistantAttachChoosePhoto: LocalizedStringResource {
        LocalizedStringResource("assistant.attach.choosePhoto", defaultValue: "Choose photo", locale: L10n.locale, bundle: .main)
    }

    /// 3 pages · 412 KB
    static var assistantAttachmentDemoFileDetail: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.demoFileDetail", defaultValue: "3 pages · 412 KB", locale: L10n.locale, bundle: .main)
    }

    /// Document photo
    static var assistantAttachmentDocumentPhoto: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.documentPhoto", defaultValue: "Document photo", locale: L10n.locale, bundle: .main)
    }

    /// Blurry document photo
    static var assistantAttachmentDocumentPhotoBlurry: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.documentPhotoBlurry", defaultValue: "Blurry document photo", locale: L10n.locale, bundle: .main)
    }

    /// The camera isn’t available
    static var assistantAttachmentErrorCameraTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.error.cameraTitle", defaultValue: "The camera isn’t available", locale: L10n.locale, bundle: .main)
    }

    /// I couldn’t open the camera on this device. You can choose a photo instead.
    static var assistantAttachmentErrorCameraUnavailable: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.error.cameraUnavailable", defaultValue: "I couldn’t open the camera on this device. You can choose a photo instead.", locale: L10n.locale, bundle: .main)
    }

    /// I couldn’t open this file
    static var assistantAttachmentErrorCantOpenTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.error.cantOpenTitle", defaultValue: "I couldn’t open this file", locale: L10n.locale, bundle: .main)
    }

    /// This PDF is password-protected. Save a copy without the password, or take photos of the pages.
    static var assistantAttachmentErrorLocked: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.error.locked", defaultValue: "This PDF is password-protected. Save a copy without the password, or take photos of the pages.", locale: L10n.locale, bundle: .main)
    }

    /// Try again with a sharp photo in good light, or enter the expense manually.
    static var assistantAttachmentErrorNoText: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.error.noText", defaultValue: "Try again with a sharp photo in good light, or enter the expense manually.", locale: L10n.locale, bundle: .main)
    }

    /// I couldn’t read any text
    static var assistantAttachmentErrorNoTextTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.error.noTextTitle", defaultValue: "I couldn’t read any text", locale: L10n.locale, bundle: .main)
    }

    /// This file is too big
    static var assistantAttachmentErrorTooBigTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.error.tooBigTitle", defaultValue: "This file is too big", locale: L10n.locale, bundle: .main)
    }

    /// I can read up to 30,000 characters at a time. Choose a shorter file or take photos of the pages you need.
    static var assistantAttachmentErrorTooLong: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.error.tooLong", defaultValue: "I can read up to 30,000 characters at a time. Choose a shorter file or take photos of the pages you need.", locale: L10n.locale, bundle: .main)
    }

    /// I can read up to 10 pages at a time. Choose a shorter file or take photos of the pages you need.
    static var assistantAttachmentErrorTooManyPages: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.error.tooManyPages", defaultValue: "I can read up to 10 pages at a time. Choose a shorter file or take photos of the pages you need.", locale: L10n.locale, bundle: .main)
    }

    /// Choose a PDF or a photo of your receipt or statement.
    static var assistantAttachmentErrorUnreadable: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.error.unreadable", defaultValue: "Choose a PDF or a photo of your receipt or statement.", locale: L10n.locale, bundle: .main)
    }

    /// %lld details hidden
    static func assistantAttachmentHiddenCount(count: Int) -> LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.hiddenCount", defaultValue: "\(count) details hidden", locale: L10n.locale, bundle: .main)
    }

    /// %lld pages
    static func assistantAttachmentPageCount(pageCount: Int) -> LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.pageCount", defaultValue: "\(pageCount) pages", locale: L10n.locale, bundle: .main)
    }

    /// Only the masked text is sent. The file stays on your phone.
    static var assistantAttachmentPrivacyNote: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.privacyNote", defaultValue: "Only the masked text is sent. The file stays on your phone.", locale: L10n.locale, bundle: .main)
    }

    /// Reading…
    static var assistantAttachmentReading: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.reading", defaultValue: "Reading…", locale: L10n.locale, bundle: .main)
    }

    /// Receipt photo
    static var assistantAttachmentReceiptPhoto: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.receiptPhoto", defaultValue: "Receipt photo", locale: L10n.locale, bundle: .main)
    }

    /// Blurry receipt photo
    static var assistantAttachmentReceiptPhotoBlurry: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.receiptPhotoBlurry", defaultValue: "Blurry receipt photo", locale: L10n.locale, bundle: .main)
    }

    /// Remove attachment
    static var assistantAttachmentRemoveA11yLabel: LocalizedStringResource {
        LocalizedStringResource("assistant.attachment.remove.a11yLabel", defaultValue: "Remove attachment", locale: L10n.locale, bundle: .main)
    }

    /// Your assets
    static var assistantCardAssetsTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.card.assets.title", defaultValue: "Your assets", locale: L10n.locale, bundle: .main)
    }

    /// No budget yet. You can set up a monthly budget in Plans.
    static var assistantCardBudgetEmpty: LocalizedStringResource {
        LocalizedStringResource("assistant.card.budget.empty", defaultValue: "No budget yet. You can set up a monthly budget in Plans.", locale: L10n.locale, bundle: .main)
    }

    /// %@ left
    static func assistantCardBudgetLeft(amount: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.card.budget.left", defaultValue: "\(amount) left", locale: L10n.locale, bundle: .main)
    }

    /// %@ over
    static func assistantCardBudgetOver(amount: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.card.budget.over", defaultValue: "\(amount) over", locale: L10n.locale, bundle: .main)
    }

    /// Next payment · %@
    static func assistantCardDebtsNextPayment(date: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.card.debts.nextPayment", defaultValue: "Next payment · \(date)", locale: L10n.locale, bundle: .main)
    }

    /// Your debts
    static var assistantCardDebtsTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.card.debts.title", defaultValue: "Your debts", locale: L10n.locale, bundle: .main)
    }

    /// Your goals
    static var assistantCardGoalsTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.card.goals.title", defaultValue: "Your goals", locale: L10n.locale, bundle: .main)
    }

    /// %@ summary
    static func assistantCardMonthOverviewTitle(monthName: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.card.monthOverview.title", defaultValue: "\(monthName) summary", locale: L10n.locale, bundle: .main)
    }

    /// Open report
    static var assistantCardOpenReport: LocalizedStringResource {
        LocalizedStringResource("assistant.card.openReport", defaultValue: "Open report", locale: L10n.locale, bundle: .main)
    }

    /// Reading receipt…
    static var assistantCardReadingReceipt: LocalizedStringResource {
        LocalizedStringResource("assistant.card.reading.receipt", defaultValue: "Reading receipt…", locale: L10n.locale, bundle: .main)
    }

    /// Reading statement…
    static var assistantCardReadingStatement: LocalizedStringResource {
        LocalizedStringResource("assistant.card.reading.statement", defaultValue: "Reading statement…", locale: L10n.locale, bundle: .main)
    }

    /// The photo is blurry and the bottom of the receipt is cut off, so I couldn’t see the total.
    static var assistantCardReceiptErrorMessage: LocalizedStringResource {
        LocalizedStringResource("assistant.card.receiptError.message", defaultValue: "The photo is blurry and the bottom of the receipt is cut off, so I couldn’t see the total.", locale: L10n.locale, bundle: .main)
    }

    /// Retake photo
    static var assistantCardReceiptErrorRetake: LocalizedStringResource {
        LocalizedStringResource("assistant.card.receiptError.retake", defaultValue: "Retake photo", locale: L10n.locale, bundle: .main)
    }

    /// Place the receipt flat on a dark surface
    static var assistantCardReceiptErrorTipFlat: LocalizedStringResource {
        LocalizedStringResource("assistant.card.receiptError.tipFlat", defaultValue: "Place the receipt flat on a dark surface", locale: L10n.locale, bundle: .main)
    }

    /// Keep the whole receipt in the frame
    static var assistantCardReceiptErrorTipFrame: LocalizedStringResource {
        LocalizedStringResource("assistant.card.receiptError.tipFrame", defaultValue: "Keep the whole receipt in the frame", locale: L10n.locale, bundle: .main)
    }

    /// Use good light and avoid shadows
    static var assistantCardReceiptErrorTipLight: LocalizedStringResource {
        LocalizedStringResource("assistant.card.receiptError.tipLight", defaultValue: "Use good light and avoid shadows", locale: L10n.locale, bundle: .main)
    }

    /// I couldn’t read the receipt
    static var assistantCardReceiptErrorTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.card.receiptError.title", defaultValue: "I couldn’t read the receipt", locale: L10n.locale, bundle: .main)
    }

    /// Budget left
    static var assistantCardSpendingSummaryBudgetLeft: LocalizedStringResource {
        LocalizedStringResource("assistant.card.spendingSummary.budgetLeft", defaultValue: "Budget left", locale: L10n.locale, bundle: .main)
    }

    /// %@ of spending
    static func assistantCardSpendingSummaryCategoryShare(share: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.card.spendingSummary.categoryShare", defaultValue: "\(share) of spending", locale: L10n.locale, bundle: .main)
    }

    /// Net
    static var assistantCardSpendingSummaryNet: LocalizedStringResource {
        LocalizedStringResource("assistant.card.spendingSummary.net", defaultValue: "Net", locale: L10n.locale, bundle: .main)
    }

    /// %@ spending
    static func assistantCardSpendingSummaryTitle(monthName: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.card.spendingSummary.title", defaultValue: "\(monthName) spending", locale: L10n.locale, bundle: .main)
    }

    /// Add coffee %@
    static func assistantChipAddCoffee(amount: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.chip.addCoffee", defaultValue: "Add coffee \(amount)", locale: L10n.locale, bundle: .main)
    }

    /// Add expense
    static var assistantChipAddExpense: LocalizedStringResource {
        LocalizedStringResource("assistant.chip.addExpense", defaultValue: "Add expense", locale: L10n.locale, bundle: .main)
    }

    /// Add money
    static var assistantChipAddMoney: LocalizedStringResource {
        LocalizedStringResource("assistant.chip.addMoney", defaultValue: "Add money", locale: L10n.locale, bundle: .main)
    }

    /// What if I pay %@ more a month on debt?
    static func assistantChipExtraPerMonthMessage(amount: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.chip.extraPerMonth.message", defaultValue: "What if I pay \(amount) more a month on debt?", locale: L10n.locale, bundle: .main)
    }

    /// %@ more a month
    static func assistantChipExtraPerMonthTitle(amount: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.chip.extraPerMonth.title", defaultValue: "\(amount) more a month", locale: L10n.locale, bundle: .main)
    }

    /// Go to goals
    static var assistantChipGoToGoals: LocalizedStringResource {
        LocalizedStringResource("assistant.chip.goToGoals", defaultValue: "Go to goals", locale: L10n.locale, bundle: .main)
    }

    /// How are my debts doing?
    static var assistantChipHowAreMyDebts: LocalizedStringResource {
        LocalizedStringResource("assistant.chip.howAreMyDebts", defaultValue: "How are my debts doing?", locale: L10n.locale, bundle: .main)
    }

    /// How’s my budget?
    static var assistantChipHowIsMyBudget: LocalizedStringResource {
        LocalizedStringResource("assistant.chip.howIsMyBudget", defaultValue: "How’s my budget?", locale: L10n.locale, bundle: .main)
    }

    /// My accounts
    static var assistantChipMyAccounts: LocalizedStringResource {
        LocalizedStringResource("assistant.chip.myAccounts", defaultValue: "My accounts", locale: L10n.locale, bundle: .main)
    }

    /// Open debt details
    static var assistantChipOpenDebtDetails: LocalizedStringResource {
        LocalizedStringResource("assistant.chip.openDebtDetails", defaultValue: "Open debt details", locale: L10n.locale, bundle: .main)
    }

    /// Open the form
    static var assistantChipOpenForm: LocalizedStringResource {
        LocalizedStringResource("assistant.chip.openForm", defaultValue: "Open the form", locale: L10n.locale, bundle: .main)
    }

    /// My portfolio breakdown
    static var assistantChipPortfolioBreakdown: LocalizedStringResource {
        LocalizedStringResource("assistant.chip.portfolioBreakdown", defaultValue: "My portfolio breakdown", locale: L10n.locale, bundle: .main)
    }

    /// Message limit reached
    static var assistantChipQuotaReachedA11yValue: LocalizedStringResource {
        LocalizedStringResource("assistant.chip.quotaReached.a11yValue", defaultValue: "Message limit reached", locale: L10n.locale, bundle: .main)
    }

    /// Record payment
    static var assistantChipRecordPayment: LocalizedStringResource {
        LocalizedStringResource("assistant.chip.recordPayment", defaultValue: "Record payment", locale: L10n.locale, bundle: .main)
    }

    /// My savings goals
    static var assistantChipSavingsGoals: LocalizedStringResource {
        LocalizedStringResource("assistant.chip.savingsGoals", defaultValue: "My savings goals", locale: L10n.locale, bundle: .main)
    }

    /// Scan receipt
    static var assistantChipScanReceipt: LocalizedStringResource {
        LocalizedStringResource("assistant.chip.scanReceipt", defaultValue: "Scan receipt", locale: L10n.locale, bundle: .main)
    }

    /// What if I pay %@ more on debt?
    static func assistantChipSimulateExtra(amount: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.chip.simulateExtra", defaultValue: "What if I pay \(amount) more on debt?", locale: L10n.locale, bundle: .main)
    }

    /// Update
    static var assistantChipUpdate: LocalizedStringResource {
        LocalizedStringResource("assistant.chip.update", defaultValue: "Update", locale: L10n.locale, bundle: .main)
    }

    /// Upload statement
    static var assistantChipUploadStatement: LocalizedStringResource {
        LocalizedStringResource("assistant.chip.uploadStatement", defaultValue: "Upload statement", locale: L10n.locale, bundle: .main)
    }

    /// Where did my money go this month?
    static var assistantChipWhereDidMyMoneyGo: LocalizedStringResource {
        LocalizedStringResource("assistant.chip.whereDidMyMoneyGo", defaultValue: "Where did my money go this month?", locale: L10n.locale, bundle: .main)
    }

    /// What you say is transcribed on your phone. You can edit it before sending.
    static var assistantComposerDictateA11yHint: LocalizedStringResource {
        LocalizedStringResource("assistant.composer.dictate.a11yHint", defaultValue: "What you say is transcribed on your phone. You can edit it before sending.", locale: L10n.locale, bundle: .main)
    }

    /// Dictate
    static var assistantComposerDictateA11yLabel: LocalizedStringResource {
        LocalizedStringResource("assistant.composer.dictate.a11yLabel", defaultValue: "Dictate", locale: L10n.locale, bundle: .main)
    }

    /// Opens the keyboard so you can dictate with its microphone.
    static var assistantComposerKeyboardDictationHint: LocalizedStringResource {
        LocalizedStringResource("assistant.composer.keyboardDictationHint", defaultValue: "Opens the keyboard so you can dictate with its microphone.", locale: L10n.locale, bundle: .main)
    }

    /// Listening…
    static var assistantComposerListeningPlaceholder: LocalizedStringResource {
        LocalizedStringResource("assistant.composer.listeningPlaceholder", defaultValue: "Listening…", locale: L10n.locale, bundle: .main)
    }

    /// Message the assistant
    static var assistantComposerPlaceholder: LocalizedStringResource {
        LocalizedStringResource("assistant.composer.placeholder", defaultValue: "Message the assistant", locale: L10n.locale, bundle: .main)
    }

    /// Send
    static var assistantComposerSendA11yLabel: LocalizedStringResource {
        LocalizedStringResource("assistant.composer.send.a11yLabel", defaultValue: "Send", locale: L10n.locale, bundle: .main)
    }

    /// Start voice chat
    static var assistantComposerStartVoiceChat: LocalizedStringResource {
        LocalizedStringResource("assistant.composer.startVoiceChat", defaultValue: "Start voice chat", locale: L10n.locale, bundle: .main)
    }

    /// Stop listening
    static var assistantComposerStopDictation: LocalizedStringResource {
        LocalizedStringResource("assistant.composer.stopDictation", defaultValue: "Stop listening", locale: L10n.locale, bundle: .main)
    }

    /// What you said stays in the text field
    static var assistantComposerStopDictationHint: LocalizedStringResource {
        LocalizedStringResource("assistant.composer.stopDictationHint", defaultValue: "What you said stays in the text field", locale: L10n.locale, bundle: .main)
    }

    /// AI
    static var assistantConfirmBadgeAi: LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.badge.ai", defaultValue: "AI", locale: L10n.locale, bundle: .main)
    }

    /// Canceled
    static var assistantConfirmBadgeCanceled: LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.badge.canceled", defaultValue: "Canceled", locale: L10n.locale, bundle: .main)
    }

    /// From receipt
    static var assistantConfirmBadgeFromReceipt: LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.badge.fromReceipt", defaultValue: "From receipt", locale: L10n.locale, bundle: .main)
    }

    /// From statement
    static var assistantConfirmBadgeFromStatement: LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.badge.fromStatement", defaultValue: "From statement", locale: L10n.locale, bundle: .main)
    }

    /// Receipt matched
    static var assistantConfirmBadgeReceiptMatched: LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.badge.receiptMatched", defaultValue: "Receipt matched", locale: L10n.locale, bundle: .main)
    }

    /// Opens transaction details.
    static var assistantConfirmCollapsedA11yHint: LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.collapsed.a11yHint", defaultValue: "Opens transaction details.", locale: L10n.locale, bundle: .main)
    }

    /// %lld transactions
    static func assistantConfirmCollapsedCount(count: Int) -> LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.collapsedCount", defaultValue: "\(count) transactions", locale: L10n.locale, bundle: .main)
    }

    /// Selects or deselects this transaction.
    static var assistantConfirmItemA11yHint: LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.item.a11yHint", defaultValue: "Selects or deselects this transaction.", locale: L10n.locale, bundle: .main)
    }

    /// Not selected
    static var assistantConfirmItemNotSelectedA11yValue: LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.item.notSelected.a11yValue", defaultValue: "Not selected", locale: L10n.locale, bundle: .main)
    }

    /// Selected
    static var assistantConfirmItemSelectedA11yValue: LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.item.selected.a11yValue", defaultValue: "Selected", locale: L10n.locale, bundle: .main)
    }

    /// This expense is already recorded. If you confirm, I’ll attach the receipt to it instead of adding a new one.
    static var assistantConfirmMatchedNote: LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.matchedNote", defaultValue: "This expense is already recorded. If you confirm, I’ll attach the receipt to it instead of adding a new one.", locale: L10n.locale, bundle: .main)
    }

    /// I didn’t select the cash advance. You could track it as a separate debt instead.
    static var assistantConfirmReviewNoteCashAdvance: LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.reviewNote.cashAdvance", defaultValue: "I didn’t select the cash advance. You could track it as a separate debt instead.", locale: L10n.locale, bundle: .main)
    }

    /// I didn’t select the lines marked Review. You can check them against the document and select them.
    static var assistantConfirmReviewNoteDocument: LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.reviewNote.document", defaultValue: "I didn’t select the lines marked Review. You can check them against the document and select them.", locale: L10n.locale, bundle: .main)
    }

    /// Save %lld transactions
    static func assistantConfirmSaveCount(selectedCount: Int) -> LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.saveCount", defaultValue: "Save \(selectedCount) transactions", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ of %2$lld selected
    static func assistantConfirmSelectedCount(selectedCount: String, totalCount: Int) -> LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.selectedCount", defaultValue: "\(selectedCount) of \(totalCount) selected", locale: L10n.locale, bundle: .main)
    }

    /// Attach receipt to this transaction?
    static var assistantConfirmTitleMatched: LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.titleMatched", defaultValue: "Attach receipt to this transaction?", locale: L10n.locale, bundle: .main)
    }

    /// %lld new transactions
    static func assistantConfirmTitleMulti(count: Int) -> LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.titleMulti", defaultValue: "\(count) new transactions", locale: L10n.locale, bundle: .main)
    }

    /// Want me to save this?
    static var assistantConfirmTitleSingle: LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.titleSingle", defaultValue: "Want me to save this?", locale: L10n.locale, bundle: .main)
    }

    /// Shows them in Transactions
    static var assistantConfirmCollapsedShowA11yHint: LocalizedStringResource {
        LocalizedStringResource("assistant.confirm.collapsedShowA11yHint", defaultValue: "Shows them in Transactions", locale: L10n.locale, bundle: .main)
    }

    /// Accept and continue
    static var assistantConsentAccept: LocalizedStringResource {
        LocalizedStringResource("assistant.consent.accept", defaultValue: "Accept and continue", locale: L10n.locale, bundle: .main)
    }

    /// You can manage your consent, my memory, and your chat history in Profile › Assistant and AI.
    static var assistantConsentBenefitManage: LocalizedStringResource {
        LocalizedStringResource("assistant.consent.benefit.manage", defaultValue: "You can manage your consent, my memory, and your chat history in Profile › Assistant and AI.", locale: L10n.locale, bundle: .main)
    }

    /// I don’t give advice, and I never change a record without your OK.
    static var assistantConsentBenefitNoAdvice: LocalizedStringResource {
        LocalizedStringResource("assistant.consent.benefit.noAdvice", defaultValue: "I don’t give advice, and I never change a record without your OK.", locale: L10n.locale, bundle: .main)
    }

    /// Only text is sent: what you type or say, and the text of receipts and documents you attach, read on your phone with card numbers, IBANs, ID numbers, email addresses and your name masked. Photos, files and recordings never leave your phone.
    static var assistantConsentBenefitTextOnly: LocalizedStringResource {
        LocalizedStringResource("assistant.consent.benefit.textOnly", defaultValue: "Only text is sent: what you type or say, and the text of receipts and documents you attach, read on your phone with card numbers, IBANs, ID numbers, email addresses and your name masked. Photos, files and recordings never leave your phone.", locale: L10n.locale, bundle: .main)
    }

    /// Details are in our [Privacy Policy](https://yabidi.com/privacy).
    static var assistantConsentDetails: LocalizedStringResource {
        LocalizedStringResource("assistant.consent.details", defaultValue: "Details are in our [Privacy Policy](https://yabidi.com/privacy).", locale: L10n.locale, bundle: .main)
    }

    /// To answer you, your message, the text of any receipt or document you attach, your chat history, the short notes I remember, and your financial summary are sent to Anthropic’s Claude model. The summary includes totals, budgets, goals, debts, account names, and the names of places where you spent money.
    static var assistantConsentMessage: LocalizedStringResource {
        LocalizedStringResource("assistant.consent.message", defaultValue: "To answer you, your message, the text of any receipt or document you attach, your chat history, the short notes I remember, and your financial summary are sent to Anthropic’s Claude model. The summary includes totals, budgets, goals, debts, account names, and the names of places where you spent money.", locale: L10n.locale, bundle: .main)
    }

    /// To continue, allow the assistant to use your data.
    static var assistantConsentRequired: LocalizedStringResource {
        LocalizedStringResource("assistant.consent.required", defaultValue: "To continue, allow the assistant to use your data.", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t save your consent. Check your internet connection and try again.
    static var assistantConsentSaveFailed: LocalizedStringResource {
        LocalizedStringResource("assistant.consent.saveFailed", defaultValue: "Couldn’t save your consent. Check your internet connection and try again.", locale: L10n.locale, bundle: .main)
    }

    /// The assistant uses AI
    static var assistantConsentTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.consent.title", defaultValue: "The assistant uses AI", locale: L10n.locale, bundle: .main)
    }

    /// The answer was cut off.
    static var assistantErrorInterrupted: LocalizedStringResource {
        LocalizedStringResource("assistant.error.interrupted", defaultValue: "The answer was cut off.", locale: L10n.locale, bundle: .main)
    }

    /// The assistant isn’t available right now. Try again in a little while.
    static var assistantErrorUnavailable: LocalizedStringResource {
        LocalizedStringResource("assistant.error.unavailable", defaultValue: "The assistant isn’t available right now. Try again in a little while.", locale: L10n.locale, bundle: .main)
    }

    /// The assistant isn’t available right now, so this answer comes from the simple assistant on your phone.
    static var assistantFallbackNotice: LocalizedStringResource {
        LocalizedStringResource("assistant.fallback.notice", defaultValue: "The assistant isn’t available right now, so this answer comes from the simple assistant on your phone.", locale: L10n.locale, bundle: .main)
    }

    /// Hi. What would you like to do today?
    static var assistantGreetingGeneric: LocalizedStringResource {
        LocalizedStringResource("assistant.greeting.generic", defaultValue: "Hi. What would you like to do today?", locale: L10n.locale, bundle: .main)
    }

    /// Hi, %@. What would you like to do today?
    static func assistantGreetingNamed(userName: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.greeting.named", defaultValue: "Hi, \(userName). What would you like to do today?", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ is %2$@ over budget
    static func assistantInsightBudgetOver(categoryName: String, overAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.insight.budgetOver", defaultValue: "\(categoryName) is \(overAmount) over budget", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ is at %2$@ of budget
    static func assistantInsightBudgetWarning(categoryName: String, percentUsed: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.insight.budgetWarning", defaultValue: "\(categoryName) is at \(percentUsed) of budget", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ is at %2$@, %3$@ is %4$@ over budget
    static func assistantInsightBudgetWarningAndOver(warningCategory: String, percentUsed: String, overCategory: String, overAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.insight.budgetWarningAndOver", defaultValue: "\(warningCategory) is at \(percentUsed), \(overCategory) is \(overAmount) over budget", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ is %2$@ used
    static func assistantInsightBudgetWarningOnly(categoryName: String, percentUsed: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.insight.budgetWarningOnly", defaultValue: "\(categoryName) is \(percentUsed) used", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ %2$@ used
    static func assistantInsightBudgetWarningPart(categoryName: String, percentUsed: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.insight.budgetWarningPart", defaultValue: "\(categoryName) \(percentUsed) used", locale: L10n.locale, bundle: .main)
    }

    /// You spent %@ less than last month
    static func assistantInsightTrendDown(percentChange: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.insight.trendDown", defaultValue: "You spent \(percentChange) less than last month", locale: L10n.locale, bundle: .main)
    }

    /// You spent about the same as last month
    static var assistantInsightTrendSame: LocalizedStringResource {
        LocalizedStringResource("assistant.insight.trendSame", defaultValue: "You spent about the same as last month", locale: L10n.locale, bundle: .main)
    }

    /// You spent %@ more than last month
    static func assistantInsightTrendUp(percentChange: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.insight.trendUp", defaultValue: "You spent \(percentChange) more than last month", locale: L10n.locale, bundle: .main)
    }

    /// %1$@: %2$@ due %3$@
    static func assistantInsightUpcomingPayment(accountName: String, amount: String, dueDate: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.insight.upcomingPayment", defaultValue: "\(accountName): \(amount) due \(dueDate)", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ at %2$@
    static func assistantItemDayTime(dayWord: String, time: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.item.dayTime", defaultValue: "\(dayWord) at \(time)", locale: L10n.locale, bundle: .main)
    }

    /// today
    static var assistantItemDayWordToday: LocalizedStringResource {
        LocalizedStringResource("assistant.item.dayWord.today", defaultValue: "today", locale: L10n.locale, bundle: .main)
    }

    /// yesterday
    static var assistantItemDayWordYesterday: LocalizedStringResource {
        LocalizedStringResource("assistant.item.dayWord.yesterday", defaultValue: "yesterday", locale: L10n.locale, bundle: .main)
    }

    /// Installment %1$lld of %2$lld
    static func assistantItemInstallment(installmentCurrent: Int, installmentTotal: Int) -> LocalizedStringResource {
        LocalizedStringResource("assistant.item.installment", defaultValue: "Installment \(installmentCurrent) of \(installmentTotal)", locale: L10n.locale, bundle: .main)
    }

    /// I don’t give financial advice; I show you the numbers and lay out options. I never save anything without your approval.
    static var assistantLegalNote: LocalizedStringResource {
        LocalizedStringResource("assistant.legalNote", defaultValue: "I don’t give financial advice; I show you the numbers and lay out options. I never save anything without your approval.", locale: L10n.locale, bundle: .main)
    }

    /// A health professional can give you better information on this. You can ask me anything about your spending.
    static var assistantLimitHealthMessage: LocalizedStringResource {
        LocalizedStringResource("assistant.limit.health.message", defaultValue: "A health professional can give you better information on this. You can ask me anything about your spending.", locale: L10n.locale, bundle: .main)
    }

    /// I can’t help with health questions
    static var assistantLimitHealthTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.limit.health.title", defaultValue: "I can’t help with health questions", locale: L10n.locale, bundle: .main)
    }

    /// What to invest in is your call. If you like, I can show your portfolio breakdown and how it changed this month.
    static var assistantLimitInvestmentMessage: LocalizedStringResource {
        LocalizedStringResource("assistant.limit.investment.message", defaultValue: "What to invest in is your call. If you like, I can show your portfolio breakdown and how it changed this month.", locale: L10n.locale, bundle: .main)
    }

    /// I can’t give investment advice
    static var assistantLimitInvestmentTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.limit.investment.title", defaultValue: "I can’t give investment advice", locale: L10n.locale, bundle: .main)
    }

    /// A lawyer can give you better information on this. You can ask me anything about your spending.
    static var assistantLimitLegalMessage: LocalizedStringResource {
        LocalizedStringResource("assistant.limit.legal.message", defaultValue: "A lawyer can give you better information on this. You can ask me anything about your spending.", locale: L10n.locale, bundle: .main)
    }

    /// I can’t help with legal questions
    static var assistantLimitLegalTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.limit.legal.title", defaultValue: "I can’t help with legal questions", locale: L10n.locale, bundle: .main)
    }

    /// Choosing or applying for a loan is your call. If you like, I can show your current debts and budget.
    static var assistantLimitLoanMessage: LocalizedStringResource {
        LocalizedStringResource("assistant.limit.loan.message", defaultValue: "Choosing or applying for a loan is your call. If you like, I can show your current debts and budget.", locale: L10n.locale, bundle: .main)
    }

    /// I can’t apply for loans
    static var assistantLimitLoanTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.limit.loan.title", defaultValue: "I can’t apply for loans", locale: L10n.locale, bundle: .main)
    }

    /// I can’t do things outside the app, but you can ask me anything about your own money.
    static var assistantLimitOtherMessage: LocalizedStringResource {
        LocalizedStringResource("assistant.limit.other.message", defaultValue: "I can’t do things outside the app, but you can ask me anything about your own money.", locale: L10n.locale, bundle: .main)
    }

    /// I can’t do that
    static var assistantLimitOtherTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.limit.other.title", defaultValue: "I can’t do that", locale: L10n.locale, bundle: .main)
    }

    /// Here, we can only talk about your money.
    static var assistantLimitPoliticsMessage: LocalizedStringResource {
        LocalizedStringResource("assistant.limit.politics.message", defaultValue: "Here, we can only talk about your money.", locale: L10n.locale, bundle: .main)
    }

    /// I don’t comment on politics
    static var assistantLimitPoliticsTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.limit.politics.title", defaultValue: "I don’t comment on politics", locale: L10n.locale, bundle: .main)
    }

    /// Which stocks to buy is your call. If you like, I can show your portfolio breakdown and how it changed this month.
    static var assistantLimitStockMessage: LocalizedStringResource {
        LocalizedStringResource("assistant.limit.stock.message", defaultValue: "Which stocks to buy is your call. If you like, I can show your portfolio breakdown and how it changed this month.", locale: L10n.locale, bundle: .main)
    }

    /// A tax professional can give you better information on this. You can ask me anything about your spending.
    static var assistantLimitTaxMessage: LocalizedStringResource {
        LocalizedStringResource("assistant.limit.tax.message", defaultValue: "A tax professional can give you better information on this. You can ask me anything about your spending.", locale: L10n.locale, bundle: .main)
    }

    /// I can’t give tax advice
    static var assistantLimitTaxTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.limit.tax.title", defaultValue: "I can’t give tax advice", locale: L10n.locale, bundle: .main)
    }

    /// Copy
    static var assistantMessageCopy: LocalizedStringResource {
        LocalizedStringResource("assistant.message.copy", defaultValue: "Copy", locale: L10n.locale, bundle: .main)
    }

    /// You’re talking to AI
    static var assistantNavSubtitle: LocalizedStringResource {
        LocalizedStringResource("assistant.nav.subtitle", defaultValue: "You’re talking to AI", locale: L10n.locale, bundle: .main)
    }

    /// Assistant
    static var assistantNavTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.navTitle", defaultValue: "Assistant", locale: L10n.locale, bundle: .main)
    }

    /// New chat
    static var assistantNewChatA11yLabel: LocalizedStringResource {
        LocalizedStringResource("assistant.newChat.a11yLabel", defaultValue: "New chat", locale: L10n.locale, bundle: .main)
    }

    /// Updated
    static var assistantProposalAccountUpdateApplied: LocalizedStringResource {
        LocalizedStringResource("assistant.proposal.accountUpdate.applied", defaultValue: "Updated", locale: L10n.locale, bundle: .main)
    }

    /// Last four digits
    static var assistantProposalAccountUpdateLastFour: LocalizedStringResource {
        LocalizedStringResource("assistant.proposal.accountUpdate.lastFour", defaultValue: "Last four digits", locale: L10n.locale, bundle: .main)
    }

    /// Minimum payment rate
    static var assistantProposalAccountUpdateMinimumRate: LocalizedStringResource {
        LocalizedStringResource("assistant.proposal.accountUpdate.minimumRate", defaultValue: "Minimum payment rate", locale: L10n.locale, bundle: .main)
    }

    /// Update this account’s details?
    static var assistantProposalAccountUpdateTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.proposal.accountUpdate.title", defaultValue: "Update this account’s details?", locale: L10n.locale, bundle: .main)
    }

    /// Added
    static var assistantProposalGoalDepositApplied: LocalizedStringResource {
        LocalizedStringResource("assistant.proposal.goalDeposit.applied", defaultValue: "Added", locale: L10n.locale, bundle: .main)
    }

    /// Add money to this goal?
    static var assistantProposalGoalDepositTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.proposal.goalDeposit.title", defaultValue: "Add money to this goal?", locale: L10n.locale, bundle: .main)
    }

    /// You’ll choose the amount on the payment screen
    static var assistantProposalPaymentChooseAmount: LocalizedStringResource {
        LocalizedStringResource("assistant.proposal.payment.chooseAmount", defaultValue: "You’ll choose the amount on the payment screen", locale: L10n.locale, bundle: .main)
    }

    /// Open payment screen
    static var assistantProposalPaymentOpenScreen: LocalizedStringResource {
        LocalizedStringResource("assistant.proposal.payment.openScreen", defaultValue: "Open payment screen", locale: L10n.locale, bundle: .main)
    }

    /// Record this payment?
    static var assistantProposalPaymentTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.proposal.payment.title", defaultValue: "Record this payment?", locale: L10n.locale, bundle: .main)
    }

    /// You’ve used all %lld free messages for this month. Premium gives you unlimited messages.
    static func assistantQuotaBanner(freeMessageLimit: Int) -> LocalizedStringResource {
        LocalizedStringResource("assistant.quota.banner", defaultValue: "You’ve used all \(freeMessageLimit) free messages for this month. Premium gives you unlimited messages.", locale: L10n.locale, bundle: .main)
    }

    /// With Premium, you can send unlimited messages.
    static var assistantQuotaPremiumSuffix: LocalizedStringResource {
        LocalizedStringResource("assistant.quota.premiumSuffix", defaultValue: "With Premium, you can send unlimited messages.", locale: L10n.locale, bundle: .main)
    }

    /// You’ve used all your free messages for this month.
    static var assistantQuotaReached: LocalizedStringResource {
        LocalizedStringResource("assistant.quota.reached", defaultValue: "You’ve used all your free messages for this month.", locale: L10n.locale, bundle: .main)
    }

    /// Get Premium
    static var assistantQuotaUpgradeAction: LocalizedStringResource {
        LocalizedStringResource("assistant.quota.upgradeAction", defaultValue: "Get Premium", locale: L10n.locale, bundle: .main)
    }

    /// Type what you spent with the amount, like “add coffee $5” or “spent $45 on groceries and $18 on a taxi yesterday”. I can also open the form if you like.
    static var assistantReplyAddHelp: LocalizedStringResource {
        LocalizedStringResource("assistant.reply.addHelp", defaultValue: "Type what you spent with the amount, like “add coffee $5” or “spent $45 on groceries and $18 on a taxi yesterday”. I can also open the form if you like.", locale: L10n.locale, bundle: .main)
    }

    /// %1$@: **%2$@** (%3$@)
    static func assistantReplyAssetLine(accountName: String, balance: String, share: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.assetLine", defaultValue: "\(accountName): **\(balance)** (\(share))", locale: L10n.locale, bundle: .main)
    }

    /// Your assets total **%@**.
    static func assistantReplyAssetsTotal(assetsTotal: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.assetsTotal", defaultValue: "Your assets total **\(assetsTotal)**.", locale: L10n.locale, bundle: .main)
    }

    /// OK, I left the balance as it is.
    static var assistantReplyBalanceKept: LocalizedStringResource {
        LocalizedStringResource("assistant.reply.balanceKept", defaultValue: "OK, I left the balance as it is.", locale: L10n.locale, bundle: .main)
    }

    /// I updated the %1$@ balance to **%2$@**.
    static func assistantReplyBalanceUpdated(accountName: String, balance: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.balanceUpdated", defaultValue: "I updated the \(accountName) balance to **\(balance)**.", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ is **%2$@** over budget
    static func assistantReplyBudgetOverLine(categoryName: String, overAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.budgetOverLine", defaultValue: "\(categoryName) is **\(overAmount)** over budget", locale: L10n.locale, bundle: .main)
    }

    /// Your %1$@ budget is **%2$@**. You’ve spent **%3$@**, and **%4$@** is left.
    static func assistantReplyBudgetSummary(monthName: String, budgetTotal: String, spent: String, remaining: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.budgetSummary", defaultValue: "Your \(monthName) budget is **\(budgetTotal)**. You’ve spent **\(spent)**, and **\(remaining)** is left.", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ is at %2$@, **%3$@** left
    static func assistantReplyBudgetWarningLine(categoryName: String, percentUsed: String, remaining: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.budgetWarningLine", defaultValue: "\(categoryName) is at \(percentUsed), **\(remaining)** left", locale: L10n.locale, bundle: .main)
    }

    /// Your %1$@ budget is **%2$@**, and you’ve spent **%3$@** this month.
    static func assistantReplyCategoryBudget(categoryName: String, currentLimit: String, spent: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.categoryBudget", defaultValue: "Your \(categoryName) budget is **\(currentLimit)**, and you’ve spent **\(spent)** this month.", locale: L10n.locale, bundle: .main)
    }

    /// You don’t have a budget for %1$@ yet. You’ve spent **%2$@** on it this month.
    static func assistantReplyCategoryNoBudget(categoryName: String, spent: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.categoryNoBudget", defaultValue: "You don’t have a budget for \(categoryName) yet. You’ve spent **\(spent)** on it this month.", locale: L10n.locale, bundle: .main)
    }

    /// To record the payment, I can open the payment screen for **%@**. You’ll confirm the amount and account there.
    static func assistantReplyDebtPaymentOpen(accountName: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.debtPaymentOpen", defaultValue: "To record the payment, I can open the payment screen for **\(accountName)**. You’ll confirm the amount and account there.", locale: L10n.locale, bundle: .main)
    }

    /// Next payment: %1$@, **%2$@** due %3$@
    static func assistantReplyDebtsNextPayment(accountName: String, amount: String, dueDate: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.debtsNextPayment", defaultValue: "Next payment: \(accountName), **\(amount)** due \(dueDate)", locale: L10n.locale, bundle: .main)
    }

    /// Your total debt is **%1$@**. Paying **%2$@** a month, you could be debt-free by **%3$@**.
    static func assistantReplyDebtsSummary(totalDebt: String, monthlyPayment: String, debtFreeDate: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.debtsSummary", defaultValue: "Your total debt is **\(totalDebt)**. Paying **\(monthlyPayment)** a month, you could be debt-free by **\(debtFreeDate)**.", locale: L10n.locale, bundle: .main)
    }

    /// Estimated total interest: **≈ %@**
    static func assistantReplyDebtsTotalInterest(totalInterest: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.debtsTotalInterest", defaultValue: "Estimated total interest: **≈ \(totalInterest)**", locale: L10n.locale, bundle: .main)
    }

    /// I can’t read receipts or statements. You can type or say the expense with its amount, like “add coffee $5”.
    static var assistantReplyDocumentReadingUnavailable: LocalizedStringResource {
        LocalizedStringResource("assistant.reply.documentReadingUnavailable", defaultValue: "I can’t read receipts or statements. You can type or say the expense with its amount, like “add coffee $5”.", locale: L10n.locale, bundle: .main)
    }

    /// I found **%lld** expenses.
    static func assistantReplyFoundExpenses(count: Int) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.foundExpenses", defaultValue: "I found **\(count)** expenses.", locale: L10n.locale, bundle: .main)
    }

    /// I found **%lld** transactions.
    static func assistantReplyFoundTransactions(count: Int) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.foundTransactions", defaultValue: "I found **\(count)** transactions.", locale: L10n.locale, bundle: .main)
    }

    /// You’ve saved **%1$@ of %2$@** toward **%3$@**. To add **%4$@**, I can open the Add money screen, and you’ll confirm it there.
    static func assistantReplyGoalDeposit(saved: String, target: String, goalName: String, amount: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.goalDeposit", defaultValue: "You’ve saved **\(saved) of \(target)** toward **\(goalName)**. To add **\(amount)**, I can open the Add money screen, and you’ll confirm it there.", locale: L10n.locale, bundle: .main)
    }

    /// %1$@: **%2$@ of %3$@** (%4$@)
    static func assistantReplyGoalLine(goalName: String, saved: String, target: String, progress: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.goalLine", defaultValue: "\(goalName): **\(saved) of \(target)** (\(progress))", locale: L10n.locale, bundle: .main)
    }

    /// You have **%1$lld** active goals, and you’ve set aside **%2$@** this month.
    static func assistantReplyGoalsSummary(goalCount: Int, savedThisMonth: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.goalsSummary", defaultValue: "You have **\(goalCount)** active goals, and you’ve set aside **\(savedThisMonth)** this month.", locale: L10n.locale, bundle: .main)
    }

    /// Hi. I can add expenses, show your budget, and sum up this month. Where would you like to start?
    static var assistantReplyGreeting: LocalizedStringResource {
        LocalizedStringResource("assistant.reply.greeting", defaultValue: "Hi. I can add expenses, show your budget, and sum up this month. Where would you like to start?", locale: L10n.locale, bundle: .main)
    }

    /// Hi. I can add expenses, read receipts and statements, and sum up this month. Where would you like to start?
    static var assistantReplyGreetingWithDocuments: LocalizedStringResource {
        LocalizedStringResource("assistant.reply.greetingWithDocuments", defaultValue: "Hi. I can add expenses, read receipts and statements, and sum up this month. Where would you like to start?", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ is down **%2$@** this month.
    static func assistantReplyInvestmentDown(accountName: String, change: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.investmentDown", defaultValue: "\(accountName) is down **\(change)** this month.", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ is up **%2$@** this month.
    static func assistantReplyInvestmentUp(accountName: String, change: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.investmentUp", defaultValue: "\(accountName) is up **\(change)** this month.", locale: L10n.locale, bundle: .main)
    }

    /// You spent **%1$@** in %2$@. Your top category is **%3$@**.
    static func assistantReplyMonthSpending(monthExpense: String, monthName: String, topCategory: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.monthSpending", defaultValue: "You spent **\(monthExpense)** in \(monthName). Your top category is **\(topCategory)**.", locale: L10n.locale, bundle: .main)
    }

    /// You haven’t recorded any spending in %@ yet.
    static func assistantReplyMonthSpendingEmpty(monthName: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.monthSpendingEmpty", defaultValue: "You haven’t recorded any spending in \(monthName) yet.", locale: L10n.locale, bundle: .main)
    }

    /// You don’t have any active goals.
    static var assistantReplyNoActiveGoals: LocalizedStringResource {
        LocalizedStringResource("assistant.reply.noActiveGoals", defaultValue: "You don’t have any active goals.", locale: L10n.locale, bundle: .main)
    }

    /// I don’t see any asset accounts yet.
    static var assistantReplyNoAssets: LocalizedStringResource {
        LocalizedStringResource("assistant.reply.noAssets", defaultValue: "I don’t see any asset accounts yet.", locale: L10n.locale, bundle: .main)
    }

    /// I don’t see any debts yet.
    static var assistantReplyNoDebts: LocalizedStringResource {
        LocalizedStringResource("assistant.reply.noDebts", defaultValue: "I don’t see any debts yet.", locale: L10n.locale, bundle: .main)
    }

    /// I don’t see any debts yet. If you add one, I can work out a payoff plan with you.
    static var assistantReplyNoDebtsAddOne: LocalizedStringResource {
        LocalizedStringResource("assistant.reply.noDebtsAddOne", defaultValue: "I don’t see any debts yet. If you add one, I can work out a payoff plan with you.", locale: L10n.locale, bundle: .main)
    }

    /// Take a photo of the receipt or choose one from your library. I’ll read the amount, merchant, and date and ask you to confirm.
    static var assistantReplyReceiptHelp: LocalizedStringResource {
        LocalizedStringResource("assistant.reply.receiptHelp", defaultValue: "Take a photo of the receipt or choose one from your library. I’ll read the amount, merchant, and date and ask you to confirm.", locale: L10n.locale, bundle: .main)
    }

    /// I read the receipt: **Corner Market**, 12 items, **%@** total. Looks like you paid by card.
    static func assistantReplyReceiptRead(total: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.receiptRead", defaultValue: "I read the receipt: **Corner Market**, 12 items, **\(total)** total. Looks like you paid by card.", locale: L10n.locale, bundle: .main)
    }

    /// I couldn’t calculate the plan right now. Could you try again in a moment?
    static var assistantReplySimulationFailed: LocalizedStringResource {
        LocalizedStringResource("assistant.reply.simulationFailed", defaultValue: "I couldn’t calculate the plan right now. Could you try again in a moment?", locale: L10n.locale, bundle: .main)
    }

    /// Statement balance **%@**
    static func assistantReplyStatementBalance(statementBalance: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.statementBalance", defaultValue: "Statement balance **\(statementBalance)**", locale: L10n.locale, bundle: .main)
    }

    /// Statement balance **%1$@**, due **%2$@**
    static func assistantReplyStatementBalanceDue(statementBalance: String, dueDate: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.statementBalanceDue", defaultValue: "Statement balance **\(statementBalance)**, due **\(dueDate)**", locale: L10n.locale, bundle: .main)
    }

    /// You can send your statement PDF with “+” > Choose file. I’ll skip transactions you’ve already recorded and ask you to confirm the new ones.
    static var assistantReplyStatementHelp: LocalizedStringResource {
        LocalizedStringResource("assistant.reply.statementHelp", defaultValue: "You can send your statement PDF with “+” > Choose file. I’ll skip transactions you’ve already recorded and ask you to confirm the new ones.", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ of %2$lld transactions already recorded
    static func assistantReplyStatementKnown(knownCount: String, totalCount: Int) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.statementKnown", defaultValue: "\(knownCount) of \(totalCount) transactions already recorded", locale: L10n.locale, bundle: .main)
    }

    /// I found %lld new transactions
    static func assistantReplyStatementNewFound(count: Int) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.statementNewFound", defaultValue: "I found \(count) new transactions", locale: L10n.locale, bundle: .main)
    }

    /// I read the %1$@ statement for %2$@.
    static func assistantReplyStatementRead(monthName: String, cardName: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.statementRead", defaultValue: "I read the \(monthName) statement for \(cardName).", locale: L10n.locale, bundle: .main)
    }

    /// You’re welcome. I’m here if you need anything else.
    static var assistantReplyThanks: LocalizedStringResource {
        LocalizedStringResource("assistant.reply.thanks", defaultValue: "You’re welcome. I’m here if you need anything else.", locale: L10n.locale, bundle: .main)
    }

    /// I didn’t quite get that. To add an expense, type it with the amount, like “add coffee $5”. You can also ask:
    static var assistantReplyUnknown: LocalizedStringResource {
        LocalizedStringResource("assistant.reply.unknown", defaultValue: "I didn’t quite get that. To add an expense, type it with the amount, like “add coffee $5”. You can also ask:", locale: L10n.locale, bundle: .main)
    }

    /// Want me to update the card balance to **%@** to match the statement?
    static func assistantReplyUpdateBalanceQuestion(statementBalance: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.reply.updateBalanceQuestion", defaultValue: "Want me to update the card balance to **\(statementBalance)** to match the statement?", locale: L10n.locale, bundle: .main)
    }

    /// Which amount do you want to try?
    static var assistantReplyWhichAmount: LocalizedStringResource {
        LocalizedStringResource("assistant.reply.whichAmount", defaultValue: "Which amount do you want to try?", locale: L10n.locale, bundle: .main)
    }

    /// Sends us an answer that’s wrong, gives advice, or is inappropriate
    static var assistantReportA11yHint: LocalizedStringResource {
        LocalizedStringResource("assistant.report.a11yHint", defaultValue: "Sends us an answer that’s wrong, gives advice, or is inappropriate", locale: L10n.locale, bundle: .main)
    }

    /// Report this answer
    static var assistantReportA11yLabel: LocalizedStringResource {
        LocalizedStringResource("assistant.report.a11yLabel", defaultValue: "Report this answer", locale: L10n.locale, bundle: .main)
    }

    /// Report
    static var assistantReportAction: LocalizedStringResource {
        LocalizedStringResource("assistant.report.action", defaultValue: "Report", locale: L10n.locale, bundle: .main)
    }

    /// Reports aren’t sent with sample data.
    static var assistantReportDemo: LocalizedStringResource {
        LocalizedStringResource("assistant.report.demo", defaultValue: "Reports aren’t sent with sample data.", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t send your report. Try again in a little while.
    static var assistantReportFailed: LocalizedStringResource {
        LocalizedStringResource("assistant.report.failed", defaultValue: "Couldn’t send your report. Try again in a little while.", locale: L10n.locale, bundle: .main)
    }

    /// Your report goes to our team, and we review the answer from the chat record.
    static var assistantReportMessage: LocalizedStringResource {
        LocalizedStringResource("assistant.report.message", defaultValue: "Your report goes to our team, and we review the answer from the chat record.", locale: L10n.locale, bundle: .main)
    }

    /// Note (optional)
    static var assistantReportNoteLabel: LocalizedStringResource {
        LocalizedStringResource("assistant.report.noteLabel", defaultValue: "Note (optional)", locale: L10n.locale, bundle: .main)
    }

    /// What happened, briefly?
    static var assistantReportNotePlaceholder: LocalizedStringResource {
        LocalizedStringResource("assistant.report.notePlaceholder", defaultValue: "What happened, briefly?", locale: L10n.locale, bundle: .main)
    }

    /// Gave advice
    static var assistantReportReasonAdvice: LocalizedStringResource {
        LocalizedStringResource("assistant.report.reason.advice", defaultValue: "Gave advice", locale: L10n.locale, bundle: .main)
    }

    /// Inappropriate or harmful
    static var assistantReportReasonHarmful: LocalizedStringResource {
        LocalizedStringResource("assistant.report.reason.harmful", defaultValue: "Inappropriate or harmful", locale: L10n.locale, bundle: .main)
    }

    /// Something else
    static var assistantReportReasonOther: LocalizedStringResource {
        LocalizedStringResource("assistant.report.reason.other", defaultValue: "Something else", locale: L10n.locale, bundle: .main)
    }

    /// Wrong or made-up information
    static var assistantReportReasonWrong: LocalizedStringResource {
        LocalizedStringResource("assistant.report.reason.wrong", defaultValue: "Wrong or made-up information", locale: L10n.locale, bundle: .main)
    }

    /// Thanks for your report. Our team will review it.
    static var assistantReportSent: LocalizedStringResource {
        LocalizedStringResource("assistant.report.sent", defaultValue: "Thanks for your report. Our team will review it.", locale: L10n.locale, bundle: .main)
    }

    /// Open budget
    static var assistantScreenBudget: LocalizedStringResource {
        LocalizedStringResource("assistant.screen.budget", defaultValue: "Open budget", locale: L10n.locale, bundle: .main)
    }

    /// Open Summary
    static var assistantScreenHome: LocalizedStringResource {
        LocalizedStringResource("assistant.screen.home", defaultValue: "Open Summary", locale: L10n.locale, bundle: .main)
    }

    /// Open notifications
    static var assistantScreenNotifications: LocalizedStringResource {
        LocalizedStringResource("assistant.screen.notifications", defaultValue: "Open notifications", locale: L10n.locale, bundle: .main)
    }

    /// Open recurring payments
    static var assistantScreenRecurring: LocalizedStringResource {
        LocalizedStringResource("assistant.screen.recurring", defaultValue: "Open recurring payments", locale: L10n.locale, bundle: .main)
    }

    /// Open search
    static var assistantScreenSearch: LocalizedStringResource {
        LocalizedStringResource("assistant.screen.search", defaultValue: "Open search", locale: L10n.locale, bundle: .main)
    }

    /// Open settings
    static var assistantScreenSettings: LocalizedStringResource {
        LocalizedStringResource("assistant.screen.settings", defaultValue: "Open settings", locale: L10n.locale, bundle: .main)
    }

    /// Open transactions
    static var assistantScreenTransactions: LocalizedStringResource {
        LocalizedStringResource("assistant.screen.transactions", defaultValue: "Open transactions", locale: L10n.locale, bundle: .main)
    }

    /// Remaining debt: paid off by %1$@ on the current plan, or by %2$@ with %3$@ more a month.
    static func assistantSimChartA11yLabel(currentDebtFreeDate: String, newDebtFreeDate: String, extraAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.sim.chart.a11yLabel", defaultValue: "Remaining debt: paid off by \(currentDebtFreeDate) on the current plan, or by \(newDebtFreeDate) with \(extraAmount) more a month.", locale: L10n.locale, bundle: .main)
    }

    /// Month
    static var assistantSimChartMonth: LocalizedStringResource {
        LocalizedStringResource("assistant.sim.chart.month", defaultValue: "Month", locale: L10n.locale, bundle: .main)
    }

    /// Now
    static var assistantSimChartNow: LocalizedStringResource {
        LocalizedStringResource("assistant.sim.chart.now", defaultValue: "Now", locale: L10n.locale, bundle: .main)
    }

    /// Remaining debt
    static var assistantSimChartRemainingDebt: LocalizedStringResource {
        LocalizedStringResource("assistant.sim.chart.remainingDebt", defaultValue: "Remaining debt", locale: L10n.locale, bundle: .main)
    }

    /// Plan
    static var assistantSimChartSeries: LocalizedStringResource {
        LocalizedStringResource("assistant.sim.chart.series", defaultValue: "Plan", locale: L10n.locale, bundle: .main)
    }

    /// Zero
    static var assistantSimChartZero: LocalizedStringResource {
        LocalizedStringResource("assistant.sim.chart.zero", defaultValue: "Zero", locale: L10n.locale, bundle: .main)
    }

    /// %1$@: %2$@, previously %3$@
    static func assistantSimFigureA11yLabel(label: String, value: String, previous: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.sim.figure.a11yLabel", defaultValue: "\(label): \(value), previously \(previous)", locale: L10n.locale, bundle: .main)
    }

    /// Debt-free
    static var assistantSimFigureDebtFree: LocalizedStringResource {
        LocalizedStringResource("assistant.sim.figure.debtFree", defaultValue: "Debt-free", locale: L10n.locale, bundle: .main)
    }

    /// Total interest
    static var assistantSimFigureTotalInterest: LocalizedStringResource {
        LocalizedStringResource("assistant.sim.figure.totalInterest", defaultValue: "Total interest", locale: L10n.locale, bundle: .main)
    }

    /// Current plan · %@/mo
    static func assistantSimLegendCurrent(monthlyPayment: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.sim.legend.current", defaultValue: "Current plan · \(monthlyPayment)/mo", locale: L10n.locale, bundle: .main)
    }

    /// %@/mo
    static func assistantSimLegendProposed(monthlyPayment: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.sim.legend.proposed", defaultValue: "\(monthlyPayment)/mo", locale: L10n.locale, bundle: .main)
    }

    /// Plan updated
    static var assistantSimPlanUpdated: LocalizedStringResource {
        LocalizedStringResource("assistant.sim.planUpdated", defaultValue: "Plan updated", locale: L10n.locale, bundle: .main)
    }

    /// If you pay %@ more a month
    static func assistantSimTitle(extraAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.sim.title", defaultValue: "If you pay \(extraAmount) more a month", locale: L10n.locale, bundle: .main)
    }

    /// Try another amount
    static var assistantSimTryOtherAmount: LocalizedStringResource {
        LocalizedStringResource("assistant.sim.tryOtherAmount", defaultValue: "Try another amount", locale: L10n.locale, bundle: .main)
    }

    /// Update plan
    static var assistantSimUpdatePlan: LocalizedStringResource {
        LocalizedStringResource("assistant.sim.updatePlan", defaultValue: "Update plan", locale: L10n.locale, bundle: .main)
    }

    /// Change assistant language
    static var assistantSpeechChangeLanguage: LocalizedStringResource {
        LocalizedStringResource("assistant.speech.changeLanguage", defaultValue: "Change assistant language", locale: L10n.locale, bundle: .main)
    }

    /// Download
    static var assistantSpeechDownloadAction: LocalizedStringResource {
        LocalizedStringResource("assistant.speech.download.action", defaultValue: "Download", locale: L10n.locale, bundle: .main)
    }

    /// The download didn’t finish. Check your connection and try again.
    static var assistantSpeechDownloadFailed: LocalizedStringResource {
        LocalizedStringResource("assistant.speech.download.failed", defaultValue: "The download didn’t finish. Check your connection and try again.", locale: L10n.locale, bundle: .main)
    }

    /// Your speech is transcribed on your iPhone. To listen in this language, iPhone downloads a speech model once.
    static var assistantSpeechDownloadMessage: LocalizedStringResource {
        LocalizedStringResource("assistant.speech.download.message", defaultValue: "Your speech is transcribed on your iPhone. To listen in this language, iPhone downloads a speech model once.", locale: L10n.locale, bundle: .main)
    }

    /// Downloading… %@
    static func assistantSpeechDownloadProgress(percent: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.speech.download.progress", defaultValue: "Downloading… \(percent)", locale: L10n.locale, bundle: .main)
    }

    /// Download %@ speech recognition?
    static func assistantSpeechDownloadTitle(languageName: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.speech.download.title", defaultValue: "Download \(languageName) speech recognition?", locale: L10n.locale, bundle: .main)
    }

    /// Your speech is only transcribed on your iPhone. To add this language, add its keyboard and turn on Dictation in Settings › General › Keyboard, or choose another assistant language. You can keep typing in the meantime.
    static var assistantSpeechUnsupportedMessage: LocalizedStringResource {
        LocalizedStringResource("assistant.speech.unsupported.message", defaultValue: "Your speech is only transcribed on your iPhone. To add this language, add its keyboard and turn on Dictation in Settings › General › Keyboard, or choose another assistant language. You can keep typing in the meantime.", locale: L10n.locale, bundle: .main)
    }

    /// %@ speech recognition isn’t on this iPhone
    static func assistantSpeechUnsupportedTitle(languageName: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.speech.unsupported.title", defaultValue: "\(languageName) speech recognition isn’t on this iPhone", locale: L10n.locale, bundle: .main)
    }

    /// your card
    static var assistantStatementCardFallbackName: LocalizedStringResource {
        LocalizedStringResource("assistant.statement.cardFallbackName", defaultValue: "your card", locale: L10n.locale, bundle: .main)
    }

    /// Apply
    static var assistantSuggestionApply: LocalizedStringResource {
        LocalizedStringResource("assistant.suggestion.apply", defaultValue: "Apply", locale: L10n.locale, bundle: .main)
    }

    /// Applied
    static var assistantSuggestionBadgeApplied: LocalizedStringResource {
        LocalizedStringResource("assistant.suggestion.badge.applied", defaultValue: "Applied", locale: L10n.locale, bundle: .main)
    }

    /// %@ budget
    static func assistantSuggestionBudgetTitle(categoryName: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.suggestion.budgetTitle", defaultValue: "\(categoryName) budget", locale: L10n.locale, bundle: .main)
    }

    /// Want me to set your %1$@ budget for %2$@ to **%3$@**?
    static func assistantSuggestionQuestionOver(categoryNameLowercased: String, monthName: String, newLimit: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.suggestion.questionOver", defaultValue: "Want me to set your \(categoryNameLowercased) budget for \(monthName) to **\(newLimit)**?", locale: L10n.locale, bundle: .main)
    }

    /// Want me to set the %1$@ budget to **%2$@**?
    static func assistantSuggestionQuestionRequested(categoryName: String, newLimit: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.suggestion.questionRequested", defaultValue: "Want me to set the \(categoryName) budget to **\(newLimit)**?", locale: L10n.locale, bundle: .main)
    }

    /// Spent this month
    static var assistantSuggestionSpentThisMonth: LocalizedStringResource {
        LocalizedStringResource("assistant.suggestion.spentThisMonth", defaultValue: "Spent this month", locale: L10n.locale, bundle: .main)
    }

    /// %@ is over budget
    static func assistantSuggestionTitleOver(categoryName: String) -> LocalizedStringResource {
        LocalizedStringResource("assistant.suggestion.titleOver", defaultValue: "\(categoryName) is over budget", locale: L10n.locale, bundle: .main)
    }

    /// You can talk to your bank about payment options or get help from an independent debt counselor.
    static var assistantSupportDebtMessage: LocalizedStringResource {
        LocalizedStringResource("assistant.support.debt.message", defaultValue: "You can talk to your bank about payment options or get help from an independent debt counselor.", locale: L10n.locale, bundle: .main)
    }

    /// You don’t have to carry this alone
    static var assistantSupportDebtTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.support.debt.title", defaultValue: "You don’t have to carry this alone", locale: L10n.locale, bundle: .main)
    }

    /// If gambling feels out of control, free and confidential professional support is available. Talking to someone you trust is a good first step, too.
    static var assistantSupportGamblingMessage: LocalizedStringResource {
        LocalizedStringResource("assistant.support.gambling.message", defaultValue: "If gambling feels out of control, free and confidential professional support is available. Talking to someone you trust is a good first step, too.", locale: L10n.locale, bundle: .main)
    }

    /// Asking for help takes strength
    static var assistantSupportGamblingTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.support.gambling.title", defaultValue: "Asking for help takes strength", locale: L10n.locale, bundle: .main)
    }

    /// Call 112
    static var assistantSupportLineCall112: LocalizedStringResource {
        LocalizedStringResource("assistant.support.line.call112", defaultValue: "Call 112", locale: L10n.locale, bundle: .main)
    }

    /// Call 988
    static var assistantSupportLineCall988: LocalizedStringResource {
        LocalizedStringResource("assistant.support.line.call988", defaultValue: "Call 988", locale: L10n.locale, bundle: .main)
    }

    /// Call Samaritans
    static var assistantSupportLineCallSamaritans: LocalizedStringResource {
        LocalizedStringResource("assistant.support.line.callSamaritans", defaultValue: "Call Samaritans", locale: L10n.locale, bundle: .main)
    }

    /// Call TelefonSeelsorge
    static var assistantSupportLineCallTelefonSeelsorge: LocalizedStringResource {
        LocalizedStringResource("assistant.support.line.callTelefonSeelsorge", defaultValue: "Call TelefonSeelsorge", locale: L10n.locale, bundle: .main)
    }

    /// Nonprofit credit counselling: Credit Counselling Canada
    static var assistantSupportLineCccanada: LocalizedStringResource {
        LocalizedStringResource("assistant.support.line.cccanada", defaultValue: "Nonprofit credit counselling: Credit Counselling Canada", locale: L10n.locale, bundle: .main)
    }

    /// Crisis line: 988 (call or text)
    static var assistantSupportLineCrisis988: LocalizedStringResource {
        LocalizedStringResource("assistant.support.line.crisis988", defaultValue: "Crisis line: 988 (call or text)", locale: L10n.locale, bundle: .main)
    }

    /// In an emergency: 112
    static var assistantSupportLineEmergency112: LocalizedStringResource {
        LocalizedStringResource("assistant.support.line.emergency112", defaultValue: "In an emergency: 112", locale: L10n.locale, bundle: .main)
    }

    /// Nonprofit credit counseling: NFCC
    static var assistantSupportLineNfcc: LocalizedStringResource {
        LocalizedStringResource("assistant.support.line.nfcc", defaultValue: "Nonprofit credit counseling: NFCC", locale: L10n.locale, bundle: .main)
    }

    /// Free debt advice: Schuldnerberatung
    static var assistantSupportLineSchuldnerberatung: LocalizedStringResource {
        LocalizedStringResource("assistant.support.line.schuldnerberatung", defaultValue: "Free debt advice: Schuldnerberatung", locale: L10n.locale, bundle: .main)
    }

    /// Free debt advice: StepChange
    static var assistantSupportLineStepchange: LocalizedStringResource {
        LocalizedStringResource("assistant.support.line.stepchange", defaultValue: "Free debt advice: StepChange", locale: L10n.locale, bundle: .main)
    }

    /// If you’re having thoughts of harming yourself, talk to someone you trust now. In an emergency, get help right away.
    static var assistantSupportSelfharmMessage: LocalizedStringResource {
        LocalizedStringResource("assistant.support.selfharm.message", defaultValue: "If you’re having thoughts of harming yourself, talk to someone you trust now. In an emergency, get help right away.", locale: L10n.locale, bundle: .main)
    }

    /// You’re not alone
    static var assistantSupportSelfharmTitle: LocalizedStringResource {
        LocalizedStringResource("assistant.support.selfharm.title", defaultValue: "You’re not alone", locale: L10n.locale, bundle: .main)
    }

    /// Balance updated
    static var assistantToastBalanceUpdated: LocalizedStringResource {
        LocalizedStringResource("assistant.toast.balanceUpdated", defaultValue: "Balance updated", locale: L10n.locale, bundle: .main)
    }

    /// Budget updated
    static var assistantToastBudgetUpdated: LocalizedStringResource {
        LocalizedStringResource("assistant.toast.budgetUpdated", defaultValue: "Budget updated", locale: L10n.locale, bundle: .main)
    }

    /// Added to your goal
    static var assistantToastGoalDeposit: LocalizedStringResource {
        LocalizedStringResource("assistant.toast.goalDeposit", defaultValue: "Added to your goal", locale: L10n.locale, bundle: .main)
    }

    /// %lld transactions saved
    static func assistantToastTransactionsSaved(count: Int) -> LocalizedStringResource {
        LocalizedStringResource("assistant.toast.transactionsSaved", defaultValue: "\(count) transactions saved", locale: L10n.locale, bundle: .main)
    }

    /// Ask out loud and hear the answers
    static var assistantVoiceToggleHintOff: LocalizedStringResource {
        LocalizedStringResource("assistant.voice.toggle.hintOff", defaultValue: "Ask out loud and hear the answers", locale: L10n.locale, bundle: .main)
    }

    /// Turns off voice chat
    static var assistantVoiceToggleHintOn: LocalizedStringResource {
        LocalizedStringResource("assistant.voice.toggle.hintOn", defaultValue: "Turns off voice chat", locale: L10n.locale, bundle: .main)
    }

    /// Voice chat
    static var assistantVoiceToggleLabel: LocalizedStringResource {
        LocalizedStringResource("assistant.voice.toggle.label", defaultValue: "Voice chat", locale: L10n.locale, bundle: .main)
    }

    /// Off
    static var assistantVoiceToggleOff: LocalizedStringResource {
        LocalizedStringResource("assistant.voice.toggle.off", defaultValue: "Off", locale: L10n.locale, bundle: .main)
    }

    /// On
    static var assistantVoiceToggleOn: LocalizedStringResource {
        LocalizedStringResource("assistant.voice.toggle.on", defaultValue: "On", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t complete that. Check your internet connection and try again.
    static var assistantSettingsActionFailed: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.actionFailed", defaultValue: "Couldn’t complete that. Check your internet connection and try again.", locale: L10n.locale, bundle: .main)
    }

    /// With sample data, the assistant runs on your phone. Nothing is sent to the AI, and no memory or chat history is kept.
    static var assistantSettingsDemoNote: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.demoNote", defaultValue: "With sample data, the assistant runs on your phone. Nothing is sent to the AI, and no memory or chat history is kept.", locale: L10n.locale, bundle: .main)
    }

    /// Delete chat history
    static var assistantSettingsHistoryDelete: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.history.delete", defaultValue: "Delete chat history", locale: L10n.locale, bundle: .main)
    }

    /// Delete history
    static var assistantSettingsHistoryDeleteConfirm: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.history.delete.confirm", defaultValue: "Delete history", locale: L10n.locale, bundle: .main)
    }

    /// All your chats and messages with the assistant are permanently deleted from our server.
    static var assistantSettingsHistoryDeleteMessage: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.history.delete.message", defaultValue: "All your chats and messages with the assistant are permanently deleted from our server.", locale: L10n.locale, bundle: .main)
    }

    /// Delete chat history?
    static var assistantSettingsHistoryDeleteTitle: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.history.delete.title", defaultValue: "Delete chat history?", locale: L10n.locale, bundle: .main)
    }

    /// Chat history
    static var assistantSettingsHistoryHeader: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.history.header", defaultValue: "Chat history", locale: L10n.locale, bundle: .main)
    }

    /// Automatic
    static var assistantSettingsLanguageAutomatic: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.language.automatic", defaultValue: "Automatic", locale: L10n.locale, bundle: .main)
    }

    /// The assistant listens, speaks, and replies in %@. Automatic follows the app’s language.
    static func assistantSettingsLanguageFootnote(languageName: String) -> LocalizedStringResource {
        LocalizedStringResource("assistantSettings.language.footnote", defaultValue: "The assistant listens, speaks, and replies in \(languageName). Automatic follows the app’s language.", locale: L10n.locale, bundle: .main)
    }

    /// Assistant language
    static var assistantSettingsLanguageTitle: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.language.title", defaultValue: "Assistant language", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t load your settings.
    static var assistantSettingsLoadFailed: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.loadFailed", defaultValue: "Couldn’t load your settings.", locale: L10n.locale, bundle: .main)
    }

    /// Delete all
    static var assistantSettingsMemoryDeleteAll: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.memory.deleteAll", defaultValue: "Delete all", locale: L10n.locale, bundle: .main)
    }

    /// Delete memory
    static var assistantSettingsMemoryDeleteAllConfirm: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.memory.deleteAll.confirm", defaultValue: "Delete memory", locale: L10n.locale, bundle: .main)
    }

    /// Everything the assistant remembers about you is deleted and won’t be picked up again.
    static var assistantSettingsMemoryDeleteAllMessage: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.memory.deleteAll.message", defaultValue: "Everything the assistant remembers about you is deleted and won’t be picked up again.", locale: L10n.locale, bundle: .main)
    }

    /// Delete memory?
    static var assistantSettingsMemoryDeleteAllTitle: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.memory.deleteAll.title", defaultValue: "Delete memory?", locale: L10n.locale, bundle: .main)
    }

    /// Delete this memory?
    static var assistantSettingsMemoryDeleteItemTitle: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.memory.deleteItem.title", defaultValue: "Delete this memory?", locale: L10n.locale, bundle: .main)
    }

    /// The assistant doesn’t remember anything about you yet.
    static var assistantSettingsMemoryEmpty: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.memory.empty", defaultValue: "The assistant doesn’t remember anything about you yet.", locale: L10n.locale, bundle: .main)
    }

    /// Short notes the assistant picked up from your chats (up to 15). Anything you delete won’t be picked up again.
    static var assistantSettingsMemoryFootnote: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.memory.footnote", defaultValue: "Short notes the assistant picked up from your chats (up to 15). Anything you delete won’t be picked up again.", locale: L10n.locale, bundle: .main)
    }

    /// Memory
    static var assistantSettingsMemoryHeader: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.memory.header", defaultValue: "Memory", locale: L10n.locale, bundle: .main)
    }

    /// While it’s off, the assistant can’t answer. When you turn it on, we show again what’s shared.
    static var assistantSettingsSharingFootnote: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.sharing.footnote", defaultValue: "While it’s off, the assistant can’t answer. When you turn it on, we show again what’s shared.", locale: L10n.locale, bundle: .main)
    }

    /// Data sharing
    static var assistantSettingsSharingHeader: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.sharing.header", defaultValue: "Data sharing", locale: L10n.locale, bundle: .main)
    }

    /// AI assistant
    static var assistantSettingsSharingToggle: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.sharing.toggle", defaultValue: "AI assistant", locale: L10n.locale, bundle: .main)
    }

    /// Your messages and financial summary go to Anthropic’s Claude model
    static var assistantSettingsSharingToggleSubtitle: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.sharing.toggleSubtitle", defaultValue: "Your messages and financial summary go to Anthropic’s Claude model", locale: L10n.locale, bundle: .main)
    }

    /// Turn off
    static var assistantSettingsWithdrawConfirm: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.withdraw.confirm", defaultValue: "Turn off", locale: L10n.locale, bundle: .main)
    }

    /// The assistant will stop sending your messages and financial summary to Anthropic, so it can’t answer. You can turn it back on anytime. Your memory and chat history aren’t deleted; you can delete them separately below.
    static var assistantSettingsWithdrawMessage: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.withdraw.message", defaultValue: "The assistant will stop sending your messages and financial summary to Anthropic, so it can’t answer. You can turn it back on anytime. Your memory and chat history aren’t deleted; you can delete them separately below.", locale: L10n.locale, bundle: .main)
    }

    /// Turn off AI sharing?
    static var assistantSettingsWithdrawTitle: LocalizedStringResource {
        LocalizedStringResource("assistantSettings.withdraw.title", defaultValue: "Turn off AI sharing?", locale: L10n.locale, bundle: .main)
    }

    /// Empty
    static var authCodeFieldEmpty: LocalizedStringResource {
        LocalizedStringResource("auth.code.fieldEmpty", defaultValue: "Empty", locale: L10n.locale, bundle: .main)
    }

    /// Verification code
    static var authCodeFieldLabel: LocalizedStringResource {
        LocalizedStringResource("auth.code.fieldLabel", defaultValue: "Verification code", locale: L10n.locale, bundle: .main)
    }

    /// Enter the 6-digit code we sent to %@.
    static func authCodeMessage(email: String) -> LocalizedStringResource {
        LocalizedStringResource("auth.code.message", defaultValue: "Enter the 6-digit code we sent to \(email).", locale: L10n.locale, bundle: .main)
    }

    /// Resend code
    static var authCodeResend: LocalizedStringResource {
        LocalizedStringResource("auth.code.resend", defaultValue: "Resend code", locale: L10n.locale, bundle: .main)
    }

    /// You can request a new code in %@.
    static func authCodeResendCountdown(waitTime: String) -> LocalizedStringResource {
        LocalizedStringResource("auth.code.resendCountdown", defaultValue: "You can request a new code in \(waitTime).", locale: L10n.locale, bundle: .main)
    }

    /// New code sent.
    static var authCodeResent: LocalizedStringResource {
        LocalizedStringResource("auth.code.resent", defaultValue: "New code sent.", locale: L10n.locale, bundle: .main)
    }

    /// If the code doesn’t arrive in a few minutes, check your spam or junk folder.
    static var authCodeSpamHint: LocalizedStringResource {
        LocalizedStringResource("auth.code.spamHint", defaultValue: "If the code doesn’t arrive in a few minutes, check your spam or junk folder.", locale: L10n.locale, bundle: .main)
    }

    /// Enter the code
    static var authCodeTitle: LocalizedStringResource {
        LocalizedStringResource("auth.code.title", defaultValue: "Enter the code", locale: L10n.locale, bundle: .main)
    }

    /// Verify
    static var authCodeVerify: LocalizedStringResource {
        LocalizedStringResource("auth.code.verify", defaultValue: "Verify", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t verify the code. Try again.
    static var authCodeVerifyFailed: LocalizedStringResource {
        LocalizedStringResource("auth.code.verifyFailed", defaultValue: "Couldn’t verify the code. Try again.", locale: L10n.locale, bundle: .main)
    }

    /// Verifying…
    static var authCodeVerifying: LocalizedStringResource {
        LocalizedStringResource("auth.code.verifying", defaultValue: "Verifying…", locale: L10n.locale, bundle: .main)
    }

    /// Email
    static var authEmailFieldLabel: LocalizedStringResource {
        LocalizedStringResource("auth.email.fieldLabel", defaultValue: "Email", locale: L10n.locale, bundle: .main)
    }

    /// We’ll send a 6-digit code to this address. No password needed. If you don’t have an account yet, we’ll create one with this email.
    static var authEmailMessage: LocalizedStringResource {
        LocalizedStringResource("auth.email.message", defaultValue: "We’ll send a 6-digit code to this address. No password needed. If you don’t have an account yet, we’ll create one with this email.", locale: L10n.locale, bundle: .main)
    }

    /// name@example.com
    static var authEmailPlaceholder: LocalizedStringResource {
        LocalizedStringResource("auth.email.placeholder", defaultValue: "name@example.com", locale: L10n.locale, bundle: .main)
    }

    /// Send code
    static var authEmailSendCode: LocalizedStringResource {
        LocalizedStringResource("auth.email.sendCode", defaultValue: "Send code", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t send the code. Try again.
    static var authEmailSendFailed: LocalizedStringResource {
        LocalizedStringResource("auth.email.sendFailed", defaultValue: "Couldn’t send the code. Try again.", locale: L10n.locale, bundle: .main)
    }

    /// Enter your email
    static var authEmailTitle: LocalizedStringResource {
        LocalizedStringResource("auth.email.title", defaultValue: "Enter your email", locale: L10n.locale, bundle: .main)
    }

    /// Sending code
    static var authSendingCode: LocalizedStringResource {
        LocalizedStringResource("auth.sendingCode", defaultValue: "Sending code", locale: L10n.locale, bundle: .main)
    }

    /// %lld hours
    static func authWaitTimeHours(hours: Int) -> LocalizedStringResource {
        LocalizedStringResource("auth.waitTime.hours", defaultValue: "\(hours) hours", locale: L10n.locale, bundle: .main)
    }

    /// %lld minutes
    static func authWaitTimeMinutes(minutes: Int) -> LocalizedStringResource {
        LocalizedStringResource("auth.waitTime.minutes", defaultValue: "\(minutes) minutes", locale: L10n.locale, bundle: .main)
    }

    /// %lld seconds
    static func authWaitTimeSeconds(seconds: Int) -> LocalizedStringResource {
        LocalizedStringResource("auth.waitTime.seconds", defaultValue: "\(seconds) seconds", locale: L10n.locale, bundle: .main)
    }

    /// Add a category budget
    static var budgetAddCategoryBudget: LocalizedStringResource {
        LocalizedStringResource("budget.addCategoryBudget", defaultValue: "Add a category budget", locale: L10n.locale, bundle: .main)
    }

    /// Categories
    static var budgetCategories: LocalizedStringResource {
        LocalizedStringResource("budget.categories", defaultValue: "Categories", locale: L10n.locale, bundle: .main)
    }

    /// %@ budget
    static func budgetCategoryName(categoryName: String) -> LocalizedStringResource {
        LocalizedStringResource("budget.category.name", defaultValue: "\(categoryName) budget", locale: L10n.locale, bundle: .main)
    }

    /// Add budget
    static var budgetEditorAddTitle: LocalizedStringResource {
        LocalizedStringResource("budget.editor.addTitle", defaultValue: "Add budget", locale: L10n.locale, bundle: .main)
    }

    /// %@ budget added
    static func budgetEditorAddedToast(categoryName: String) -> LocalizedStringResource {
        LocalizedStringResource("budget.editor.addedToast", defaultValue: "\(categoryName) budget added", locale: L10n.locale, bundle: .main)
    }

    /// Edit limit
    static var budgetEditorEditTitle: LocalizedStringResource {
        LocalizedStringResource("budget.editor.editTitle", defaultValue: "Edit limit", locale: L10n.locale, bundle: .main)
    }

    /// Monthly limit
    static var budgetEditorMonthlyLimit: LocalizedStringResource {
        LocalizedStringResource("budget.editor.monthlyLimit", defaultValue: "Monthly limit", locale: L10n.locale, bundle: .main)
    }

    /// %@ spent this month
    static func budgetEditorSpentThisMonth(spent: String) -> LocalizedStringResource {
        LocalizedStringResource("budget.editor.spentThisMonth", defaultValue: "\(spent) spent this month", locale: L10n.locale, bundle: .main)
    }

    /// %@ budget updated
    static func budgetEditorUpdatedToast(categoryName: String) -> LocalizedStringResource {
        LocalizedStringResource("budget.editor.updatedToast", defaultValue: "\(categoryName) budget updated", locale: L10n.locale, bundle: .main)
    }

    /// Set a budget
    static var budgetEmptyAction: LocalizedStringResource {
        LocalizedStringResource("budget.empty.action", defaultValue: "Set a budget", locale: L10n.locale, bundle: .main)
    }

    /// Set a monthly limit for a category, and you’ll see what’s left here as you spend.
    static var budgetEmptyMessage: LocalizedStringResource {
        LocalizedStringResource("budget.empty.message", defaultValue: "Set a monthly limit for a category, and you’ll see what’s left here as you spend.", locale: L10n.locale, bundle: .main)
    }

    /// No budgets yet
    static var budgetEmptyTitle: LocalizedStringResource {
        LocalizedStringResource("budget.empty.title", defaultValue: "No budgets yet", locale: L10n.locale, bundle: .main)
    }

    /// Edits the monthly limit.
    static var budgetRowEditHint: LocalizedStringResource {
        LocalizedStringResource("budget.row.editHint", defaultValue: "Edits the monthly limit.", locale: L10n.locale, bundle: .main)
    }

    /// Fixed expense, paid
    static var budgetRowFixedPaid: LocalizedStringResource {
        LocalizedStringResource("budget.row.fixedPaid", defaultValue: "Fixed expense, paid", locale: L10n.locale, bundle: .main)
    }

    /// %@ over
    static func budgetRowOver(overAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("budget.row.over", defaultValue: "\(overAmount) over", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ of %2$@
    static func budgetRowSpentOfLimitAccessibility(spent: String, limit: String) -> LocalizedStringResource {
        LocalizedStringResource("budget.row.spentOfLimitAccessibility", defaultValue: "\(spent) of \(limit)", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ · %2$@ left
    static func budgetRowWarning(spentPercent: String, remainingAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("budget.row.warning", defaultValue: "\(spentPercent) · \(remainingAmount) left", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ budget set to %2$@
    static func budgetSuggestionAppliedToast(categoryName: String, newLimit: String) -> LocalizedStringResource {
        LocalizedStringResource("budget.suggestion.appliedToast", defaultValue: "\(categoryName) budget set to \(newLimit)", locale: L10n.locale, bundle: .main)
    }

    /// Apply
    static var budgetSuggestionApply: LocalizedStringResource {
        LocalizedStringResource("budget.suggestion.apply", defaultValue: "Apply", locale: L10n.locale, bundle: .main)
    }

    /// Set to %@
    static func budgetSuggestionApplyAmount(suggestedLimit: String) -> LocalizedStringResource {
        LocalizedStringResource("budget.suggestion.applyAmount", defaultValue: "Set to \(suggestedLimit)", locale: L10n.locale, bundle: .main)
    }

    /// Suggestion
    static var budgetSuggestionBadge: LocalizedStringResource {
        LocalizedStringResource("budget.suggestion.badge", defaultValue: "Suggestion", locale: L10n.locale, bundle: .main)
    }

    /// Last month, you spent %1$@ on %2$@. Your budget is %3$@. Want me to set your %4$@ budget to %5$@?
    static func budgetSuggestionMessageLastMonth(spent: String, categoryName: String, currentLimit: String, nextMonth: String, suggestedLimit: String) -> LocalizedStringResource {
        LocalizedStringResource("budget.suggestion.message.lastMonth", defaultValue: "Last month, you spent \(spent) on \(categoryName). Your budget is \(currentLimit). Want me to set your \(nextMonth) budget to \(suggestedLimit)?", locale: L10n.locale, bundle: .main)
    }

    /// In the last %1$lld months, you spent an average of %2$@ on %3$@. Your budget is %4$@. Want me to set your %5$@ budget to %6$@?
    static func budgetSuggestionMessageMonths(months: Int, averageSpent: String, categoryName: String, currentLimit: String, nextMonth: String, suggestedLimit: String) -> LocalizedStringResource {
        LocalizedStringResource("budget.suggestion.message.months", defaultValue: "In the last \(months) months, you spent an average of \(averageSpent) on \(categoryName). Your budget is \(currentLimit). Want me to set your \(nextMonth) budget to \(suggestedLimit)?", locale: L10n.locale, bundle: .main)
    }

    /// %lld days to go
    static func budgetSummaryDaysLeft(daysLeft: Int) -> LocalizedStringResource {
        LocalizedStringResource("budget.summary.daysLeft", defaultValue: "\(daysLeft) days to go", locale: L10n.locale, bundle: .main)
    }

    /// last day
    static var budgetSummaryLastDay: LocalizedStringResource {
        LocalizedStringResource("budget.summary.lastDay", defaultValue: "last day", locale: L10n.locale, bundle: .main)
    }

    /// %@ budget
    static func budgetSummaryMonthTitle(monthName: String) -> LocalizedStringResource {
        LocalizedStringResource("budget.summary.monthTitle", defaultValue: "\(monthName) budget", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ over · %2$@
    static func budgetSummaryOver(overAmount: String, daysText: String) -> LocalizedStringResource {
        LocalizedStringResource("budget.summary.over", defaultValue: "\(overAmount) over · \(daysText)", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ left · %2$@
    static func budgetSummaryRemaining(remainingAmount: String, daysText: String) -> LocalizedStringResource {
        LocalizedStringResource("budget.summary.remaining", defaultValue: "\(remainingAmount) left · \(daysText)", locale: L10n.locale, bundle: .main)
    }

    /// Choose from library
    static var cameraChooseFromLibraryA11yLabel: LocalizedStringResource {
        LocalizedStringResource("camera.chooseFromLibrary.a11yLabel", defaultValue: "Choose from library", locale: L10n.locale, bundle: .main)
    }

    /// Flash: auto
    static var cameraFlashAutoA11yLabel: LocalizedStringResource {
        LocalizedStringResource("camera.flash.auto.a11yLabel", defaultValue: "Flash: auto", locale: L10n.locale, bundle: .main)
    }

    /// Flash: off
    static var cameraFlashOffA11yLabel: LocalizedStringResource {
        LocalizedStringResource("camera.flash.off.a11yLabel", defaultValue: "Flash: off", locale: L10n.locale, bundle: .main)
    }

    /// Manual
    static var cameraManualButton: LocalizedStringResource {
        LocalizedStringResource("camera.manual.button", defaultValue: "Manual", locale: L10n.locale, bundle: .main)
    }

    /// Document
    static var cameraModeDocument: LocalizedStringResource {
        LocalizedStringResource("camera.mode.document", defaultValue: "Document", locale: L10n.locale, bundle: .main)
    }

    /// Scan type
    static var cameraModePickerLabel: LocalizedStringResource {
        LocalizedStringResource("camera.mode.pickerLabel", defaultValue: "Scan type", locale: L10n.locale, bundle: .main)
    }

    /// Receipt
    static var cameraModeReceipt: LocalizedStringResource {
        LocalizedStringResource("camera.mode.receipt", defaultValue: "Receipt", locale: L10n.locale, bundle: .main)
    }

    /// Document detected
    static var cameraScanDocumentDetected: LocalizedStringResource {
        LocalizedStringResource("camera.scan.documentDetected", defaultValue: "Document detected", locale: L10n.locale, bundle: .main)
    }

    /// Frame the document
    static var cameraScanFrameDocument: LocalizedStringResource {
        LocalizedStringResource("camera.scan.frameDocument", defaultValue: "Frame the document", locale: L10n.locale, bundle: .main)
    }

    /// Frame the receipt
    static var cameraScanFrameReceipt: LocalizedStringResource {
        LocalizedStringResource("camera.scan.frameReceipt", defaultValue: "Frame the receipt", locale: L10n.locale, bundle: .main)
    }

    /// Receipt detected
    static var cameraScanReceiptDetected: LocalizedStringResource {
        LocalizedStringResource("camera.scan.receiptDetected", defaultValue: "Receipt detected", locale: L10n.locale, bundle: .main)
    }

    /// Take photo
    static var cameraShutterA11yLabel: LocalizedStringResource {
        LocalizedStringResource("camera.shutter.a11yLabel", defaultValue: "Take photo", locale: L10n.locale, bundle: .main)
    }

    /// AI suggestion: %@
    static func categorySheetAiSuggestion(categoryName: String) -> LocalizedStringResource {
        LocalizedStringResource("categorySheet.aiSuggestion", defaultValue: "AI suggestion: \(categoryName)", locale: L10n.locale, bundle: .main)
    }

    /// Choose AI suggestion: %@
    static func categorySheetAiSuggestionA11y(categoryName: String) -> LocalizedStringResource {
        LocalizedStringResource("categorySheet.aiSuggestionA11y", defaultValue: "Choose AI suggestion: \(categoryName)", locale: L10n.locale, bundle: .main)
    }

    /// Try a different word.
    static var categorySheetEmptyMessage: LocalizedStringResource {
        LocalizedStringResource("categorySheet.empty.message", defaultValue: "Try a different word.", locale: L10n.locale, bundle: .main)
    }

    /// No matching categories
    static var categorySheetEmptyTitle: LocalizedStringResource {
        LocalizedStringResource("categorySheet.empty.title", defaultValue: "No matching categories", locale: L10n.locale, bundle: .main)
    }

    /// Suggested by the assistant
    static var categorySheetReasonAssistant: LocalizedStringResource {
        LocalizedStringResource("categorySheet.reason.assistant", defaultValue: "Suggested by the assistant", locale: L10n.locale, bundle: .main)
    }

    /// Based on your past transactions
    static var categorySheetReasonHistory: LocalizedStringResource {
        LocalizedStringResource("categorySheet.reason.history", defaultValue: "Based on your past transactions", locale: L10n.locale, bundle: .main)
    }

    /// Based on items on your receipt
    static var categorySheetReasonReceipt: LocalizedStringResource {
        LocalizedStringResource("categorySheet.reason.receipt", defaultValue: "Based on items on your receipt", locale: L10n.locale, bundle: .main)
    }

    /// Search categories
    static var categorySheetSearchPlaceholder: LocalizedStringResource {
        LocalizedStringResource("categorySheet.searchPlaceholder", defaultValue: "Search categories", locale: L10n.locale, bundle: .main)
    }

    /// Category
    static var categorySheetTitle: LocalizedStringResource {
        LocalizedStringResource("categorySheet.title", defaultValue: "Category", locale: L10n.locale, bundle: .main)
    }

    /// Back to Summary
    static var celebrationBackToSummary: LocalizedStringResource {
        LocalizedStringResource("celebration.backToSummary", defaultValue: "Back to Summary", locale: L10n.locale, bundle: .main)
    }

    /// Back to goals
    static var celebrationGoalDoneBackToGoals: LocalizedStringResource {
        LocalizedStringResource("celebration.goalDone.backToGoals", defaultValue: "Back to goals", locale: L10n.locale, bundle: .main)
    }

    /// Your goal
    static var celebrationGoalDoneFallbackName: LocalizedStringResource {
        LocalizedStringResource("celebration.goalDone.fallbackName", defaultValue: "Your goal", locale: L10n.locale, bundle: .main)
    }

    /// Nice work. You reached your %@ goal.
    static func celebrationGoalDoneMessageAmount(goalAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("celebration.goalDone.message.amount", defaultValue: "Nice work. You reached your \(goalAmount) goal.", locale: L10n.locale, bundle: .main)
    }

    /// Nice work. You reached another goal.
    static var celebrationGoalDoneMessageGeneric: LocalizedStringResource {
        LocalizedStringResource("celebration.goalDone.message.generic", defaultValue: "Nice work. You reached another goal.", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ of %2$lld goals complete
    static func celebrationGoalDoneProgress(completedCount: String, totalGoals: Int) -> LocalizedStringResource {
        LocalizedStringResource("celebration.goalDone.progress", defaultValue: "\(completedCount) of \(totalGoals) goals complete", locale: L10n.locale, bundle: .main)
    }

    /// Saved
    static var celebrationGoalDoneSaved: LocalizedStringResource {
        LocalizedStringResource("celebration.goalDone.saved", defaultValue: "Saved", locale: L10n.locale, bundle: .main)
    }

    /// Set a new goal
    static var celebrationGoalDoneSetNewGoal: LocalizedStringResource {
        LocalizedStringResource("celebration.goalDone.setNewGoal", defaultValue: "Set a new goal", locale: L10n.locale, bundle: .main)
    }

    /// %@ is fully funded
    static func celebrationGoalDoneTitle(goalName: String) -> LocalizedStringResource {
        LocalizedStringResource("celebration.goalDone.title", defaultValue: "\(goalName) is fully funded", locale: L10n.locale, bundle: .main)
    }

    /// Your debt
    static var celebrationPaidOffFallbackName: LocalizedStringResource {
        LocalizedStringResource("celebration.paidOff.fallbackName", defaultValue: "Your debt", locale: L10n.locale, bundle: .main)
    }

    /// Nice work. You paid off %@ on this card.
    static func celebrationPaidOffMessageCard(clearedAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("celebration.paidOff.message.card", defaultValue: "Nice work. You paid off \(clearedAmount) on this card.", locale: L10n.locale, bundle: .main)
    }

    /// Nice work. Another debt is paid off.
    static var celebrationPaidOffMessageGeneric: LocalizedStringResource {
        LocalizedStringResource("celebration.paidOff.message.generic", defaultValue: "Nice work. Another debt is paid off.", locale: L10n.locale, bundle: .main)
    }

    /// Nice work. You paid off %@ on this loan.
    static func celebrationPaidOffMessageLoan(clearedAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("celebration.paidOff.message.loan", defaultValue: "Nice work. You paid off \(clearedAmount) on this loan.", locale: L10n.locale, bundle: .main)
    }

    /// Nice work. %@ is paid off.
    static func celebrationPaidOffMessageNamed(debtName: String) -> LocalizedStringResource {
        LocalizedStringResource("celebration.paidOff.message.named", defaultValue: "Nice work. \(debtName) is paid off.", locale: L10n.locale, bundle: .main)
    }

    /// Nice work. You paid off %@ on this account.
    static func celebrationPaidOffMessageOtherAccount(clearedAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("celebration.paidOff.message.otherAccount", defaultValue: "Nice work. You paid off \(clearedAmount) on this account.", locale: L10n.locale, bundle: .main)
    }

    /// Nice work. You paid back the %@ you owed.
    static func celebrationPaidOffMessagePerson(clearedAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("celebration.paidOff.message.person", defaultValue: "Nice work. You paid back the \(clearedAmount) you owed.", locale: L10n.locale, bundle: .main)
    }

    /// No debts left
    static var celebrationPaidOffNoDebtsLeft: LocalizedStringResource {
        LocalizedStringResource("celebration.paidOff.noDebtsLeft", defaultValue: "No debts left", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ of %2$lld debts paid off
    static func celebrationPaidOffProgress(paidOffCount: String, totalDebts: Int) -> LocalizedStringResource {
        LocalizedStringResource("celebration.paidOff.progress", defaultValue: "\(paidOffCount) of \(totalDebts) debts paid off", locale: L10n.locale, bundle: .main)
    }

    /// %@ is paid off
    static func celebrationPaidOffTitle(debtName: String) -> LocalizedStringResource {
        LocalizedStringResource("celebration.paidOff.title", defaultValue: "\(debtName) is paid off", locale: L10n.locale, bundle: .main)
    }

    /// Total remaining
    static var celebrationPaidOffTotalRemaining: LocalizedStringResource {
        LocalizedStringResource("celebration.paidOff.totalRemaining", defaultValue: "Total remaining", locale: L10n.locale, bundle: .main)
    }

    /// View plan
    static var celebrationPaidOffViewPlan: LocalizedStringResource {
        LocalizedStringResource("celebration.paidOff.viewPlan", defaultValue: "View plan", locale: L10n.locale, bundle: .main)
    }

    /// Up next
    static var celebrationUpNext: LocalizedStringResource {
        LocalizedStringResource("celebration.upNext", defaultValue: "Up next", locale: L10n.locale, bundle: .main)
    }

    /// Add
    static var commonAdd: LocalizedStringResource {
        LocalizedStringResource("common.add", defaultValue: "Add", locale: L10n.locale, bundle: .main)
    }

    /// All
    static var commonAll: LocalizedStringResource {
        LocalizedStringResource("common.all", defaultValue: "All", locale: L10n.locale, bundle: .main)
    }

    /// Cancel
    static var commonCancel: LocalizedStringResource {
        LocalizedStringResource("common.cancel", defaultValue: "Cancel", locale: L10n.locale, bundle: .main)
    }

    /// Close
    static var commonClose: LocalizedStringResource {
        LocalizedStringResource("common.close", defaultValue: "Close", locale: L10n.locale, bundle: .main)
    }

    /// Confirm
    static var commonConfirm: LocalizedStringResource {
        LocalizedStringResource("common.confirm", defaultValue: "Confirm", locale: L10n.locale, bundle: .main)
    }

    /// Continue
    static var commonContinueAction: LocalizedStringResource {
        LocalizedStringResource("common.continueAction", defaultValue: "Continue", locale: L10n.locale, bundle: .main)
    }

    /// Delete
    static var commonDelete: LocalizedStringResource {
        LocalizedStringResource("common.delete", defaultValue: "Delete", locale: L10n.locale, bundle: .main)
    }

    /// Done
    static var commonDone: LocalizedStringResource {
        LocalizedStringResource("common.done", defaultValue: "Done", locale: L10n.locale, bundle: .main)
    }

    /// Edit
    static var commonEdit: LocalizedStringResource {
        LocalizedStringResource("common.edit", defaultValue: "Edit", locale: L10n.locale, bundle: .main)
    }

    /// Expense
    static var commonExpense: LocalizedStringResource {
        LocalizedStringResource("common.expense", defaultValue: "Expense", locale: L10n.locale, bundle: .main)
    }

    /// hidden amount
    static var commonHiddenAmount: LocalizedStringResource {
        LocalizedStringResource("common.hiddenAmount", defaultValue: "hidden amount", locale: L10n.locale, bundle: .main)
    }

    /// Income
    static var commonIncome: LocalizedStringResource {
        LocalizedStringResource("common.income", defaultValue: "Income", locale: L10n.locale, bundle: .main)
    }

    /// Review
    static var commonNeedsReview: LocalizedStringResource {
        LocalizedStringResource("common.needsReview", defaultValue: "Review", locale: L10n.locale, bundle: .main)
    }

    /// Not now
    static var commonNotNow: LocalizedStringResource {
        LocalizedStringResource("common.notNow", defaultValue: "Not now", locale: L10n.locale, bundle: .main)
    }

    /// OK
    static var commonOk: LocalizedStringResource {
        LocalizedStringResource("common.ok", defaultValue: "OK", locale: L10n.locale, bundle: .main)
    }

    /// Try again
    static var commonRetry: LocalizedStringResource {
        LocalizedStringResource("common.retry", defaultValue: "Try again", locale: L10n.locale, bundle: .main)
    }

    /// Save
    static var commonSave: LocalizedStringResource {
        LocalizedStringResource("common.save", defaultValue: "Save", locale: L10n.locale, bundle: .main)
    }

    /// Saved
    static var commonSaved: LocalizedStringResource {
        LocalizedStringResource("common.saved", defaultValue: "Saved", locale: L10n.locale, bundle: .main)
    }

    /// Simulation, not advice.
    static var commonSimulationNotAdvice: LocalizedStringResource {
        LocalizedStringResource("common.simulationNotAdvice", defaultValue: "Simulation, not advice.", locale: L10n.locale, bundle: .main)
    }

    /// Skip
    static var commonSkip: LocalizedStringResource {
        LocalizedStringResource("common.skip", defaultValue: "Skip", locale: L10n.locale, bundle: .main)
    }

    /// This month
    static var commonThisMonth: LocalizedStringResource {
        LocalizedStringResource("common.thisMonth", defaultValue: "This month", locale: L10n.locale, bundle: .main)
    }

    /// Today
    static var commonToday: LocalizedStringResource {
        LocalizedStringResource("common.today", defaultValue: "Today", locale: L10n.locale, bundle: .main)
    }

    /// Tomorrow
    static var commonTomorrow: LocalizedStringResource {
        LocalizedStringResource("common.tomorrow", defaultValue: "Tomorrow", locale: L10n.locale, bundle: .main)
    }

    /// Transfer
    static var commonTransfer: LocalizedStringResource {
        LocalizedStringResource("common.transfer", defaultValue: "Transfer", locale: L10n.locale, bundle: .main)
    }

    /// Undo
    static var commonUndo: LocalizedStringResource {
        LocalizedStringResource("common.undo", defaultValue: "Undo", locale: L10n.locale, bundle: .main)
    }

    /// Yesterday
    static var commonYesterday: LocalizedStringResource {
        LocalizedStringResource("common.yesterday", defaultValue: "Yesterday", locale: L10n.locale, bundle: .main)
    }

    /// yabidi keeps your data on its servers, so it needs a connection to continue.
    static var connectionMessage: LocalizedStringResource {
        LocalizedStringResource("connection.message", defaultValue: "yabidi keeps your data on its servers, so it needs a connection to continue.", locale: L10n.locale, bundle: .main)
    }

    /// No internet connection
    static var connectionNoInternetTitle: LocalizedStringResource {
        LocalizedStringResource("connection.noInternet.title", defaultValue: "No internet connection", locale: L10n.locale, bundle: .main)
    }

    /// Trying again
    static var connectionRetrying: LocalizedStringResource {
        LocalizedStringResource("connection.retrying", defaultValue: "Trying again", locale: L10n.locale, bundle: .main)
    }

    /// Can’t reach the server
    static var connectionServerUnreachableTitle: LocalizedStringResource {
        LocalizedStringResource("connection.serverUnreachable.title", defaultValue: "Can’t reach the server", locale: L10n.locale, bundle: .main)
    }

    /// Add debt
    static var debtsAddDebt: LocalizedStringResource {
        LocalizedStringResource("debts.addDebt", defaultValue: "Add debt", locale: L10n.locale, bundle: .main)
    }

    /// All your debts are paid off
    static var debtsAllPaidOff: LocalizedStringResource {
        LocalizedStringResource("debts.allPaidOff", defaultValue: "All your debts are paid off", locale: L10n.locale, bundle: .main)
    }

    /// Can’t estimate
    static var debtsCannotEstimate: LocalizedStringResource {
        LocalizedStringResource("debts.cannotEstimate", defaultValue: "Can’t estimate", locale: L10n.locale, bundle: .main)
    }

    /// Interest
    static var debtsChartStrategyInterestLabel: LocalizedStringResource {
        LocalizedStringResource("debts.chart.strategy.interestLabel", defaultValue: "Interest", locale: L10n.locale, bundle: .main)
    }

    /// Month
    static var debtsChartStrategyMonthLabel: LocalizedStringResource {
        LocalizedStringResource("debts.chart.strategy.monthLabel", defaultValue: "Month", locale: L10n.locale, bundle: .main)
    }

    /// Now
    static var debtsChartStrategyNowTick: LocalizedStringResource {
        LocalizedStringResource("debts.chart.strategy.nowTick", defaultValue: "Now", locale: L10n.locale, bundle: .main)
    }

    /// Strategy
    static var debtsChartStrategySeriesLabel: LocalizedStringResource {
        LocalizedStringResource("debts.chart.strategy.seriesLabel", defaultValue: "Strategy", locale: L10n.locale, bundle: .main)
    }

    /// %@K
    static func debtsChartStrategyYAxisThousands(thousands: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.chart.strategy.yAxisThousands", defaultValue: "\(thousands)K", locale: L10n.locale, bundle: .main)
    }

    /// Debt
    static var debtsChartTimelineDebtLabel: LocalizedStringResource {
        LocalizedStringResource("debts.chart.timeline.debtLabel", defaultValue: "Debt", locale: L10n.locale, bundle: .main)
    }

    /// End
    static var debtsChartTimelineEndLabel: LocalizedStringResource {
        LocalizedStringResource("debts.chart.timeline.endLabel", defaultValue: "End", locale: L10n.locale, bundle: .main)
    }

    /// %@ isn’t paid off in this plan
    static func debtsChartTimelineNotPaidOffAccessibility(debtName: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.chart.timeline.notPaidOffAccessibility", defaultValue: "\(debtName) isn’t paid off in this plan", locale: L10n.locale, bundle: .main)
    }

    /// Payoff
    static var debtsChartTimelinePayoffLabel: LocalizedStringResource {
        LocalizedStringResource("debts.chart.timeline.payoffLabel", defaultValue: "Payoff", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ by %2$@
    static func debtsChartTimelineRowAccessibility(debtName: String, payoffMonth: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.chart.timeline.rowAccessibility", defaultValue: "\(debtName) by \(payoffMonth)", locale: L10n.locale, bundle: .main)
    }

    /// Start
    static var debtsChartTimelineStartLabel: LocalizedStringResource {
        LocalizedStringResource("debts.chart.timeline.startLabel", defaultValue: "Start", locale: L10n.locale, bundle: .main)
    }

    /// Debt payoff plan: %@.
    static func debtsChartTimelineSummaryAccessibility(debtList: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.chart.timeline.summaryAccessibility", defaultValue: "Debt payoff plan: \(debtList).", locale: L10n.locale, bundle: .main)
    }

    /// Avalanche would finish in month %1$lld, Snowball in month %2$lld.
    static func debtsComparisonAccessibilityEndMonths(avalancheMonths: Int, snowballMonths: Int) -> LocalizedStringResource {
        LocalizedStringResource("debts.comparison.accessibility.endMonths", defaultValue: "Avalanche would finish in month \(avalancheMonths), Snowball in month \(snowballMonths).", locale: L10n.locale, bundle: .main)
    }

    /// Both would finish in month %lld.
    static func debtsComparisonAccessibilitySameEndMonth(months: Int) -> LocalizedStringResource {
        LocalizedStringResource("debts.comparison.accessibility.sameEndMonth", defaultValue: "Both would finish in month \(months).", locale: L10n.locale, bundle: .main)
    }

    /// Total interest: Avalanche %1$@, Snowball %2$@. %3$@
    static func debtsComparisonAccessibilitySummary(avalancheInterest: String, snowballInterest: String, endSentence: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.comparison.accessibility.summary", defaultValue: "Total interest: Avalanche \(avalancheInterest), Snowball \(snowballInterest). \(endSentence)", locale: L10n.locale, bundle: .main)
    }

    /// Avalanche would cost about %@ less in interest.
    static func debtsComparisonAvalancheLessInterest(interestDifference: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.comparison.avalancheLessInterest", defaultValue: "Avalanche would cost about \(interestDifference) less in interest.", locale: L10n.locale, bundle: .main)
    }

    /// Avalanche would cost about %@ more in interest.
    static func debtsComparisonAvalancheMoreInterest(interestDifference: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.comparison.avalancheMoreInterest", defaultValue: "Avalanche would cost about \(interestDifference) more in interest.", locale: L10n.locale, bundle: .main)
    }

    /// Both would finish in %@.
    static func debtsComparisonBothFinish(debtFreeMonth: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.comparison.bothFinish", defaultValue: "Both would finish in \(debtFreeMonth).", locale: L10n.locale, bundle: .main)
    }

    /// Interest over time
    static var debtsComparisonCaption: LocalizedStringResource {
        LocalizedStringResource("debts.comparison.caption", defaultValue: "Interest over time", locale: L10n.locale, bundle: .main)
    }

    /// Avalanche would finish in %1$@, Snowball in %2$@.
    static func debtsComparisonFinishDates(avalancheEnd: String, snowballEnd: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.comparison.finishDates", defaultValue: "Avalanche would finish in \(avalancheEnd), Snowball in \(snowballEnd).", locale: L10n.locale, bundle: .main)
    }

    /// With Snowball, %1$@ would be paid off in %2$@.
    static func debtsComparisonQuickWinAccount(debtName: String, payoffMonth: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.comparison.quickWin.account", defaultValue: "With Snowball, \(debtName) would be paid off in \(payoffMonth).", locale: L10n.locale, bundle: .main)
    }

    /// With Snowball, your debt to %1$@ would be paid off in %2$@.
    static func debtsComparisonQuickWinPerson(personName: String, payoffMonth: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.comparison.quickWin.person", defaultValue: "With Snowball, your debt to \(personName) would be paid off in \(payoffMonth).", locale: L10n.locale, bundle: .main)
    }

    /// Both strategies would cost the same in interest.
    static var debtsComparisonSameInterest: LocalizedStringResource {
        LocalizedStringResource("debts.comparison.sameInterest", defaultValue: "Both strategies would cost the same in interest.", locale: L10n.locale, bundle: .main)
    }

    /// Snowball would cost about %@ less in interest.
    static func debtsComparisonSnowballLessInterest(interestDifference: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.comparison.snowballLessInterest", defaultValue: "Snowball would cost about \(interestDifference) less in interest.", locale: L10n.locale, bundle: .main)
    }

    /// Snowball would cost about %@ more in interest.
    static func debtsComparisonSnowballMoreInterest(interestDifference: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.comparison.snowballMoreInterest", defaultValue: "Snowball would cost about \(interestDifference) more in interest.", locale: L10n.locale, bundle: .main)
    }

    /// Avalanche vs. Snowball
    static var debtsComparisonTitle: LocalizedStringResource {
        LocalizedStringResource("debts.comparison.title", defaultValue: "Avalanche vs. Snowball", locale: L10n.locale, bundle: .main)
    }

    /// Debt-free estimate
    static var debtsDebtFreeEstimate: LocalizedStringResource {
        LocalizedStringResource("debts.debtFreeEstimate", defaultValue: "Debt-free estimate", locale: L10n.locale, bundle: .main)
    }

    /// Archive
    static var debtsDetailArchive: LocalizedStringResource {
        LocalizedStringResource("debts.detail.archive", defaultValue: "Archive", locale: L10n.locale, bundle: .main)
    }

    /// Debt · •••• %@
    static func debtsDetailCaptionCardNumber(lastFour: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.caption.cardNumber", defaultValue: "Debt · •••• \(lastFour)", locale: L10n.locale, bundle: .main)
    }

    /// Debt · %@
    static func debtsDetailCaptionInstitution(institution: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.caption.institution", defaultValue: "Debt · \(institution)", locale: L10n.locale, bundle: .main)
    }

    /// %@ available
    static func debtsDetailCardAvailable(availableCredit: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.cardAvailable", defaultValue: "\(availableCredit) available", locale: L10n.locale, bundle: .main)
    }

    /// %@ used
    static func debtsDetailCardUsed(utilization: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.cardUsed", defaultValue: "\(utilization) used", locale: L10n.locale, bundle: .main)
    }

    /// Lost connection to %@. Your balance may be out of date.
    static func debtsDetailConnectionLost(institution: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.connectionLost", defaultValue: "Lost connection to \(institution). Your balance may be out of date.", locale: L10n.locale, bundle: .main)
    }

    /// Payment due: %@
    static func debtsDetailDueBadgeAccessibilityLabel(dueText: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.dueBadgeAccessibilityLabel", defaultValue: "Payment due: \(dueText)", locale: L10n.locale, bundle: .main)
    }

    /// Due date
    static var debtsDetailDueDate: LocalizedStringResource {
        LocalizedStringResource("debts.detail.dueDate", defaultValue: "Due date", locale: L10n.locale, bundle: .main)
    }

    /// In %lld days
    static func debtsDetailDueInDays(days: Int) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.dueInDays", defaultValue: "In \(days) days", locale: L10n.locale, bundle: .main)
    }

    /// Debt
    static var debtsDetailFallbackTitle: LocalizedStringResource {
        LocalizedStringResource("debts.detail.fallbackTitle", defaultValue: "Debt", locale: L10n.locale, bundle: .main)
    }

    /// Monthly interest rate: %1$@. That’s about %2$@ in interest this month.
    static func debtsDetailFootnoteInterest(monthlyRate: String, interestThisMonth: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.footnote.interest", defaultValue: "Monthly interest rate: \(monthlyRate). That’s about \(interestThisMonth) in interest this month.", locale: L10n.locale, bundle: .main)
    }

    /// No interest on this debt, so the remaining balance won’t grow.
    static var debtsDetailFootnoteNoInterest: LocalizedStringResource {
        LocalizedStringResource("debts.detail.footnote.noInterest", defaultValue: "No interest on this debt, so the remaining balance won’t grow.", locale: L10n.locale, bundle: .main)
    }

    /// This debt is paid off. If there’s new spending on it, it’ll be added back to the plan.
    static var debtsDetailFootnotePaidOff: LocalizedStringResource {
        LocalizedStringResource("debts.detail.footnote.paidOff", defaultValue: "This debt is paid off. If there’s new spending on it, it’ll be added back to the plan.", locale: L10n.locale, bundle: .main)
    }

    /// Available credit
    static var debtsDetailInfoAvailableCredit: LocalizedStringResource {
        LocalizedStringResource("debts.detail.info.availableCredit", defaultValue: "Available credit", locale: L10n.locale, bundle: .main)
    }

    /// Card number
    static var debtsDetailInfoCardNumber: LocalizedStringResource {
        LocalizedStringResource("debts.detail.info.cardNumber", defaultValue: "Card number", locale: L10n.locale, bundle: .main)
    }

    /// Connected
    static var debtsDetailInfoConnected: LocalizedStringResource {
        LocalizedStringResource("debts.detail.info.connected", defaultValue: "Connected", locale: L10n.locale, bundle: .main)
    }

    /// Connection
    static var debtsDetailInfoConnection: LocalizedStringResource {
        LocalizedStringResource("debts.detail.info.connection", defaultValue: "Connection", locale: L10n.locale, bundle: .main)
    }

    /// Credit limit
    static var debtsDetailInfoCreditLimit: LocalizedStringResource {
        LocalizedStringResource("debts.detail.info.creditLimit", defaultValue: "Credit limit", locale: L10n.locale, bundle: .main)
    }

    /// Disconnected
    static var debtsDetailInfoDisconnected: LocalizedStringResource {
        LocalizedStringResource("debts.detail.info.disconnected", defaultValue: "Disconnected", locale: L10n.locale, bundle: .main)
    }

    /// Issuer
    static var debtsDetailInfoIssuer: LocalizedStringResource {
        LocalizedStringResource("debts.detail.info.issuer", defaultValue: "Issuer", locale: L10n.locale, bundle: .main)
    }

    /// Lender
    static var debtsDetailInfoLender: LocalizedStringResource {
        LocalizedStringResource("debts.detail.info.lender", defaultValue: "Lender", locale: L10n.locale, bundle: .main)
    }

    /// Minimum payment
    static var debtsDetailInfoMinimumPayment: LocalizedStringResource {
        LocalizedStringResource("debts.detail.info.minimumPayment", defaultValue: "Minimum payment", locale: L10n.locale, bundle: .main)
    }

    /// Monthly interest rate
    static var debtsDetailInfoMonthlyInterestRate: LocalizedStringResource {
        LocalizedStringResource("debts.detail.info.monthlyInterestRate", defaultValue: "Monthly interest rate", locale: L10n.locale, bundle: .main)
    }

    /// Note
    static var debtsDetailInfoNote: LocalizedStringResource {
        LocalizedStringResource("debts.detail.info.note", defaultValue: "Note", locale: L10n.locale, bundle: .main)
    }

    /// Original balance
    static var debtsDetailInfoOriginalBalance: LocalizedStringResource {
        LocalizedStringResource("debts.detail.info.originalBalance", defaultValue: "Original balance", locale: L10n.locale, bundle: .main)
    }

    /// Owed to
    static var debtsDetailInfoOwedTo: LocalizedStringResource {
        LocalizedStringResource("debts.detail.info.owedTo", defaultValue: "Owed to", locale: L10n.locale, bundle: .main)
    }

    /// Payments made
    static var debtsDetailInfoPaymentsMade: LocalizedStringResource {
        LocalizedStringResource("debts.detail.info.paymentsMade", defaultValue: "Payments made", locale: L10n.locale, bundle: .main)
    }

    /// Statement date
    static var debtsDetailInfoStatementDate: LocalizedStringResource {
        LocalizedStringResource("debts.detail.info.statementDate", defaultValue: "Statement date", locale: L10n.locale, bundle: .main)
    }

    /// Day %@ of each month
    static func debtsDetailInfoStatementDayValue(dayOfMonth: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.info.statementDayValue", defaultValue: "Day \(dayOfMonth) of each month", locale: L10n.locale, bundle: .main)
    }

    /// Interest
    static var debtsDetailInterest: LocalizedStringResource {
        LocalizedStringResource("debts.detail.interest", defaultValue: "Interest", locale: L10n.locale, bundle: .main)
    }

    /// %lld payments left
    static func debtsDetailLoanPaymentsLeft(paymentsLeft: Int) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.loanPaymentsLeft", defaultValue: "\(paymentsLeft) payments left", locale: L10n.locale, bundle: .main)
    }

    /// %1$lld of %2$lld payments made
    static func debtsDetailLoanPaymentsMade(paymentsMade: Int, totalPayments: Int) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.loanPaymentsMade", defaultValue: "\(paymentsMade) of \(totalPayments) payments made", locale: L10n.locale, bundle: .main)
    }

    /// Monthly payment
    static var debtsDetailMonthlyPayment: LocalizedStringResource {
        LocalizedStringResource("debts.detail.monthlyPayment", defaultValue: "Monthly payment", locale: L10n.locale, bundle: .main)
    }

    /// %@ monthly
    static func debtsDetailMonthlyRateValue(monthlyRate: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.monthlyRateValue", defaultValue: "\(monthlyRate) monthly", locale: L10n.locale, bundle: .main)
    }

    /// More
    static var debtsDetailMoreAccessibilityLabel: LocalizedStringResource {
        LocalizedStringResource("debts.detail.moreAccessibilityLabel", defaultValue: "More", locale: L10n.locale, bundle: .main)
    }

    /// Next payment
    static var debtsDetailNextPayment: LocalizedStringResource {
        LocalizedStringResource("debts.detail.nextPayment", defaultValue: "Next payment", locale: L10n.locale, bundle: .main)
    }

    /// Every payment on this loan has been made.
    static var debtsDetailNoPaymentsLeftMessage: LocalizedStringResource {
        LocalizedStringResource("debts.detail.noPaymentsLeft.message", defaultValue: "Every payment on this loan has been made.", locale: L10n.locale, bundle: .main)
    }

    /// No payments left
    static var debtsDetailNoPaymentsLeftTitle: LocalizedStringResource {
        LocalizedStringResource("debts.detail.noPaymentsLeft.title", defaultValue: "No payments left", locale: L10n.locale, bundle: .main)
    }

    /// Purchases and payments for this debt show up here.
    static var debtsDetailNoTransactionsDebtMessage: LocalizedStringResource {
        LocalizedStringResource("debts.detail.noTransactions.debtMessage", defaultValue: "Purchases and payments for this debt show up here.", locale: L10n.locale, bundle: .main)
    }

    /// Payments you make to this person show up here.
    static var debtsDetailNoTransactionsPersonMessage: LocalizedStringResource {
        LocalizedStringResource("debts.detail.noTransactions.personMessage", defaultValue: "Payments you make to this person show up here.", locale: L10n.locale, bundle: .main)
    }

    /// No transactions
    static var debtsDetailNoTransactionsTitle: LocalizedStringResource {
        LocalizedStringResource("debts.detail.noTransactions.title", defaultValue: "No transactions", locale: L10n.locale, bundle: .main)
    }

    /// It may have been deleted.
    static var debtsDetailNotFoundMessage: LocalizedStringResource {
        LocalizedStringResource("debts.detail.notFound.message", defaultValue: "It may have been deleted.", locale: L10n.locale, bundle: .main)
    }

    /// Debt not found
    static var debtsDetailNotFoundTitle: LocalizedStringResource {
        LocalizedStringResource("debts.detail.notFound.title", defaultValue: "Debt not found", locale: L10n.locale, bundle: .main)
    }

    /// Overdue
    static var debtsDetailOverdue: LocalizedStringResource {
        LocalizedStringResource("debts.detail.overdue", defaultValue: "Overdue", locale: L10n.locale, bundle: .main)
    }

    /// Payment %lld
    static func debtsDetailPaymentNumber(paymentNumber: Int) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.paymentNumber", defaultValue: "Payment \(paymentNumber)", locale: L10n.locale, bundle: .main)
    }

    /// Payoff estimate
    static var debtsDetailPayoffEstimate: LocalizedStringResource {
        LocalizedStringResource("debts.detail.payoffEstimate", defaultValue: "Payoff estimate", locale: L10n.locale, bundle: .main)
    }

    /// Planned this month
    static var debtsDetailPlannedThisMonth: LocalizedStringResource {
        LocalizedStringResource("debts.detail.plannedThisMonth", defaultValue: "Planned this month", locale: L10n.locale, bundle: .main)
    }

    /// Reconnect
    static var debtsDetailReconnect: LocalizedStringResource {
        LocalizedStringResource("debts.detail.reconnect", defaultValue: "Reconnect", locale: L10n.locale, bundle: .main)
    }

    /// %@ reconnected
    static func debtsDetailReconnectedToast(institution: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.reconnectedToast", defaultValue: "\(institution) reconnected", locale: L10n.locale, bundle: .main)
    }

    /// Record payment
    static var debtsDetailRecordPayment: LocalizedStringResource {
        LocalizedStringResource("debts.detail.recordPayment", defaultValue: "Record payment", locale: L10n.locale, bundle: .main)
    }

    /// Closed %@
    static func debtsDetailStatementClosed(statementDate: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.statement.closed", defaultValue: "Closed \(statementDate)", locale: L10n.locale, bundle: .main)
    }

    /// Closed %1$@ · due %2$@
    static func debtsDetailStatementClosedWithDue(statementDate: String, dueDate: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.statement.closedWithDue", defaultValue: "Closed \(statementDate) · due \(dueDate)", locale: L10n.locale, bundle: .main)
    }

    /// %@ billing cycle
    static func debtsDetailStatementCycleTitle(month: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.statement.cycleTitle", defaultValue: "\(month) billing cycle", locale: L10n.locale, bundle: .main)
    }

    /// Once you add a statement date, the billing cycle will show up here.
    static var debtsDetailStatementNoStatementDate: LocalizedStringResource {
        LocalizedStringResource("debts.detail.statement.noStatementDate", defaultValue: "Once you add a statement date, the billing cycle will show up here.", locale: L10n.locale, bundle: .main)
    }

    /// Closes %@ · current billing cycle
    static func debtsDetailStatementOpenCycle(statementDate: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.statement.openCycle", defaultValue: "Closes \(statementDate) · current billing cycle", locale: L10n.locale, bundle: .main)
    }

    /// %@ statement
    static func debtsDetailStatementTitle(month: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.statement.title", defaultValue: "\(month) statement", locale: L10n.locale, bundle: .main)
    }

    /// Statement date: %@
    static func debtsDetailStatementDateCaption(statementDate: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.detail.statementDateCaption", defaultValue: "Statement date: \(statementDate)", locale: L10n.locale, bundle: .main)
    }

    /// Details
    static var debtsDetailTabDetails: LocalizedStringResource {
        LocalizedStringResource("debts.detail.tab.details", defaultValue: "Details", locale: L10n.locale, bundle: .main)
    }

    /// Schedule
    static var debtsDetailTabSchedule: LocalizedStringResource {
        LocalizedStringResource("debts.detail.tab.schedule", defaultValue: "Schedule", locale: L10n.locale, bundle: .main)
    }

    /// Statements
    static var debtsDetailTabStatements: LocalizedStringResource {
        LocalizedStringResource("debts.detail.tab.statements", defaultValue: "Statements", locale: L10n.locale, bundle: .main)
    }

    /// Transactions
    static var debtsDetailTabTransactions: LocalizedStringResource {
        LocalizedStringResource("debts.detail.tab.transactions", defaultValue: "Transactions", locale: L10n.locale, bundle: .main)
    }

    /// Minimum payment
    static var debtsDetailTileMinimum: LocalizedStringResource {
        LocalizedStringResource("debts.detail.tile.minimum", defaultValue: "Minimum payment", locale: L10n.locale, bundle: .main)
    }

    /// No payment
    static var debtsDetailTileNoPayment: LocalizedStringResource {
        LocalizedStringResource("debts.detail.tile.noPayment", defaultValue: "No payment", locale: L10n.locale, bundle: .main)
    }

    /// Not in plan
    static var debtsDetailTileNotInPlan: LocalizedStringResource {
        LocalizedStringResource("debts.detail.tile.notInPlan", defaultValue: "Not in plan", locale: L10n.locale, bundle: .main)
    }

    /// Unarchive
    static var debtsDetailUnarchive: LocalizedStringResource {
        LocalizedStringResource("debts.detail.unarchive", defaultValue: "Unarchive", locale: L10n.locale, bundle: .main)
    }

    /// Account unarchived
    static var debtsDetailUnarchivedToast: LocalizedStringResource {
        LocalizedStringResource("debts.detail.unarchivedToast", defaultValue: "Account unarchived", locale: L10n.locale, bundle: .main)
    }

    /// Upcoming payments
    static var debtsDetailUpcomingPayments: LocalizedStringResource {
        LocalizedStringResource("debts.detail.upcomingPayments", defaultValue: "Upcoming payments", locale: L10n.locale, bundle: .main)
    }

    /// Upload loan statement
    static var debtsDetailUploadLoanStatement: LocalizedStringResource {
        LocalizedStringResource("debts.detail.uploadLoanStatement", defaultValue: "Upload loan statement", locale: L10n.locale, bundle: .main)
    }

    /// Upload new statement
    static var debtsDetailUploadNewStatement: LocalizedStringResource {
        LocalizedStringResource("debts.detail.uploadNewStatement", defaultValue: "Upload new statement", locale: L10n.locale, bundle: .main)
    }

    /// Upload statement
    static var debtsDetailUploadStatement: LocalizedStringResource {
        LocalizedStringResource("debts.detail.uploadStatement", defaultValue: "Upload statement", locale: L10n.locale, bundle: .main)
    }

    /// View all transactions
    static var debtsDetailViewAllTransactions: LocalizedStringResource {
        LocalizedStringResource("debts.detail.viewAllTransactions", defaultValue: "View all transactions", locale: L10n.locale, bundle: .main)
    }

    /// View
    static var debtsDetailViewPickerAccessibilityLabel: LocalizedStringResource {
        LocalizedStringResource("debts.detail.viewPickerAccessibilityLabel", defaultValue: "View", locale: L10n.locale, bundle: .main)
    }

    /// No due date
    static var debtsDueBadgeNoDate: LocalizedStringResource {
        LocalizedStringResource("debts.dueBadge.noDate", defaultValue: "No due date", locale: L10n.locale, bundle: .main)
    }

    /// If you add a new debt, I’ll recalculate your payoff plan.
    static var debtsEmptyAllPaidOffMessage: LocalizedStringResource {
        LocalizedStringResource("debts.empty.allPaidOff.message", defaultValue: "If you add a new debt, I’ll recalculate your payoff plan.", locale: L10n.locale, bundle: .main)
    }

    /// Add a credit card, a loan, or money you owe someone, and I’ll map out a payoff plan.
    static var debtsEmptyNoDebtsMessage: LocalizedStringResource {
        LocalizedStringResource("debts.empty.noDebts.message", defaultValue: "Add a credit card, a loan, or money you owe someone, and I’ll map out a payoff plan.", locale: L10n.locale, bundle: .main)
    }

    /// No debts yet
    static var debtsEmptyNoDebtsTitle: LocalizedStringResource {
        LocalizedStringResource("debts.empty.noDebts.title", defaultValue: "No debts yet", locale: L10n.locale, bundle: .main)
    }

    /// Estimates use today’s interest rates. Simulation, not advice.
    static var debtsEstimatesNote: LocalizedStringResource {
        LocalizedStringResource("debts.estimatesNote", defaultValue: "Estimates use today’s interest rates. Simulation, not advice.", locale: L10n.locale, bundle: .main)
    }

    /// Your debts
    static var debtsListTitle: LocalizedStringResource {
        LocalizedStringResource("debts.list.title", defaultValue: "Your debts", locale: L10n.locale, bundle: .main)
    }

    /// Plan all your debts together
    static var debtsPremiumTitle: LocalizedStringResource {
        LocalizedStringResource("debts.premium.title", defaultValue: "Plan all your debts together", locale: L10n.locale, bundle: .main)
    }

    /// With more than one debt, the payoff plan is part of yabidi Premium.
    static var debtsPremiumMessage: LocalizedStringResource {
        LocalizedStringResource("debts.premium.message", defaultValue: "With more than one debt, the payoff plan is part of yabidi Premium.", locale: L10n.locale, bundle: .main)
    }

    /// Avalanche or snowball, and which debt to pay off first
    static var debtsPremiumBenefitOrder: LocalizedStringResource {
        LocalizedStringResource("debts.premium.benefit.order", defaultValue: "Avalanche or snowball, and which debt to pay off first", locale: L10n.locale, bundle: .main)
    }

    /// Your payoff timeline and debt-free date
    static var debtsPremiumBenefitTimeline: LocalizedStringResource {
        LocalizedStringResource("debts.premium.benefit.timeline", defaultValue: "Your payoff timeline and debt-free date", locale: L10n.locale, bundle: .main)
    }

    /// What-if simulations for paying a little more
    static var debtsPremiumBenefitSimulation: LocalizedStringResource {
        LocalizedStringResource("debts.premium.benefit.simulation", defaultValue: "What-if simulations for paying a little more", locale: L10n.locale, bundle: .main)
    }

    /// See Premium
    static var debtsPremiumAction: LocalizedStringResource {
        LocalizedStringResource("debts.premium.action", defaultValue: "See Premium", locale: L10n.locale, bundle: .main)
    }

    /// Your debt list, payments and due-date reminders stay free.
    static var debtsPremiumFreeNote: LocalizedStringResource {
        LocalizedStringResource("debts.premium.freeNote", defaultValue: "Your debt list, payments and due-date reminders stay free.", locale: L10n.locale, bundle: .main)
    }

    /// Payoff estimates and the monthly plan for several debts are part of Premium.
    static var debtsDetailPlanPremium: LocalizedStringResource {
        LocalizedStringResource("debts.detail.planPremium", defaultValue: "Payoff estimates and the monthly plan for several debts are part of Premium.", locale: L10n.locale, bundle: .main)
    }

    /// This budget doesn’t cover your minimum payments, so the estimates are incomplete.
    static var debtsMonthlyBudgetBelowMinimums: LocalizedStringResource {
        LocalizedStringResource("debts.monthlyBudget.belowMinimums", defaultValue: "This budget doesn’t cover your minimum payments, so the estimates are incomplete.", locale: L10n.locale, bundle: .main)
    }

    /// Monthly payoff budget
    static var debtsMonthlyBudgetLabel: LocalizedStringResource {
        LocalizedStringResource("debts.monthlyBudget.label", defaultValue: "Monthly payoff budget", locale: L10n.locale, bundle: .main)
    }

    /// Minimum payments total %@
    static func debtsMonthlyBudgetMinimumsTotal(minimumsTotal: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.monthlyBudget.minimumsTotal", defaultValue: "Minimum payments total \(minimumsTotal)", locale: L10n.locale, bundle: .main)
    }

    /// %@ a month
    static func debtsMonthlyBudgetValue(monthlyBudget: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.monthlyBudget.value", defaultValue: "\(monthlyBudget) a month", locale: L10n.locale, bundle: .main)
    }

    /// No interest
    static var debtsNoInterest: LocalizedStringResource {
        LocalizedStringResource("debts.noInterest", defaultValue: "No interest", locale: L10n.locale, bundle: .main)
    }

    /// Credit card
    static var debtsOrderCreditCard: LocalizedStringResource {
        LocalizedStringResource("debts.order.creditCard", defaultValue: "Credit card", locale: L10n.locale, bundle: .main)
    }

    /// payment %1$lld of %2$lld
    static func debtsOrderLoanPayment(nextPaymentNumber: Int, totalPayments: Int) -> LocalizedStringResource {
        LocalizedStringResource("debts.order.loanPayment", defaultValue: "payment \(nextPaymentNumber) of \(totalPayments)", locale: L10n.locale, bundle: .main)
    }

    /// not paid off in this plan
    static var debtsOrderNotPaidOffInPlan: LocalizedStringResource {
        LocalizedStringResource("debts.order.notPaidOffInPlan", defaultValue: "not paid off in this plan", locale: L10n.locale, bundle: .main)
    }

    /// paid last
    static var debtsOrderPaidLast: LocalizedStringResource {
        LocalizedStringResource("debts.order.paidLast", defaultValue: "paid last", locale: L10n.locale, bundle: .main)
    }

    /// paid off in %@
    static func debtsOrderPaidOffIn(payoffMonth: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.order.paidOffIn", defaultValue: "paid off in \(payoffMonth)", locale: L10n.locale, bundle: .main)
    }

    /// Person
    static var debtsOrderPerson: LocalizedStringResource {
        LocalizedStringResource("debts.order.person", defaultValue: "Person", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ of %2$@ paid off
    static func debtsPaidOfOriginal(paidPercent: String, originalBalance: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.paidOfOriginal", defaultValue: "\(paidPercent) of \(originalBalance) paid off", locale: L10n.locale, bundle: .main)
    }

    /// Payoff order
    static var debtsPayoffOrder: LocalizedStringResource {
        LocalizedStringResource("debts.payoffOrder", defaultValue: "Payoff order", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ · %2$@ a month
    static func debtsPayoffPlanSubtitle(strategyName: String, monthlyBudget: String) -> LocalizedStringResource {
        LocalizedStringResource("debts.payoffPlan.subtitle", defaultValue: "\(strategyName) · \(monthlyBudget) a month", locale: L10n.locale, bundle: .main)
    }

    /// Payoff plan
    static var debtsPayoffPlanTitle: LocalizedStringResource {
        LocalizedStringResource("debts.payoffPlan.title", defaultValue: "Payoff plan", locale: L10n.locale, bundle: .main)
    }

    /// Recalculating your plan
    static var debtsRecalculatingAccessibilityLabel: LocalizedStringResource {
        LocalizedStringResource("debts.recalculatingAccessibilityLabel", defaultValue: "Recalculating your plan", locale: L10n.locale, bundle: .main)
    }

    /// Paid off
    static var debtsStatusPaidOff: LocalizedStringResource {
        LocalizedStringResource("debts.status.paidOff", defaultValue: "Paid off", locale: L10n.locale, bundle: .main)
    }

    /// Avalanche
    static var debtsStrategyAvalanche: LocalizedStringResource {
        LocalizedStringResource("debts.strategy.avalanche", defaultValue: "Avalanche", locale: L10n.locale, bundle: .main)
    }

    /// Payoff strategy
    static var debtsStrategyLabel: LocalizedStringResource {
        LocalizedStringResource("debts.strategy.label", defaultValue: "Payoff strategy", locale: L10n.locale, bundle: .main)
    }

    /// Snowball
    static var debtsStrategySnowball: LocalizedStringResource {
        LocalizedStringResource("debts.strategy.snowball", defaultValue: "Snowball", locale: L10n.locale, bundle: .main)
    }

    /// Total debt
    static var debtsTotalDebt: LocalizedStringResource {
        LocalizedStringResource("debts.totalDebt", defaultValue: "Total debt", locale: L10n.locale, bundle: .main)
    }

    /// Total interest
    static var debtsTotalInterest: LocalizedStringResource {
        LocalizedStringResource("debts.totalInterest", defaultValue: "Total interest", locale: L10n.locale, bundle: .main)
    }

    /// Not set
    static var debtsValueNotSet: LocalizedStringResource {
        LocalizedStringResource("debts.value.notSet", defaultValue: "Not set", locale: L10n.locale, bundle: .main)
    }

    /// Discard changes
    static var dsDiscardGuardDiscard: LocalizedStringResource {
        LocalizedStringResource("ds.discardGuard.discard", defaultValue: "Discard changes", locale: L10n.locale, bundle: .main)
    }

    /// Keep editing
    static var dsDiscardGuardKeepEditing: LocalizedStringResource {
        LocalizedStringResource("ds.discardGuard.keepEditing", defaultValue: "Keep editing", locale: L10n.locale, bundle: .main)
    }

    /// If you leave now, what you entered will be lost.
    static var dsDiscardGuardMessage: LocalizedStringResource {
        LocalizedStringResource("ds.discardGuard.message", defaultValue: "If you leave now, what you entered will be lost.", locale: L10n.locale, bundle: .main)
    }

    /// You have unsaved changes
    static var dsDiscardGuardTitle: LocalizedStringResource {
        LocalizedStringResource("ds.discardGuard.title", defaultValue: "You have unsaved changes", locale: L10n.locale, bundle: .main)
    }

    /// Hide amounts
    static var dsHideAmountsHide: LocalizedStringResource {
        LocalizedStringResource("ds.hideAmounts.hide", defaultValue: "Hide amounts", locale: L10n.locale, bundle: .main)
    }

    /// Show amounts
    static var dsHideAmountsShow: LocalizedStringResource {
        LocalizedStringResource("ds.hideAmounts.show", defaultValue: "Show amounts", locale: L10n.locale, bundle: .main)
    }

    /// Added by AI
    static var dsTransactionRowBadgeAddedByAI: LocalizedStringResource {
        LocalizedStringResource("ds.transactionRow.badge.addedByAI", defaultValue: "Added by AI", locale: L10n.locale, bundle: .main)
    }

    /// From statement
    static var dsTransactionRowBadgeFromStatement: LocalizedStringResource {
        LocalizedStringResource("ds.transactionRow.badge.fromStatement", defaultValue: "From statement", locale: L10n.locale, bundle: .main)
    }

    /// Receipt matched
    static var dsTransactionRowBadgeReceiptMatched: LocalizedStringResource {
        LocalizedStringResource("ds.transactionRow.badge.receiptMatched", defaultValue: "Receipt matched", locale: L10n.locale, bundle: .main)
    }

    /// Recurring
    static var dsTransactionRowBadgeRecurring: LocalizedStringResource {
        LocalizedStringResource("ds.transactionRow.badge.recurring", defaultValue: "Recurring", locale: L10n.locale, bundle: .main)
    }

    /// Cash
    static var dsTransactionRowCashAccount: LocalizedStringResource {
        LocalizedStringResource("ds.transactionRow.cashAccount", defaultValue: "Cash", locale: L10n.locale, bundle: .main)
    }

    /// Transfer · %@
    static func dsTransactionRowTransferWithDate(date: String) -> LocalizedStringResource {
        LocalizedStringResource("ds.transactionRow.transferWithDate", defaultValue: "Transfer · \(date)", locale: L10n.locale, bundle: .main)
    }

    /// Assistant is typing
    static var dsTypingIndicatorAccessibilityLabel: LocalizedStringResource {
        LocalizedStringResource("ds.typingIndicator.accessibilityLabel", defaultValue: "Assistant is typing", locale: L10n.locale, bundle: .main)
    }

    /// New email
    static var emailChangeFieldLabel: LocalizedStringResource {
        LocalizedStringResource("email.change.fieldLabel", defaultValue: "New email", locale: L10n.locale, bundle: .main)
    }

    /// We’ll send a 6-digit code to this address.
    static var emailChangeMessage: LocalizedStringResource {
        LocalizedStringResource("email.change.message", defaultValue: "We’ll send a 6-digit code to this address.", locale: L10n.locale, bundle: .main)
    }

    /// We’ll send a 6-digit code to this address. Notifications and emails will go there. You’ll still sign in with Apple.
    static var emailChangeMessageApple: LocalizedStringResource {
        LocalizedStringResource("email.change.messageApple", defaultValue: "We’ll send a 6-digit code to this address. Notifications and emails will go there. You’ll still sign in with Apple.", locale: L10n.locale, bundle: .main)
    }

    /// We’ll send a 6-digit code to this address. Once you enter it, you’ll sign in with this address.
    static var emailChangeMessageEmail: LocalizedStringResource {
        LocalizedStringResource("email.change.messageEmail", defaultValue: "We’ll send a 6-digit code to this address. Once you enter it, you’ll sign in with this address.", locale: L10n.locale, bundle: .main)
    }

    /// We’ll send a 6-digit code to this address. Notifications and emails will go there. You’ll still sign in with Google.
    static var emailChangeMessageGoogle: LocalizedStringResource {
        LocalizedStringResource("email.change.messageGoogle", defaultValue: "We’ll send a 6-digit code to this address. Notifications and emails will go there. You’ll still sign in with Google.", locale: L10n.locale, bundle: .main)
    }

    /// Your new email
    static var emailChangeTitle: LocalizedStringResource {
        LocalizedStringResource("email.change.title", defaultValue: "Your new email", locale: L10n.locale, bundle: .main)
    }

    /// Email updated
    static var emailChangeUpdatedToast: LocalizedStringResource {
        LocalizedStringResource("email.change.updatedToast", defaultValue: "Email updated", locale: L10n.locale, bundle: .main)
    }

    /// This document is too long for me. I can read up to 10 pages or 30,000 characters.
    static var errorAssistantAttachmentTooLarge: LocalizedStringResource {
        LocalizedStringResource("error.assistant.attachmentTooLarge", defaultValue: "This document is too long for me. I can read up to 10 pages or 30,000 characters.", locale: L10n.locale, bundle: .main)
    }

    /// The assistant is busy right now. Try again in a little while.
    static var errorAssistantBusy: LocalizedStringResource {
        LocalizedStringResource("error.assistant.busy", defaultValue: "The assistant is busy right now. Try again in a little while.", locale: L10n.locale, bundle: .main)
    }

    /// The assistant is still replying in this chat. Try again when it’s done.
    static var errorAssistantConversationBusy: LocalizedStringResource {
        LocalizedStringResource("error.assistant.conversationBusy", defaultValue: "The assistant is still replying in this chat. Try again when it’s done.", locale: L10n.locale, bundle: .main)
    }

    /// The assistant can’t reply right now. Try again in a moment.
    static var errorAssistantFailed: LocalizedStringResource {
        LocalizedStringResource("error.assistant.failed", defaultValue: "The assistant can’t reply right now. Try again in a moment.", locale: L10n.locale, bundle: .main)
    }

    /// Your message is too long. You can write up to 4,000 characters.
    static var errorAssistantMessageTooLong: LocalizedStringResource {
        LocalizedStringResource("error.assistant.messageTooLong", defaultValue: "Your message is too long. You can write up to 4,000 characters.", locale: L10n.locale, bundle: .main)
    }

    /// The reply took too long. Try again.
    static var errorAssistantTimedOut: LocalizedStringResource {
        LocalizedStringResource("error.assistant.timedOut", defaultValue: "The reply took too long. Try again.", locale: L10n.locale, bundle: .main)
    }

    /// The assistant isn’t available right now.
    static var errorAssistantUnavailable: LocalizedStringResource {
        LocalizedStringResource("error.assistant.unavailable", defaultValue: "The assistant isn’t available right now.", locale: L10n.locale, bundle: .main)
    }

    /// Too many incorrect attempts. Request a new code.
    static var errorAuthCodeAttemptsExceeded: LocalizedStringResource {
        LocalizedStringResource("error.auth.codeAttemptsExceeded", defaultValue: "Too many incorrect attempts. Request a new code.", locale: L10n.locale, bundle: .main)
    }

    /// That code is incorrect or has expired. Try again or request a new code.
    static var errorAuthCodeInvalid: LocalizedStringResource {
        LocalizedStringResource("error.auth.codeInvalid", defaultValue: "That code is incorrect or has expired. Try again or request a new code.", locale: L10n.locale, bundle: .main)
    }

    /// Can’t send a code right now. Try again in a moment.
    static var errorAuthCodeUnavailable: LocalizedStringResource {
        LocalizedStringResource("error.auth.codeUnavailable", defaultValue: "Can’t send a code right now. Try again in a moment.", locale: L10n.locale, bundle: .main)
    }

    /// Another yabidi account already uses this email. Enter a different address.
    static var errorAuthEmailTaken: LocalizedStringResource {
        LocalizedStringResource("error.auth.emailTaken", defaultValue: "Another yabidi account already uses this email. Enter a different address.", locale: L10n.locale, bundle: .main)
    }

    /// This email is already on your account.
    static var errorAuthEmailUnchanged: LocalizedStringResource {
        LocalizedStringResource("error.auth.emailUnchanged", defaultValue: "This email is already on your account.", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t verify your identity. Try signing in again.
    static var errorAuthIdentityNotVerified: LocalizedStringResource {
        LocalizedStringResource("error.auth.identityNotVerified", defaultValue: "Couldn’t verify your identity. Try signing in again.", locale: L10n.locale, bundle: .main)
    }

    /// Enter a valid email address, like name@example.com.
    static var errorAuthInvalidEmail: LocalizedStringResource {
        LocalizedStringResource("error.auth.invalidEmail", defaultValue: "Enter a valid email address, like name@example.com.", locale: L10n.locale, bundle: .main)
    }

    /// This sign-in method isn’t available yet.
    static var errorAuthMethodNotConfigured: LocalizedStringResource {
        LocalizedStringResource("error.auth.methodNotConfigured", defaultValue: "This sign-in method isn’t available yet.", locale: L10n.locale, bundle: .main)
    }

    /// Your session has expired. Sign in again to continue.
    static var errorAuthSessionExpired: LocalizedStringResource {
        LocalizedStringResource("error.auth.sessionExpired", defaultValue: "Your session has expired. Sign in again to continue.", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t sign you in. Try again.
    static var errorAuthSignInFailed: LocalizedStringResource {
        LocalizedStringResource("error.auth.signInFailed", defaultValue: "Couldn’t sign you in. Try again.", locale: L10n.locale, bundle: .main)
    }

    /// For your security, you’ve been signed out. Sign in again.
    static var errorAuthSignedOutForSecurity: LocalizedStringResource {
        LocalizedStringResource("error.auth.signedOutForSecurity", defaultValue: "For your security, you’ve been signed out. Sign in again.", locale: L10n.locale, bundle: .main)
    }

    /// Too many attempts. Try again in a little while.
    static var errorAuthTooManyAttempts: LocalizedStringResource {
        LocalizedStringResource("error.auth.tooManyAttempts", defaultValue: "Too many attempts. Try again in a little while.", locale: L10n.locale, bundle: .main)
    }

    /// Too many attempts. Try again in %@.
    static func errorAuthTooManyAttemptsWait(waitTime: String) -> LocalizedStringResource {
        LocalizedStringResource("error.auth.tooManyAttemptsWait", defaultValue: "Too many attempts. Try again in \(waitTime).", locale: L10n.locale, bundle: .main)
    }

    /// No internet connection. Check your connection and try again.
    static var errorNetworkOffline: LocalizedStringResource {
        LocalizedStringResource("error.network.offline", defaultValue: "No internet connection. Check your connection and try again.", locale: L10n.locale, bundle: .main)
    }

    /// The server took too long to respond. Try again.
    static var errorNetworkTimedOut: LocalizedStringResource {
        LocalizedStringResource("error.network.timedOut", defaultValue: "The server took too long to respond. Try again.", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t reach the server. Try again in a moment.
    static var errorNetworkUnreachable: LocalizedStringResource {
        LocalizedStringResource("error.network.unreachable", defaultValue: "Couldn’t reach the server. Try again in a moment.", locale: L10n.locale, bundle: .main)
    }

    /// This photo couldn’t be read. Choose another photo.
    static var errorPhotoUnreadable: LocalizedStringResource {
        LocalizedStringResource("error.photo.unreadable", defaultValue: "This photo couldn’t be read. Choose another photo.", locale: L10n.locale, bundle: .main)
    }

    /// Canceled.
    static var errorRequestCancelled: LocalizedStringResource {
        LocalizedStringResource("error.request.cancelled", defaultValue: "Canceled.", locale: L10n.locale, bundle: .main)
    }

    /// The server sent an unexpected response. Try again in a moment.
    static var errorServerInvalidResponse: LocalizedStringResource {
        LocalizedStringResource("error.server.invalidResponse", defaultValue: "The server sent an unexpected response. Try again in a moment.", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t find that item.
    static var errorServerNotFound: LocalizedStringResource {
        LocalizedStringResource("error.server.notFound", defaultValue: "Couldn’t find that item.", locale: L10n.locale, bundle: .main)
    }

    /// Too many requests. Try again in a little while.
    static var errorServerRateLimited: LocalizedStringResource {
        LocalizedStringResource("error.server.rateLimited", defaultValue: "Too many requests. Try again in a little while.", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t process the request. Update yabidi and try again.
    static var errorServerRequestRejected: LocalizedStringResource {
        LocalizedStringResource("error.server.requestRejected", defaultValue: "Couldn’t process the request. Update yabidi and try again.", locale: L10n.locale, bundle: .main)
    }

    /// The server isn’t responding right now. Try again in a moment.
    static var errorServerUnavailable: LocalizedStringResource {
        LocalizedStringResource("error.server.unavailable", defaultValue: "The server isn’t responding right now. Try again in a moment.", locale: L10n.locale, bundle: .main)
    }

    /// No matching transactions
    static var filterApplyNone: LocalizedStringResource {
        LocalizedStringResource("filter.apply.none", defaultValue: "No matching transactions", locale: L10n.locale, bundle: .main)
    }

    /// Show %lld transactions
    static func filterApplyShow(matchCount: Int) -> LocalizedStringResource {
        LocalizedStringResource("filter.apply.show", defaultValue: "Show \(matchCount) transactions", locale: L10n.locale, bundle: .main)
    }

    /// Earlier
    static var filterDateEarlier: LocalizedStringResource {
        LocalizedStringResource("filter.date.earlier", defaultValue: "Earlier", locale: L10n.locale, bundle: .main)
    }

    /// Choose an earlier month
    static var filterDateEarlierA11y: LocalizedStringResource {
        LocalizedStringResource("filter.date.earlierA11y", defaultValue: "Choose an earlier month", locale: L10n.locale, bundle: .main)
    }

    /// Last month
    static var filterDateLastMonth: LocalizedStringResource {
        LocalizedStringResource("filter.date.lastMonth", defaultValue: "Last month", locale: L10n.locale, bundle: .main)
    }

    /// Only transactions marked “Review”
    static var filterNeedsReviewSubtitle: LocalizedStringResource {
        LocalizedStringResource("filter.needsReview.subtitle", defaultValue: "Only transactions marked “Review”", locale: L10n.locale, bundle: .main)
    }

    /// Needs review
    static var filterNeedsReviewTitle: LocalizedStringResource {
        LocalizedStringResource("filter.needsReview.title", defaultValue: "Needs review", locale: L10n.locale, bundle: .main)
    }

    /// Reset
    static var filterReset: LocalizedStringResource {
        LocalizedStringResource("filter.reset", defaultValue: "Reset", locale: L10n.locale, bundle: .main)
    }

    /// Accounts
    static var filterSectionAccounts: LocalizedStringResource {
        LocalizedStringResource("filter.section.accounts", defaultValue: "Accounts", locale: L10n.locale, bundle: .main)
    }

    /// Categories
    static var filterSectionCategories: LocalizedStringResource {
        LocalizedStringResource("filter.section.categories", defaultValue: "Categories", locale: L10n.locale, bundle: .main)
    }

    /// Categories · %lld
    static func filterSectionCategoriesCount(selectedCount: Int) -> LocalizedStringResource {
        LocalizedStringResource("filter.section.categoriesCount", defaultValue: "Categories · \(selectedCount)", locale: L10n.locale, bundle: .main)
    }

    /// Source
    static var filterSectionSource: LocalizedStringResource {
        LocalizedStringResource("filter.section.source", defaultValue: "Source", locale: L10n.locale, bundle: .main)
    }

    /// AI
    static var filterSourceAi: LocalizedStringResource {
        LocalizedStringResource("filter.source.ai", defaultValue: "AI", locale: L10n.locale, bundle: .main)
    }

    /// Manual
    static var filterSourceManual: LocalizedStringResource {
        LocalizedStringResource("filter.source.manual", defaultValue: "Manual", locale: L10n.locale, bundle: .main)
    }

    /// Receipt
    static var filterSourceReceipt: LocalizedStringResource {
        LocalizedStringResource("filter.source.receipt", defaultValue: "Receipt", locale: L10n.locale, bundle: .main)
    }

    /// Statement
    static var filterSourceStatement: LocalizedStringResource {
        LocalizedStringResource("filter.source.statement", defaultValue: "Statement", locale: L10n.locale, bundle: .main)
    }

    /// Filters
    static var filterTitle: LocalizedStringResource {
        LocalizedStringResource("filter.title", defaultValue: "Filters", locale: L10n.locale, bundle: .main)
    }

    /// Changes aren’t saved in sample data.
    static var financeErrorDemoReadOnly: LocalizedStringResource {
        LocalizedStringResource("finance.error.demoReadOnly", defaultValue: "Changes aren’t saved in sample data.", locale: L10n.locale, bundle: .main)
    }

    /// This feature is part of yabidi Premium.
    static var financeErrorPremiumRequired: LocalizedStringResource {
        LocalizedStringResource("finance.error.premiumRequired", defaultValue: "This feature is part of yabidi Premium.", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t save your change
    static var financeErrorUnavailable: LocalizedStringResource {
        LocalizedStringResource("finance.error.unavailable", defaultValue: "Couldn’t save your change", locale: L10n.locale, bundle: .main)
    }

    /// %1$@%2$@%3$@M
    static func formatChartAxisMillions(sign: String, currencySymbol: String, shortAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("format.chartAxis.millions", defaultValue: "\(sign)\(currencySymbol)\(shortAmount)M", locale: L10n.locale, bundle: .main)
    }

    /// %1$@%2$@%3$@K
    static func formatChartAxisThousands(sign: String, currencySymbol: String, shortAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("format.chartAxis.thousands", defaultValue: "\(sign)\(currencySymbol)\(shortAmount)K", locale: L10n.locale, bundle: .main)
    }

    /// Added %@ to your goal
    static func goalsAddMoneyAddedToast(amount: String) -> LocalizedStringResource {
        LocalizedStringResource("goals.addMoney.addedToast", defaultValue: "Added \(amount) to your goal", locale: L10n.locale, bundle: .main)
    }

    /// Amount to add
    static var goalsAddMoneyAmountAccessibilityLabel: LocalizedStringResource {
        LocalizedStringResource("goals.addMoney.amountAccessibilityLabel", defaultValue: "Amount to add", locale: L10n.locale, bundle: .main)
    }

    /// Add money
    static var goalsAddMoneyButton: LocalizedStringResource {
        LocalizedStringResource("goals.addMoney.button", defaultValue: "Add money", locale: L10n.locale, bundle: .main)
    }

    /// Add money to %@
    static func goalsAddMoneyButtonAccessibilityLabel(goalName: String) -> LocalizedStringResource {
        LocalizedStringResource("goals.addMoney.buttonAccessibilityLabel", defaultValue: "Add money to \(goalName)", locale: L10n.locale, bundle: .main)
    }

    /// Add %@
    static func goalsAddMoneyCta(amount: String) -> LocalizedStringResource {
        LocalizedStringResource("goals.addMoney.cta", defaultValue: "Add \(amount)", locale: L10n.locale, bundle: .main)
    }

    /// %@ left to reach this goal.
    static func goalsAddMoneyHelperRemaining(remainingAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("goals.addMoney.helper.remaining", defaultValue: "\(remainingAmount) left to reach this goal.", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ left to reach this goal. Saving in %2$@.
    static func goalsAddMoneyHelperRemainingWithAccount(remainingAmount: String, accountName: String) -> LocalizedStringResource {
        LocalizedStringResource("goals.addMoney.helper.remainingWithAccount", defaultValue: "\(remainingAmount) left to reach this goal. Saving in \(accountName).", locale: L10n.locale, bundle: .main)
    }

    /// Remaining amount
    static var goalsAddMoneyRemainingChip: LocalizedStringResource {
        LocalizedStringResource("goals.addMoney.remainingChip", defaultValue: "Remaining amount", locale: L10n.locale, bundle: .main)
    }

    /// Add money
    static var goalsAddMoneyTitle: LocalizedStringResource {
        LocalizedStringResource("goals.addMoney.title", defaultValue: "Add money", locale: L10n.locale, bundle: .main)
    }

    /// All your goals are complete
    static var goalsAllCompleted: LocalizedStringResource {
        LocalizedStringResource("goals.allCompleted", defaultValue: "All your goals are complete", locale: L10n.locale, bundle: .main)
    }

    /// Completed in %@
    static func goalsCardCompletedIn(completedMonth: String) -> LocalizedStringResource {
        LocalizedStringResource("goals.card.completedIn", defaultValue: "Completed in \(completedMonth)", locale: L10n.locale, bundle: .main)
    }

    /// Target date passed · %@ to go
    static func goalsCardDatePassedRemaining(remainingAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("goals.card.datePassedRemaining", defaultValue: "Target date passed · \(remainingAmount) to go", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ a month to reach it by %2$@
    static func goalsCardMonthlyNeeded(monthlyAmount: String, targetDate: String) -> LocalizedStringResource {
        LocalizedStringResource("goals.card.monthlyNeeded", defaultValue: "\(monthlyAmount) a month to reach it by \(targetDate)", locale: L10n.locale, bundle: .main)
    }

    /// No target date · %@ to go
    static func goalsCardNoDateRemaining(remainingAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("goals.card.noDateRemaining", defaultValue: "No target date · \(remainingAmount) to go", locale: L10n.locale, bundle: .main)
    }

    /// Nothing added this month yet
    static var goalsCardNothingAddedThisMonth: LocalizedStringResource {
        LocalizedStringResource("goals.card.nothingAddedThisMonth", defaultValue: "Nothing added this month yet", locale: L10n.locale, bundle: .main)
    }

    /// %@ to go
    static func goalsCardRemaining(remainingAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("goals.card.remaining", defaultValue: "\(remainingAmount) to go", locale: L10n.locale, bundle: .main)
    }

    /// Completed
    static var goalsCompleted: LocalizedStringResource {
        LocalizedStringResource("goals.completed", defaultValue: "Completed", locale: L10n.locale, bundle: .main)
    }

    /// Create a goal
    static var goalsEmptyAction: LocalizedStringResource {
        LocalizedStringResource("goals.empty.action", defaultValue: "Create a goal", locale: L10n.locale, bundle: .main)
    }

    /// A vacation, an emergency fund, a new phone… Set a goal and I’ll work out how much to set aside each month.
    static var goalsEmptyMessage: LocalizedStringResource {
        LocalizedStringResource("goals.empty.message", defaultValue: "A vacation, an emergency fund, a new phone… Set a goal and I’ll work out how much to set aside each month.", locale: L10n.locale, bundle: .main)
    }

    /// No goals yet
    static var goalsEmptyTitle: LocalizedStringResource {
        LocalizedStringResource("goals.empty.title", defaultValue: "No goals yet", locale: L10n.locale, bundle: .main)
    }

    /// Add date
    static var goalsNewAddDate: LocalizedStringResource {
        LocalizedStringResource("goals.new.addDate", defaultValue: "Add date", locale: L10n.locale, bundle: .main)
    }

    /// Goal amount
    static var goalsNewAmountLabel: LocalizedStringResource {
        LocalizedStringResource("goals.new.amountLabel", defaultValue: "Goal amount", locale: L10n.locale, bundle: .main)
    }

    /// Create goal
    static var goalsNewCreateButton: LocalizedStringResource {
        LocalizedStringResource("goals.new.createButton", defaultValue: "Create goal", locale: L10n.locale, bundle: .main)
    }

    /// Goal created
    static var goalsNewCreatedToast: LocalizedStringResource {
        LocalizedStringResource("goals.new.createdToast", defaultValue: "Goal created", locale: L10n.locale, bundle: .main)
    }

    /// Calculating the monthly amount. %@
    static func goalsNewHintCalculating(netSentence: String) -> LocalizedStringResource {
        LocalizedStringResource("goals.new.hint.calculating", defaultValue: "Calculating the monthly amount. \(netSentence)", locale: L10n.locale, bundle: .main)
    }

    /// Enter an amount and a date, and I’ll work out how much to set aside each month. %@
    static func goalsNewHintEnterAmountAndDate(netSentence: String) -> LocalizedStringResource {
        LocalizedStringResource("goals.new.hint.enterAmountAndDate", defaultValue: "Enter an amount and a date, and I’ll work out how much to set aside each month. \(netSentence)", locale: L10n.locale, bundle: .main)
    }

    /// You have %@ left over this month.
    static func goalsNewHintNetSurplus(netSurplus: String) -> LocalizedStringResource {
        LocalizedStringResource("goals.new.hint.netSurplus", defaultValue: "You have \(netSurplus) left over this month.", locale: L10n.locale, bundle: .main)
    }

    /// Nothing left over this month so far.
    static var goalsNewHintNoSurplus: LocalizedStringResource {
        LocalizedStringResource("goals.new.hint.noSurplus", defaultValue: "Nothing left over this month so far.", locale: L10n.locale, bundle: .main)
    }

    /// Pick a date and I’ll work out the monthly amount. %@
    static func goalsNewHintPickDate(netSentence: String) -> LocalizedStringResource {
        LocalizedStringResource("goals.new.hint.pickDate", defaultValue: "Pick a date and I’ll work out the monthly amount. \(netSentence)", locale: L10n.locale, bundle: .main)
    }

    /// You’ll see the monthly amount once you create the goal. %@
    static func goalsNewHintPreviewFailed(netSentence: String) -> LocalizedStringResource {
        LocalizedStringResource("goals.new.hint.previewFailed", defaultValue: "You’ll see the monthly amount once you create the goal. \(netSentence)", locale: L10n.locale, bundle: .main)
    }

    /// %1$lld months · about %2$@ a month. %3$@
    static func goalsNewHintProjection(months: Int, monthlyAmount: String, netSentence: String) -> LocalizedStringResource {
        LocalizedStringResource("goals.new.hint.projection", defaultValue: "\(months) months · about \(monthlyAmount) a month. \(netSentence)", locale: L10n.locale, bundle: .main)
    }

    /// Car
    static var goalsNewIconCar: LocalizedStringResource {
        LocalizedStringResource("goals.new.icon.car", defaultValue: "Car", locale: L10n.locale, bundle: .main)
    }

    /// Education
    static var goalsNewIconEducation: LocalizedStringResource {
        LocalizedStringResource("goals.new.icon.education", defaultValue: "Education", locale: L10n.locale, bundle: .main)
    }

    /// Emergency
    static var goalsNewIconEmergency: LocalizedStringResource {
        LocalizedStringResource("goals.new.icon.emergency", defaultValue: "Emergency", locale: L10n.locale, bundle: .main)
    }

    /// Goal
    static var goalsNewIconGoal: LocalizedStringResource {
        LocalizedStringResource("goals.new.icon.goal", defaultValue: "Goal", locale: L10n.locale, bundle: .main)
    }

    /// Home
    static var goalsNewIconHome: LocalizedStringResource {
        LocalizedStringResource("goals.new.icon.home", defaultValue: "Home", locale: L10n.locale, bundle: .main)
    }

    /// Phone
    static var goalsNewIconPhone: LocalizedStringResource {
        LocalizedStringResource("goals.new.icon.phone", defaultValue: "Phone", locale: L10n.locale, bundle: .main)
    }

    /// Travel
    static var goalsNewIconTravel: LocalizedStringResource {
        LocalizedStringResource("goals.new.icon.travel", defaultValue: "Travel", locale: L10n.locale, bundle: .main)
    }

    /// Icon
    static var goalsNewIconLabel: LocalizedStringResource {
        LocalizedStringResource("goals.new.iconLabel", defaultValue: "Icon", locale: L10n.locale, bundle: .main)
    }

    /// Goal name
    static var goalsNewNameLabel: LocalizedStringResource {
        LocalizedStringResource("goals.new.nameLabel", defaultValue: "Goal name", locale: L10n.locale, bundle: .main)
    }

    /// E.g., down payment on a house
    static var goalsNewNamePlaceholder: LocalizedStringResource {
        LocalizedStringResource("goals.new.namePlaceholder", defaultValue: "E.g., down payment on a house", locale: L10n.locale, bundle: .main)
    }

    /// No account
    static var goalsNewNoAccountOption: LocalizedStringResource {
        LocalizedStringResource("goals.new.noAccountOption", defaultValue: "No account", locale: L10n.locale, bundle: .main)
    }

    /// None
    static var goalsNewNoAccountValue: LocalizedStringResource {
        LocalizedStringResource("goals.new.noAccountValue", defaultValue: "None", locale: L10n.locale, bundle: .main)
    }

    /// Remind me every month
    static var goalsNewRemindMonthly: LocalizedStringResource {
        LocalizedStringResource("goals.new.remindMonthly", defaultValue: "Remind me every month", locale: L10n.locale, bundle: .main)
    }

    /// Remove date
    static var goalsNewRemoveDateAccessibilityLabel: LocalizedStringResource {
        LocalizedStringResource("goals.new.removeDateAccessibilityLabel", defaultValue: "Remove date", locale: L10n.locale, bundle: .main)
    }

    /// Save in
    static var goalsNewSaveIn: LocalizedStringResource {
        LocalizedStringResource("goals.new.saveIn", defaultValue: "Save in", locale: L10n.locale, bundle: .main)
    }

    /// Target date
    static var goalsNewTargetDate: LocalizedStringResource {
        LocalizedStringResource("goals.new.targetDate", defaultValue: "Target date", locale: L10n.locale, bundle: .main)
    }

    /// New goal
    static var goalsNewTitle: LocalizedStringResource {
        LocalizedStringResource("goals.new.title", defaultValue: "New goal", locale: L10n.locale, bundle: .main)
    }

    /// New goal
    static var goalsNewGoalAction: LocalizedStringResource {
        LocalizedStringResource("goals.newGoal.action", defaultValue: "New goal", locale: L10n.locale, bundle: .main)
    }

    /// The free plan includes 1 active goal. Add more with Premium.
    static var goalsLimitNote: LocalizedStringResource {
        LocalizedStringResource("goals.limitNote", defaultValue: "The free plan includes 1 active goal. Add more with Premium.", locale: L10n.locale, bundle: .main)
    }

    /// This goal may have been deleted.
    static var goalsNotFoundMessage: LocalizedStringResource {
        LocalizedStringResource("goals.notFound.message", defaultValue: "This goal may have been deleted.", locale: L10n.locale, bundle: .main)
    }

    /// Goal not found
    static var goalsNotFoundTitle: LocalizedStringResource {
        LocalizedStringResource("goals.notFound.title", defaultValue: "Goal not found", locale: L10n.locale, bundle: .main)
    }

    /// %@ this month
    static func goalsSavedThisMonth(amountThisMonth: String) -> LocalizedStringResource {
        LocalizedStringResource("goals.savedThisMonth", defaultValue: "\(amountThisMonth) this month", locale: L10n.locale, bundle: .main)
    }

    /// No money added this month yet
    static var goalsTotalCardNothingAddedThisMonth: LocalizedStringResource {
        LocalizedStringResource("goals.totalCard.nothingAddedThisMonth", defaultValue: "No money added this month yet", locale: L10n.locale, bundle: .main)
    }

    /// Total saved
    static var goalsTotalSaved: LocalizedStringResource {
        LocalizedStringResource("goals.totalSaved", defaultValue: "Total saved", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ · %2$@ left
    static func homeAlertNearLimitSubtitle(spentOfLimit: String, remaining: String) -> LocalizedStringResource {
        LocalizedStringResource("home.alert.nearLimit.subtitle", defaultValue: "\(spentOfLimit) · \(remaining) left", locale: L10n.locale, bundle: .main)
    }

    /// You’ve used %1$@ of your %2$@ budget
    static func homeAlertNearLimitTitle(percentUsed: String, categoryName: String) -> LocalizedStringResource {
        LocalizedStringResource("home.alert.nearLimit.title", defaultValue: "You’ve used \(percentUsed) of your \(categoryName) budget", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ · %2$@ is also at %3$@
    static func homeAlertOverBudgetSubtitleWithWarning(spentOfLimit: String, otherCategoryName: String, percentUsed: String) -> LocalizedStringResource {
        LocalizedStringResource("home.alert.overBudget.subtitleWithWarning", defaultValue: "\(spentOfLimit) · \(otherCategoryName) is also at \(percentUsed)", locale: L10n.locale, bundle: .main)
    }

    /// %@ is over budget
    static func homeAlertOverBudgetTitle(categoryName: String) -> LocalizedStringResource {
        LocalizedStringResource("home.alert.overBudget.title", defaultValue: "\(categoryName) is over budget", locale: L10n.locale, bundle: .main)
    }

    /// Ask the assistant
    static var homeAskAssistant: LocalizedStringResource {
        LocalizedStringResource("home.askAssistant", defaultValue: "Ask the assistant", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ over · %2$lld days to go
    static func homeBudgetOverFootnote(overAmount: String, daysLeft: Int) -> LocalizedStringResource {
        LocalizedStringResource("home.budget.overFootnote", defaultValue: "\(overAmount) over · \(daysLeft) days to go", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ left · %2$lld days to go
    static func homeBudgetRemainingFootnote(remaining: String, daysLeft: Int) -> LocalizedStringResource {
        LocalizedStringResource("home.budget.remainingFootnote", defaultValue: "\(remaining) left · \(daysLeft) days to go", locale: L10n.locale, bundle: .main)
    }

    /// %@ budget
    static func homeBudgetTitle(monthName: String) -> LocalizedStringResource {
        LocalizedStringResource("home.budget.title", defaultValue: "\(monthName) budget", locale: L10n.locale, bundle: .main)
    }

    /// Add account
    static var homeEmptyAddAccount: LocalizedStringResource {
        LocalizedStringResource("home.empty.addAccount", defaultValue: "Add account", locale: L10n.locale, bundle: .main)
    }

    /// Add an account to see your net worth, budget, and upcoming payments.
    static var homeEmptyMessage: LocalizedStringResource {
        LocalizedStringResource("home.empty.message", defaultValue: "Add an account to see your net worth, budget, and upcoming payments.", locale: L10n.locale, bundle: .main)
    }

    /// Add an account or upload a statement to see your net worth, budget, and upcoming payments.
    static var homeEmptyMessageWithDocuments: LocalizedStringResource {
        LocalizedStringResource("home.empty.messageWithDocuments", defaultValue: "Add an account or upload a statement to see your net worth, budget, and upcoming payments.", locale: L10n.locale, bundle: .main)
    }

    /// Your summary will show up here
    static var homeEmptyTitle: LocalizedStringResource {
        LocalizedStringResource("home.empty.title", defaultValue: "Your summary will show up here", locale: L10n.locale, bundle: .main)
    }

    /// Upload statement
    static var homeEmptyUploadStatement: LocalizedStringResource {
        LocalizedStringResource("home.empty.uploadStatement", defaultValue: "Upload statement", locale: L10n.locale, bundle: .main)
    }

    /// Opens your budget
    static var homeHintOpensBudget: LocalizedStringResource {
        LocalizedStringResource("home.hint.opensBudget", defaultValue: "Opens your budget", locale: L10n.locale, bundle: .main)
    }

    /// Assistant
    static var homeInsightBadge: LocalizedStringResource {
        LocalizedStringResource("home.insight.badge", defaultValue: "Assistant", locale: L10n.locale, bundle: .main)
    }

    /// You spent %1$@ on groceries in %2$@, %3$@ less than in %4$@.
    static func homeInsightGroceriesDownBody(amount: String, monthName: String, percentChange: String, previousMonthName: String) -> LocalizedStringResource {
        LocalizedStringResource("home.insight.groceriesDown.body", defaultValue: "You spent \(amount) on groceries in \(monthName), \(percentChange) less than in \(previousMonthName).", locale: L10n.locale, bundle: .main)
    }

    /// Grocery spending is down
    static var homeInsightGroceriesDownTitle: LocalizedStringResource {
        LocalizedStringResource("home.insight.groceriesDown.title", defaultValue: "Grocery spending is down", locale: L10n.locale, bundle: .main)
    }

    /// You spent %1$@ on groceries in %2$@, the same as in %3$@.
    static func homeInsightGroceriesSameBody(amount: String, monthName: String, previousMonthName: String) -> LocalizedStringResource {
        LocalizedStringResource("home.insight.groceriesSame.body", defaultValue: "You spent \(amount) on groceries in \(monthName), the same as in \(previousMonthName).", locale: L10n.locale, bundle: .main)
    }

    /// Grocery spending held steady
    static var homeInsightGroceriesSameTitle: LocalizedStringResource {
        LocalizedStringResource("home.insight.groceriesSame.title", defaultValue: "Grocery spending held steady", locale: L10n.locale, bundle: .main)
    }

    /// You spent %1$@ on groceries in %2$@, %3$@ more than in %4$@.
    static func homeInsightGroceriesUpBody(amount: String, monthName: String, percentChange: String, previousMonthName: String) -> LocalizedStringResource {
        LocalizedStringResource("home.insight.groceriesUp.body", defaultValue: "You spent \(amount) on groceries in \(monthName), \(percentChange) more than in \(previousMonthName).", locale: L10n.locale, bundle: .main)
    }

    /// Grocery spending is up
    static var homeInsightGroceriesUpTitle: LocalizedStringResource {
        LocalizedStringResource("home.insight.groceriesUp.title", defaultValue: "Grocery spending is up", locale: L10n.locale, bundle: .main)
    }

    /// Spending is down %@ from last month.
    static func homeMonthExpenseDown(percentChange: String) -> LocalizedStringResource {
        LocalizedStringResource("home.month.expenseDown", defaultValue: "Spending is down \(percentChange) from last month.", locale: L10n.locale, bundle: .main)
    }

    /// Spending is about the same as last month.
    static var homeMonthExpenseSame: LocalizedStringResource {
        LocalizedStringResource("home.month.expenseSame", defaultValue: "Spending is about the same as last month.", locale: L10n.locale, bundle: .main)
    }

    /// Spending is up %@ from last month.
    static func homeMonthExpenseUp(percentChange: String) -> LocalizedStringResource {
        LocalizedStringResource("home.month.expenseUp", defaultValue: "Spending is up \(percentChange) from last month.", locale: L10n.locale, bundle: .main)
    }

    /// Opens the monthly report
    static var homeMonthHint: LocalizedStringResource {
        LocalizedStringResource("home.month.hint", defaultValue: "Opens the monthly report", locale: L10n.locale, bundle: .main)
    }

    /// Syncing…
    static var homeNavSubtitleSyncing: LocalizedStringResource {
        LocalizedStringResource("home.navSubtitle.syncing", defaultValue: "Syncing…", locale: L10n.locale, bundle: .main)
    }

    /// Summary
    static var homeNavTitle: LocalizedStringResource {
        LocalizedStringResource("home.navTitle", defaultValue: "Summary", locale: L10n.locale, bundle: .main)
    }

    /// Assets
    static var homeNetWorthAssets: LocalizedStringResource {
        LocalizedStringResource("home.netWorth.assets", defaultValue: "Assets", locale: L10n.locale, bundle: .main)
    }

    /// %@ this month
    static func homeNetWorthChangeThisMonth(change: String) -> LocalizedStringResource {
        LocalizedStringResource("home.netWorth.changeThisMonth", defaultValue: "\(change) this month", locale: L10n.locale, bundle: .main)
    }

    /// Debts
    static var homeNetWorthDebts: LocalizedStringResource {
        LocalizedStringResource("home.netWorth.debts", defaultValue: "Debts", locale: L10n.locale, bundle: .main)
    }

    /// Opens your accounts
    static var homeNetWorthHint: LocalizedStringResource {
        LocalizedStringResource("home.netWorth.hint", defaultValue: "Opens your accounts", locale: L10n.locale, bundle: .main)
    }

    /// Net worth
    static var homeNetWorthTitle: LocalizedStringResource {
        LocalizedStringResource("home.netWorth.title", defaultValue: "Net worth", locale: L10n.locale, bundle: .main)
    }

    /// No transactions yet today.
    static var homeTodayEmpty: LocalizedStringResource {
        LocalizedStringResource("home.today.empty", defaultValue: "No transactions yet today.", locale: L10n.locale, bundle: .main)
    }

    /// Add transaction
    static var homeToolbarAddTransactionA11y: LocalizedStringResource {
        LocalizedStringResource("home.toolbar.addTransactionA11y", defaultValue: "Add transaction", locale: L10n.locale, bundle: .main)
    }

    /// Notifications, %lld new
    static func homeToolbarNotificationsUnreadA11y(unreadCount: Int) -> LocalizedStringResource {
        LocalizedStringResource("home.toolbar.notificationsUnreadA11y", defaultValue: "Notifications, \(unreadCount) new", locale: L10n.locale, bundle: .main)
    }

    /// Profile and settings
    static var homeToolbarProfileA11y: LocalizedStringResource {
        LocalizedStringResource("home.toolbar.profileA11y", defaultValue: "Profile and settings", locale: L10n.locale, bundle: .main)
    }

    /// Upcoming
    static var homeUpcomingHeader: LocalizedStringResource {
        LocalizedStringResource("home.upcoming.header", defaultValue: "Upcoming", locale: L10n.locale, bundle: .main)
    }

    /// Payoff plan · in %lld days
    static func homeUpcomingInPlanDays(daysLeft: Int) -> LocalizedStringResource {
        LocalizedStringResource("home.upcoming.inPlanDays", defaultValue: "Payoff plan · in \(daysLeft) days", locale: L10n.locale, bundle: .main)
    }

    /// Payoff plan · today
    static var homeUpcomingInPlanToday: LocalizedStringResource {
        LocalizedStringResource("home.upcoming.inPlanToday", defaultValue: "Payoff plan · today", locale: L10n.locale, bundle: .main)
    }

    /// Payoff plan · tomorrow
    static var homeUpcomingInPlanTomorrow: LocalizedStringResource {
        LocalizedStringResource("home.upcoming.inPlanTomorrow", defaultValue: "Payoff plan · tomorrow", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ · in %2$lld days
    static func homeUpcomingInstitutionDays(institution: String, daysLeft: Int) -> LocalizedStringResource {
        LocalizedStringResource("home.upcoming.institutionDays", defaultValue: "\(institution) · in \(daysLeft) days", locale: L10n.locale, bundle: .main)
    }

    /// %@ · today
    static func homeUpcomingInstitutionToday(institution: String) -> LocalizedStringResource {
        LocalizedStringResource("home.upcoming.institutionToday", defaultValue: "\(institution) · today", locale: L10n.locale, bundle: .main)
    }

    /// %@ · tomorrow
    static func homeUpcomingInstitutionTomorrow(institution: String) -> LocalizedStringResource {
        LocalizedStringResource("home.upcoming.institutionTomorrow", defaultValue: "\(institution) · tomorrow", locale: L10n.locale, bundle: .main)
    }

    /// See all
    static var homeUpcomingSeeAll: LocalizedStringResource {
        LocalizedStringResource("home.upcoming.seeAll", defaultValue: "See all", locale: L10n.locale, bundle: .main)
    }

    /// Amount
    static var intentAddExpenseAmountParam: LocalizedStringResource {
        LocalizedStringResource("intent.addExpense.amountParam", defaultValue: "Amount", locale: L10n.locale, bundle: .main)
    }

    /// Adds an expense to yabidi and asks you to confirm before saving.
    static var intentAddExpenseDescription: LocalizedStringResource {
        LocalizedStringResource("intent.addExpense.description", defaultValue: "Adds an expense to yabidi and asks you to confirm before saving.", locale: L10n.locale, bundle: .main)
    }

    /// Expense
    static var intentAddExpenseDescriptionDefault: LocalizedStringResource {
        LocalizedStringResource("intent.addExpense.descriptionDefault", defaultValue: "Expense", locale: L10n.locale, bundle: .main)
    }

    /// Description
    static var intentAddExpenseDescriptionParam: LocalizedStringResource {
        LocalizedStringResource("intent.addExpense.descriptionParam", defaultValue: "Description", locale: L10n.locale, bundle: .main)
    }

    /// Add expense
    static var intentAddExpenseTitle: LocalizedStringResource {
        LocalizedStringResource("intent.addExpense.title", defaultValue: "Add expense", locale: L10n.locale, bundle: .main)
    }

    /// Category budgets, savings goals, and your monthly cash flow, all at a glance.
    static var launchIntroBudgetBody: LocalizedStringResource {
        LocalizedStringResource("launch.intro.budget.body", defaultValue: "Category budgets, savings goals, and your monthly cash flow, all at a glance.", locale: L10n.locale, bundle: .main)
    }

    /// Emergency fund
    static var launchIntroBudgetSampleGoal: LocalizedStringResource {
        LocalizedStringResource("launch.intro.budget.sampleGoal", defaultValue: "Emergency fund", locale: L10n.locale, bundle: .main)
    }

    /// September budget
    static var launchIntroBudgetSampleName: LocalizedStringResource {
        LocalizedStringResource("launch.intro.budget.sampleName", defaultValue: "September budget", locale: L10n.locale, bundle: .main)
    }

    /// 42%
    static var launchIntroBudgetSamplePercent: LocalizedStringResource {
        LocalizedStringResource("launch.intro.budget.samplePercent", defaultValue: "42%", locale: L10n.locale, bundle: .main)
    }

    /// Your budget and goals in one place
    static var launchIntroBudgetTitle: LocalizedStringResource {
        LocalizedStringResource("launch.intro.budget.title", defaultValue: "Your budget and goals in one place", locale: L10n.locale, bundle: .main)
    }

    /// Type or say what you spent. The assistant fills in the amount, category, and account.
    static var launchIntroChatBody: LocalizedStringResource {
        LocalizedStringResource("launch.intro.chat.body", defaultValue: "Type or say what you spent. The assistant fills in the amount, category, and account.", locale: L10n.locale, bundle: .main)
    }

    /// 5
    static var launchIntroChatSampleAmount: LocalizedStringResource {
        LocalizedStringResource("launch.intro.chat.sampleAmount", defaultValue: "5", locale: L10n.locale, bundle: .main)
    }

    /// Add coffee $5
    static var launchIntroChatSampleMessage: LocalizedStringResource {
        LocalizedStringResource("launch.intro.chat.sampleMessage", defaultValue: "Add coffee $5", locale: L10n.locale, bundle: .main)
    }

    /// Coffee
    static var launchIntroChatSampleTitle: LocalizedStringResource {
        LocalizedStringResource("launch.intro.chat.sampleTitle", defaultValue: "Coffee", locale: L10n.locale, bundle: .main)
    }

    /// Just tell yabidi what you spent
    static var launchIntroChatTitle: LocalizedStringResource {
        LocalizedStringResource("launch.intro.chat.title", defaultValue: "Just tell yabidi what you spent", locale: L10n.locale, bundle: .main)
    }

    /// See when each debt could be paid off. Clear numbers, not advice.
    static var launchIntroDebtBody: LocalizedStringResource {
        LocalizedStringResource("launch.intro.debt.body", defaultValue: "See when each debt could be paid off. Clear numbers, not advice.", locale: L10n.locale, bundle: .main)
    }

    /// Card 1
    static var launchIntroDebtSampleCard1: LocalizedStringResource {
        LocalizedStringResource("launch.intro.debt.sampleCard1", defaultValue: "Card 1", locale: L10n.locale, bundle: .main)
    }

    /// Card 2
    static var launchIntroDebtSampleCard2: LocalizedStringResource {
        LocalizedStringResource("launch.intro.debt.sampleCard2", defaultValue: "Card 2", locale: L10n.locale, bundle: .main)
    }

    /// Debt-free date: May 2027
    static var launchIntroDebtSampleDebtFree: LocalizedStringResource {
        LocalizedStringResource("launch.intro.debt.sampleDebtFree", defaultValue: "Debt-free date: May 2027", locale: L10n.locale, bundle: .main)
    }

    /// Loan
    static var launchIntroDebtSampleLoan: LocalizedStringResource {
        LocalizedStringResource("launch.intro.debt.sampleLoan", defaultValue: "Loan", locale: L10n.locale, bundle: .main)
    }

    /// Track your debt payoff step by step
    static var launchIntroDebtTitle: LocalizedStringResource {
        LocalizedStringResource("launch.intro.debt.title", defaultValue: "Track your debt payoff step by step", locale: L10n.locale, bundle: .main)
    }

    /// By continuing, you agree to the [Terms](https://yabidi.com/terms) and acknowledge the [Privacy Policy](https://yabidi.com/privacy).
    static var launchLegalAgreement: LocalizedStringResource {
        LocalizedStringResource("launch.legal.agreement", defaultValue: "By continuing, you agree to the [Terms](https://yabidi.com/terms) and acknowledge the [Privacy Policy](https://yabidi.com/privacy).", locale: L10n.locale, bundle: .main)
    }

    /// Loading your data
    static var launchLoadingAccessibilityLabel: LocalizedStringResource {
        LocalizedStringResource("launch.loading.accessibilityLabel", defaultValue: "Loading your data", locale: L10n.locale, bundle: .main)
    }

    /// Continue with Apple
    static var launchSignInApple: LocalizedStringResource {
        LocalizedStringResource("launch.signIn.apple", defaultValue: "Continue with Apple", locale: L10n.locale, bundle: .main)
    }

    /// Continue with email
    static var launchSignInEmail: LocalizedStringResource {
        LocalizedStringResource("launch.signIn.email", defaultValue: "Continue with email", locale: L10n.locale, bundle: .main)
    }

    /// Continue with Google
    static var launchSignInGoogle: LocalizedStringResource {
        LocalizedStringResource("launch.signIn.google", defaultValue: "Continue with Google", locale: L10n.locale, bundle: .main)
    }

    /// Signing in
    static var launchSignInInProgress: LocalizedStringResource {
        LocalizedStringResource("launch.signIn.inProgress", defaultValue: "Signing in", locale: L10n.locale, bundle: .main)
    }

    /// Unlock yabidi
    static var lockAuthReason: LocalizedStringResource {
        LocalizedStringResource("lock.authReason", defaultValue: "Unlock yabidi", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t unlock with Face ID. You can use your passcode instead.
    static var lockFaceIDFailed: LocalizedStringResource {
        LocalizedStringResource("lock.faceIDFailed", defaultValue: "Couldn’t unlock with Face ID. You can use your passcode instead.", locale: L10n.locale, bundle: .main)
    }

    /// Your amounts are hidden. Use Face ID to unlock.
    static var lockMessage: LocalizedStringResource {
        LocalizedStringResource("lock.message", defaultValue: "Your amounts are hidden. Use Face ID to unlock.", locale: L10n.locale, bundle: .main)
    }

    /// yabidi is locked
    static var lockTitle: LocalizedStringResource {
        LocalizedStringResource("lock.title", defaultValue: "yabidi is locked", locale: L10n.locale, bundle: .main)
    }

    /// Unlock with Face ID
    static var lockUnlockWithFaceID: LocalizedStringResource {
        LocalizedStringResource("lock.unlockWithFaceID", defaultValue: "Unlock with Face ID", locale: L10n.locale, bundle: .main)
    }

    /// Use passcode
    static var lockUnlockWithPasscode: LocalizedStringResource {
        LocalizedStringResource("lock.unlockWithPasscode", defaultValue: "Use passcode", locale: L10n.locale, bundle: .main)
    }

    /// Bank accounts
    static var modelAccountGroupBank: LocalizedStringResource {
        LocalizedStringResource("model.accountGroup.bank", defaultValue: "Bank accounts", locale: L10n.locale, bundle: .main)
    }

    /// Cards & loans
    static var modelAccountGroupCardsAndLoans: LocalizedStringResource {
        LocalizedStringResource("model.accountGroup.cardsAndLoans", defaultValue: "Cards & loans", locale: L10n.locale, bundle: .main)
    }

    /// Cash
    static var modelAccountGroupCash: LocalizedStringResource {
        LocalizedStringResource("model.accountGroup.cash", defaultValue: "Cash", locale: L10n.locale, bundle: .main)
    }

    /// Investments
    static var modelAccountGroupInvestment: LocalizedStringResource {
        LocalizedStringResource("model.accountGroup.investment", defaultValue: "Investments", locale: L10n.locale, bundle: .main)
    }

    /// People
    static var modelAccountGroupPerson: LocalizedStringResource {
        LocalizedStringResource("model.accountGroup.person", defaultValue: "People", locale: L10n.locale, bundle: .main)
    }

    /// Bank account
    static var modelAccountKindBank: LocalizedStringResource {
        LocalizedStringResource("model.accountKind.bank", defaultValue: "Bank account", locale: L10n.locale, bundle: .main)
    }

    /// Cash
    static var modelAccountKindCash: LocalizedStringResource {
        LocalizedStringResource("model.accountKind.cash", defaultValue: "Cash", locale: L10n.locale, bundle: .main)
    }

    /// Credit card
    static var modelAccountKindCreditCard: LocalizedStringResource {
        LocalizedStringResource("model.accountKind.creditCard", defaultValue: "Credit card", locale: L10n.locale, bundle: .main)
    }

    /// Investment
    static var modelAccountKindInvestment: LocalizedStringResource {
        LocalizedStringResource("model.accountKind.investment", defaultValue: "Investment", locale: L10n.locale, bundle: .main)
    }

    /// Loan
    static var modelAccountKindLoan: LocalizedStringResource {
        LocalizedStringResource("model.accountKind.loan", defaultValue: "Loan", locale: L10n.locale, bundle: .main)
    }

    /// Person
    static var modelAccountKindPerson: LocalizedStringResource {
        LocalizedStringResource("model.accountKind.person", defaultValue: "Person", locale: L10n.locale, bundle: .main)
    }

    /// Bills & utilities
    static var modelCategoryBills: LocalizedStringResource {
        LocalizedStringResource("model.category.bills", defaultValue: "Bills & utilities", locale: L10n.locale, bundle: .main)
    }

    /// Education
    static var modelCategoryEducation: LocalizedStringResource {
        LocalizedStringResource("model.category.education", defaultValue: "Education", locale: L10n.locale, bundle: .main)
    }

    /// Entertainment
    static var modelCategoryEntertainment: LocalizedStringResource {
        LocalizedStringResource("model.category.entertainment", defaultValue: "Entertainment", locale: L10n.locale, bundle: .main)
    }

    /// Food & dining
    static var modelCategoryFood: LocalizedStringResource {
        LocalizedStringResource("model.category.food", defaultValue: "Food & dining", locale: L10n.locale, bundle: .main)
    }

    /// Health
    static var modelCategoryHealth: LocalizedStringResource {
        LocalizedStringResource("model.category.health", defaultValue: "Health", locale: L10n.locale, bundle: .main)
    }

    /// Housing
    static var modelCategoryHome: LocalizedStringResource {
        LocalizedStringResource("model.category.home", defaultValue: "Housing", locale: L10n.locale, bundle: .main)
    }

    /// Groceries
    static var modelCategoryMarket: LocalizedStringResource {
        LocalizedStringResource("model.category.market", defaultValue: "Groceries", locale: L10n.locale, bundle: .main)
    }

    /// Other
    static var modelCategoryOther: LocalizedStringResource {
        LocalizedStringResource("model.category.other", defaultValue: "Other", locale: L10n.locale, bundle: .main)
    }

    /// Shopping
    static var modelCategoryShopping: LocalizedStringResource {
        LocalizedStringResource("model.category.shopping", defaultValue: "Shopping", locale: L10n.locale, bundle: .main)
    }

    /// Transportation
    static var modelCategoryTransport: LocalizedStringResource {
        LocalizedStringResource("model.category.transport", defaultValue: "Transportation", locale: L10n.locale, bundle: .main)
    }

    /// Every 2 weeks
    static var modelFrequencyBiweekly: LocalizedStringResource {
        LocalizedStringResource("model.frequency.biweekly", defaultValue: "Every 2 weeks", locale: L10n.locale, bundle: .main)
    }

    /// Monthly
    static var modelFrequencyMonthly: LocalizedStringResource {
        LocalizedStringResource("model.frequency.monthly", defaultValue: "Monthly", locale: L10n.locale, bundle: .main)
    }

    /// Twice a month
    static var modelFrequencySemimonthly: LocalizedStringResource {
        LocalizedStringResource("model.frequency.semimonthly", defaultValue: "Twice a month", locale: L10n.locale, bundle: .main)
    }

    /// Weekly
    static var modelFrequencyWeekly: LocalizedStringResource {
        LocalizedStringResource("model.frequency.weekly", defaultValue: "Weekly", locale: L10n.locale, bundle: .main)
    }

    /// Yearly
    static var modelFrequencyYearly: LocalizedStringResource {
        LocalizedStringResource("model.frequency.yearly", defaultValue: "Yearly", locale: L10n.locale, bundle: .main)
    }

    /// Avalanche
    static var modelPayoffAvalanche: LocalizedStringResource {
        LocalizedStringResource("model.payoff.avalanche", defaultValue: "Avalanche", locale: L10n.locale, bundle: .main)
    }

    /// Snowball
    static var modelPayoffSnowball: LocalizedStringResource {
        LocalizedStringResource("model.payoff.snowball", defaultValue: "Snowball", locale: L10n.locale, bundle: .main)
    }

    /// Extra payments go to the highest-interest debt first. You pay the least interest overall.
    static var modelPayoffExplanationAvalanche: LocalizedStringResource {
        LocalizedStringResource("model.payoffExplanation.avalanche", defaultValue: "Extra payments go to the highest-interest debt first. You pay the least interest overall.", locale: L10n.locale, bundle: .main)
    }

    /// Extra payments go to the smallest debt first. Quick wins can help you stay motivated.
    static var modelPayoffExplanationSnowball: LocalizedStringResource {
        LocalizedStringResource("model.payoffExplanation.snowball", defaultValue: "Extra payments go to the smallest debt first. Quick wins can help you stay motivated.", locale: L10n.locale, bundle: .main)
    }

    /// Installment %1$lld of %2$lld
    static func modelTransactionInstallment(installmentCurrent: Int, installmentTotal: Int) -> LocalizedStringResource {
        LocalizedStringResource("model.transaction.installment", defaultValue: "Installment \(installmentCurrent) of \(installmentTotal)", locale: L10n.locale, bundle: .main)
    }

    /// Added by AI
    static var modelTxSourceAi: LocalizedStringResource {
        LocalizedStringResource("model.txSource.ai", defaultValue: "Added by AI", locale: L10n.locale, bundle: .main)
    }

    /// From receipt
    static var modelTxSourceReceipt: LocalizedStringResource {
        LocalizedStringResource("model.txSource.receipt", defaultValue: "From receipt", locale: L10n.locale, bundle: .main)
    }

    /// From statement
    static var modelTxSourceStatement: LocalizedStringResource {
        LocalizedStringResource("model.txSource.statement", defaultValue: "From statement", locale: L10n.locale, bundle: .main)
    }

    /// Budget alerts, upcoming payments, and notes from the assistant will show up here.
    static var notificationsEmptyMessage: LocalizedStringResource {
        LocalizedStringResource("notifications.empty.message", defaultValue: "Budget alerts, upcoming payments, and notes from the assistant will show up here.", locale: L10n.locale, bundle: .main)
    }

    /// No notifications
    static var notificationsEmptyTitle: LocalizedStringResource {
        LocalizedStringResource("notifications.empty.title", defaultValue: "No notifications", locale: L10n.locale, bundle: .main)
    }

    /// Earlier
    static var notificationsGroupEarlier: LocalizedStringResource {
        LocalizedStringResource("notifications.group.earlier", defaultValue: "Earlier", locale: L10n.locale, bundle: .main)
    }

    /// This week
    static var notificationsGroupThisWeek: LocalizedStringResource {
        LocalizedStringResource("notifications.group.thisWeek", defaultValue: "This week", locale: L10n.locale, bundle: .main)
    }

    /// New: %1$@, %2$@, %3$@
    static func notificationsRowUnreadA11y(title: String, body: String, time: String) -> LocalizedStringResource {
        LocalizedStringResource("notifications.row.unreadA11y", defaultValue: "New: \(title), \(body), \(time)", locale: L10n.locale, bundle: .main)
    }

    /// Notifications
    static var notificationsTitle: LocalizedStringResource {
        LocalizedStringResource("notifications.title", defaultValue: "Notifications", locale: L10n.locale, bundle: .main)
    }

    /// Notification settings
    static var notificationsToolbarSettingsA11y: LocalizedStringResource {
        LocalizedStringResource("notifications.toolbar.settingsA11y", defaultValue: "Notification settings", locale: L10n.locale, bundle: .main)
    }

    /// You can add the rest later. Your plan updates automatically.
    static var onboardingAccountsAddLaterNote: LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.addLaterNote", defaultValue: "You can add the rest later. Your plan updates automatically.", locale: L10n.locale, bundle: .main)
    }

    /// Add manually
    static var onboardingAccountsAddManually: LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.addManually", defaultValue: "Add manually", locale: L10n.locale, bundle: .main)
    }

    /// Bank, card, cash
    static var onboardingAccountsAddManuallySubtitle: LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.addManuallySubtitle", defaultValue: "Bank, card, cash", locale: L10n.locale, bundle: .main)
    }

    /// Added %@
    static func onboardingAccountsAddedAnnouncement(accountName: String) -> LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.addedAnnouncement", defaultValue: "Added \(accountName)", locale: L10n.locale, bundle: .main)
    }

    /// %lld selected
    static func onboardingAccountsAddedCount(checkedCount: Int) -> LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.addedCount", defaultValue: "\(checkedCount) selected", locale: L10n.locale, bundle: .main)
    }

    /// Accounts added
    static var onboardingAccountsAddedHeader: LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.addedHeader", defaultValue: "Accounts added", locale: L10n.locale, bundle: .main)
    }

    /// All added
    static var onboardingAccountsAllAdded: LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.allAdded", defaultValue: "All added", locale: L10n.locale, bundle: .main)
    }

    /// Continue with %lld accounts
    static func onboardingAccountsContinueCount(checkedCount: Int) -> LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.continueCount", defaultValue: "Continue with \(checkedCount) accounts", locale: L10n.locale, bundle: .main)
    }

    /// Continue without accounts
    static var onboardingAccountsContinueNone: LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.continueNone", defaultValue: "Continue without accounts", locale: L10n.locale, bundle: .main)
    }

    /// From bank statement
    static var onboardingAccountsFromBankStatementBadge: LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.fromBankStatementBadge", defaultValue: "From bank statement", locale: L10n.locale, bundle: .main)
    }

    /// From statement
    static var onboardingAccountsFromStatementBadge: LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.fromStatementBadge", defaultValue: "From statement", locale: L10n.locale, bundle: .main)
    }

    /// Add your bank account, card, or cash, and enter the balance yourself.
    static var onboardingAccountsMessageManual: LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.messageManual", defaultValue: "Add your bank account, card, or cash, and enter the balance yourself.", locale: L10n.locale, bundle: .main)
    }

    /// The quickest way is to upload a bank or card statement. I’ll read it and fill in the details for you.
    static var onboardingAccountsMessageWithDocuments: LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.messageWithDocuments", defaultValue: "The quickest way is to upload a bank or card statement. I’ll read it and fill in the details for you.", locale: L10n.locale, bundle: .main)
    }

    /// Owed
    static var onboardingAccountsOwedCaption: LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.owedCaption", defaultValue: "Owed", locale: L10n.locale, bundle: .main)
    }

    /// Reading…
    static var onboardingAccountsReading: LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.reading", defaultValue: "Reading…", locale: L10n.locale, bundle: .main)
    }

    /// Added manually
    static var onboardingAccountsSourceManual: LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.sourceManual", defaultValue: "Added manually", locale: L10n.locale, bundle: .main)
    }

    /// %@ · Added manually
    static func onboardingAccountsSourceManualWithKind(accountKind: String) -> LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.sourceManualWithKind", defaultValue: "\(accountKind) · Added manually", locale: L10n.locale, bundle: .main)
    }

    /// Add your accounts
    static var onboardingAccountsTitle: LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.title", defaultValue: "Add your accounts", locale: L10n.locale, bundle: .main)
    }

    /// Upload a document
    static var onboardingAccountsUploadDocument: LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.uploadDocument", defaultValue: "Upload a document", locale: L10n.locale, bundle: .main)
    }

    /// Bank or card statement, PDF
    static var onboardingAccountsUploadDocumentSubtitle: LocalizedStringResource {
        LocalizedStringResource("onboarding.accounts.uploadDocumentSubtitle", defaultValue: "Bank or card statement, PDF", locale: L10n.locale, bundle: .main)
    }

    /// Back
    static var onboardingBackA11y: LocalizedStringResource {
        LocalizedStringResource("onboarding.backA11y", defaultValue: "Back", locale: L10n.locale, bundle: .main)
    }

    /// I’ll split it across categories using a standard starting mix. You can change each one later.
    static var onboardingBudgetAiNoteDefault: LocalizedStringResource {
        LocalizedStringResource("onboarding.budget.aiNoteDefault", defaultValue: "I’ll split it across categories using a standard starting mix. You can change each one later.", locale: L10n.locale, bundle: .main)
    }

    /// I’ll split it across categories based on your past spending. You can change each one later.
    static var onboardingBudgetAiNoteHistory: LocalizedStringResource {
        LocalizedStringResource("onboarding.budget.aiNoteHistory", defaultValue: "I’ll split it across categories based on your past spending. You can change each one later.", locale: L10n.locale, bundle: .main)
    }

    /// Monthly budget
    static var onboardingBudgetAmountA11y: LocalizedStringResource {
        LocalizedStringResource("onboarding.budget.amountA11y", defaultValue: "Monthly budget", locale: L10n.locale, bundle: .main)
    }

    /// Enter an amount.
    static var onboardingBudgetAmountError: LocalizedStringResource {
        LocalizedStringResource("onboarding.budget.amountError", defaultValue: "Enter an amount.", locale: L10n.locale, bundle: .main)
    }

    /// Currency, Turkish lira
    static var onboardingBudgetCurrencyA11y: LocalizedStringResource {
        LocalizedStringResource("onboarding.budget.currencyA11y", defaultValue: "Currency, Turkish lira", locale: L10n.locale, bundle: .main)
    }

    /// Change it anytime in Profile
    static var onboardingBudgetCurrencyChangeHint: LocalizedStringResource {
        LocalizedStringResource("onboarding.budget.currencyChangeHint", defaultValue: "Change it anytime in Profile", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ (%2$@)
    static func onboardingBudgetCurrencyOption(currencyName: String, currencyCode: String) -> LocalizedStringResource {
        LocalizedStringResource("onboarding.budget.currencyOption", defaultValue: "\(currencyName) (\(currencyCode))", locale: L10n.locale, bundle: .main)
    }

    /// Turkish lira (TRY)
    static var onboardingBudgetCurrencyTRY: LocalizedStringResource {
        LocalizedStringResource("onboarding.budget.currencyTRY", defaultValue: "Turkish lira (TRY)", locale: L10n.locale, bundle: .main)
    }

    /// Income this month: %@
    static func onboardingBudgetIncome(income: String) -> LocalizedStringResource {
        LocalizedStringResource("onboarding.budget.income", defaultValue: "Income this month: \(income)", locale: L10n.locale, bundle: .main)
    }

    /// Over the last %1$lld months, you spent an average of %2$@ a month. You can pick a starting point based on that.
    static func onboardingBudgetMessageAverage(months: Int, averageSpending: String) -> LocalizedStringResource {
        LocalizedStringResource("onboarding.budget.messageAverage", defaultValue: "Over the last \(months) months, you spent an average of \(averageSpending) a month. You can pick a starting point based on that.", locale: L10n.locale, bundle: .main)
    }

    /// You can start with the total of your category budgets and change it later.
    static var onboardingBudgetMessageExistingBudgets: LocalizedStringResource {
        LocalizedStringResource("onboarding.budget.messageExistingBudgets", defaultValue: "You can start with the total of your category budgets and change it later.", locale: L10n.locale, bundle: .main)
    }

    /// Enter how much you plan to spend each month. You can change it anytime.
    static var onboardingBudgetMessageNoHistory: LocalizedStringResource {
        LocalizedStringResource("onboarding.budget.messageNoHistory", defaultValue: "Enter how much you plan to spend each month. You can change it anytime.", locale: L10n.locale, bundle: .main)
    }

    /// No income yet this month
    static var onboardingBudgetNoIncome: LocalizedStringResource {
        LocalizedStringResource("onboarding.budget.noIncome", defaultValue: "No income yet this month", locale: L10n.locale, bundle: .main)
    }

    /// What’s your monthly budget?
    static var onboardingBudgetTitle: LocalizedStringResource {
        LocalizedStringResource("onboarding.budget.title", defaultValue: "What’s your monthly budget?", locale: L10n.locale, bundle: .main)
    }

    /// A monthly limit and category budgets
    static var onboardingGoalsBudgetSubtitle: LocalizedStringResource {
        LocalizedStringResource("onboarding.goals.budget.subtitle", defaultValue: "A monthly limit and category budgets", locale: L10n.locale, bundle: .main)
    }

    /// Make a budget
    static var onboardingGoalsBudgetTitle: LocalizedStringResource {
        LocalizedStringResource("onboarding.goals.budget.title", defaultValue: "Make a budget", locale: L10n.locale, bundle: .main)
    }

    /// Continue with %lld goals
    static func onboardingGoalsContinueCount(selectedCount: Int) -> LocalizedStringResource {
        LocalizedStringResource("onboarding.goals.continueCount", defaultValue: "Continue with \(selectedCount) goals", locale: L10n.locale, bundle: .main)
    }

    /// Continue without choosing
    static var onboardingGoalsContinueNone: LocalizedStringResource {
        LocalizedStringResource("onboarding.goals.continueNone", defaultValue: "Continue without choosing", locale: L10n.locale, bundle: .main)
    }

    /// Account and portfolio values
    static var onboardingGoalsInvestmentsSubtitle: LocalizedStringResource {
        LocalizedStringResource("onboarding.goals.investments.subtitle", defaultValue: "Account and portfolio values", locale: L10n.locale, bundle: .main)
    }

    /// Track my investments
    static var onboardingGoalsInvestmentsTitle: LocalizedStringResource {
        LocalizedStringResource("onboarding.goals.investments.title", defaultValue: "Track my investments", locale: L10n.locale, bundle: .main)
    }

    /// Pick as many as you like.
    static var onboardingGoalsMessage: LocalizedStringResource {
        LocalizedStringResource("onboarding.goals.message", defaultValue: "Pick as many as you like.", locale: L10n.locale, bundle: .main)
    }

    /// A payoff plan for cards and loans
    static var onboardingGoalsPayOffDebtSubtitle: LocalizedStringResource {
        LocalizedStringResource("onboarding.goals.payOffDebt.subtitle", defaultValue: "A payoff plan for cards and loans", locale: L10n.locale, bundle: .main)
    }

    /// Pay off my debt
    static var onboardingGoalsPayOffDebtTitle: LocalizedStringResource {
        LocalizedStringResource("onboarding.goals.payOffDebt.title", defaultValue: "Pay off my debt", locale: L10n.locale, bundle: .main)
    }

    /// Set a goal and track your progress
    static var onboardingGoalsSaveSubtitle: LocalizedStringResource {
        LocalizedStringResource("onboarding.goals.save.subtitle", defaultValue: "Set a goal and track your progress", locale: L10n.locale, bundle: .main)
    }

    /// Save money
    static var onboardingGoalsSaveTitle: LocalizedStringResource {
        LocalizedStringResource("onboarding.goals.save.title", defaultValue: "Save money", locale: L10n.locale, bundle: .main)
    }

    /// What are your money goals?
    static var onboardingGoalsTitle: LocalizedStringResource {
        LocalizedStringResource("onboarding.goals.title", defaultValue: "What are your money goals?", locale: L10n.locale, bundle: .main)
    }

    /// See where your money goes
    static var onboardingGoalsTrackSpendingSubtitle: LocalizedStringResource {
        LocalizedStringResource("onboarding.goals.trackSpending.subtitle", defaultValue: "See where your money goes", locale: L10n.locale, bundle: .main)
    }

    /// Track my spending
    static var onboardingGoalsTrackSpendingTitle: LocalizedStringResource {
        LocalizedStringResource("onboarding.goals.trackSpending.title", defaultValue: "Track my spending", locale: L10n.locale, bundle: .main)
    }

    /// Continue
    static var onboardingNameContinue: LocalizedStringResource {
        LocalizedStringResource("onboarding.name.continue", defaultValue: "Continue", locale: L10n.locale, bundle: .main)
    }

    /// We’ll use it to greet you in notifications and chat. You can change it later in Profile.
    static var onboardingNameMessage: LocalizedStringResource {
        LocalizedStringResource("onboarding.name.message", defaultValue: "We’ll use it to greet you in notifications and chat. You can change it later in Profile.", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t save your name. Check your connection and try again, or skip this step.
    static var onboardingNameSaveFailed: LocalizedStringResource {
        LocalizedStringResource("onboarding.name.saveFailed", defaultValue: "Couldn’t save your name. Check your connection and try again, or skip this step.", locale: L10n.locale, bundle: .main)
    }

    /// What’s your name?
    static var onboardingNameTitle: LocalizedStringResource {
        LocalizedStringResource("onboarding.name.title", defaultValue: "What’s your name?", locale: L10n.locale, bundle: .main)
    }

    /// Allow notifications
    static var onboardingNotifyAllow: LocalizedStringResource {
        LocalizedStringResource("onboarding.notify.allow", defaultValue: "Allow notifications", locale: L10n.locale, bundle: .main)
    }

    /// A quick note when a budget reaches 80%
    static var onboardingNotifyBenefitBudget: LocalizedStringResource {
        LocalizedStringResource("onboarding.notify.benefitBudget", defaultValue: "A quick note when a budget reaches 80%", locale: L10n.locale, bundle: .main)
    }

    /// A reminder 3 days before each due date
    static var onboardingNotifyBenefitDueDate: LocalizedStringResource {
        LocalizedStringResource("onboarding.notify.benefitDueDate", defaultValue: "A reminder 3 days before each due date", locale: L10n.locale, bundle: .main)
    }

    /// An optional weekly spending summary
    static var onboardingNotifyBenefitStatement: LocalizedStringResource {
        LocalizedStringResource("onboarding.notify.benefitStatement", defaultValue: "An optional weekly spending summary", locale: L10n.locale, bundle: .main)
    }

    /// You can change this anytime in Settings.
    static var onboardingNotifyFootnote: LocalizedStringResource {
        LocalizedStringResource("onboarding.notify.footnote", defaultValue: "You can change this anytime in Settings.", locale: L10n.locale, bundle: .main)
    }

    /// I’ll only notify you when it matters.
    static var onboardingNotifyMessage: LocalizedStringResource {
        LocalizedStringResource("onboarding.notify.message", defaultValue: "I’ll only notify you when it matters.", locale: L10n.locale, bundle: .main)
    }

    /// Stay on top of your payments
    static var onboardingNotifyTitle: LocalizedStringResource {
        LocalizedStringResource("onboarding.notify.title", defaultValue: "Stay on top of your payments", locale: L10n.locale, bundle: .main)
    }

    /// Waiting for permission
    static var onboardingNotifyWaiting: LocalizedStringResource {
        LocalizedStringResource("onboarding.notify.waiting", defaultValue: "Waiting for permission", locale: L10n.locale, bundle: .main)
    }

    /// Setup progress
    static var onboardingProgressA11yLabel: LocalizedStringResource {
        LocalizedStringResource("onboarding.progress.a11yLabel", defaultValue: "Setup progress", locale: L10n.locale, bundle: .main)
    }

    /// Step %1$lld of %2$lld
    static func onboardingProgressA11yValue(current: Int, total: Int) -> LocalizedStringResource {
        LocalizedStringResource("onboarding.progress.a11yValue", defaultValue: "Step \(current) of \(total)", locale: L10n.locale, bundle: .main)
    }

    /// Saving
    static var operationSavingA11y: LocalizedStringResource {
        LocalizedStringResource("operation.savingA11y", defaultValue: "Saving", locale: L10n.locale, bundle: .main)
    }

    /// There are no payments left to record.
    static var paymentClosedMessage: LocalizedStringResource {
        LocalizedStringResource("payment.closed.message", defaultValue: "There are no payments left to record.", locale: L10n.locale, bundle: .main)
    }

    /// This debt is paid off
    static var paymentClosedTitle: LocalizedStringResource {
        LocalizedStringResource("payment.closed.title", defaultValue: "This debt is paid off", locale: L10n.locale, bundle: .main)
    }

    /// Enter an amount
    static var paymentCtaEnterAmount: LocalizedStringResource {
        LocalizedStringResource("payment.cta.enterAmount", defaultValue: "Enter an amount", locale: L10n.locale, bundle: .main)
    }

    /// Record %@ payment
    static func paymentCtaRecord(amount: String) -> LocalizedStringResource {
        LocalizedStringResource("payment.cta.record", defaultValue: "Record \(amount) payment", locale: L10n.locale, bundle: .main)
    }

    /// Record payment
    static var paymentCtaRecordHiddenAmount: LocalizedStringResource {
        LocalizedStringResource("payment.cta.recordHiddenAmount", defaultValue: "Record payment", locale: L10n.locale, bundle: .main)
    }

    /// Payment amount
    static var paymentCustomAmountAccessibilityLabel: LocalizedStringResource {
        LocalizedStringResource("payment.customAmountAccessibilityLabel", defaultValue: "Payment amount", locale: L10n.locale, bundle: .main)
    }

    /// Date
    static var paymentDate: LocalizedStringResource {
        LocalizedStringResource("payment.date", defaultValue: "Date", locale: L10n.locale, bundle: .main)
    }

    /// Enter an amount to see your remaining balance and interest.
    static var paymentNoteCustomEmpty: LocalizedStringResource {
        LocalizedStringResource("payment.note.custom.empty", defaultValue: "Enter an amount to see your remaining balance and interest.", locale: L10n.locale, bundle: .main)
    }

    /// Paying the full balance means no interest on this statement, and the card is paid off.
    static var paymentNoteFullCard: LocalizedStringResource {
        LocalizedStringResource("payment.note.full.card", defaultValue: "Paying the full balance means no interest on this statement, and the card is paid off.", locale: L10n.locale, bundle: .main)
    }

    /// Paying the full balance pays off the loan, so no more interest is charged.
    static var paymentNoteFullLoan: LocalizedStringResource {
        LocalizedStringResource("payment.note.full.loan", defaultValue: "Paying the full balance pays off the loan, so no more interest is charged.", locale: L10n.locale, bundle: .main)
    }

    /// Paying the full balance pays off this debt.
    static var paymentNoteFullOther: LocalizedStringResource {
        LocalizedStringResource("payment.note.full.other", defaultValue: "Paying the full balance pays off this debt.", locale: L10n.locale, bundle: .main)
    }

    /// Covers this month’s payment.
    static var paymentNoteLoanPayment: LocalizedStringResource {
        LocalizedStringResource("payment.note.loanPayment", defaultValue: "Covers this month’s payment.", locale: L10n.locale, bundle: .main)
    }

    /// Covers this month’s payment. Your remaining balance will be %@.
    static func paymentNoteLoanPaymentWithRemaining(remainingBalance: String) -> LocalizedStringResource {
        LocalizedStringResource("payment.note.loanPayment.withRemaining", defaultValue: "Covers this month’s payment. Your remaining balance will be \(remainingBalance).", locale: L10n.locale, bundle: .main)
    }

    /// If you pay the minimum, your remaining balance will be %@.
    static func paymentNoteMinimumNoRate(remainingBalance: String) -> LocalizedStringResource {
        LocalizedStringResource("payment.note.minimum.noRate", defaultValue: "If you pay the minimum, your remaining balance will be \(remainingBalance).", locale: L10n.locale, bundle: .main)
    }

    /// If you pay the minimum, the rest carries over to next month.
    static var paymentNoteMinimumNoRateNoPreview: LocalizedStringResource {
        LocalizedStringResource("payment.note.minimum.noRateNoPreview", defaultValue: "If you pay the minimum, the rest carries over to next month.", locale: L10n.locale, bundle: .main)
    }

    /// If you pay the minimum, the remaining %1$@ will be charged %2$@ monthly interest.
    static func paymentNoteMinimumRate(remainingBalance: String, monthlyRate: String) -> LocalizedStringResource {
        LocalizedStringResource("payment.note.minimum.rate", defaultValue: "If you pay the minimum, the remaining \(remainingBalance) will be charged \(monthlyRate) monthly interest.", locale: L10n.locale, bundle: .main)
    }

    /// If you pay the minimum, the remaining balance will be charged %@ monthly interest.
    static func paymentNoteMinimumRateNoPreview(monthlyRate: String) -> LocalizedStringResource {
        LocalizedStringResource("payment.note.minimum.rateNoPreview", defaultValue: "If you pay the minimum, the remaining balance will be charged \(monthlyRate) monthly interest.", locale: L10n.locale, bundle: .main)
    }

    /// Your remaining balance will be %@.
    static func paymentNotePartialNoRate(remainingBalance: String) -> LocalizedStringResource {
        LocalizedStringResource("payment.note.partial.noRate", defaultValue: "Your remaining balance will be \(remainingBalance).", locale: L10n.locale, bundle: .main)
    }

    /// The rest carries over to next month.
    static var paymentNotePartialNoRateNoPreview: LocalizedStringResource {
        LocalizedStringResource("payment.note.partial.noRateNoPreview", defaultValue: "The rest carries over to next month.", locale: L10n.locale, bundle: .main)
    }

    /// The remaining %1$@ will be charged %2$@ monthly interest.
    static func paymentNotePartialRate(remainingBalance: String, monthlyRate: String) -> LocalizedStringResource {
        LocalizedStringResource("payment.note.partial.rate", defaultValue: "The remaining \(remainingBalance) will be charged \(monthlyRate) monthly interest.", locale: L10n.locale, bundle: .main)
    }

    /// The remaining balance will be charged %@ monthly interest.
    static func paymentNotePartialRateNoPreview(monthlyRate: String) -> LocalizedStringResource {
        LocalizedStringResource("payment.note.partial.rateNoPreview", defaultValue: "The remaining balance will be charged \(monthlyRate) monthly interest.", locale: L10n.locale, bundle: .main)
    }

    /// This matches your plan. Your remaining balance will be %@.
    static func paymentNotePlannedNoRate(remainingBalance: String) -> LocalizedStringResource {
        LocalizedStringResource("payment.note.planned.noRate", defaultValue: "This matches your plan. Your remaining balance will be \(remainingBalance).", locale: L10n.locale, bundle: .main)
    }

    /// This matches your plan.
    static var paymentNotePlannedNoRateNoPreview: LocalizedStringResource {
        LocalizedStringResource("payment.note.planned.noRateNoPreview", defaultValue: "This matches your plan.", locale: L10n.locale, bundle: .main)
    }

    /// This matches your plan. The remaining %@ will be charged interest.
    static func paymentNotePlannedRate(remainingBalance: String) -> LocalizedStringResource {
        LocalizedStringResource("payment.note.planned.rate", defaultValue: "This matches your plan. The remaining \(remainingBalance) will be charged interest.", locale: L10n.locale, bundle: .main)
    }

    /// This matches your plan. The remaining balance will be charged interest.
    static var paymentNotePlannedRateNoPreview: LocalizedStringResource {
        LocalizedStringResource("payment.note.planned.rateNoPreview", defaultValue: "This matches your plan. The remaining balance will be charged interest.", locale: L10n.locale, bundle: .main)
    }

    /// Enter your own amount
    static var paymentOptionCustomSubtitle: LocalizedStringResource {
        LocalizedStringResource("payment.option.custom.subtitle", defaultValue: "Enter your own amount", locale: L10n.locale, bundle: .main)
    }

    /// Other amount
    static var paymentOptionCustomTitle: LocalizedStringResource {
        LocalizedStringResource("payment.option.custom.title", defaultValue: "Other amount", locale: L10n.locale, bundle: .main)
    }

    /// Pays off the card
    static var paymentOptionFullSubtitleCard: LocalizedStringResource {
        LocalizedStringResource("payment.option.full.subtitle.card", defaultValue: "Pays off the card", locale: L10n.locale, bundle: .main)
    }

    /// Pays off the loan
    static var paymentOptionFullSubtitleLoan: LocalizedStringResource {
        LocalizedStringResource("payment.option.full.subtitle.loan", defaultValue: "Pays off the loan", locale: L10n.locale, bundle: .main)
    }

    /// Pays off the debt
    static var paymentOptionFullSubtitleOther: LocalizedStringResource {
        LocalizedStringResource("payment.option.full.subtitle.other", defaultValue: "Pays off the debt", locale: L10n.locale, bundle: .main)
    }

    /// Full balance
    static var paymentOptionFullTitle: LocalizedStringResource {
        LocalizedStringResource("payment.option.full.title", defaultValue: "Full balance", locale: L10n.locale, bundle: .main)
    }

    /// Due this month
    static var paymentOptionLoanPaymentSubtitle: LocalizedStringResource {
        LocalizedStringResource("payment.option.loanPayment.subtitle", defaultValue: "Due this month", locale: L10n.locale, bundle: .main)
    }

    /// Monthly payment
    static var paymentOptionLoanPaymentTitle: LocalizedStringResource {
        LocalizedStringResource("payment.option.loanPayment.title", defaultValue: "Monthly payment", locale: L10n.locale, bundle: .main)
    }

    /// Avoids late fees
    static var paymentOptionMinimumSubtitle: LocalizedStringResource {
        LocalizedStringResource("payment.option.minimum.subtitle", defaultValue: "Avoids late fees", locale: L10n.locale, bundle: .main)
    }

    /// Minimum payment
    static var paymentOptionMinimumTitle: LocalizedStringResource {
        LocalizedStringResource("payment.option.minimum.title", defaultValue: "Minimum payment", locale: L10n.locale, bundle: .main)
    }

    /// This month’s plan
    static var paymentOptionPlannedSubtitle: LocalizedStringResource {
        LocalizedStringResource("payment.option.planned.subtitle", defaultValue: "This month’s plan", locale: L10n.locale, bundle: .main)
    }

    /// Planned
    static var paymentOptionPlannedTitle: LocalizedStringResource {
        LocalizedStringResource("payment.option.planned.title", defaultValue: "Planned", locale: L10n.locale, bundle: .main)
    }

    /// Payment recorded
    static var paymentRecordedToast: LocalizedStringResource {
        LocalizedStringResource("payment.recordedToast", defaultValue: "Payment recorded", locale: L10n.locale, bundle: .main)
    }

    /// Pay from %@
    static func paymentSourceAccessibilityLabel(accountName: String) -> LocalizedStringResource {
        LocalizedStringResource("payment.source.accessibilityLabel", defaultValue: "Pay from \(accountName)", locale: L10n.locale, bundle: .main)
    }

    /// %@ left after payment
    static func paymentSourceAfterPayment(remainingBalance: String) -> LocalizedStringResource {
        LocalizedStringResource("payment.source.afterPayment", defaultValue: "\(remainingBalance) left after payment", locale: L10n.locale, bundle: .main)
    }

    /// Balance: %@
    static func paymentSourceBalance(balance: String) -> LocalizedStringResource {
        LocalizedStringResource("payment.source.balance", defaultValue: "Balance: \(balance)", locale: L10n.locale, bundle: .main)
    }

    /// From %@
    static func paymentSourceFromAccount(accountName: String) -> LocalizedStringResource {
        LocalizedStringResource("payment.source.fromAccount", defaultValue: "From \(accountName)", locale: L10n.locale, bundle: .main)
    }

    /// Balance too low · %@
    static func paymentSourceInsufficientFunds(balance: String) -> LocalizedStringResource {
        LocalizedStringResource("payment.source.insufficientFunds", defaultValue: "Balance too low · \(balance)", locale: L10n.locale, bundle: .main)
    }

    /// Pay from
    static var paymentSourcePickerLabel: LocalizedStringResource {
        LocalizedStringResource("payment.source.pickerLabel", defaultValue: "Pay from", locale: L10n.locale, bundle: .main)
    }

    /// Record payment
    static var paymentTitle: LocalizedStringResource {
        LocalizedStringResource("payment.title", defaultValue: "Record payment", locale: L10n.locale, bundle: .main)
    }

    /// You can manage your subscription or change your plan in the App Store.
    static var paywallActiveMessage: LocalizedStringResource {
        LocalizedStringResource("paywall.active.message", defaultValue: "You can manage your subscription or change your plan in the App Store.", locale: L10n.locale, bundle: .main)
    }

    /// Premium is active
    static var paywallActiveTitle: LocalizedStringResource {
        LocalizedStringResource("paywall.active.title", defaultValue: "Premium is active", locale: L10n.locale, bundle: .main)
    }

    /// Unlimited assistant messages, typed or spoken
    static var paywallBenefitAssistant: LocalizedStringResource {
        LocalizedStringResource("paywall.benefit.assistant", defaultValue: "Unlimited assistant messages, typed or spoken", locale: L10n.locale, bundle: .main)
    }

    /// As many savings goals as you like
    static var paywallBenefitGoals: LocalizedStringResource {
        LocalizedStringResource("paywall.benefit.goals", defaultValue: "As many savings goals as you like", locale: L10n.locale, bundle: .main)
    }

    /// One plan for all your debts, with strategies and what-if simulations
    static var paywallBenefitDebtPlan: LocalizedStringResource {
        LocalizedStringResource("paywall.benefit.debtPlan", defaultValue: "One plan for all your debts, with strategies and what-if simulations", locale: L10n.locale, bundle: .main)
    }

    /// Free plan: unlimited budgets, accounts, transactions and reminders, 1 active goal, a payoff plan for 1 debt and %lld assistant messages a month.
    static func paywallFreePlanSummary(freeLimit: Int) -> LocalizedStringResource {
        LocalizedStringResource("paywall.freePlan.summary", defaultValue: "Free plan: unlimited budgets, accounts, transactions and reminders, 1 active goal, a payoff plan for 1 debt and \(freeLimit) assistant messages a month.", locale: L10n.locale, bundle: .main)
    }

    /// yabidi Premium lifts the limits of the free plan.
    static var paywallIntroLimits: LocalizedStringResource {
        LocalizedStringResource("paywall.intro.limits", defaultValue: "yabidi Premium lifts the limits of the free plan.", locale: L10n.locale, bundle: .main)
    }

    /// More than one active goal is part of Premium.
    static var paywallReasonGoals: LocalizedStringResource {
        LocalizedStringResource("paywall.reason.goals", defaultValue: "More than one active goal is part of Premium.", locale: L10n.locale, bundle: .main)
    }

    /// Planning several debts together is part of Premium.
    static var paywallReasonDebtPlan: LocalizedStringResource {
        LocalizedStringResource("paywall.reason.debtPlan", defaultValue: "Planning several debts together is part of Premium.", locale: L10n.locale, bundle: .main)
    }

    /// Get Premium
    static var paywallCtaGoPremium: LocalizedStringResource {
        LocalizedStringResource("paywall.cta.goPremium", defaultValue: "Get Premium", locale: L10n.locale, bundle: .main)
    }

    /// Manage subscription
    static var paywallCtaManage: LocalizedStringResource {
        LocalizedStringResource("paywall.cta.manage", defaultValue: "Manage subscription", locale: L10n.locale, bundle: .main)
    }

    /// Starting…
    static var paywallCtaStarting: LocalizedStringResource {
        LocalizedStringResource("paywall.cta.starting", defaultValue: "Starting…", locale: L10n.locale, bundle: .main)
    }

    /// Subscribe monthly
    static var paywallCtaSubscribeMonthly: LocalizedStringResource {
        LocalizedStringResource("paywall.cta.subscribeMonthly", defaultValue: "Subscribe monthly", locale: L10n.locale, bundle: .main)
    }

    /// Subscribe yearly
    static var paywallCtaSubscribeYearly: LocalizedStringResource {
        LocalizedStringResource("paywall.cta.subscribeYearly", defaultValue: "Subscribe yearly", locale: L10n.locale, bundle: .main)
    }

    /// Try free for %@
    static func paywallCtaTryFree(duration: String) -> LocalizedStringResource {
        LocalizedStringResource("paywall.cta.tryFree", defaultValue: "Try free for \(duration)", locale: L10n.locale, bundle: .main)
    }

    /// When you confirm, %@ a month is charged to your Apple Account.
    static func paywallDisclosureMonthly(price: String) -> LocalizedStringResource {
        LocalizedStringResource("paywall.disclosure.monthly", defaultValue: "When you confirm, \(price) a month is charged to your Apple Account.", locale: L10n.locale, bundle: .main)
    }

    /// The subscription renews automatically every month at the same price unless you cancel at least 24 hours before the end of the period. You can manage or cancel it in Settings › your name › Subscriptions.
    static var paywallDisclosureRenewMonthly: LocalizedStringResource {
        LocalizedStringResource("paywall.disclosure.renewMonthly", defaultValue: "The subscription renews automatically every month at the same price unless you cancel at least 24 hours before the end of the period. You can manage or cancel it in Settings › your name › Subscriptions.", locale: L10n.locale, bundle: .main)
    }

    /// The subscription renews automatically every year at the same price unless you cancel at least 24 hours before the end of the period. You can manage or cancel it in Settings › your name › Subscriptions.
    static var paywallDisclosureRenewYearly: LocalizedStringResource {
        LocalizedStringResource("paywall.disclosure.renewYearly", defaultValue: "The subscription renews automatically every year at the same price unless you cancel at least 24 hours before the end of the period. You can manage or cancel it in Settings › your name › Subscriptions.", locale: L10n.locale, bundle: .main)
    }

    /// After the %1$@ free trial, %2$@ a year is charged to your Apple Account. Cancel at least 24 hours before the trial ends to avoid being charged.
    static func paywallDisclosureTrial(duration: String, price: String) -> LocalizedStringResource {
        LocalizedStringResource("paywall.disclosure.trial", defaultValue: "After the \(duration) free trial, \(price) a year is charged to your Apple Account. Cancel at least 24 hours before the trial ends to avoid being charged.", locale: L10n.locale, bundle: .main)
    }

    /// When you confirm, %@ a year is charged to your Apple Account.
    static func paywallDisclosureYearly(price: String) -> LocalizedStringResource {
        LocalizedStringResource("paywall.disclosure.yearly", defaultValue: "When you confirm, \(price) a year is charged to your Apple Account.", locale: L10n.locale, bundle: .main)
    }

    /// Privacy Policy
    static var paywallLinkPrivacy: LocalizedStringResource {
        LocalizedStringResource("paywall.link.privacy", defaultValue: "Privacy Policy", locale: L10n.locale, bundle: .main)
    }

    /// Terms of Use
    static var paywallLinkTerms: LocalizedStringResource {
        LocalizedStringResource("paywall.link.terms", defaultValue: "Terms of Use", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t complete the purchase
    static var paywallNoticeFailedTitle: LocalizedStringResource {
        LocalizedStringResource("paywall.notice.failed.title", defaultValue: "Couldn’t complete the purchase", locale: L10n.locale, bundle: .main)
    }

    /// The yabidi Premium subscription on this Apple Account is linked to another yabidi account. Sign in with that account to use it.
    static var paywallNoticeOtherAccountMessage: LocalizedStringResource {
        LocalizedStringResource("paywall.notice.otherAccount.message", defaultValue: "The yabidi Premium subscription on this Apple Account is linked to another yabidi account. Sign in with that account to use it.", locale: L10n.locale, bundle: .main)
    }

    /// Subscription is on another account
    static var paywallNoticeOtherAccountTitle: LocalizedStringResource {
        LocalizedStringResource("paywall.notice.otherAccount.title", defaultValue: "Subscription is on another account", locale: L10n.locale, bundle: .main)
    }

    /// Premium turns on by itself once the purchase is approved.
    static var paywallNoticePendingMessage: LocalizedStringResource {
        LocalizedStringResource("paywall.notice.pending.message", defaultValue: "Premium turns on by itself once the purchase is approved.", locale: L10n.locale, bundle: .main)
    }

    /// Waiting for approval
    static var paywallNoticePendingTitle: LocalizedStringResource {
        LocalizedStringResource("paywall.notice.pending.title", defaultValue: "Waiting for approval", locale: L10n.locale, bundle: .main)
    }

    /// Premium is linked to your account. Sign in to your yabidi account to subscribe.
    static var paywallNoticeSignInMessage: LocalizedStringResource {
        LocalizedStringResource("paywall.notice.signIn.message", defaultValue: "Premium is linked to your account. Sign in to your yabidi account to subscribe.", locale: L10n.locale, bundle: .main)
    }

    /// Sign in first
    static var paywallNoticeSignInTitle: LocalizedStringResource {
        LocalizedStringResource("paywall.notice.signIn.title", defaultValue: "Sign in first", locale: L10n.locale, bundle: .main)
    }

    /// The App Store completed your purchase. Premium turns on as soon as we reach our server, so don’t pay again.
    static var paywallNoticeVerifyingMessage: LocalizedStringResource {
        LocalizedStringResource("paywall.notice.verifying.message", defaultValue: "The App Store completed your purchase. Premium turns on as soon as we reach our server, so don’t pay again.", locale: L10n.locale, bundle: .main)
    }

    /// Verifying your purchase
    static var paywallNoticeVerifyingTitle: LocalizedStringResource {
        LocalizedStringResource("paywall.notice.verifying.title", defaultValue: "Verifying your purchase", locale: L10n.locale, bundle: .main)
    }

    /// Best value
    static var paywallPlanBestValueBadge: LocalizedStringResource {
        LocalizedStringResource("paywall.plan.bestValueBadge", defaultValue: "Best value", locale: L10n.locale, bundle: .main)
    }

    /// Monthly
    static var paywallPlanMonthlyTitle: LocalizedStringResource {
        LocalizedStringResource("paywall.plan.monthly.title", defaultValue: "Monthly", locale: L10n.locale, bundle: .main)
    }

    /// Renews every month
    static var paywallPlanRenewsMonthly: LocalizedStringResource {
        LocalizedStringResource("paywall.plan.renewsMonthly", defaultValue: "Renews every month", locale: L10n.locale, bundle: .main)
    }

    /// Renews every year
    static var paywallPlanRenewsYearly: LocalizedStringResource {
        LocalizedStringResource("paywall.plan.renewsYearly", defaultValue: "Renews every year", locale: L10n.locale, bundle: .main)
    }

    /// Free for %@, then renews every year
    static func paywallPlanTrialThenYearly(duration: String) -> LocalizedStringResource {
        LocalizedStringResource("paywall.plan.trialThenYearly", defaultValue: "Free for \(duration), then renews every year", locale: L10n.locale, bundle: .main)
    }

    /// Yearly
    static var paywallPlanYearlyTitle: LocalizedStringResource {
        LocalizedStringResource("paywall.plan.yearly.title", defaultValue: "Yearly", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t reach the App Store. Check your connection and try again.
    static var paywallPlansLoadFailedMessage: LocalizedStringResource {
        LocalizedStringResource("paywall.plans.loadFailedMessage", defaultValue: "Couldn’t reach the App Store. Check your connection and try again.", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t load plans
    static var paywallPlansLoadFailedTitle: LocalizedStringResource {
        LocalizedStringResource("paywall.plans.loadFailedTitle", defaultValue: "Couldn’t load plans", locale: L10n.locale, bundle: .main)
    }

    /// Loading plans
    static var paywallPlansLoading: LocalizedStringResource {
        LocalizedStringResource("paywall.plans.loading", defaultValue: "Loading plans", locale: L10n.locale, bundle: .main)
    }

    /// Restore purchases
    static var paywallRestoreButton: LocalizedStringResource {
        LocalizedStringResource("paywall.restore.button", defaultValue: "Restore purchases", locale: L10n.locale, bundle: .main)
    }

    /// Restoring…
    static var paywallRestoreInProgress: LocalizedStringResource {
        LocalizedStringResource("paywall.restore.inProgress", defaultValue: "Restoring…", locale: L10n.locale, bundle: .main)
    }

    /// No active yabidi Premium subscription was found for this Apple Account.
    static var paywallRestoreNothingFoundMessage: LocalizedStringResource {
        LocalizedStringResource("paywall.restore.nothingFound.message", defaultValue: "No active yabidi Premium subscription was found for this Apple Account.", locale: L10n.locale, bundle: .main)
    }

    /// No purchases to restore
    static var paywallRestoreNothingFoundTitle: LocalizedStringResource {
        LocalizedStringResource("paywall.restore.nothingFound.title", defaultValue: "No purchases to restore", locale: L10n.locale, bundle: .main)
    }

    /// Premium is now active
    static var paywallToastActivated: LocalizedStringResource {
        LocalizedStringResource("paywall.toast.activated", defaultValue: "Premium is now active", locale: L10n.locale, bundle: .main)
    }

    /// Premium restored
    static var paywallToastRestored: LocalizedStringResource {
        LocalizedStringResource("paywall.toast.restored", defaultValue: "Premium restored", locale: L10n.locale, bundle: .main)
    }

    /// day
    static var paywallUnitDay: LocalizedStringResource {
        LocalizedStringResource("paywall.unit.day", defaultValue: "day", locale: L10n.locale, bundle: .main)
    }

    /// month
    static var paywallUnitMonth: LocalizedStringResource {
        LocalizedStringResource("paywall.unit.month", defaultValue: "month", locale: L10n.locale, bundle: .main)
    }

    /// week
    static var paywallUnitWeek: LocalizedStringResource {
        LocalizedStringResource("paywall.unit.week", defaultValue: "week", locale: L10n.locale, bundle: .main)
    }

    /// year
    static var paywallUnitYear: LocalizedStringResource {
        LocalizedStringResource("paywall.unit.year", defaultValue: "year", locale: L10n.locale, bundle: .main)
    }

    /// New plan
    static var plansAddButtonNewPlanAccessibilityLabel: LocalizedStringResource {
        LocalizedStringResource("plans.addButton.newPlanAccessibilityLabel", defaultValue: "New plan", locale: L10n.locale, bundle: .main)
    }

    /// Amount
    static var plansAmountFieldAccessibilityLabelDefault: LocalizedStringResource {
        LocalizedStringResource("plans.amountField.accessibilityLabelDefault", defaultValue: "Amount", locale: L10n.locale, bundle: .main)
    }

    /// Enter a valid amount.
    static var plansAmountFieldInvalidAmount: LocalizedStringResource {
        LocalizedStringResource("plans.amountField.invalidAmount", defaultValue: "Enter a valid amount.", locale: L10n.locale, bundle: .main)
    }

    /// Plans
    static var plansNavigationTitle: LocalizedStringResource {
        LocalizedStringResource("plans.navigationTitle", defaultValue: "Plans", locale: L10n.locale, bundle: .main)
    }

    /// Section
    static var plansSectionPickerAccessibilityLabel: LocalizedStringResource {
        LocalizedStringResource("plans.sectionPicker.accessibilityLabel", defaultValue: "Section", locale: L10n.locale, bundle: .main)
    }

    /// You sign in with Apple. Your email is only used for notifications and emails, and your sign-in stays the same.
    static var profileEmailFootnoteApple: LocalizedStringResource {
        LocalizedStringResource("profile.email.footnoteApple", defaultValue: "You sign in with Apple. Your email is only used for notifications and emails, and your sign-in stays the same.", locale: L10n.locale, bundle: .main)
    }

    /// Your email is also how you sign in. If you change it, you’ll sign in with the new address.
    static var profileEmailFootnoteEmail: LocalizedStringResource {
        LocalizedStringResource("profile.email.footnoteEmail", defaultValue: "Your email is also how you sign in. If you change it, you’ll sign in with the new address.", locale: L10n.locale, bundle: .main)
    }

    /// You sign in with Google. Your email is only used for notifications and emails, and your sign-in stays the same.
    static var profileEmailFootnoteGoogle: LocalizedStringResource {
        LocalizedStringResource("profile.email.footnoteGoogle", defaultValue: "You sign in with Google. Your email is only used for notifications and emails, and your sign-in stays the same.", locale: L10n.locale, bundle: .main)
    }

    /// Change it with a code sent to the new address
    static var profileEmailHint: LocalizedStringResource {
        LocalizedStringResource("profile.email.hint", defaultValue: "Change it with a code sent to the new address", locale: L10n.locale, bundle: .main)
    }

    /// Last name
    static var profileFamilyName: LocalizedStringResource {
        LocalizedStringResource("profile.familyName", defaultValue: "Last name", locale: L10n.locale, bundle: .main)
    }

    /// First name
    static var profileGivenName: LocalizedStringResource {
        LocalizedStringResource("profile.givenName", defaultValue: "First name", locale: L10n.locale, bundle: .main)
    }

    /// Apple shares your name only the first time you sign in. You can add it here.
    static var profileNameAppleFootnote: LocalizedStringResource {
        LocalizedStringResource("profile.name.appleFootnote", defaultValue: "Apple shares your name only the first time you sign in. You can add it here.", locale: L10n.locale, bundle: .main)
    }

    /// Your name is used to greet you in notifications and chat. A first or last name is enough.
    static var profileNameEditFootnote: LocalizedStringResource {
        LocalizedStringResource("profile.name.editFootnote", defaultValue: "Your name is used to greet you in notifications and chat. A first or last name is enough.", locale: L10n.locale, bundle: .main)
    }

    /// Name
    static var profileNameEditTitle: LocalizedStringResource {
        LocalizedStringResource("profile.name.editTitle", defaultValue: "Name", locale: L10n.locale, bundle: .main)
    }

    /// Your last name
    static var profileNameFamilyPlaceholder: LocalizedStringResource {
        LocalizedStringResource("profile.name.familyPlaceholder", defaultValue: "Your last name", locale: L10n.locale, bundle: .main)
    }

    /// Your name is used to greet you in notifications and chat.
    static var profileNameFootnote: LocalizedStringResource {
        LocalizedStringResource("profile.name.footnote", defaultValue: "Your name is used to greet you in notifications and chat.", locale: L10n.locale, bundle: .main)
    }

    /// Your first name
    static var profileNameGivenPlaceholder: LocalizedStringResource {
        LocalizedStringResource("profile.name.givenPlaceholder", defaultValue: "Your first name", locale: L10n.locale, bundle: .main)
    }

    /// Edits your first and last name
    static var profileNameHint: LocalizedStringResource {
        LocalizedStringResource("profile.name.hint", defaultValue: "Edits your first and last name", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t save your name. Check your connection and try again.
    static var profileNameSaveFailed: LocalizedStringResource {
        LocalizedStringResource("profile.name.saveFailed", defaultValue: "Couldn’t save your name. Check your connection and try again.", locale: L10n.locale, bundle: .main)
    }

    /// Use up to %lld characters.
    static func profileNameTooLong(maxLength: Int) -> LocalizedStringResource {
        LocalizedStringResource("profile.name.tooLong", defaultValue: "Use up to \(maxLength) characters.", locale: L10n.locale, bundle: .main)
    }

    /// Name updated
    static var profileNameUpdatedToast: LocalizedStringResource {
        LocalizedStringResource("profile.name.updatedToast", defaultValue: "Name updated", locale: L10n.locale, bundle: .main)
    }

    /// Profile
    static var profileNavTitle: LocalizedStringResource {
        LocalizedStringResource("profile.navTitle", defaultValue: "Profile", locale: L10n.locale, bundle: .main)
    }

    /// Change photo
    static var profilePhotoChange: LocalizedStringResource {
        LocalizedStringResource("profile.photo.change", defaultValue: "Change photo", locale: L10n.locale, bundle: .main)
    }

    /// Choose photo
    static var profilePhotoChoose: LocalizedStringResource {
        LocalizedStringResource("profile.photo.choose", defaultValue: "Choose photo", locale: L10n.locale, bundle: .main)
    }

    /// Remove
    static var profilePhotoRemove: LocalizedStringResource {
        LocalizedStringResource("profile.photo.remove", defaultValue: "Remove", locale: L10n.locale, bundle: .main)
    }

    /// Remove profile photo
    static var profilePhotoRemoveA11y: LocalizedStringResource {
        LocalizedStringResource("profile.photo.removeA11y", defaultValue: "Remove profile photo", locale: L10n.locale, bundle: .main)
    }

    /// Remove photo
    static var profilePhotoRemoveConfirmButton: LocalizedStringResource {
        LocalizedStringResource("profile.photo.removeConfirmButton", defaultValue: "Remove photo", locale: L10n.locale, bundle: .main)
    }

    /// Your initials will show instead. You can choose a new photo anytime.
    static var profilePhotoRemoveConfirmMessage: LocalizedStringResource {
        LocalizedStringResource("profile.photo.removeConfirmMessage", defaultValue: "Your initials will show instead. You can choose a new photo anytime.", locale: L10n.locale, bundle: .main)
    }

    /// Remove your profile photo?
    static var profilePhotoRemoveConfirmTitle: LocalizedStringResource {
        LocalizedStringResource("profile.photo.removeConfirmTitle", defaultValue: "Remove your profile photo?", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t remove your photo. Check your connection.
    static var profilePhotoRemoveFailed: LocalizedStringResource {
        LocalizedStringResource("profile.photo.removeFailed", defaultValue: "Couldn’t remove your photo. Check your connection.", locale: L10n.locale, bundle: .main)
    }

    /// Profile photo removed
    static var profilePhotoRemovedToast: LocalizedStringResource {
        LocalizedStringResource("profile.photo.removedToast", defaultValue: "Profile photo removed", locale: L10n.locale, bundle: .main)
    }

    /// Profile photo updated
    static var profilePhotoUpdatedToast: LocalizedStringResource {
        LocalizedStringResource("profile.photo.updatedToast", defaultValue: "Profile photo updated", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t upload your photo. Check your connection.
    static var profilePhotoUploadFailed: LocalizedStringResource {
        LocalizedStringResource("profile.photo.uploadFailed", defaultValue: "Couldn’t upload your photo. Check your connection.", locale: L10n.locale, bundle: .main)
    }

    /// Personal info
    static var profileSectionPersonal: LocalizedStringResource {
        LocalizedStringResource("profile.section.personal", defaultValue: "Personal info", locale: L10n.locale, bundle: .main)
    }

    /// Add recurring payment
    static var recurringAdd: LocalizedStringResource {
        LocalizedStringResource("recurring.add", defaultValue: "Add recurring payment", locale: L10n.locale, bundle: .main)
    }

    /// Add rent, bills, or subscriptions. I’ll remind you before each payment is due.
    static var recurringEmptyMessage: LocalizedStringResource {
        LocalizedStringResource("recurring.empty.message", defaultValue: "Add rent, bills, or subscriptions. I’ll remind you before each payment is due.", locale: L10n.locale, bundle: .main)
    }

    /// No recurring payments
    static var recurringEmptyTitle: LocalizedStringResource {
        LocalizedStringResource("recurring.empty.title", defaultValue: "No recurring payments", locale: L10n.locale, bundle: .main)
    }

    /// I noticed
    static var recurringPriceIncreaseBadge: LocalizedStringResource {
        LocalizedStringResource("recurring.priceIncrease.badge", defaultValue: "I noticed", locale: L10n.locale, bundle: .main)
    }

    /// You were charged %1$@ this month instead of %2$@. That’s %3$@ more a year. Want me to remind you before the next charge?
    static func recurringPriceIncreaseMessage(newAmount: String, previousAmount: String, yearlyDifference: String) -> LocalizedStringResource {
        LocalizedStringResource("recurring.priceIncrease.message", defaultValue: "You were charged \(newAmount) this month instead of \(previousAmount). That’s \(yearlyDifference) more a year. Want me to remind you before the next charge?", locale: L10n.locale, bundle: .main)
    }

    /// Remind me
    static var recurringPriceIncreaseRemind: LocalizedStringResource {
        LocalizedStringResource("recurring.priceIncrease.remind", defaultValue: "Remind me", locale: L10n.locale, bundle: .main)
    }

    /// %@ went up
    static func recurringPriceIncreaseTitle(paymentTitle: String) -> LocalizedStringResource {
        LocalizedStringResource("recurring.priceIncrease.title", defaultValue: "\(paymentTitle) went up", locale: L10n.locale, bundle: .main)
    }

    /// Every other %@
    static func recurringRowBiweekly(weekday: String) -> LocalizedStringResource {
        LocalizedStringResource("recurring.row.biweekly", defaultValue: "Every other \(weekday)", locale: L10n.locale, bundle: .main)
    }

    /// Monthly on day %@
    static func recurringRowMonthly(dayOfMonth: String) -> LocalizedStringResource {
        LocalizedStringResource("recurring.row.monthly", defaultValue: "Monthly on day \(dayOfMonth)", locale: L10n.locale, bundle: .main)
    }

    /// %@ · Paused
    static func recurringRowPaused(schedule: String) -> LocalizedStringResource {
        LocalizedStringResource("recurring.row.paused", defaultValue: "\(schedule) · Paused", locale: L10n.locale, bundle: .main)
    }

    /// Twice a month · next %@
    static func recurringRowSemimonthly(date: String) -> LocalizedStringResource {
        LocalizedStringResource("recurring.row.semimonthly", defaultValue: "Twice a month · next \(date)", locale: L10n.locale, bundle: .main)
    }

    /// Amount varies · %@
    static func recurringRowVariable(paidDate: String) -> LocalizedStringResource {
        LocalizedStringResource("recurring.row.variable", defaultValue: "Amount varies · \(paidDate)", locale: L10n.locale, bundle: .main)
    }

    /// Every %@
    static func recurringRowWeekly(weekday: String) -> LocalizedStringResource {
        LocalizedStringResource("recurring.row.weekly", defaultValue: "Every \(weekday)", locale: L10n.locale, bundle: .main)
    }

    /// Yearly on %@
    static func recurringRowYearly(date: String) -> LocalizedStringResource {
        LocalizedStringResource("recurring.row.yearly", defaultValue: "Yearly on \(date)", locale: L10n.locale, bundle: .main)
    }

    /// Paid this month
    static var recurringSectionPaidThisMonth: LocalizedStringResource {
        LocalizedStringResource("recurring.section.paidThisMonth", defaultValue: "Paid this month", locale: L10n.locale, bundle: .main)
    }

    /// Paused
    static var recurringSectionPaused: LocalizedStringResource {
        LocalizedStringResource("recurring.section.paused", defaultValue: "Paused", locale: L10n.locale, bundle: .main)
    }

    /// Upcoming
    static var recurringSectionUpcoming: LocalizedStringResource {
        LocalizedStringResource("recurring.section.upcoming", defaultValue: "Upcoming", locale: L10n.locale, bundle: .main)
    }

    /// %@ of your income
    static func recurringSummaryIncomeShare(incomeShare: String) -> LocalizedStringResource {
        LocalizedStringResource("recurring.summary.incomeShare", defaultValue: "\(incomeShare) of your income", locale: L10n.locale, bundle: .main)
    }

    /// Monthly recurring payments
    static var recurringSummaryLabel: LocalizedStringResource {
        LocalizedStringResource("recurring.summary.label", defaultValue: "Monthly recurring payments", locale: L10n.locale, bundle: .main)
    }

    /// %lld payments
    static func recurringSummaryPaymentCount(activeCount: Int) -> LocalizedStringResource {
        LocalizedStringResource("recurring.summary.paymentCount", defaultValue: "\(activeCount) payments", locale: L10n.locale, bundle: .main)
    }

    /// Recurring
    static var recurringTitle: LocalizedStringResource {
        LocalizedStringResource("recurring.title", defaultValue: "Recurring", locale: L10n.locale, bundle: .main)
    }

    /// I’ll remind you %lld days before it’s due
    static func recurringToastRemindDaysBefore(days: Int) -> LocalizedStringResource {
        LocalizedStringResource("recurring.toast.remindDaysBefore", defaultValue: "I’ll remind you \(days) days before it’s due", locale: L10n.locale, bundle: .main)
    }

    /// I’ll remind you on the due date
    static var recurringToastRemindOnDueDate: LocalizedStringResource {
        LocalizedStringResource("recurring.toast.remindOnDueDate", defaultValue: "I’ll remind you on the due date", locale: L10n.locale, bundle: .main)
    }

    /// Records this payment.
    static var recurringUpcomingRecordHint: LocalizedStringResource {
        LocalizedStringResource("recurring.upcoming.recordHint", defaultValue: "Records this payment.", locale: L10n.locale, bundle: .main)
    }

    /// %@M
    static func reportAxisMillions(number: String) -> LocalizedStringResource {
        LocalizedStringResource("report.axis.millions", defaultValue: "\(number)M", locale: L10n.locale, bundle: .main)
    }

    /// %@K
    static func reportAxisThousands(number: String) -> LocalizedStringResource {
        LocalizedStringResource("report.axis.thousands", defaultValue: "\(number)K", locale: L10n.locale, bundle: .main)
    }

    /// %lld months
    static func reportCaptionMonths(monthCount: Int) -> LocalizedStringResource {
        LocalizedStringResource("report.caption.months", defaultValue: "\(monthCount) months", locale: L10n.locale, bundle: .main)
    }

    /// 7 days
    static var reportCaptionSevenDays: LocalizedStringResource {
        LocalizedStringResource("report.caption.sevenDays", defaultValue: "7 days", locale: L10n.locale, bundle: .main)
    }

    /// No expenses in this period.
    static var reportCategoriesEmpty: LocalizedStringResource {
        LocalizedStringResource("report.categories.empty", defaultValue: "No expenses in this period.", locale: L10n.locale, bundle: .main)
    }

    /// Other
    static var reportCategoriesOtherSlice: LocalizedStringResource {
        LocalizedStringResource("report.categories.otherSlice", defaultValue: "Other", locale: L10n.locale, bundle: .main)
    }

    /// %@ spending
    static func reportCategoriesScopeMonth(monthName: String) -> LocalizedStringResource {
        LocalizedStringResource("report.categories.scopeMonth", defaultValue: "\(monthName) spending", locale: L10n.locale, bundle: .main)
    }

    /// Spending in the last 7 days
    static var reportCategoriesScopeWeek: LocalizedStringResource {
        LocalizedStringResource("report.categories.scopeWeek", defaultValue: "Spending in the last 7 days", locale: L10n.locale, bundle: .main)
    }

    /// %@ spending
    static func reportCategoriesScopeYear(year: String) -> LocalizedStringResource {
        LocalizedStringResource("report.categories.scopeYear", defaultValue: "\(year) spending", locale: L10n.locale, bundle: .main)
    }

    /// Total
    static var reportCategoriesTotal: LocalizedStringResource {
        LocalizedStringResource("report.categories.total", defaultValue: "Total", locale: L10n.locale, bundle: .main)
    }

    /// Amount
    static var reportChartAmountAxis: LocalizedStringResource {
        LocalizedStringResource("report.chart.amountAxis", defaultValue: "Amount", locale: L10n.locale, bundle: .main)
    }

    /// Day
    static var reportChartDayAxis: LocalizedStringResource {
        LocalizedStringResource("report.chart.dayAxis", defaultValue: "Day", locale: L10n.locale, bundle: .main)
    }

    /// Series
    static var reportChartSeriesAxis: LocalizedStringResource {
        LocalizedStringResource("report.chart.seriesAxis", defaultValue: "Series", locale: L10n.locale, bundle: .main)
    }

    /// Type
    static var reportChartTypeAxis: LocalizedStringResource {
        LocalizedStringResource("report.chart.typeAxis", defaultValue: "Type", locale: L10n.locale, bundle: .main)
    }

    /// Income and expenses, %1$@. %2$@: income %3$@, expenses %4$@.
    static func reportIncomeExpenseA11ySummary(rangeCaption: String, currentPeriodName: String, income: String, expense: String) -> LocalizedStringResource {
        LocalizedStringResource("report.incomeExpense.a11ySummary", defaultValue: "Income and expenses, \(rangeCaption). \(currentPeriodName): income \(income), expenses \(expense).", locale: L10n.locale, bundle: .main)
    }

    /// Income and expenses
    static var reportIncomeExpenseTitle: LocalizedStringResource {
        LocalizedStringResource("report.incomeExpense.title", defaultValue: "Income and expenses", locale: L10n.locale, bundle: .main)
    }

    /// %lld transactions
    static func reportMerchantsCount(count: Int) -> LocalizedStringResource {
        LocalizedStringResource("report.merchants.count", defaultValue: "\(count) transactions", locale: L10n.locale, bundle: .main)
    }

    /// No spending in this period.
    static var reportMerchantsEmpty: LocalizedStringResource {
        LocalizedStringResource("report.merchants.empty", defaultValue: "No spending in this period.", locale: L10n.locale, bundle: .main)
    }

    /// Where you spent the most
    static var reportMerchantsHeader: LocalizedStringResource {
        LocalizedStringResource("report.merchants.header", defaultValue: "Where you spent the most", locale: L10n.locale, bundle: .main)
    }

    /// Period
    static var reportPeriodLabel: LocalizedStringResource {
        LocalizedStringResource("report.period.label", defaultValue: "Period", locale: L10n.locale, bundle: .main)
    }

    /// Month
    static var reportPeriodMonth: LocalizedStringResource {
        LocalizedStringResource("report.period.month", defaultValue: "Month", locale: L10n.locale, bundle: .main)
    }

    /// Week
    static var reportPeriodWeek: LocalizedStringResource {
        LocalizedStringResource("report.period.week", defaultValue: "Week", locale: L10n.locale, bundle: .main)
    }

    /// Year
    static var reportPeriodYear: LocalizedStringResource {
        LocalizedStringResource("report.period.year", defaultValue: "Year", locale: L10n.locale, bundle: .main)
    }

    /// Net
    static var reportSummaryNet: LocalizedStringResource {
        LocalizedStringResource("report.summary.net", defaultValue: "Net", locale: L10n.locale, bundle: .main)
    }

    /// Savings rate
    static var reportSummarySavingsRate: LocalizedStringResource {
        LocalizedStringResource("report.summary.savingsRate", defaultValue: "Savings rate", locale: L10n.locale, bundle: .main)
    }

    /// %@ report
    static func reportTitleMonth(monthName: String) -> LocalizedStringResource {
        LocalizedStringResource("report.title.month", defaultValue: "\(monthName) report", locale: L10n.locale, bundle: .main)
    }

    /// Weekly report
    static var reportTitleWeek: LocalizedStringResource {
        LocalizedStringResource("report.title.week", defaultValue: "Weekly report", locale: L10n.locale, bundle: .main)
    }

    /// %@ report
    static func reportTitleYear(year: String) -> LocalizedStringResource {
        LocalizedStringResource("report.title.year", defaultValue: "\(year) report", locale: L10n.locale, bundle: .main)
    }

    /// Last 7 days
    static var reportTrendSeriesLast7Days: LocalizedStringResource {
        LocalizedStringResource("report.trend.seriesLast7Days", defaultValue: "Last 7 days", locale: L10n.locale, bundle: .main)
    }

    /// Previous 7 days
    static var reportTrendSeriesPrevious7Days: LocalizedStringResource {
        LocalizedStringResource("report.trend.seriesPrevious7Days", defaultValue: "Previous 7 days", locale: L10n.locale, bundle: .main)
    }

    /// Cumulative spending
    static var reportTrendTitle: LocalizedStringResource {
        LocalizedStringResource("report.trend.title", defaultValue: "Cumulative spending", locale: L10n.locale, bundle: .main)
    }

    /// Budget
    static var routerPlansSectionBudget: LocalizedStringResource {
        LocalizedStringResource("router.plansSection.budget", defaultValue: "Budget", locale: L10n.locale, bundle: .main)
    }

    /// Debts
    static var routerPlansSectionDebts: LocalizedStringResource {
        LocalizedStringResource("router.plansSection.debts", defaultValue: "Debts", locale: L10n.locale, bundle: .main)
    }

    /// Goals
    static var routerPlansSectionGoals: LocalizedStringResource {
        LocalizedStringResource("router.plansSection.goals", defaultValue: "Goals", locale: L10n.locale, bundle: .main)
    }

    /// In %lld days
    static func rulesDueDaysLeft(daysLeft: Int) -> LocalizedStringResource {
        LocalizedStringResource("rules.due.daysLeft", defaultValue: "In \(daysLeft) days", locale: L10n.locale, bundle: .main)
    }

    /// Overdue
    static var rulesDueOverdue: LocalizedStringResource {
        LocalizedStringResource("rules.due.overdue", defaultValue: "Overdue", locale: L10n.locale, bundle: .main)
    }

    /// Budget %@
    static func searchCategoryBudgetHidden(hiddenMask: String) -> LocalizedStringResource {
        LocalizedStringResource("search.category.budgetHidden", defaultValue: "Budget \(hiddenMask)", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ of %2$@ budget
    static func searchCategoryBudgetProgress(spent: String, limit: String) -> LocalizedStringResource {
        LocalizedStringResource("search.category.budgetProgress", defaultValue: "\(spent) of \(limit) budget", locale: L10n.locale, bundle: .main)
    }

    /// Opens your budget.
    static var searchCategoryOpenBudgetHint: LocalizedStringResource {
        LocalizedStringResource("search.category.openBudgetHint", defaultValue: "Opens your budget.", locale: L10n.locale, bundle: .main)
    }

    /// %@ this month
    static func searchCategorySpentThisMonth(spent: String) -> LocalizedStringResource {
        LocalizedStringResource("search.category.spentThisMonth", defaultValue: "\(spent) this month", locale: L10n.locale, bundle: .main)
    }

    /// Clear search
    static var searchClearA11y: LocalizedStringResource {
        LocalizedStringResource("search.clearA11y", defaultValue: "Clear search", locale: L10n.locale, bundle: .main)
    }

    /// No transactions found for “%@”. Try a different word or amount.
    static func searchEmptyMessage(query: String) -> LocalizedStringResource {
        LocalizedStringResource("search.empty.message", defaultValue: "No transactions found for “\(query)”. Try a different word or amount.", locale: L10n.locale, bundle: .main)
    }

    /// You can search by description, note, category, account, or amount.
    static var searchHint: LocalizedStringResource {
        LocalizedStringResource("search.hint", defaultValue: "You can search by description, note, category, account, or amount.", locale: L10n.locale, bundle: .main)
    }

    /// %lld more transactions
    static func searchMoreResults(remaining: Int) -> LocalizedStringResource {
        LocalizedStringResource("search.moreResults", defaultValue: "\(remaining) more transactions", locale: L10n.locale, bundle: .main)
    }

    /// Search transactions
    static var searchPlaceholder: LocalizedStringResource {
        LocalizedStringResource("search.placeholder", defaultValue: "Search transactions", locale: L10n.locale, bundle: .main)
    }

    /// Recent search: %@
    static func searchRecentItemA11y(term: String) -> LocalizedStringResource {
        LocalizedStringResource("search.recent.itemA11y", defaultValue: "Recent search: \(term)", locale: L10n.locale, bundle: .main)
    }

    /// Recent searches
    static var searchRecentTitle: LocalizedStringResource {
        LocalizedStringResource("search.recent.title", defaultValue: "Recent searches", locale: L10n.locale, bundle: .main)
    }

    /// All time
    static var searchScopeAllTime: LocalizedStringResource {
        LocalizedStringResource("search.scope.allTime", defaultValue: "All time", locale: L10n.locale, bundle: .main)
    }

    /// Date
    static var searchScopeDate: LocalizedStringResource {
        LocalizedStringResource("search.scope.date", defaultValue: "Date", locale: L10n.locale, bundle: .main)
    }

    /// Categories
    static var searchSectionCategories: LocalizedStringResource {
        LocalizedStringResource("search.section.categories", defaultValue: "Categories", locale: L10n.locale, bundle: .main)
    }

    /// %1$lld transactions · %2$@
    static func searchSummary(count: Int, period: String) -> LocalizedStringResource {
        LocalizedStringResource("search.summary", defaultValue: "\(count) transactions · \(period)", locale: L10n.locale, bundle: .main)
    }

    /// You can change category budgets in Plans > Budget.
    static var settingsCategoriesFootnote: LocalizedStringResource {
        LocalizedStringResource("settings.categories.footnote", defaultValue: "You can change category budgets in Plans > Budget.", locale: L10n.locale, bundle: .main)
    }

    /// Monthly budget: %@
    static func settingsCategoriesMonthlyBudget(limit: String) -> LocalizedStringResource {
        LocalizedStringResource("settings.categories.monthlyBudget", defaultValue: "Monthly budget: \(limit)", locale: L10n.locale, bundle: .main)
    }

    /// No budget
    static var settingsCategoriesNoBudget: LocalizedStringResource {
        LocalizedStringResource("settings.categories.noBudget", defaultValue: "No budget", locale: L10n.locale, bundle: .main)
    }

    /// Open budget
    static var settingsCategoriesOpenBudget: LocalizedStringResource {
        LocalizedStringResource("settings.categories.openBudget", defaultValue: "Open budget", locale: L10n.locale, bundle: .main)
    }

    /// Categories
    static var settingsCategoriesTitle: LocalizedStringResource {
        LocalizedStringResource("settings.categories.title", defaultValue: "Categories", locale: L10n.locale, bundle: .main)
    }

    /// Account
    static var settingsCsvAccount: LocalizedStringResource {
        LocalizedStringResource("settings.csv.account", defaultValue: "Account", locale: L10n.locale, bundle: .main)
    }

    /// Amount
    static var settingsCsvAmount: LocalizedStringResource {
        LocalizedStringResource("settings.csv.amount", defaultValue: "Amount", locale: L10n.locale, bundle: .main)
    }

    /// Category
    static var settingsCsvCategory: LocalizedStringResource {
        LocalizedStringResource("settings.csv.category", defaultValue: "Category", locale: L10n.locale, bundle: .main)
    }

    /// Currency
    static var settingsCsvCurrency: LocalizedStringResource {
        LocalizedStringResource("settings.csv.currency", defaultValue: "Currency", locale: L10n.locale, bundle: .main)
    }

    /// Date
    static var settingsCsvDate: LocalizedStringResource {
        LocalizedStringResource("settings.csv.date", defaultValue: "Date", locale: L10n.locale, bundle: .main)
    }

    /// Note
    static var settingsCsvNote: LocalizedStringResource {
        LocalizedStringResource("settings.csv.note", defaultValue: "Note", locale: L10n.locale, bundle: .main)
    }

    /// Source
    static var settingsCsvSource: LocalizedStringResource {
        LocalizedStringResource("settings.csv.source", defaultValue: "Source", locale: L10n.locale, bundle: .main)
    }

    /// Added manually
    static var settingsCsvSourceManual: LocalizedStringResource {
        LocalizedStringResource("settings.csv.sourceManual", defaultValue: "Added manually", locale: L10n.locale, bundle: .main)
    }

    /// Time
    static var settingsCsvTime: LocalizedStringResource {
        LocalizedStringResource("settings.csv.time", defaultValue: "Time", locale: L10n.locale, bundle: .main)
    }

    /// Description
    static var settingsCsvTitle: LocalizedStringResource {
        LocalizedStringResource("settings.csv.title", defaultValue: "Description", locale: L10n.locale, bundle: .main)
    }

    /// To account
    static var settingsCsvToAccount: LocalizedStringResource {
        LocalizedStringResource("settings.csv.toAccount", defaultValue: "To account", locale: L10n.locale, bundle: .main)
    }

    /// Type
    static var settingsCsvType: LocalizedStringResource {
        LocalizedStringResource("settings.csv.type", defaultValue: "Type", locale: L10n.locale, bundle: .main)
    }

    /// Euro (€)
    static var settingsCurrencyEur: LocalizedStringResource {
        LocalizedStringResource("settings.currency.eur", defaultValue: "Euro (€)", locale: L10n.locale, bundle: .main)
    }

    /// British pound (£)
    static var settingsCurrencyGbp: LocalizedStringResource {
        LocalizedStringResource("settings.currency.gbp", defaultValue: "British pound (£)", locale: L10n.locale, bundle: .main)
    }

    /// Turkish lira (₺)
    static var settingsCurrencyTry: LocalizedStringResource {
        LocalizedStringResource("settings.currency.try", defaultValue: "Turkish lira (₺)", locale: L10n.locale, bundle: .main)
    }

    /// US dollar ($)
    static var settingsCurrencyUsd: LocalizedStringResource {
        LocalizedStringResource("settings.currency.usd", defaultValue: "US dollar ($)", locale: L10n.locale, bundle: .main)
    }

    /// Delete my account and data
    static var settingsDataDeleteAccount: LocalizedStringResource {
        LocalizedStringResource("settings.data.deleteAccount", defaultValue: "Delete my account and data", locale: L10n.locale, bundle: .main)
    }

    /// Export my data
    static var settingsDataExport: LocalizedStringResource {
        LocalizedStringResource("settings.data.export", defaultValue: "Export my data", locale: L10n.locale, bundle: .main)
    }

    /// yabidi-transactions.csv
    static var settingsDataExportFileName: LocalizedStringResource {
        LocalizedStringResource("settings.data.exportFileName", defaultValue: "yabidi-transactions.csv", locale: L10n.locale, bundle: .main)
    }

    /// CSV · %lld transactions
    static func settingsDataExportSubtitle(transactionCount: Int) -> LocalizedStringResource {
        LocalizedStringResource("settings.data.exportSubtitle", defaultValue: "CSV · \(transactionCount) transactions", locale: L10n.locale, bundle: .main)
    }

    /// Data
    static var settingsDataHeader: LocalizedStringResource {
        LocalizedStringResource("settings.data.header", defaultValue: "Data", locale: L10n.locale, bundle: .main)
    }

    /// Delete account
    static var settingsDeleteAccountConfirmButton: LocalizedStringResource {
        LocalizedStringResource("settings.deleteAccount.confirmButton", defaultValue: "Delete account", locale: L10n.locale, bundle: .main)
    }

    /// Your accounts, transactions, budgets, goals, and debt payoff plans will be permanently deleted. This can’t be undone. If you have a Premium subscription, it isn’t canceled automatically. You can cancel it in the App Store.
    static var settingsDeleteAccountConfirmMessage: LocalizedStringResource {
        LocalizedStringResource("settings.deleteAccount.confirmMessage", defaultValue: "Your accounts, transactions, budgets, goals, and debt payoff plans will be permanently deleted. This can’t be undone. If you have a Premium subscription, it isn’t canceled automatically. You can cancel it in the App Store.", locale: L10n.locale, bundle: .main)
    }

    /// Delete your account and data?
    static var settingsDeleteAccountConfirmTitle: LocalizedStringResource {
        LocalizedStringResource("settings.deleteAccount.confirmTitle", defaultValue: "Delete your account and data?", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t delete account. Check your connection.
    static var settingsDeleteAccountFailedToast: LocalizedStringResource {
        LocalizedStringResource("settings.deleteAccount.failedToast", defaultValue: "Couldn’t delete account. Check your connection.", locale: L10n.locale, bundle: .main)
    }

    /// yabidi %@ · Not financial advice
    static func settingsFooterVersionDisclaimer(appVersion: String) -> LocalizedStringResource {
        LocalizedStringResource("settings.footer.versionDisclaimer", defaultValue: "yabidi \(appVersion) · Not financial advice", locale: L10n.locale, bundle: .main)
    }

    /// Appearance
    static var settingsGeneralAppearance: LocalizedStringResource {
        LocalizedStringResource("settings.general.appearance", defaultValue: "Appearance", locale: L10n.locale, bundle: .main)
    }

    /// Primary currency
    static var settingsGeneralBaseCurrency: LocalizedStringResource {
        LocalizedStringResource("settings.general.baseCurrency", defaultValue: "Primary currency", locale: L10n.locale, bundle: .main)
    }

    /// Country
    static var settingsGeneralCountry: LocalizedStringResource {
        LocalizedStringResource("settings.general.country", defaultValue: "Country", locale: L10n.locale, bundle: .main)
    }

    /// General
    static var settingsGeneralHeader: LocalizedStringResource {
        LocalizedStringResource("settings.general.header", defaultValue: "General", locale: L10n.locale, bundle: .main)
    }

    /// Language
    static var settingsGeneralLanguage: LocalizedStringResource {
        LocalizedStringResource("settings.general.language", defaultValue: "Language", locale: L10n.locale, bundle: .main)
    }

    /// Opens Settings to change the app language
    static var settingsGeneralLanguageHint: LocalizedStringResource {
        LocalizedStringResource("settings.general.languageHint", defaultValue: "Opens Settings to change the app language", locale: L10n.locale, bundle: .main)
    }

    /// Tap + in the top-right corner, or type something like “coffee $5” to the assistant. The assistant shows a card so you can confirm each entry.
    static var settingsHelpAddTransactionBody: LocalizedStringResource {
        LocalizedStringResource("settings.help.addTransaction.body", defaultValue: "Tap + in the top-right corner, or type something like “coffee $5” to the assistant. The assistant shows a card so you can confirm each entry.", locale: L10n.locale, bundle: .main)
    }

    /// How do I add a transaction?
    static var settingsHelpAddTransactionHeading: LocalizedStringResource {
        LocalizedStringResource("settings.help.addTransaction.heading", defaultValue: "How do I add a transaction?", locale: L10n.locale, bundle: .main)
    }

    /// You can export all your transactions as a CSV file from Profile > Data.
    static var settingsHelpDataBody: LocalizedStringResource {
        LocalizedStringResource("settings.help.data.body", defaultValue: "You can export all your transactions as a CSV file from Profile > Data.", locale: L10n.locale, bundle: .main)
    }

    /// Where’s my data?
    static var settingsHelpDataHeading: LocalizedStringResource {
        LocalizedStringResource("settings.help.data.heading", defaultValue: "Where’s my data?", locale: L10n.locale, bundle: .main)
    }

    /// The eye button on Summary turns every amount into ••••. Amounts stay hidden in the app switcher too.
    static var settingsHelpHideAmountsBody: LocalizedStringResource {
        LocalizedStringResource("settings.help.hideAmounts.body", defaultValue: "The eye button on Summary turns every amount into ••••. Amounts stay hidden in the app switcher too.", locale: L10n.locale, bundle: .main)
    }

    /// How do I hide amounts?
    static var settingsHelpHideAmountsHeading: LocalizedStringResource {
        LocalizedStringResource("settings.help.hideAmounts.heading", defaultValue: "How do I hide amounts?", locale: L10n.locale, bundle: .main)
    }

    /// Profile
    static var settingsNavTitle: LocalizedStringResource {
        LocalizedStringResource("settings.navTitle", defaultValue: "Profile", locale: L10n.locale, bundle: .main)
    }

    /// Budget alerts
    static var settingsNotificationsBudgetAlerts: LocalizedStringResource {
        LocalizedStringResource("settings.notifications.budgetAlerts", defaultValue: "Budget alerts", locale: L10n.locale, bundle: .main)
    }

    /// At %@ and when you go over
    static func settingsNotificationsBudgetAlertsSubtitle(threshold: String) -> LocalizedStringResource {
        LocalizedStringResource("settings.notifications.budgetAlertsSubtitle", defaultValue: "At \(threshold) and when you go over", locale: L10n.locale, bundle: .main)
    }

    /// Payment reminders
    static var settingsNotificationsPaymentReminders: LocalizedStringResource {
        LocalizedStringResource("settings.notifications.paymentReminders", defaultValue: "Payment reminders", locale: L10n.locale, bundle: .main)
    }

    /// %lld days before
    static func settingsNotificationsReminderDaysBefore(days: Int) -> LocalizedStringResource {
        LocalizedStringResource("settings.notifications.reminderDaysBefore", defaultValue: "\(days) days before", locale: L10n.locale, bundle: .main)
    }

    /// On the due date
    static var settingsNotificationsReminderOnDueDate: LocalizedStringResource {
        LocalizedStringResource("settings.notifications.reminderOnDueDate", defaultValue: "On the due date", locale: L10n.locale, bundle: .main)
    }

    /// Weekly summary
    static var settingsNotificationsWeeklySummary: LocalizedStringResource {
        LocalizedStringResource("settings.notifications.weeklySummary", defaultValue: "Weekly summary", locale: L10n.locale, bundle: .main)
    }

    /// Sundays at 7 PM
    static var settingsNotificationsWeeklySummarySubtitle: LocalizedStringResource {
        LocalizedStringResource("settings.notifications.weeklySummarySubtitle", defaultValue: "Sundays at 7 PM", locale: L10n.locale, bundle: .main)
    }

    /// Saturdays at 7 PM
    static var settingsNotificationsWeeklySummarySubtitleSaturday: LocalizedStringResource {
        LocalizedStringResource("settings.notifications.weeklySummarySubtitleSaturday", defaultValue: "Saturdays at 7 PM", locale: L10n.locale, bundle: .main)
    }

    /// Active
    static var settingsPremiumActiveBadge: LocalizedStringResource {
        LocalizedStringResource("settings.premium.activeBadge", defaultValue: "Active", locale: L10n.locale, bundle: .main)
    }

    /// Shows Premium plans
    static var settingsPremiumHint: LocalizedStringResource {
        LocalizedStringResource("settings.premium.hint", defaultValue: "Shows Premium plans", locale: L10n.locale, bundle: .main)
    }

    /// yabidi Premium
    static var settingsPremiumTitle: LocalizedStringResource {
        LocalizedStringResource("settings.premium.title", defaultValue: "yabidi Premium", locale: L10n.locale, bundle: .main)
    }

    /// Add your name
    static var settingsProfileAddName: LocalizedStringResource {
        LocalizedStringResource("settings.profile.addName", defaultValue: "Add your name", locale: L10n.locale, bundle: .main)
    }

    /// Edit profile
    static var settingsProfileEdit: LocalizedStringResource {
        LocalizedStringResource("settings.profile.edit", defaultValue: "Edit profile", locale: L10n.locale, bundle: .main)
    }

    /// Your profile
    static var settingsProfileFallbackName: LocalizedStringResource {
        LocalizedStringResource("settings.profile.fallbackName", defaultValue: "Your profile", locale: L10n.locale, bundle: .main)
    }

    /// Opens your profile
    static var settingsProfileHint: LocalizedStringResource {
        LocalizedStringResource("settings.profile.hint", defaultValue: "Opens your profile", locale: L10n.locale, bundle: .main)
    }

    /// Assistant and AI
    static var settingsSecurityAssistant: LocalizedStringResource {
        LocalizedStringResource("settings.security.assistant", defaultValue: "Assistant and AI", locale: L10n.locale, bundle: .main)
    }

    /// Language, data sharing, memory, and chat history
    static var settingsSecurityAssistantSubtitle: LocalizedStringResource {
        LocalizedStringResource("settings.security.assistantSubtitle", defaultValue: "Language, data sharing, memory, and chat history", locale: L10n.locale, bundle: .main)
    }

    /// Lock with Face ID
    static var settingsSecurityFaceIDLock: LocalizedStringResource {
        LocalizedStringResource("settings.security.faceIDLock", defaultValue: "Lock with Face ID", locale: L10n.locale, bundle: .main)
    }

    /// Asks when you open yabidi or return after 5+ minutes
    static var settingsSecurityFaceIDLockSubtitle: LocalizedStringResource {
        LocalizedStringResource("settings.security.faceIDLockSubtitle", defaultValue: "Asks when you open yabidi or return after 5+ minutes", locale: L10n.locale, bundle: .main)
    }

    /// Security & privacy
    static var settingsSecurityHeader: LocalizedStringResource {
        LocalizedStringResource("settings.security.header", defaultValue: "Security & privacy", locale: L10n.locale, bundle: .main)
    }

    /// Hide amounts
    static var settingsSecurityHideAmounts: LocalizedStringResource {
        LocalizedStringResource("settings.security.hideAmounts", defaultValue: "Hide amounts", locale: L10n.locale, bundle: .main)
    }

    /// All amounts show as ••••
    static var settingsSecurityHideAmountsSubtitle: LocalizedStringResource {
        LocalizedStringResource("settings.security.hideAmountsSubtitle", defaultValue: "All amounts show as ••••", locale: L10n.locale, bundle: .main)
    }

    /// iCloud backup
    static var settingsSecurityICloudBackup: LocalizedStringResource {
        LocalizedStringResource("settings.security.iCloudBackup", defaultValue: "iCloud backup", locale: L10n.locale, bundle: .main)
    }

    /// Available with Premium
    static var settingsSecurityICloudBackupLocked: LocalizedStringResource {
        LocalizedStringResource("settings.security.iCloudBackupLocked", defaultValue: "Available with Premium", locale: L10n.locale, bundle: .main)
    }

    /// iCloud backup, available with Premium
    static var settingsSecurityICloudBackupLockedA11y: LocalizedStringResource {
        LocalizedStringResource("settings.security.iCloudBackupLockedA11y", defaultValue: "iCloud backup, available with Premium", locale: L10n.locale, bundle: .main)
    }

    /// Your data is backed up to iCloud
    static var settingsSecurityICloudBackupSubtitle: LocalizedStringResource {
        LocalizedStringResource("settings.security.iCloudBackupSubtitle", defaultValue: "Your data is backed up to iCloud", locale: L10n.locale, bundle: .main)
    }

    /// Sign out
    static var settingsSignOutButton: LocalizedStringResource {
        LocalizedStringResource("settings.signOut.button", defaultValue: "Sign out", locale: L10n.locale, bundle: .main)
    }

    /// Your data stays on this device. When you sign back in, you’ll pick up where you left off.
    static var settingsSignOutConfirmMessageDemo: LocalizedStringResource {
        LocalizedStringResource("settings.signOut.confirmMessageDemo", defaultValue: "Your data stays on this device. When you sign back in, you’ll pick up where you left off.", locale: L10n.locale, bundle: .main)
    }

    /// Your data stays in your account. When you sign back in, you’ll pick up where you left off.
    static var settingsSignOutConfirmMessageLive: LocalizedStringResource {
        LocalizedStringResource("settings.signOut.confirmMessageLive", defaultValue: "Your data stays in your account. When you sign back in, you’ll pick up where you left off.", locale: L10n.locale, bundle: .main)
    }

    /// Sign out?
    static var settingsSignOutConfirmTitle: LocalizedStringResource {
        LocalizedStringResource("settings.signOut.confirmTitle", defaultValue: "Sign out?", locale: L10n.locale, bundle: .main)
    }

    /// Support
    static var settingsSupportHeader: LocalizedStringResource {
        LocalizedStringResource("settings.support.header", defaultValue: "Support", locale: L10n.locale, bundle: .main)
    }

    /// Help & support
    static var settingsSupportHelp: LocalizedStringResource {
        LocalizedStringResource("settings.support.help", defaultValue: "Help & support", locale: L10n.locale, bundle: .main)
    }

    /// Privacy policy
    static var settingsSupportPrivacy: LocalizedStringResource {
        LocalizedStringResource("settings.support.privacy", defaultValue: "Privacy policy", locale: L10n.locale, bundle: .main)
    }

    /// Terms of use
    static var settingsSupportTerms: LocalizedStringResource {
        LocalizedStringResource("settings.support.terms", defaultValue: "Terms of use", locale: L10n.locale, bundle: .main)
    }

    /// about
    static var speechApproximately: LocalizedStringResource {
        LocalizedStringResource("speech.approximately", defaultValue: "about", locale: L10n.locale, bundle: .main)
    }

    /// On-device speech recognition isn’t available for this language. You can dictate with the keyboard’s microphone.
    static var speechErrorLanguage: LocalizedStringResource {
        LocalizedStringResource("speech.error.language", defaultValue: "On-device speech recognition isn’t available for this language. You can dictate with the keyboard’s microphone.", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t turn on the microphone. Another app may be using it.
    static var speechErrorMicrophone: LocalizedStringResource {
        LocalizedStringResource("speech.error.microphone", defaultValue: "Couldn’t turn on the microphone. Another app may be using it.", locale: L10n.locale, bundle: .main)
    }

    /// Microphone or speech recognition access is off. You can turn it on in Settings.
    static var speechErrorPermission: LocalizedStringResource {
        LocalizedStringResource("speech.error.permission", defaultValue: "Microphone or speech recognition access is off. You can turn it on in Settings.", locale: L10n.locale, bundle: .main)
    }

    /// Speech recognition isn’t available right now. Try again in a little while.
    static var speechErrorUnavailable: LocalizedStringResource {
        LocalizedStringResource("speech.error.unavailable", defaultValue: "Speech recognition isn’t available right now. Try again in a little while.", locale: L10n.locale, bundle: .main)
    }

    /// Amounts are hidden, so I didn’t read them out.
    static var speechHiddenNotice: LocalizedStringResource {
        LocalizedStringResource("speech.hiddenNotice", defaultValue: "Amounts are hidden, so I didn’t read them out.", locale: L10n.locale, bundle: .main)
    }

    /// Add split
    static var splitAddPart: LocalizedStringResource {
        LocalizedStringResource("split.addPart", defaultValue: "Add split", locale: L10n.locale, bundle: .main)
    }

    /// I moved the detergent and paper towels from your receipt to Housing. You can change this.
    static var splitAiNote: LocalizedStringResource {
        LocalizedStringResource("split.aiNote", defaultValue: "I moved the detergent and paper towels from your receipt to Housing. You can change this.", locale: L10n.locale, bundle: .main)
    }

    /// Split not saved
    static var splitDiscardTitle: LocalizedStringResource {
        LocalizedStringResource("split.discard.title", defaultValue: "Split not saved", locale: L10n.locale, bundle: .main)
    }

    /// Over by
    static var splitOver: LocalizedStringResource {
        LocalizedStringResource("split.over", defaultValue: "Over by", locale: L10n.locale, bundle: .main)
    }

    /// Amount for %@
    static func splitPartAmountA11y(categoryName: String) -> LocalizedStringResource {
        LocalizedStringResource("split.part.amountA11y", defaultValue: "Amount for \(categoryName)", locale: L10n.locale, bundle: .main)
    }

    /// Changes the category or removes this split.
    static var splitPartCategoryHint: LocalizedStringResource {
        LocalizedStringResource("split.part.categoryHint", defaultValue: "Changes the category or removes this split.", locale: L10n.locale, bundle: .main)
    }

    /// Remove split
    static var splitPartRemove: LocalizedStringResource {
        LocalizedStringResource("split.part.remove", defaultValue: "Remove split", locale: L10n.locale, bundle: .main)
    }

    /// Remaining
    static var splitRemaining: LocalizedStringResource {
        LocalizedStringResource("split.remaining", defaultValue: "Remaining", locale: L10n.locale, bundle: .main)
    }

    /// Save split
    static var splitSave: LocalizedStringResource {
        LocalizedStringResource("split.save", defaultValue: "Save split", locale: L10n.locale, bundle: .main)
    }

    /// Split transaction
    static var splitTitle: LocalizedStringResource {
        LocalizedStringResource("split.title", defaultValue: "Split transaction", locale: L10n.locale, bundle: .main)
    }

    /// Split into %lld transactions
    static func splitToastDone(partCount: Int) -> LocalizedStringResource {
        LocalizedStringResource("split.toast.done", defaultValue: "Split into \(partCount) transactions", locale: L10n.locale, bundle: .main)
    }

    /// Payment issue
    static var subscriptionBadgePaymentIssue: LocalizedStringResource {
        LocalizedStringResource("subscription.badge.paymentIssue", defaultValue: "Payment issue", locale: L10n.locale, bundle: .main)
    }

    /// Trial
    static var subscriptionBadgeTrial: LocalizedStringResource {
        LocalizedStringResource("subscription.badge.trial", defaultValue: "Trial", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ · Ends %2$@
    static func subscriptionDetailEnds(plan: String, date: String) -> LocalizedStringResource {
        LocalizedStringResource("subscription.detail.ends", defaultValue: "\(plan) · Ends \(date)", locale: L10n.locale, bundle: .main)
    }

    /// Payment failed · Access until %@
    static func subscriptionDetailGracePeriod(date: String) -> LocalizedStringResource {
        LocalizedStringResource("subscription.detail.gracePeriod", defaultValue: "Payment failed · Access until \(date)", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ · Renews %2$@
    static func subscriptionDetailRenews(plan: String, date: String) -> LocalizedStringResource {
        LocalizedStringResource("subscription.detail.renews", defaultValue: "\(plan) · Renews \(date)", locale: L10n.locale, bundle: .main)
    }

    /// Free trial · Ends %@
    static func subscriptionDetailTrialEnds(date: String) -> LocalizedStringResource {
        LocalizedStringResource("subscription.detail.trialEnds", defaultValue: "Free trial · Ends \(date)", locale: L10n.locale, bundle: .main)
    }

    /// Free trial · Paid plan starts %@
    static func subscriptionDetailTrialRenews(date: String) -> LocalizedStringResource {
        LocalizedStringResource("subscription.detail.trialRenews", defaultValue: "Free trial · Paid plan starts \(date)", locale: L10n.locale, bundle: .main)
    }

    /// The App Store couldn’t complete the purchase. Try again in a little while.
    static var subscriptionErrorGeneric: LocalizedStringResource {
        LocalizedStringResource("subscription.error.generic", defaultValue: "The App Store couldn’t complete the purchase. Try again in a little while.", locale: L10n.locale, bundle: .main)
    }

    /// Your purchase was verified, but the subscription isn’t active yet. Try Restore Purchases.
    static var subscriptionErrorNotActiveAfterPurchase: LocalizedStringResource {
        LocalizedStringResource("subscription.error.notActiveAfterPurchase", defaultValue: "Your purchase was verified, but the subscription isn’t active yet. Try Restore Purchases.", locale: L10n.locale, bundle: .main)
    }

    /// This subscription isn’t available in your region’s App Store.
    static var subscriptionErrorNotInStorefront: LocalizedStringResource {
        LocalizedStringResource("subscription.error.notInStorefront", defaultValue: "This subscription isn’t available in your region’s App Store.", locale: L10n.locale, bundle: .main)
    }

    /// This plan can’t be purchased right now. Try again in a little while.
    static var subscriptionErrorProductUnavailable: LocalizedStringResource {
        LocalizedStringResource("subscription.error.productUnavailable", defaultValue: "This plan can’t be purchased right now. Try again in a little while.", locale: L10n.locale, bundle: .main)
    }

    /// Purchases are turned off on this device. Check your Screen Time settings.
    static var subscriptionErrorPurchaseNotAllowed: LocalizedStringResource {
        LocalizedStringResource("subscription.error.purchaseNotAllowed", defaultValue: "Purchases are turned off on this device. Check your Screen Time settings.", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t reach the server. Check your connection and try again.
    static var subscriptionErrorServerUnreachable: LocalizedStringResource {
        LocalizedStringResource("subscription.error.serverUnreachable", defaultValue: "Couldn’t reach the server. Check your connection and try again.", locale: L10n.locale, bundle: .main)
    }

    /// We couldn’t verify the purchase. Try again.
    static var subscriptionErrorUnverified: LocalizedStringResource {
        LocalizedStringResource("subscription.error.unverified", defaultValue: "We couldn’t verify the purchase. Try again.", locale: L10n.locale, bundle: .main)
    }

    /// Free plan · %1$lld/%2$lld messages this month
    static func subscriptionFreeQuota(used: Int, limit: Int) -> LocalizedStringResource {
        LocalizedStringResource("subscription.free.quota", defaultValue: "Free plan · \(used)/\(limit) messages this month", locale: L10n.locale, bundle: .main)
    }

    /// Unlimited assistant, goals and debt planning
    static var subscriptionFreeBenefits: LocalizedStringResource {
        LocalizedStringResource("subscription.free.benefits", defaultValue: "Unlimited assistant, goals and debt planning", locale: L10n.locale, bundle: .main)
    }

    /// Free plan · no message limit
    static var subscriptionFreeUnlimitedMessages: LocalizedStringResource {
        LocalizedStringResource("subscription.free.unlimitedMessages", defaultValue: "Free plan · no message limit", locale: L10n.locale, bundle: .main)
    }

    /// Change or cancel your subscription in the App Store
    static var subscriptionManageHint: LocalizedStringResource {
        LocalizedStringResource("subscription.manage.hint", defaultValue: "Change or cancel your subscription in the App Store", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t save your change
    static var syncToastChangeNotSaved: LocalizedStringResource {
        LocalizedStringResource("sync.toast.changeNotSaved", defaultValue: "Couldn’t save your change", locale: L10n.locale, bundle: .main)
    }

    /// Accounts
    static var tabAccounts: LocalizedStringResource {
        LocalizedStringResource("tab.accounts", defaultValue: "Accounts", locale: L10n.locale, bundle: .main)
    }

    /// Assistant
    static var tabAssistant: LocalizedStringResource {
        LocalizedStringResource("tab.assistant", defaultValue: "Assistant", locale: L10n.locale, bundle: .main)
    }

    /// Plans
    static var tabPlans: LocalizedStringResource {
        LocalizedStringResource("tab.plans", defaultValue: "Plans", locale: L10n.locale, bundle: .main)
    }

    /// Summary
    static var tabSummary: LocalizedStringResource {
        LocalizedStringResource("tab.summary", defaultValue: "Summary", locale: L10n.locale, bundle: .main)
    }

    /// Transactions
    static var tabTransactions: LocalizedStringResource {
        LocalizedStringResource("tab.transactions", defaultValue: "Transactions", locale: L10n.locale, bundle: .main)
    }

    /// Account
    static var txAccountLabel: LocalizedStringResource {
        LocalizedStringResource("tx.accountLabel", defaultValue: "Account", locale: L10n.locale, bundle: .main)
    }

    /// %@: not selected
    static func txAddAccountA11yNotSelected(role: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.add.accountA11yNotSelected", defaultValue: "\(role): not selected", locale: L10n.locale, bundle: .main)
    }

    /// AI suggestion
    static var txAddAiSuggestion: LocalizedStringResource {
        LocalizedStringResource("tx.add.aiSuggestion", defaultValue: "AI suggestion", locale: L10n.locale, bundle: .main)
    }

    /// Amount
    static var txAddAmountLabel: LocalizedStringResource {
        LocalizedStringResource("tx.add.amountLabel", defaultValue: "Amount", locale: L10n.locale, bundle: .main)
    }

    /// Category: %@, suggested by AI
    static func txAddCategoryA11ySuggested(categoryName: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.add.categoryA11ySuggested", defaultValue: "Category: \(categoryName), suggested by AI", locale: L10n.locale, bundle: .main)
    }

    /// Choose an account
    static var txAddChooseAccount: LocalizedStringResource {
        LocalizedStringResource("tx.add.chooseAccount", defaultValue: "Choose an account", locale: L10n.locale, bundle: .main)
    }

    /// Choose a category
    static var txAddChooseCategory: LocalizedStringResource {
        LocalizedStringResource("tx.add.chooseCategory", defaultValue: "Choose a category", locale: L10n.locale, bundle: .main)
    }

    /// Choose a date
    static var txAddChooseDate: LocalizedStringResource {
        LocalizedStringResource("tx.add.chooseDate", defaultValue: "Choose a date", locale: L10n.locale, bundle: .main)
    }

    /// Currency: %@
    static func txAddCurrencyA11y(currencyCode: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.add.currencyA11y", defaultValue: "Currency: \(currencyCode)", locale: L10n.locale, bundle: .main)
    }

    /// Currency
    static var txAddCurrencyLabel: LocalizedStringResource {
        LocalizedStringResource("tx.add.currencyLabel", defaultValue: "Currency", locale: L10n.locale, bundle: .main)
    }

    /// Euro
    static var txAddCurrencyNameEur: LocalizedStringResource {
        LocalizedStringResource("tx.add.currencyName.eur", defaultValue: "Euro", locale: L10n.locale, bundle: .main)
    }

    /// Turkish lira
    static var txAddCurrencyNameTry: LocalizedStringResource {
        LocalizedStringResource("tx.add.currencyName.try", defaultValue: "Turkish lira", locale: L10n.locale, bundle: .main)
    }

    /// US dollar
    static var txAddCurrencyNameUsd: LocalizedStringResource {
        LocalizedStringResource("tx.add.currencyName.usd", defaultValue: "US dollar", locale: L10n.locale, bundle: .main)
    }

    /// If you leave without saving, your changes will be lost.
    static var txAddDiscardMessage: LocalizedStringResource {
        LocalizedStringResource("tx.add.discard.message", defaultValue: "If you leave without saving, your changes will be lost.", locale: L10n.locale, bundle: .main)
    }

    /// %lld installments
    static func txAddInstallmentCountA11y(installments: Int) -> LocalizedStringResource {
        LocalizedStringResource("tx.add.installmentCountA11y", defaultValue: "\(installments) installments", locale: L10n.locale, bundle: .main)
    }

    /// Installments are only available on credit cards.
    static var txAddInstallmentNoteCardOnly: LocalizedStringResource {
        LocalizedStringResource("tx.add.installmentNote.cardOnly", defaultValue: "Installments are only available on credit cards.", locale: L10n.locale, bundle: .main)
    }

    /// %1$lld installments · %2$@ total
    static func txAddInstallmentNoteCountTotal(installments: Int, total: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.add.installmentNote.countTotal", defaultValue: "\(installments) installments · \(total) total", locale: L10n.locale, bundle: .main)
    }

    /// Pay in full · %@ statement
    static func txAddInstallmentNotePayInFullStatement(statementMonth: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.add.installmentNote.payInFullStatement", defaultValue: "Pay in full · \(statementMonth) statement", locale: L10n.locale, bundle: .main)
    }

    /// %1$lld × %2$@ · %3$@ total
    static func txAddInstallmentNotePerInstallment(installments: Int, perInstallment: String, total: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.add.installmentNote.perInstallment", defaultValue: "\(installments) × \(perInstallment) · \(total) total", locale: L10n.locale, bundle: .main)
    }

    /// Add a note
    static var txAddNotePlaceholder: LocalizedStringResource {
        LocalizedStringResource("tx.add.notePlaceholder", defaultValue: "Add a note", locale: L10n.locale, bundle: .main)
    }

    /// Like rent, bills, or subscriptions
    static var txAddRecurringExamples: LocalizedStringResource {
        LocalizedStringResource("tx.add.recurring.examples", defaultValue: "Like rent, bills, or subscriptions", locale: L10n.locale, bundle: .main)
    }

    /// Frequency
    static var txAddRecurringFrequency: LocalizedStringResource {
        LocalizedStringResource("tx.add.recurring.frequency", defaultValue: "Frequency", locale: L10n.locale, bundle: .main)
    }

    /// Repeats every 2 weeks
    static var txAddRecurringRepeatsBiweekly: LocalizedStringResource {
        LocalizedStringResource("tx.add.recurring.repeatsBiweekly", defaultValue: "Repeats every 2 weeks", locale: L10n.locale, bundle: .main)
    }

    /// Repeats monthly on day %@
    static func txAddRecurringRepeatsMonthly(dayOfMonth: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.add.recurring.repeatsMonthly", defaultValue: "Repeats monthly on day \(dayOfMonth)", locale: L10n.locale, bundle: .main)
    }

    /// Repeats twice a month
    static var txAddRecurringRepeatsSemimonthly: LocalizedStringResource {
        LocalizedStringResource("tx.add.recurring.repeatsSemimonthly", defaultValue: "Repeats twice a month", locale: L10n.locale, bundle: .main)
    }

    /// Repeats weekly
    static var txAddRecurringRepeatsWeekly: LocalizedStringResource {
        LocalizedStringResource("tx.add.recurring.repeatsWeekly", defaultValue: "Repeats weekly", locale: L10n.locale, bundle: .main)
    }

    /// Repeats yearly
    static var txAddRecurringRepeatsYearly: LocalizedStringResource {
        LocalizedStringResource("tx.add.recurring.repeatsYearly", defaultValue: "Repeats yearly", locale: L10n.locale, bundle: .main)
    }

    /// Recurring
    static var txAddRecurringTitle: LocalizedStringResource {
        LocalizedStringResource("tx.add.recurring.title", defaultValue: "Recurring", locale: L10n.locale, bundle: .main)
    }

    /// Choose a category to save.
    static var txAddSaveHintCategory: LocalizedStringResource {
        LocalizedStringResource("tx.add.saveHint.category", defaultValue: "Choose a category to save.", locale: L10n.locale, bundle: .main)
    }

    /// Choose two different accounts for a transfer.
    static var txAddSaveHintTransfer: LocalizedStringResource {
        LocalizedStringResource("tx.add.saveHint.transfer", defaultValue: "Choose two different accounts for a transfer.", locale: L10n.locale, bundle: .main)
    }

    /// Add transaction
    static var txAddTitle: LocalizedStringResource {
        LocalizedStringResource("tx.add.title", defaultValue: "Add transaction", locale: L10n.locale, bundle: .main)
    }

    /// Description
    static var txAddTitleLabel: LocalizedStringResource {
        LocalizedStringResource("tx.add.titleLabel", defaultValue: "Description", locale: L10n.locale, bundle: .main)
    }

    /// Description (e.g., Trader Joe’s)
    static var txAddTitlePlaceholderExpense: LocalizedStringResource {
        LocalizedStringResource("tx.add.titlePlaceholder.expense", defaultValue: "Description (e.g., Trader Joe’s)", locale: L10n.locale, bundle: .main)
    }

    /// Description (e.g., Paycheck)
    static var txAddTitlePlaceholderIncome: LocalizedStringResource {
        LocalizedStringResource("tx.add.titlePlaceholder.income", defaultValue: "Description (e.g., Paycheck)", locale: L10n.locale, bundle: .main)
    }

    /// Description (optional)
    static var txAddTitlePlaceholderTransfer: LocalizedStringResource {
        LocalizedStringResource("tx.add.titlePlaceholder.transfer", defaultValue: "Description (optional)", locale: L10n.locale, bundle: .main)
    }

    /// Add transaction
    static var txAddAction: LocalizedStringResource {
        LocalizedStringResource("tx.addAction", defaultValue: "Add transaction", locale: L10n.locale, bundle: .main)
    }

    /// Category: %@
    static func txCategoryA11y(categoryName: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.categoryA11y", defaultValue: "Category: \(categoryName)", locale: L10n.locale, bundle: .main)
    }

    /// Category
    static var txCategoryLabel: LocalizedStringResource {
        LocalizedStringResource("tx.categoryLabel", defaultValue: "Category", locale: L10n.locale, bundle: .main)
    }

    /// Clear
    static var txClear: LocalizedStringResource {
        LocalizedStringResource("tx.clear", defaultValue: "Clear", locale: L10n.locale, bundle: .main)
    }

    /// Date
    static var txDateLabel: LocalizedStringResource {
        LocalizedStringResource("tx.dateLabel", defaultValue: "Date", locale: L10n.locale, bundle: .main)
    }

    /// Delete transaction?
    static var txDeleteConfirmTitle: LocalizedStringResource {
        LocalizedStringResource("tx.delete.confirmTitle", defaultValue: "Delete transaction?", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ (%2$@) will be permanently deleted.
    static func txDeleteMessage(title: String, signedAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.delete.message", defaultValue: "\(title) (\(signedAmount)) will be permanently deleted.", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ (%2$@) will be permanently deleted. The attached receipt will be removed too.
    static func txDeleteMessageWithReceipt(title: String, signedAmount: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.delete.messageWithReceipt", defaultValue: "\(title) (\(signedAmount)) will be permanently deleted. The attached receipt will be removed too.", locale: L10n.locale, bundle: .main)
    }

    /// Added by AI
    static var txDetailBadgeAddedByAI: LocalizedStringResource {
        LocalizedStringResource("tx.detail.badge.addedByAI", defaultValue: "Added by AI", locale: L10n.locale, bundle: .main)
    }

    /// From receipt
    static var txDetailBadgeFromReceipt: LocalizedStringResource {
        LocalizedStringResource("tx.detail.badge.fromReceipt", defaultValue: "From receipt", locale: L10n.locale, bundle: .main)
    }

    /// From statement
    static var txDetailBadgeFromStatement: LocalizedStringResource {
        LocalizedStringResource("tx.detail.badge.fromStatement", defaultValue: "From statement", locale: L10n.locale, bundle: .main)
    }

    /// Recurring
    static var txDetailBadgeRecurring: LocalizedStringResource {
        LocalizedStringResource("tx.detail.badge.recurring", defaultValue: "Recurring", locale: L10n.locale, bundle: .main)
    }

    /// Delete transaction
    static var txDetailDelete: LocalizedStringResource {
        LocalizedStringResource("tx.detail.delete", defaultValue: "Delete transaction", locale: L10n.locale, bundle: .main)
    }

    /// %1$lld of %2$lld
    static func txDetailInstallmentProgress(current: Int, total: Int) -> LocalizedStringResource {
        LocalizedStringResource("tx.detail.installmentProgress", defaultValue: "\(current) of \(total)", locale: L10n.locale, bundle: .main)
    }

    /// Single payment
    static var txDetailInstallmentsSingle: LocalizedStringResource {
        LocalizedStringResource("tx.detail.installments.single", defaultValue: "Single payment", locale: L10n.locale, bundle: .main)
    }

    /// More from %@
    static func txDetailMoreFrom(title: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.detail.moreFrom", defaultValue: "More from \(title)", locale: L10n.locale, bundle: .main)
    }

    /// Go back
    static var txDetailNotFoundBack: LocalizedStringResource {
        LocalizedStringResource("tx.detail.notFound.back", defaultValue: "Go back", locale: L10n.locale, bundle: .main)
    }

    /// Matched
    static var txDetailReceiptMatched: LocalizedStringResource {
        LocalizedStringResource("tx.detail.receipt.matched", defaultValue: "Matched", locale: L10n.locale, bundle: .main)
    }

    /// Opens the receipt in the Assistant tab.
    static var txDetailReceiptOpenHint: LocalizedStringResource {
        LocalizedStringResource("tx.detail.receipt.openHint", defaultValue: "Opens the receipt in the Assistant tab.", locale: L10n.locale, bundle: .main)
    }

    /// Read by the assistant
    static var txDetailReceiptRead: LocalizedStringResource {
        LocalizedStringResource("tx.detail.receipt.read", defaultValue: "Read by the assistant", locale: L10n.locale, bundle: .main)
    }

    /// Read by the assistant, amount matches
    static var txDetailReceiptReadMatched: LocalizedStringResource {
        LocalizedStringResource("tx.detail.receipt.readMatched", defaultValue: "Read by the assistant, amount matches", locale: L10n.locale, bundle: .main)
    }

    /// Receipt
    static var txDetailReceiptTitle: LocalizedStringResource {
        LocalizedStringResource("tx.detail.receipt.title", defaultValue: "Receipt", locale: L10n.locale, bundle: .main)
    }

    /// Receipt · 12 items
    static var txDetailReceiptTitleDemo: LocalizedStringResource {
        LocalizedStringResource("tx.detail.receipt.titleDemo", defaultValue: "Receipt · 12 items", locale: L10n.locale, bundle: .main)
    }

    /// This transaction needs review. If the details are correct, mark it as reviewed.
    static var txDetailReviewBanner: LocalizedStringResource {
        LocalizedStringResource("tx.detail.review.banner", defaultValue: "This transaction needs review. If the details are correct, mark it as reviewed.", locale: L10n.locale, bundle: .main)
    }

    /// Mark as reviewed
    static var txDetailReviewConfirm: LocalizedStringResource {
        LocalizedStringResource("tx.detail.review.confirm", defaultValue: "Mark as reviewed", locale: L10n.locale, bundle: .main)
    }

    /// Marked as reviewed
    static var txDetailReviewToast: LocalizedStringResource {
        LocalizedStringResource("tx.detail.review.toast", defaultValue: "Marked as reviewed", locale: L10n.locale, bundle: .main)
    }

    /// Split transaction
    static var txDetailSplit: LocalizedStringResource {
        LocalizedStringResource("tx.detail.split", defaultValue: "Split transaction", locale: L10n.locale, bundle: .main)
    }

    /// Transaction
    static var txDetailTitle: LocalizedStringResource {
        LocalizedStringResource("tx.detail.title", defaultValue: "Transaction", locale: L10n.locale, bundle: .main)
    }

    /// Edit transaction
    static var txEditTitle: LocalizedStringResource {
        LocalizedStringResource("tx.edit.title", defaultValue: "Edit transaction", locale: L10n.locale, bundle: .main)
    }

    /// Account
    static var txFilterChipAccount: LocalizedStringResource {
        LocalizedStringResource("tx.filterChip.account", defaultValue: "Account", locale: L10n.locale, bundle: .main)
    }

    /// Account: %@
    static func txFilterChipAccountA11y(accountTitle: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.filterChip.accountA11y", defaultValue: "Account: \(accountTitle)", locale: L10n.locale, bundle: .main)
    }

    /// %lld accounts
    static func txFilterChipAccountCount(accountCount: Int) -> LocalizedStringResource {
        LocalizedStringResource("tx.filterChip.accountCount", defaultValue: "\(accountCount) accounts", locale: L10n.locale, bundle: .main)
    }

    /// All accounts
    static var txFilterChipAllAccounts: LocalizedStringResource {
        LocalizedStringResource("tx.filterChip.allAccounts", defaultValue: "All accounts", locale: L10n.locale, bundle: .main)
    }

    /// Date: %@
    static func txFilterChipDateA11y(monthTitle: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.filterChip.dateA11y", defaultValue: "Date: \(monthTitle)", locale: L10n.locale, bundle: .main)
    }

    /// Month: %@
    static func txFilterChipMonthA11y(monthTitle: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.filterChip.monthA11y", defaultValue: "Month: \(monthTitle)", locale: L10n.locale, bundle: .main)
    }

    /// Pay in full
    static var txInstallmentsPayInFull: LocalizedStringResource {
        LocalizedStringResource("tx.installments.payInFull", defaultValue: "Pay in full", locale: L10n.locale, bundle: .main)
    }

    /// Installments
    static var txInstallmentsLabel: LocalizedStringResource {
        LocalizedStringResource("tx.installmentsLabel", defaultValue: "Installments", locale: L10n.locale, bundle: .main)
    }

    /// Type
    static var txKindLabel: LocalizedStringResource {
        LocalizedStringResource("tx.kindLabel", defaultValue: "Type", locale: L10n.locale, bundle: .main)
    }

    /// Clear filters
    static var txListClearFilter: LocalizedStringResource {
        LocalizedStringResource("tx.list.clearFilter", defaultValue: "Clear filters", locale: L10n.locale, bundle: .main)
    }

    /// Clear filters
    static var txListClearFiltersA11y: LocalizedStringResource {
        LocalizedStringResource("tx.list.clearFiltersA11y", defaultValue: "Clear filters", locale: L10n.locale, bundle: .main)
    }

    /// Duplicate
    static var txListDuplicate: LocalizedStringResource {
        LocalizedStringResource("tx.list.duplicate", defaultValue: "Duplicate", locale: L10n.locale, bundle: .main)
    }

    /// Add your first expense or upload a statement. I’ll sort your transactions into categories.
    static var txListEmptyMessage: LocalizedStringResource {
        LocalizedStringResource("tx.list.empty.message", defaultValue: "Add your first expense or upload a statement. I’ll sort your transactions into categories.", locale: L10n.locale, bundle: .main)
    }

    /// Scan a receipt
    static var txListEmptyScanReceipt: LocalizedStringResource {
        LocalizedStringResource("tx.list.empty.scanReceipt", defaultValue: "Scan a receipt", locale: L10n.locale, bundle: .main)
    }

    /// No transactions yet
    static var txListEmptyTitle: LocalizedStringResource {
        LocalizedStringResource("tx.list.empty.title", defaultValue: "No transactions yet", locale: L10n.locale, bundle: .main)
    }

    /// Type “Coffee $5”
    static var txListEmptyTypeExample: LocalizedStringResource {
        LocalizedStringResource("tx.list.empty.typeExample", defaultValue: "Type “Coffee $5”", locale: L10n.locale, bundle: .main)
    }

    /// Upload a statement
    static var txListEmptyUploadStatement: LocalizedStringResource {
        LocalizedStringResource("tx.list.empty.uploadStatement", defaultValue: "Upload a statement", locale: L10n.locale, bundle: .main)
    }

    /// Filter
    static var txListFilterButton: LocalizedStringResource {
        LocalizedStringResource("tx.list.filterButton", defaultValue: "Filter", locale: L10n.locale, bundle: .main)
    }

    /// Filter, %lld filters applied
    static func txListFilterButtonActive(activeFilterCount: Int) -> LocalizedStringResource {
        LocalizedStringResource("tx.list.filterButtonActive", defaultValue: "Filter, \(activeFilterCount) filters applied", locale: L10n.locale, bundle: .main)
    }

    /// No transactions match these filters.
    static var txListNoResultsMessage: LocalizedStringResource {
        LocalizedStringResource("tx.list.noResults.message", defaultValue: "No transactions match these filters.", locale: L10n.locale, bundle: .main)
    }

    /// Recurring payments
    static var txListRecurringButton: LocalizedStringResource {
        LocalizedStringResource("tx.list.recurringButton", defaultValue: "Recurring payments", locale: L10n.locale, bundle: .main)
    }

    /// Category
    static var txListSwipeCategory: LocalizedStringResource {
        LocalizedStringResource("tx.list.swipe.category", defaultValue: "Category", locale: L10n.locale, bundle: .main)
    }

    /// Transactions
    static var txListTitle: LocalizedStringResource {
        LocalizedStringResource("tx.list.title", defaultValue: "Transactions", locale: L10n.locale, bundle: .main)
    }

    /// %1$lld transactions added to %2$@
    static func txListSavedElsewhere(count: Int, month: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.list.savedElsewhere", defaultValue: "\(count) transactions added to \(month)", locale: L10n.locale, bundle: .main)
    }

    /// Show
    static var txListSavedElsewhereShow: LocalizedStringResource {
        LocalizedStringResource("tx.list.savedElsewhereShow", defaultValue: "Show", locale: L10n.locale, bundle: .main)
    }

    /// No results
    static var txNoResults: LocalizedStringResource {
        LocalizedStringResource("tx.noResults", defaultValue: "No results", locale: L10n.locale, bundle: .main)
    }

    /// This transaction may have been deleted.
    static var txNotFoundMessage: LocalizedStringResource {
        LocalizedStringResource("tx.notFound.message", defaultValue: "This transaction may have been deleted.", locale: L10n.locale, bundle: .main)
    }

    /// Transaction not found
    static var txNotFoundTitle: LocalizedStringResource {
        LocalizedStringResource("tx.notFound.title", defaultValue: "Transaction not found", locale: L10n.locale, bundle: .main)
    }

    /// Note
    static var txNoteLabel: LocalizedStringResource {
        LocalizedStringResource("tx.noteLabel", defaultValue: "Note", locale: L10n.locale, bundle: .main)
    }

    /// Mark as recurring
    static var txRecurringMake: LocalizedStringResource {
        LocalizedStringResource("tx.recurring.make", defaultValue: "Mark as recurring", locale: L10n.locale, bundle: .main)
    }

    /// Remove from recurring
    static var txRecurringRemove: LocalizedStringResource {
        LocalizedStringResource("tx.recurring.remove", defaultValue: "Remove from recurring", locale: L10n.locale, bundle: .main)
    }

    /// Marked as recurring
    static var txRecurringToastMade: LocalizedStringResource {
        LocalizedStringResource("tx.recurring.toast.made", defaultValue: "Marked as recurring", locale: L10n.locale, bundle: .main)
    }

    /// Removed from recurring
    static var txRecurringToastRemoved: LocalizedStringResource {
        LocalizedStringResource("tx.recurring.toast.removed", defaultValue: "Removed from recurring", locale: L10n.locale, bundle: .main)
    }

    /// Category changed to %@
    static func txToastCategoryChanged(categoryName: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.toast.categoryChanged", defaultValue: "Category changed to \(categoryName)", locale: L10n.locale, bundle: .main)
    }

    /// Deleted · %@
    static func txToastDeleted(title: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.toast.deleted", defaultValue: "Deleted · \(title)", locale: L10n.locale, bundle: .main)
    }

    /// Duplicated · %@
    static func txToastDuplicated(title: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.toast.duplicated", defaultValue: "Duplicated · \(title)", locale: L10n.locale, bundle: .main)
    }

    /// Saved · %@
    static func txToastSaved(title: String) -> LocalizedStringResource {
        LocalizedStringResource("tx.toast.saved", defaultValue: "Saved · \(title)", locale: L10n.locale, bundle: .main)
    }

    /// From
    static var txTransferFrom: LocalizedStringResource {
        LocalizedStringResource("tx.transfer.from", defaultValue: "From", locale: L10n.locale, bundle: .main)
    }

    /// To
    static var txTransferTo: LocalizedStringResource {
        LocalizedStringResource("tx.transfer.to", defaultValue: "To", locale: L10n.locale, bundle: .main)
    }

    /// Send now
    static var voiceActionSendNow: LocalizedStringResource {
        LocalizedStringResource("voice.action.sendNow", defaultValue: "Send now", locale: L10n.locale, bundle: .main)
    }

    /// Start listening
    static var voiceActionStartListening: LocalizedStringResource {
        LocalizedStringResource("voice.action.startListening", defaultValue: "Start listening", locale: L10n.locale, bundle: .main)
    }

    /// Stop reading and listen
    static var voiceActionStopSpeaking: LocalizedStringResource {
        LocalizedStringResource("voice.action.stopSpeaking", defaultValue: "Stop reading and listen", locale: L10n.locale, bundle: .main)
    }

    /// Waiting
    static var voiceActionWaiting: LocalizedStringResource {
        LocalizedStringResource("voice.action.waiting", defaultValue: "Waiting", locale: L10n.locale, bundle: .main)
    }

    /// When you stop talking, I send what you said and read the answer out loud.
    static var voiceBenefitAutoSend: LocalizedStringResource {
        LocalizedStringResource("voice.benefit.autoSend", defaultValue: "When you stop talking, I send what you said and read the answer out loud.", locale: L10n.locale, bundle: .main)
    }

    /// What you say shows up as text before it’s sent, so you can fix it.
    static var voiceBenefitEditBeforeSend: LocalizedStringResource {
        LocalizedStringResource("voice.benefit.editBeforeSend", defaultValue: "What you say shows up as text before it’s sent, so you can fix it.", locale: L10n.locale, bundle: .main)
    }

    /// Tap while I’m reading and I’ll stop and listen.
    static var voiceBenefitInterrupt: LocalizedStringResource {
        LocalizedStringResource("voice.benefit.interrupt", defaultValue: "Tap while I’m reading and I’ll stop and listen.", locale: L10n.locale, bundle: .main)
    }

    /// Only the transcribed text is sent.
    static var voiceBenefitTextOnly: LocalizedStringResource {
        LocalizedStringResource("voice.benefit.textOnly", defaultValue: "Only the transcribed text is sent.", locale: L10n.locale, bundle: .main)
    }

    /// End voice chat
    static var voiceClose: LocalizedStringResource {
        LocalizedStringResource("voice.close", defaultValue: "End voice chat", locale: L10n.locale, bundle: .main)
    }

    /// Continue on the consent screen.
    static var voiceDetailConsent: LocalizedStringResource {
        LocalizedStringResource("voice.detail.consent", defaultValue: "Continue on the consent screen.", locale: L10n.locale, bundle: .main)
    }

    /// Speak. I’ll send it when you stop.
    static var voiceDetailListening: LocalizedStringResource {
        LocalizedStringResource("voice.detail.listening", defaultValue: "Speak. I’ll send it when you stop.", locale: L10n.locale, bundle: .main)
    }

    /// Tap the microphone to continue.
    static var voiceDetailPaused: LocalizedStringResource {
        LocalizedStringResource("voice.detail.paused", defaultValue: "Tap the microphone to continue.", locale: L10n.locale, bundle: .main)
    }

    /// With Premium, you can talk as much as you like.
    static var voiceDetailQuota: LocalizedStringResource {
        LocalizedStringResource("voice.detail.quota", defaultValue: "With Premium, you can talk as much as you like.", locale: L10n.locale, bundle: .main)
    }

    /// Tap to interrupt.
    static var voiceDetailSpeaking: LocalizedStringResource {
        LocalizedStringResource("voice.detail.speaking", defaultValue: "Tap to interrupt.", locale: L10n.locale, bundle: .main)
    }

    /// Then I’ll keep listening.
    static var voiceDetailWaitingForCard: LocalizedStringResource {
        LocalizedStringResource("voice.detail.waitingForCard", defaultValue: "Then I’ll keep listening.", locale: L10n.locale, bundle: .main)
    }

    /// Voice chat ended
    static var voiceEnded: LocalizedStringResource {
        LocalizedStringResource("voice.ended", defaultValue: "Voice chat ended", locale: L10n.locale, bundle: .main)
    }

    /// Allow microphone
    static var voicePermissionAllow: LocalizedStringResource {
        LocalizedStringResource("voice.permission.allow", defaultValue: "Allow microphone", locale: L10n.locale, bundle: .main)
    }

    /// To dictate and use voice chat, allow yabidi to use the microphone and speech recognition in Settings.
    static var voicePermissionDeniedMessage: LocalizedStringResource {
        LocalizedStringResource("voice.permission.deniedMessage", defaultValue: "To dictate and use voice chat, allow yabidi to use the microphone and speech recognition in Settings.", locale: L10n.locale, bundle: .main)
    }

    /// Microphone access is off
    static var voicePermissionDeniedTitle: LocalizedStringResource {
        LocalizedStringResource("voice.permission.deniedTitle", defaultValue: "Microphone access is off", locale: L10n.locale, bundle: .main)
    }

    /// I transcribe what you say on your phone. Your recording never leaves your phone.
    static var voicePermissionMessage: LocalizedStringResource {
        LocalizedStringResource("voice.permission.message", defaultValue: "I transcribe what you say on your phone. Your recording never leaves your phone.", locale: L10n.locale, bundle: .main)
    }

    /// Open Settings
    static var voicePermissionOpenSettings: LocalizedStringResource {
        LocalizedStringResource("voice.permission.openSettings", defaultValue: "Open Settings", locale: L10n.locale, bundle: .main)
    }

    /// Only a basic voice is installed for this language. You can download a higher-quality %@ voice in Settings › Accessibility › Spoken Content › Voices.
    static func voiceQualityHintMessage(languageName: String) -> LocalizedStringResource {
        LocalizedStringResource("voice.qualityHint.message", defaultValue: "Only a basic voice is installed for this language. You can download a higher-quality \(languageName) voice in Settings › Accessibility › Spoken Content › Voices.", locale: L10n.locale, bundle: .main)
    }

    /// A more natural voice
    static var voiceQualityHintTitle: LocalizedStringResource {
        LocalizedStringResource("voice.qualityHint.title", defaultValue: "A more natural voice", locale: L10n.locale, bundle: .main)
    }

    /// Your consent is needed
    static var voiceStatusConsent: LocalizedStringResource {
        LocalizedStringResource("voice.status.consent", defaultValue: "Your consent is needed", locale: L10n.locale, bundle: .main)
    }

    /// Couldn’t recognize speech
    static var voiceStatusError: LocalizedStringResource {
        LocalizedStringResource("voice.status.error", defaultValue: "Couldn’t recognize speech", locale: L10n.locale, bundle: .main)
    }

    /// I stopped listening
    static var voiceStatusIdle: LocalizedStringResource {
        LocalizedStringResource("voice.status.idle", defaultValue: "I stopped listening", locale: L10n.locale, bundle: .main)
    }

    /// Listening
    static var voiceStatusListening: LocalizedStringResource {
        LocalizedStringResource("voice.status.listening", defaultValue: "Listening", locale: L10n.locale, bundle: .main)
    }

    /// Sent
    static var voiceStatusSent: LocalizedStringResource {
        LocalizedStringResource("voice.status.sent", defaultValue: "Sent", locale: L10n.locale, bundle: .main)
    }

    /// Speaking
    static var voiceStatusSpeaking: LocalizedStringResource {
        LocalizedStringResource("voice.status.speaking", defaultValue: "Speaking", locale: L10n.locale, bundle: .main)
    }

    /// Turning on the microphone
    static var voiceStatusStarting: LocalizedStringResource {
        LocalizedStringResource("voice.status.starting", defaultValue: "Turning on the microphone", locale: L10n.locale, bundle: .main)
    }

    /// Confirm or cancel the card
    static var voiceStatusWaitingForCard: LocalizedStringResource {
        LocalizedStringResource("voice.status.waitingForCard", defaultValue: "Confirm or cancel the card", locale: L10n.locale, bundle: .main)
    }

    /// See your monthly budget and the categories to keep an eye on.
    static var widgetBudgetDescription: LocalizedStringResource {
        LocalizedStringResource("widget.budget.description", defaultValue: "See your monthly budget and the categories to keep an eye on.", locale: L10n.locale, bundle: .main)
    }

    /// Set one up to see your month here.
    static var widgetBudgetEmptyMessage: LocalizedStringResource {
        LocalizedStringResource("widget.budget.empty.message", defaultValue: "Set one up to see your month here.", locale: L10n.locale, bundle: .main)
    }

    /// No budget yet
    static var widgetBudgetEmptyTitle: LocalizedStringResource {
        LocalizedStringResource("widget.budget.empty.title", defaultValue: "No budget yet", locale: L10n.locale, bundle: .main)
    }

    /// %@ budget
    static func widgetBudgetHeader(monthName: String) -> LocalizedStringResource {
        LocalizedStringResource("widget.budget.header", defaultValue: "\(monthName) budget", locale: L10n.locale, bundle: .main)
    }

    /// Budget
    static var widgetBudgetName: LocalizedStringResource {
        LocalizedStringResource("widget.budget.name", defaultValue: "Budget", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ left · %2$lld days to go
    static func widgetBudgetRemaining(remaining: String, daysLeft: Int) -> LocalizedStringResource {
        LocalizedStringResource("widget.budget.remaining", defaultValue: "\(remaining) left · \(daysLeft) days to go", locale: L10n.locale, bundle: .main)
    }

    /// %1$@ left, %2$lld days to go
    static func widgetBudgetRemainingA11y(remaining: String, daysLeft: Int) -> LocalizedStringResource {
        LocalizedStringResource("widget.budget.remainingA11y", defaultValue: "\(remaining) left, \(daysLeft) days to go", locale: L10n.locale, bundle: .main)
    }

    /// Add expense
    static var widgetControlAddExpense: LocalizedStringResource {
        LocalizedStringResource("widget.control.addExpense", defaultValue: "Add expense", locale: L10n.locale, bundle: .main)
    }

    /// Ask assistant
    static var widgetControlAskAssistant: LocalizedStringResource {
        LocalizedStringResource("widget.control.askAssistant", defaultValue: "Ask assistant", locale: L10n.locale, bundle: .main)
    }

    /// Budget
    static var widgetLockBudgetGaugeLabel: LocalizedStringResource {
        LocalizedStringResource("widget.lock.budgetGaugeLabel", defaultValue: "Budget", locale: L10n.locale, bundle: .main)
    }

    /// Budget, not updated
    static var widgetLockBudgetStaleA11y: LocalizedStringResource {
        LocalizedStringResource("widget.lock.budgetStaleA11y", defaultValue: "Budget, not updated", locale: L10n.locale, bundle: .main)
    }

    /// See your budget, next payment, and today’s spending.
    static var widgetLockDescription: LocalizedStringResource {
        LocalizedStringResource("widget.lock.description", defaultValue: "See your budget, next payment, and today’s spending.", locale: L10n.locale, bundle: .main)
    }

    /// yabidi
    static var widgetLockName: LocalizedStringResource {
        LocalizedStringResource("widget.lock.name", defaultValue: "yabidi", locale: L10n.locale, bundle: .main)
    }

    /// No upcoming payments
    static var widgetLockNoUpcomingPayment: LocalizedStringResource {
        LocalizedStringResource("widget.lock.noUpcomingPayment", defaultValue: "No upcoming payments", locale: L10n.locale, bundle: .main)
    }

    /// %@ · not updated
    static func widgetLockPaymentStale(date: String) -> LocalizedStringResource {
        LocalizedStringResource("widget.lock.paymentStale", defaultValue: "\(date) · not updated", locale: L10n.locale, bundle: .main)
    }

    /// Today: %@
    static func widgetLockTodayInline(todayTotal: String) -> LocalizedStringResource {
        LocalizedStringResource("widget.lock.todayInline", defaultValue: "Today: \(todayTotal)", locale: L10n.locale, bundle: .main)
    }

    /// What you own minus what you owe.
    static var widgetNetWorthDescription: LocalizedStringResource {
        LocalizedStringResource("widget.netWorth.description", defaultValue: "What you own minus what you owe.", locale: L10n.locale, bundle: .main)
    }

    /// Net worth
    static var widgetNetWorthHeader: LocalizedStringResource {
        LocalizedStringResource("widget.netWorth.header", defaultValue: "Net worth", locale: L10n.locale, bundle: .main)
    }

    /// Net worth
    static var widgetNetWorthName: LocalizedStringResource {
        LocalizedStringResource("widget.netWorth.name", defaultValue: "Net worth", locale: L10n.locale, bundle: .main)
    }

    /// Open yabidi
    static var widgetOpenApp: LocalizedStringResource {
        LocalizedStringResource("widget.openApp", defaultValue: "Open yabidi", locale: L10n.locale, bundle: .main)
    }

    /// Not updated
    static var widgetStale: LocalizedStringResource {
        LocalizedStringResource("widget.stale", defaultValue: "Not updated", locale: L10n.locale, bundle: .main)
    }

    /// Add
    static var widgetTodayAdd: LocalizedStringResource {
        LocalizedStringResource("widget.today.add", defaultValue: "Add", locale: L10n.locale, bundle: .main)
    }

    /// See what you’ve spent today and add expenses quickly.
    static var widgetTodayDescription: LocalizedStringResource {
        LocalizedStringResource("widget.today.description", defaultValue: "See what you’ve spent today and add expenses quickly.", locale: L10n.locale, bundle: .main)
    }

    /// Today
    static var widgetTodayHeader: LocalizedStringResource {
        LocalizedStringResource("widget.today.header", defaultValue: "Today", locale: L10n.locale, bundle: .main)
    }

    /// Today
    static var widgetTodayName: LocalizedStringResource {
        LocalizedStringResource("widget.today.name", defaultValue: "Today", locale: L10n.locale, bundle: .main)
    }

    /// %lld transactions
    static func widgetTodayTransactionCount(count: Int) -> LocalizedStringResource {
        LocalizedStringResource("widget.today.transactionCount", defaultValue: "\(count) transactions", locale: L10n.locale, bundle: .main)
    }
}

#if DEBUG
/// Testler için: İngilizcesi çoğul olan her anahtar, örnek argümanlarla (metinler "A1", "B2"…, sayılar 3).
nonisolated enum L10nSamples {
    static var plural: [(key: String, resource: LocalizedStringResource)] {
        [
            ("assistant.attachment.hiddenCount", .assistantAttachmentHiddenCount(count: 3)),
            ("assistant.attachment.pageCount", .assistantAttachmentPageCount(pageCount: 3)),
            ("assistant.confirm.collapsedCount", .assistantConfirmCollapsedCount(count: 3)),
            ("assistant.confirm.saveCount", .assistantConfirmSaveCount(selectedCount: 3)),
            ("assistant.confirm.titleMulti", .assistantConfirmTitleMulti(count: 3)),
            ("assistant.quota.banner", .assistantQuotaBanner(freeMessageLimit: 3)),
            ("assistant.reply.foundExpenses", .assistantReplyFoundExpenses(count: 3)),
            ("assistant.reply.foundTransactions", .assistantReplyFoundTransactions(count: 3)),
            ("assistant.reply.goalsSummary", .assistantReplyGoalsSummary(goalCount: 3, savedThisMonth: "B2")),
            ("assistant.reply.statementKnown", .assistantReplyStatementKnown(knownCount: "A1", totalCount: 3)),
            ("assistant.reply.statementNewFound", .assistantReplyStatementNewFound(count: 3)),
            ("assistant.toast.transactionsSaved", .assistantToastTransactionsSaved(count: 3)),
            ("auth.waitTime.hours", .authWaitTimeHours(hours: 3)),
            ("auth.waitTime.minutes", .authWaitTimeMinutes(minutes: 3)),
            ("auth.waitTime.seconds", .authWaitTimeSeconds(seconds: 3)),
            ("budget.suggestion.message.months", .budgetSuggestionMessageMonths(months: 3, averageSpent: "B2", categoryName: "C3", currentLimit: "D4", nextMonth: "E5", suggestedLimit: "F6")),
            ("budget.summary.daysLeft", .budgetSummaryDaysLeft(daysLeft: 3)),
            ("celebration.goalDone.progress", .celebrationGoalDoneProgress(completedCount: "A1", totalGoals: 3)),
            ("celebration.paidOff.progress", .celebrationPaidOffProgress(paidOffCount: "A1", totalDebts: 3)),
            ("debts.detail.dueInDays", .debtsDetailDueInDays(days: 3)),
            ("debts.detail.loanPaymentsLeft", .debtsDetailLoanPaymentsLeft(paymentsLeft: 3)),
            ("debts.detail.loanPaymentsMade", .debtsDetailLoanPaymentsMade(paymentsMade: 3, totalPayments: 3)),
            ("filter.apply.show", .filterApplyShow(matchCount: 3)),
            ("goals.new.hint.projection", .goalsNewHintProjection(months: 3, monthlyAmount: "B2", netSentence: "C3")),
            ("home.budget.overFootnote", .homeBudgetOverFootnote(overAmount: "A1", daysLeft: 3)),
            ("home.budget.remainingFootnote", .homeBudgetRemainingFootnote(remaining: "A1", daysLeft: 3)),
            ("home.upcoming.inPlanDays", .homeUpcomingInPlanDays(daysLeft: 3)),
            ("home.upcoming.institutionDays", .homeUpcomingInstitutionDays(institution: "A1", daysLeft: 3)),
            ("onboarding.accounts.continueCount", .onboardingAccountsContinueCount(checkedCount: 3)),
            ("onboarding.budget.messageAverage", .onboardingBudgetMessageAverage(months: 3, averageSpending: "B2")),
            ("onboarding.goals.continueCount", .onboardingGoalsContinueCount(selectedCount: 3)),
            ("paywall.freePlan.summary", .paywallFreePlanSummary(freeLimit: 3)),
            ("profile.name.tooLong", .profileNameTooLong(maxLength: 3)),
            ("recurring.summary.paymentCount", .recurringSummaryPaymentCount(activeCount: 3)),
            ("recurring.toast.remindDaysBefore", .recurringToastRemindDaysBefore(days: 3)),
            ("report.caption.months", .reportCaptionMonths(monthCount: 3)),
            ("report.merchants.count", .reportMerchantsCount(count: 3)),
            ("rules.due.daysLeft", .rulesDueDaysLeft(daysLeft: 3)),
            ("search.moreResults", .searchMoreResults(remaining: 3)),
            ("search.summary", .searchSummary(count: 3, period: "B2")),
            ("settings.data.exportSubtitle", .settingsDataExportSubtitle(transactionCount: 3)),
            ("settings.notifications.reminderDaysBefore", .settingsNotificationsReminderDaysBefore(days: 3)),
            ("split.toast.done", .splitToastDone(partCount: 3)),
            ("tx.add.installmentCountA11y", .txAddInstallmentCountA11y(installments: 3)),
            ("tx.add.installmentNote.countTotal", .txAddInstallmentNoteCountTotal(installments: 3, total: "B2")),
            ("tx.filterChip.accountCount", .txFilterChipAccountCount(accountCount: 3)),
            ("tx.list.filterButtonActive", .txListFilterButtonActive(activeFilterCount: 3)),
            ("tx.list.savedElsewhere", .txListSavedElsewhere(count: 3, month: "B2")),
            ("widget.budget.remaining", .widgetBudgetRemaining(remaining: "A1", daysLeft: 3)),
            ("widget.budget.remainingA11y", .widgetBudgetRemainingA11y(remaining: "A1", daysLeft: 3)),
            ("widget.today.transactionCount", .widgetTodayTransactionCount(count: 3)),
        ]
    }
}
#endif
