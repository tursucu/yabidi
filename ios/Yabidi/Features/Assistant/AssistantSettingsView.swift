import SwiftUI

/// Profil › "Asistan ve yapay zeka" (docs/decisions/launch-v1.md §8–9; App Store 5.1.1(ii), 5.1.2(i)):
/// - asistan dili: Otomatik (uygulamanın dili), Türkçe, English, Français; tanıma, sesli okuma ve sohbet bu dilde,
/// - yapay zeka veri paylaşımı: onayı gösterir, verir (onay sayfasıyla) ya da geri çeker; onay sunucudadır,
/// - hafıza: asistanın hatırladığı kısa bilgileri listeler, tek tek ya da hepsini siler,
/// - sohbet geçmişi: sunucudaki bütün sohbetleri ve mesajları siler,
/// - gizlilik politikası bağlantısı.
/// Silme ve geri çekme onayları alttan açılan sayfadır. Örnek veride asistan cihazda çalışır; paylaşım ve geçmiş yoktur.
struct AssistantSettingsView: View {
    @Environment(AppStore.self) private var store
    @Environment(AssistantModel.self) private var model

    @State private var consent: AIConsentStatus?
    @State private var memory: [MemoryItem] = []
    @State private var loading = true
    @State private var loadFailed = false
    @State private var working = false
    @State private var message: String?
    @State private var showConsent = false
    @State private var consentBusy = false
    @State private var consentError: String?
    @State private var confirmWithdraw = false
    @State private var confirmMemory = false
    @State private var confirmHistory = false
    @State private var memoryToDelete: MemoryItem?
    @AppStorage(AsstLanguage.choiceKey) private var languageRaw = AsstLanguage.Choice.automatic.rawValue

    private var isDemo: Bool { store.mode == .demo }

    var body: some View {
        YBPage {
            languageSection
            if isDemo {
                Text(.assistantSettingsDemoNote)
                    .font(.subheadline)
                    .foregroundStyle(.ybTextSecondary)
                    .fixedSize(horizontal: false, vertical: true)
            } else {
                if loadFailed {
                    YBBanner(tone: .warning, text: String(localized: .assistantSettingsLoadFailed),
                             actionTitle: String(localized: .commonRetry)) { Task { await load() } }
                }
                if let message {
                    YBBanner(tone: .negative, text: message)
                }
                sharingSection
                memorySection
                historySection
            }
            privacySection
        }
        .navigationTitle(.settingsSecurityAssistant)
        .navigationBarTitleDisplayMode(.inline)
        .task { await load() }
        .sheet(isPresented: $showConsent) {
            YBFittedSheet {
                AsstConsentPrimer(busy: consentBusy, error: consentError,
                                  onAccept: { Task { await grant() } }, onDecline: { showConsent = false })
            }
        }
        .ybConfirmDialog(Text(.assistantSettingsWithdrawTitle), isPresented: $confirmWithdraw,
                         message: Text(.assistantSettingsWithdrawMessage),
                         confirmTitle: .assistantSettingsWithdrawConfirm, systemImage: "hand.raised") { Task { await withdraw() } }
        .ybConfirmDialog(Text(.assistantSettingsMemoryDeleteAllTitle), isPresented: $confirmMemory,
                         message: Text(.assistantSettingsMemoryDeleteAllMessage),
                         confirmTitle: .assistantSettingsMemoryDeleteAllConfirm, systemImage: "trash") { Task { await deleteAllMemory() } }
        .ybConfirmDialog(Text(.assistantSettingsHistoryDeleteTitle), isPresented: $confirmHistory,
                         message: Text(.assistantSettingsHistoryDeleteMessage),
                         confirmTitle: .assistantSettingsHistoryDeleteConfirm, systemImage: "trash") { Task { await deleteHistory() } }
        .ybConfirmDialog(Text(.assistantSettingsMemoryDeleteItemTitle), isPresented: memoryConfirmBinding,
                         message: Text(memoryToDelete?.text ?? ""),
                         confirmTitle: .commonDelete, systemImage: "trash") {
            if let item = memoryToDelete { Task { await deleteMemory(item) } }
        }
    }

    // MARK: - Bölümler

    private var language: AsstLanguage.Choice {
        AsstLanguage.Choice(rawValue: languageRaw) ?? .automatic
    }

