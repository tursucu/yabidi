import SwiftUI

/// `YbOnbAccounts`: "Belge yükle" (mock okuma, bulunan hesap listeye eklenir) ya da "Elle ekle" (hesap formu);
/// "Eklenenler" satırları dokunarak işaretlenir/kaldırılır, düğme işaretli hesap sayısını gösterir.
struct OnbAccountsStep: View {
    @Binding var items: [OnbAccountItem]
    /// Hesaplar sunucuya ekleniyor (düğmede bekleme göstergesi).
    var busy = false
    var onAddManually: () -> Void
    var onContinue: () -> Void

    @Environment(AppStore.self) private var store
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var reading = false
    @State private var foundTick = 0
    @State private var toggleTick = 0

    var body: some View {
        OnbStepPage {
            OnbTitleBlock(title: Text(.onboardingAccountsTitle),
                          message: Capabilities.accountsFromDocuments
                            ? Text(.onboardingAccountsMessageWithDocuments)
                            : Text(.onboardingAccountsMessageManual))
            HStack(alignment: .top, spacing: YBSpace.s3) {
                // Belgeden hesap bulma yok (asistan belgeden yalnızca hareket önerir): hesaplar elle eklenir.
                if Capabilities.accountsFromDocuments {
                    documentCard
                }
                manualCard
            }
            .fixedSize(horizontal: false, vertical: true)

            if !items.isEmpty {
                YBSectionHeader(title: .onboardingAccountsAddedHeader, trailing: String(localized: .onboardingAccountsAddedCount(checkedCount: checkedCount)))
                YBList {
                    ForEach($items) { $item in
                        row($item)
                    }
                }
            }
            Text(.onboardingAccountsAddLaterNote)
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
        } dock: {
            Button(action: onContinue) {
                Group {
                    if checkedCount > 0 {
                        Text(.onboardingAccountsContinueCount(checkedCount: checkedCount))
                    } else {
                        Text(.onboardingAccountsContinueNone)
                    }
                }
                .ybBusy(busy)
            }
            .buttonStyle(.yb(.primary, size: .block))
            .disabled(busy)
        }
        .sensoryFeedback(.success, trigger: foundTick)
        .sensoryFeedback(.selection, trigger: toggleTick)
    }

    private var checkedCount: Int { items.filter(\.isOn).count }

    // MARK: Seçim kartları

    private var documentCard: some View {
        let next = nextDetectable
        return choiceCard(isRecommended: true) {
            readDocument()
        } content: {
            ZStack {
                if reading {
                    ProgressView().controlSize(.small)
                } else {
                    Image(systemName: "doc.text").font(.system(size: 15, weight: .semibold))
                }
            }
            .foregroundStyle(.ybPrimary)
            .frame(width: 30, height: 30)
            .background(.ybPrimarySoft, in: RoundedRectangle(cornerRadius: YBRadius.sm, style: .continuous))
            .accessibilityHidden(true)
            Text(.onboardingAccountsUploadDocument).font(.headline).foregroundStyle(.ybText)
            Group {
                if reading {
                    Text(.onboardingAccountsReading)
                } else if next == nil {
                    Text(.onboardingAccountsAllAdded)
                } else {
                    Text(.onboardingAccountsUploadDocumentSubtitle)
                }
            }
            .font(.footnote)
            .foregroundStyle(.ybTextSecondary)
        }
        .disabled(reading || next == nil)
        .opacity(next == nil && !reading ? 0.6 : 1)
    }

