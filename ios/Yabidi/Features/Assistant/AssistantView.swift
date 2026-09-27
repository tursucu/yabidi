import SwiftUI
import PhotosUI
import UniformTypeIdentifiers

/// `YbAssistant` (sekme kökü): sohbet, öneri çipleri ve AI kartları; sekme çubuğunun üstünde yüzen cam giriş çubuğu,
/// "+" ile ek menüsü (`YbAttach`: Fotoğraf çek / Fotoğraf seç / Dosya seç; gerçek veride). Seçilen belge telefonda okunur
/// ve yazma alanının üstünde ek olarak durur ("Okunuyor…"); isteğe bağlı bir notla gönderilir, sunucuya yalnızca
/// maskelenmiş metni gider. Sohbet durumu `AssistantModel`'dedir.
/// - Başlıkta "Yapay zekayla konuşuyorsun"; sağda sesli sohbet (dalga) ve yeni sohbet düğmeleri.
/// - Mikrofon: konuşma telefonda canlı yazıya dökülür (`VoiceDictation`); metni düzeltip sen gönderirsin.
/// - Sesli sohbet açıkken giriş çubuğunun yerinde sesli sohbet paneli durur (`VoiceConversation`).
struct AssistantView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(AssistantModel.self) private var model
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @Environment(\.scenePhase) private var scenePhase
    @Environment(ProfileService.self) private var profile: ProfileService?
    @FocusState private var composerFocused: Bool
    @State private var showPhotoPicker = false
    @State private var photoItem: PhotosPickerItem?
    @State private var showFileImporter = false
    @State private var dictation = VoiceDictation()
    @State private var voice = VoiceConversation()
    /// Alt sayfa kapandıktan sonra çalışacak iş (sistem izin istemi sayfa kapanmadan açılmasın).
    @State private var afterSheet: (() -> Void)?

    private let bottomID = "asst-bottom"
    /// Sesle yazma ve sesli sohbet açık mı (docs/decisions/launch-v1.md §7: kararlıysa v1'de). Kapatılırsa mikrofon
    /// yazma alanına odaklanır (klavyedeki dikte) ve başlıkta sesli sohbet düğmesi olmaz.
    private static let voiceEnabled = true

    var body: some View {
        ScrollViewReader { proxy in
            ScrollView {
                VStack(alignment: .leading, spacing: 10) {
                    ForEach(model.messages) { message in
                        AsstMessageView(message: message)
                            .id(message.id)
                            .transition(rowTransition)
                    }
                    if model.isTyping {
                        AsstTypingRow()
                            .transition(rowTransition)
                    }
                    Color.clear
                        .frame(height: 1)
                        .id(bottomID)
                        .accessibilityHidden(true)
                }
                .padding(.horizontal, YBSpace.s4)
                .padding(.top, YBSpace.s2)
                .padding(.bottom, YBSpace.s3)
                // Yalnızca öğe eklenip çıkınca canlandırılır; akan metin canlandırılmaz.
                .animation(reduceMotion ? .easeInOut(duration: 0.2) : .smooth(duration: 0.3), value: model.revision)
            }
            .scrollDismissesKeyboard(.interactively)
            .defaultScrollAnchor(.bottom, for: .initialOffset)
            .defaultScrollAnchor(.bottom, for: .sizeChanges)
            .background(Color.ybBg.ignoresSafeArea())
            .safeAreaInset(edge: .bottom, spacing: 0) { dock }
            .onChange(of: model.scrollTick) { scrollToBottom(proxy) }
            .onChange(of: composerFocused) { _, focused in
                if focused { scrollToBottom(proxy, after: 0.35) }
                // Alana dokununca dikte biter; metin düzeltilebilir.
                if focused && dictation.isActive { Task { await dictation.stop() } }
            }
        }
        .navigationTitle(.assistantNavTitle)
        .navigationSubtitle(String(localized: .assistantNavSubtitle))
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            if Self.voiceEnabled {
                ToolbarItem(placement: .topBarTrailing) { voiceToggle }
            }
            ToolbarItem(placement: .topBarTrailing) {
                Button {
                    composerFocused = false
                    dictation.cancel()
                    voice.stop()
                    model.newConversation()
                } label: {
                    Image(systemName: "square.and.pencil")
                }
                .accessibilityLabel(.assistantNewChatA11yLabel)
            }
        }
        .photosPicker(isPresented: $showPhotoPicker, selection: $photoItem, matching: .images)
        .fileImporter(isPresented: $showFileImporter, allowedContentTypes: [.pdf, .image]) { result in
            guard case .success(let url) = result else { return }
            model.attachFile(at: url)
        }
        .onChange(of: photoItem) { _, item in
            guard let item else { return }
            photoItem = nil
            model.attachPhoto(item)
        }
        // Başka ekranlardaki "Ekstre yükle" ve "Fiş tara" (`Router.requestAttachment`).
        .onChange(of: router.attachRequest, initial: true) { _, request in
            guard let request else { return }
            router.attachRequest = nil
            openAttachment(request)
        }
        // Belgedeki ad soyad göndermeden önce maskelenir (profil yalnızca bellekte).
        .onChange(of: profile?.fullName, initial: true) { _, name in
            model.ownerNames = [name].compactMap { $0 }
        }
        // "Düzenle" ile açılan sheet'te kaydedilen hareket onay kartını da kapatır.
        .onChange(of: store.transactions.count) { model.reconcile(store: store) }
        .onChange(of: router.sheet == nil) { _, closed in
            if closed { model.endEditing() }
        }
        .sheet(item: sheetBinding, onDismiss: sheetDismissed) { sheet in
            AsstSheetContent(sheet: sheet, after: { afterSheet = $0 }, dictation: dictation, voice: voice)
                .environment(store)
                .environment(router)
                .environment(model)
        }
        // 402: ücretsiz mesaj hakkı doldu. Kota bandı görünür; ödeme ekranı açılır (sesli sohbette açılmaz).
        .onChange(of: model.paywallTick) {
            composerFocused = false
            if !voice.isActive { router.present(.paywall) }
        }
        // Kart onaylanınca ya da vazgeçilince sesli sohbet dinlemeye döner.
        .onChange(of: model.revision) { voice.resumeIfCardsResolved() }
        // Sekme ya da uygulama değişince mikrofon kapanır (arka planda dinlenmez).
        .onChange(of: scenePhase) { _, phase in
            if phase != .active { stopVoice() }
        }
        .onChange(of: router.tab) { _, tab in
            if tab != .assistant { stopVoice() }
        }
        .onDisappear { stopVoice() }
        // Açılış çipleri kullanıcının para birimiyle (ilk çalıştırma çipinin tutarı).
        .onAppear { model.prepare(store: store) }
        .sensoryFeedback(.success, trigger: model.successTick)
        .sensoryFeedback(.start, trigger: dictation.startTick)
        .sensoryFeedback(.stop, trigger: dictation.stopTick)
        .sensoryFeedback(.start, trigger: voice.startTick)
        .sensoryFeedback(.stop, trigger: voice.stopTick)
        #if DEBUG
        .task { await debugAutomation() }
        #endif
    }

    private var rowTransition: AnyTransition {
        reduceMotion ? .opacity : .opacity.combined(with: .offset(y: 12))
    }

    private func scrollToBottom(_ proxy: ScrollViewProxy, after delay: Double = 0.05) {
        Task {
            try? await Task.sleep(for: .seconds(delay))
            withAnimation(reduceMotion ? nil : .smooth(duration: 0.3)) {
                proxy.scrollTo(bottomID, anchor: .bottom)
            }
        }
    }

    private func stopVoice() {
        dictation.cancel()
        voice.stop()
    }

    private var sheetBinding: Binding<AsstSheet?> {
        Binding(get: { model.sheet }, set: { model.sheet = $0 })
    }

    private func sheetDismissed() {
        model.sheetDidDismiss()
        let action = afterSheet
        afterSheet = nil
        action?()
    }

    // MARK: - Başlık

    /// Sesli sohbet düğmesi (dalga): açıkken dolu.
    private var voiceToggle: some View {
        Button {
            composerFocused = false
            dictation.cancel()
            voice.toggle(model: model, store: store)
        } label: {
            Image(systemName: voice.isActive ? "waveform.circle.fill" : "waveform")
        }
        .accessibilityLabel(.assistantVoiceToggleLabel)
        .accessibilityValue(voice.isActive ? Text(.assistantVoiceToggleOn) : Text(.assistantVoiceToggleOff))
        .accessibilityHint(voice.isActive ? Text(.assistantVoiceToggleHintOn) : Text(.assistantVoiceToggleHintOff))
        .disabled(!voice.isActive && !model.canSend(store))
    }

    // MARK: - Giriş çubuğu

    /// Sekme çubuğunun üstünde yüzen bölge: kota bandı + giriş çubuğu (sesli sohbette panel).
    private var dock: some View {
        VStack(spacing: YBSpace.s2) {
            if !model.canSend(store) {
                YBBanner(tone: .warning, text: model.quotaMessage(store), actionTitle: String(localized: .assistantQuotaUpgradeAction)) {
                    router.present(.paywall)
                }
                .transition(.opacity)
            }
            if voice.isActive {
                if voice.showsVoiceQualityHint {
                    AsstVoiceQualityHint { voice.dismissVoiceQualityHint() }
                        .transition(.opacity)
                }
                AsstVoicePanel(voice: voice)
                    .transition(.opacity)
            } else {
                composer
            }
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.top, YBSpace.s2)
        .padding(.bottom, YBSpace.s3)
        .animation(reduceMotion ? nil : .smooth(duration: 0.25), value: model.canSend(store))
        .animation(reduceMotion ? nil : .smooth(duration: 0.25), value: voice.isActive)
        .animation(reduceMotion ? nil : .smooth(duration: 0.25), value: voice.showsVoiceQualityHint)
    }

    /// `yb-composer`: cam "+" dairesi ve cam giriş alanı (tek satırda kapsül, 4 satıra kadar büyür).
    private var composer: some View {
        let enabled = model.canSend(store)
        let hasText = !model.draft.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        // Okunmuş ek metinsiz de gönderilir.
        let canSubmit = hasText || model.attachment?.document != nil
        let listening = dictation.isActive
        return VStack(alignment: .leading, spacing: YBSpace.s2) {
            if let attachment = model.attachment {
                AsstComposerAttachment(attachment: attachment) { model.removeAttachment() }
                    .transition(.opacity.combined(with: .move(edge: .bottom)))
            }
            composerBar(enabled: enabled, canSubmit: canSubmit, listening: listening)
        }
        .animation(reduceMotion ? nil : .smooth(duration: 0.25), value: model.attachment?.id)
    }

    private func composerBar(enabled: Bool, canSubmit: Bool, listening: Bool) -> some View {
        @Bindable var model = model
        return GlassEffectContainer(spacing: YBSpace.s2) {
            HStack(alignment: .bottom, spacing: YBSpace.s2) {
                // Belge okuma gerçek veride (sunucudaki asistan okur); örnek veride ek menüsü yok.
                if AssistantModel.documentReadingAvailable {
                    attachMenu(enabled: enabled && !listening)
                }
                HStack(alignment: .bottom, spacing: YBSpace.s1) {
                    TextField(.assistantComposerPlaceholder, text: $model.draft,
                              prompt: (listening ? Text(.assistantComposerListeningPlaceholder) : Text(.assistantComposerPlaceholder)).foregroundStyle(.ybTextTertiary),
                              axis: .vertical)
                        .lineLimit(1...4)
                        .font(.body)
                        .foregroundStyle(enabled ? Color.ybText : Color.ybTextDisabled)
                        .tint(.ybPrimary)
                        .focused($composerFocused)
                        .padding(.vertical, 11)
                        .disabled(!enabled)
                    if listening {
                        stopDictationButton
                            .transition(.scale(scale: 0.6).combined(with: .opacity))
                    } else if canSubmit && enabled {
                        sendButton
                            .transition(.scale(scale: 0.6).combined(with: .opacity))
                    } else {
                        micButton(enabled: enabled)
                            .transition(.opacity)
                    }
                }
                .padding(.leading, YBSpace.s4)
                .padding(.trailing, 6)
                .frame(minHeight: YBSize.controlMd)
                .glassEffect(.regular, in: RoundedRectangle(cornerRadius: 22, style: .continuous))
                .animation(reduceMotion ? nil : .snappy(duration: 0.2), value: canSubmit)
                .animation(reduceMotion ? nil : .snappy(duration: 0.2), value: listening)
            }
        }
    }

    /// Ek seçici: kamera (varsa; yoksa nedeni alttan açılan sayfada), galeri ya da Dosyalar.
    private func openAttachment(_ request: AttachRequest) {
        guard AssistantModel.documentReadingAvailable, model.canSend(store) else { return }
        composerFocused = false
        switch request {
        case .camera:
            if DocumentCameraView.isAvailable {
                router.presentFullScreen(.camera)
            } else {
                model.showAttachmentIssue(.cameraUnavailable)
            }
        case .photo: showPhotoPicker = true
        case .file: showFileImporter = true
        }
    }

    /// `YbAttach`: sistem menüsü (ikon sağda, alt satırlı "Dosya seç").
    private func attachMenu(enabled: Bool) -> some View {
        Menu {
            Button {
                openAttachment(.camera)
            } label: {
                Label(.assistantActionTakePhoto, systemImage: "camera")
            }
            Button {
                openAttachment(.photo)
            } label: {
                Label(.assistantAttachChoosePhoto, systemImage: "photo")
            }
            Button {
                openAttachment(.file)
            } label: {
                Label {
                    Text(.assistantAttachChooseFile)
                    Text(.assistantAttachChooseFileSubtitle)
                } icon: {
                    Image(systemName: "doc")
                }
            }
        } label: {
            Image(systemName: "plus")
                .font(.system(size: 18, weight: .semibold))
                .foregroundStyle(enabled ? Color.ybText : Color.ybTextDisabled)
                .frame(width: YBSize.touchMin, height: YBSize.touchMin)
                .contentShape(Circle())
        }
        .menuOrder(.fixed)
        .disabled(!enabled)
        .glassEffect(.regular.interactive(), in: .circle)
        .accessibilityLabel(.assistantAttachA11yLabel)
    }

    /// Mikrofon: dokununca konuşma telefonda yazıya dökülür (dokunma alanı 44 pt).
    @ViewBuilder
    private func micButton(enabled: Bool) -> some View {
        if Self.voiceEnabled {
            voiceMicButton(enabled: enabled)
        } else {
            micHint(enabled: enabled)
        }
    }

    /// Mikrofon ipucu: alana odaklanır; dikte klavyedeki mikrofonla yapılır.
    private func micHint(enabled: Bool) -> some View {
        Button {
            composerFocused = true
        } label: {
            Image(systemName: "mic")
                .font(.body)
                .foregroundStyle(enabled ? Color.ybTextSecondary : Color.ybTextDisabled)
                .frame(width: 32, height: YBSize.controlMd)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .disabled(!enabled)
        .accessibilityLabel(.assistantComposerDictateA11yLabel)
        .accessibilityHint(.assistantComposerKeyboardDictationHint)
    }

    private func voiceMicButton(enabled: Bool) -> some View {
        Button {
            composerFocused = false
            dictation.toggle(model: model)
        } label: {
            Image(systemName: "mic")
                .font(.body)
                .foregroundStyle(enabled ? Color.ybTextSecondary : Color.ybTextDisabled)
                .frame(width: YBSize.touchMin, height: YBSize.controlMd)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .disabled(!enabled)
        .accessibilityLabel(.assistantComposerDictateA11yLabel)
        .accessibilityHint(.assistantComposerDictateA11yHint)
        .accessibilityAction(named: Text(.assistantComposerStartVoiceChat)) {
            voice.start(model: model, store: store)
        }
    }

    /// Dinlerken: `primary` daire içinde durdur; etrafında ses düzeyi.
    private var stopDictationButton: some View {
        Button {
            Task { await dictation.stop() }
        } label: {
            ZStack {
                Circle()
                    .stroke(Color.ybPrimary.opacity(0.35), lineWidth: 3)
                    .frame(width: 32 + CGFloat(dictation.level) * 8, height: 32 + CGFloat(dictation.level) * 8)
                    .animation(reduceMotion ? nil : .easeOut(duration: 0.12), value: dictation.level)
                Image(systemName: "stop.fill")
                    .font(.system(size: 12, weight: .bold))
                    .foregroundStyle(.ybOnPrimary)
                    .frame(width: 32, height: 32)
                    .background(.ybPrimary, in: Circle())
            }
            .frame(width: YBSize.touchMin, height: YBSize.controlMd)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(.assistantComposerStopDictation)
        .accessibilityHint(.assistantComposerStopDictationHint)
    }

    /// `yb-send`: 32 pt `primary` daire.
    private var sendButton: some View {
        Button {
            model.send(store: store)
        } label: {
            Image(systemName: "arrow.up")
                .font(.system(size: 15, weight: .bold))
                .foregroundStyle(.ybOnPrimary)
                .frame(width: 32, height: 32)
                .background(.ybPrimary, in: Circle())
                .frame(width: YBSize.touchMin, height: YBSize.controlMd)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(.assistantComposerSendA11yLabel)
    }

    // MARK: - DEBUG

    #if DEBUG
    /// Ekran görüntüleri ve deneme için açılış argümanları (yalnızca DEBUG):
    /// `-ybAsstSend "kahve 85 lira ekle"` mesajı gönderir; `-ybVoiceAuto dictation|voice` mikrofonu ya da sesli sohbeti
    /// açar (mikrofonsuz denemek için `-ybVoiceScript "…"` ile). `-ybAsstAttach <yol>` bilgisayardaki bir PDF'i ya da
    /// görseli ek olarak okur (galeriden seçilmiş gibi: `-ybAsstAttachSource photo`); `-ybAsstAttachSend YES` okununca
    /// gönderir (`-ybAsstAttachText "…"` notuyla).
    private func debugAutomation() async {
        let defaults = UserDefaults.standard
        if let path = defaults.string(forKey: "ybAsstAttach"), !path.isEmpty {
            await debugAttach(path: path, defaults: defaults)
        }
        guard defaults.string(forKey: "ybAsstSend") != nil || defaults.string(forKey: "ybVoiceAuto") != nil else { return }
        try? await Task.sleep(for: .seconds(1))
        if let text = defaults.string(forKey: "ybAsstSend"), !text.isEmpty {
            for message in text.components(separatedBy: "|") {
                model.send(message, store: store)
                try? await Task.sleep(for: .seconds(0.3))
            }
        }
        guard Self.voiceEnabled else { return }
        switch defaults.string(forKey: "ybVoiceAuto") {
        case "dictation": dictation.begin(model: model)
        case "voice": voice.start(model: model, store: store)
        default: break
        }
    }

    private func debugAttach(path: String, defaults: UserDefaults) async {
        try? await Task.sleep(for: .seconds(1.5))
        let url = URL(fileURLWithPath: path)
        if defaults.string(forKey: "ybAsstAttachSource") == "photo", let data = try? Data(contentsOf: url) {
            model.debugAttachPhoto(data)
        } else {
            model.attachFile(at: url)
        }
        guard defaults.bool(forKey: "ybAsstAttachSend") else { return }
        for _ in 0..<120 {
            try? await Task.sleep(for: .milliseconds(250))
            guard let attachment = model.attachment else { return }
            if attachment.document != nil { break }
        }
        if let note = defaults.string(forKey: "ybAsstAttachText") { model.draft = note }
        model.send(store: store)
    }
    #endif
}

#Preview {
    NavigationStack {
        AssistantView()
    }
    .environment(AppStore(mode: .demo))
    .environment(Router())
    .environment(AssistantModel())
}