    /// Asistanın dinlediği, konuştuğu ve cevap verdiği dil.
    private var languageSection: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            YBList {
                Menu {
                    Picker(selection: $languageRaw) {
                        ForEach(AsstLanguage.Choice.allCases) { choice in
                            Text(verbatim: choice.title).tag(choice.rawValue)
                        }
                    } label: {
                        Text(.assistantSettingsLanguageTitle)
                    }
                } label: {
                    YBSettingsRow(.assistantSettingsLanguageTitle, systemImage: "character.bubble", value: language.title,
                                  accessory: .menu)
                }
                .buttonStyle(.ybRow)
            }
            Text(.assistantSettingsLanguageFootnote(languageName: AsstLanguage.displayName(
                AsstLanguage.resolve(language, appLanguage: L10n.language))))
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
                .padding(.horizontal, YBSpace.s1)
        }
        .sensoryFeedback(.selection, trigger: languageRaw)
    }

    private var sharingSection: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            YBSectionHeader(title: String(localized: .assistantSettingsSharingHeader))
            YBList {
                YBSettingsRow(.assistantSettingsSharingToggle, subtitle: .assistantSettingsSharingToggleSubtitle,
                              systemImage: "sparkles", accessory: .toggle(sharingBinding))
                    .disabled(loading || working)
            }
            Text(.assistantSettingsSharingFootnote)
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
                .padding(.horizontal, YBSpace.s1)
        }
    }

    private var memorySection: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            YBSectionHeader(title: String(localized: .assistantSettingsMemoryHeader),
                            actionTitle: memory.isEmpty ? nil : String(localized: .assistantSettingsMemoryDeleteAll),
                            action: memory.isEmpty ? nil : { confirmMemory = true })
            if loading {
                ProgressView()
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, YBSpace.s4)
            } else if memory.isEmpty {
                Text(.assistantSettingsMemoryEmpty)
                    .font(.subheadline)
                    .foregroundStyle(.ybTextSecondary)
                    .padding(.horizontal, YBSpace.s1)
            } else {
                YBList(separatorInset: YBSpace.s4) {
                    ForEach(memory) { item in
                        memoryRow(item)
                    }
                }
            }
            Text(.assistantSettingsMemoryFootnote)
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
                .padding(.horizontal, YBSpace.s1)
        }
    }

    private func memoryRow(_ item: MemoryItem) -> some View {
        HStack(spacing: YBSpace.s3) {
            VStack(alignment: .leading, spacing: 2) {
                Text(verbatim: item.text)
                    .font(.body)
                    .foregroundStyle(.ybText)
                    .fixedSize(horizontal: false, vertical: true)
                if let date = item.createdAt {
                    Text(Fmt.dayMonthYear(date))
                        .font(.footnote)
                        .foregroundStyle(.ybTextSecondary)
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            Button {
                memoryToDelete = item
            } label: {
                Image(systemName: "trash")
                    .foregroundStyle(.ybNegative)
                    .frame(width: YBSize.touchMin, height: YBSize.touchMin)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .disabled(working)
            .accessibilityLabel(.commonDelete)
        }
        .padding(.leading, YBSpace.s4)
        .padding(.trailing, YBSpace.s1)
        .padding(.vertical, YBSpace.s1)
        .frame(minHeight: 52)
        .accessibilityElement(children: .combine)
    }

    private var historySection: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            YBSectionHeader(title: String(localized: .assistantSettingsHistoryHeader))
            YBList {
                Button {
                    confirmHistory = true
                } label: {
                    YBSettingsRow(.assistantSettingsHistoryDelete, systemImage: "trash", titleColor: .ybNegative, accessory: .none)
                }
                .buttonStyle(.ybRow)
                .disabled(working)
            }
        }
    }

    private var privacySection: some View {
        YBList {
            Link(destination: AsstConsentPrimer.privacyURL) {
                YBSettingsRow(.settingsSupportPrivacy, systemImage: "hand.raised", accessory: .chevron)
            }
            .buttonStyle(.ybRow)
        }
    }

    // MARK: - Durum

    private var sharingBinding: Binding<Bool> {
        Binding(get: { consent?.granted ?? AIConsent.isGranted }, set: { on in
            if on {
                consentError = nil
                showConsent = true
            } else {
                confirmWithdraw = true
            }
        })
    }

    private var memoryConfirmBinding: Binding<Bool> {
        Binding(get: { memoryToDelete != nil }, set: { if !$0 { memoryToDelete = nil } })
    }

    // MARK: - İşlemler

    private func load() async {
        guard !isDemo else {
            loading = false
            return
        }
        loading = true
        loadFailed = false
        do {
            async let status = model.consentService.status()
            async let items = APIClient.shared.memory()
            let (loadedStatus, loadedItems) = try await (status, items)
            consent = loadedStatus
            memory = loadedItems
            if loadedStatus.granted { AIConsent.markGranted() } else { AIConsent.clear() }
        } catch {
            loadFailed = true
        }
        loading = false
    }

    private func grant() async {
        consentBusy = true
        consentError = nil
        do {
            consent = try await model.consentService.grant(version: AIConsent.version)
            AIConsent.markGranted()
            showConsent = false
        } catch {
            consentError = String(localized: .assistantConsentSaveFailed)
        }
        consentBusy = false
    }

    private func withdraw() async {
        await perform {
            consent = try await model.consentService.withdraw()
            AIConsent.clear()
        }
    }

    private func deleteMemory(_ item: MemoryItem) async {
        memoryToDelete = nil
        await perform {
            try await APIClient.shared.deleteMemoryItem(id: item.id)
            memory.removeAll { $0.id == item.id }
        }
    }

    private func deleteAllMemory() async {
        await perform {
            try await APIClient.shared.deleteAllMemory()
            memory = []
        }
    }

    private func deleteHistory() async {
        await perform {
            try await APIClient.shared.deleteChatHistory()
            // Sunucudaki sohbet silindi: asistan yeni sohbetle başlar.
            model.newConversation()
        }
    }

    private func perform(_ work: () async throws -> Void) async {
        working = true
        message = nil
        do {
            try await work()
        } catch {
            message = String(localized: .assistantSettingsActionFailed)
        }
        working = false
    }
}

#Preview {
    NavigationStack {
        AssistantSettingsView()
    }
    .environment(AppStore(mode: .demo))
    .environment(AssistantModel())
}