    private var manualCard: some View {
        choiceCard(isRecommended: false, action: onAddManually) {
            Image(systemName: "pencil")
                .font(.system(size: 15, weight: .semibold))
                .foregroundStyle(.ybText)
                .frame(width: 30, height: 30)
                .background(.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.sm, style: .continuous))
                .accessibilityHidden(true)
            Text(.onboardingAccountsAddManually).font(.headline).foregroundStyle(.ybText)
            Text(.onboardingAccountsAddManuallySubtitle).font(.footnote).foregroundStyle(.ybTextSecondary)
        }
    }

    private func choiceCard(isRecommended: Bool, action: @escaping () -> Void,
                            @ViewBuilder content: () -> some View) -> some View {
        Button(action: action) {
            VStack(alignment: .leading, spacing: 10) { content() }
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
                .padding(.vertical, YBSpace.s3)
                .padding(.horizontal, 14)
                .ybSelectable(isSelected: isRecommended)
        }
        .buttonStyle(OnbPressStyle())
        .accessibilityElement(children: .combine)
    }

    // MARK: Eklenenler

    private func row(_ item: Binding<OnbAccountItem>) -> some View {
        let it = item.wrappedValue
        return Button {
            item.wrappedValue.isOn.toggle()
            toggleTick += 1
        } label: {
            YBRow(title: it.account.name) {
                YBAccountBadge(kind: it.account.kind)
            } subtitle: {
                subtitle(it)
            } trailing: {
                HStack(spacing: YBSpace.s3) {
                    VStack(alignment: .trailing, spacing: 2) {
                        YBAmount(value: it.account.balance, currency: it.account.currency,
                                 color: it.isOn ? nil : .ybTextSecondary)
                        if it.account.isLiability {
                            Text(.onboardingAccountsOwedCaption).font(.footnote).foregroundStyle(.ybTextSecondary)
                        }
                    }
                    YBCheckbox(isOn: it.isOn)
                }
            }
        }
        .buttonStyle(.ybRow)
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(it.isOn ? [.isToggle, .isSelected] : [.isToggle])
    }

    @ViewBuilder
    private func subtitle(_ item: OnbAccountItem) -> some View {
        switch item.source {
        case .document:
            sourceLine(Text(item.account.institution),
                       YBBadge(text: .onboardingAccountsFromBankStatementBadge, systemImage: "sparkles", tone: .ai))
        case .statement:
            sourceLine(Text(item.account.kind.title),
                       YBBadge(text: .onboardingAccountsFromStatementBadge, systemImage: "sparkles", tone: .ai))
        case .manual:
            if item.account.kind == .cash {
                Text(.onboardingAccountsSourceManual)
            } else {
                Text(.onboardingAccountsSourceManualWithKind(accountKind: item.account.kind.title))
            }
        }
    }

    /// Alt satır ve kaynak rozeti yan yana; sığmazsa (uzun çeviri, büyük yazı) rozet alta iner.
    private func sourceLine(_ text: Text, _ badge: some View) -> some View {
        ViewThatFits(in: .horizontal) {
            HStack(spacing: 6) {
                text
                badge
            }
            VStack(alignment: .leading, spacing: 4) {
                text
                badge
            }
        }
    }

    // MARK: Belge okuma (mock)

    /// Belgeden bulunabilecek sıradaki hesap (örnek veride kayıtlı; kişi ve nakit belgeden gelmez).
    private var nextDetectable: Account? {
        store.activeAccounts.first { account in
            account.kind != .person && account.kind != .cash && !items.contains { $0.id == account.id }
        }
    }

    private func readDocument() {
        guard !reading, let account = nextDetectable else { return }
        reading = true
        Task {
            try? await Task.sleep(for: .seconds(1.2))
            let source: OnbAccountItem.Source = account.kind == .creditCard ? .statement : .document
            withAnimation(reduceMotion ? .easeOut(duration: 0.2) : .smooth(duration: 0.35)) {
                items.append(OnbAccountItem(account: account, source: source))
                reading = false
            }
            foundTick += 1
            UIAccessibility.post(notification: .announcement,
                                 argument: String(localized: .onboardingAccountsAddedAnnouncement(accountName: account.name)))
        }
    }
}

#Preview {
    @Previewable @State var items: [OnbAccountItem] = []
    OnbAccountsStep(items: $items, onAddManually: {}, onContinue: {})
        .background(Color.ybBg)
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
