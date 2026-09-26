import SwiftUI
import PhotosUI
import UniformTypeIdentifiers

/// `YbAssistant` (sekme kökü): sohbet, öneri çipleri ve AI kartları; sekme çubuğunun üstünde yüzen cam giriş çubuğu,
/// "+" ile ek menüsü (`YbAttach`: Fotoğraf çek / Fotoğraf seç / Dosya seç). Sohbet durumu `AssistantModel`'dedir.
struct AssistantView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(AssistantModel.self) private var model
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @FocusState private var composerFocused: Bool
    @State private var showPhotoPicker = false
    @State private var photoItem: PhotosPickerItem?
    @State private var showFileImporter = false

    private let bottomID = "asst-bottom"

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
            }
        }
        .navigationTitle("Asistan")
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Button {
                    composerFocused = false
                    model.newConversation()
                } label: {
                    Image(systemName: "square.and.pencil")
                }
                .accessibilityLabel("Yeni sohbet")
            }
        }
        .photosPicker(isPresented: $showPhotoPicker, selection: $photoItem, matching: .images)
        .fileImporter(isPresented: $showFileImporter, allowedContentTypes: [.pdf]) { result in
            guard case .success(let url) = result else { return }
            model.receiveStatement(AsstAttachments.file(from: url), store: store)
        }
        .onChange(of: photoItem) { _, item in
            guard let item else { return }
            photoItem = nil
            Task {
                let image = await AsstAttachments.thumbnail(from: item)
                model.receiveReceipt(image: image, store: store)
            }
        }
        // "Düzenle" ile açılan sheet'te kaydedilen hareket onay kartını da kapatır.
        .onChange(of: store.transactions.count) { model.reconcile(store: store) }
        .onChange(of: router.sheet == nil) { _, closed in
            if closed { model.endEditing() }
        }
        .sensoryFeedback(.success, trigger: model.successTick)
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

    // MARK: - Giriş çubuğu

    /// Sekme çubuğunun üstünde yüzen bölge: kota bandı + giriş çubuğu.
    private var dock: some View {
        VStack(spacing: YBSpace.s2) {
            if !model.canSend(store) {
                YBBanner(tone: .warning,
                         text: String(localized: "Bu ayki \(store.aiMessagesLimit) ücretsiz mesaj hakkını kullandın. Premium ile sınırsız yazabilirsin."),
                         actionTitle: String(localized: "Premium’a geç")) {
                    router.present(.paywall)
                }
                .transition(.opacity)
            }
            composer
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.top, YBSpace.s2)
        .padding(.bottom, YBSpace.s3)
        .animation(reduceMotion ? nil : .smooth(duration: 0.25), value: model.canSend(store))
    }

    /// `yb-composer`: cam "+" dairesi ve cam giriş alanı (tek satırda kapsül, 4 satıra kadar büyür).
    private var composer: some View {
        @Bindable var model = model
        let enabled = model.canSend(store)
        let hasText = !model.draft.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        return GlassEffectContainer(spacing: YBSpace.s2) {
            HStack(alignment: .bottom, spacing: YBSpace.s2) {
                // Belge okuma yalnızca örnek verilerde; gerçek modda ek menüsü gösterilmez.
                if AssistantModel.documentReadingAvailable {
                    attachMenu(enabled: enabled)
                }
                HStack(alignment: .bottom, spacing: YBSpace.s1) {
                    TextField("Asistana yaz", text: $model.draft,
                              prompt: Text("Asistana yaz").foregroundStyle(.ybTextTertiary), axis: .vertical)
                        .lineLimit(1...4)
                        .font(.body)
                        .foregroundStyle(enabled ? Color.ybText : Color.ybTextDisabled)
                        .tint(.ybPrimary)
                        .focused($composerFocused)
                        .padding(.vertical, 11)
                        .disabled(!enabled)
                    if hasText && enabled {
                        sendButton
                            .transition(.scale(scale: 0.6).combined(with: .opacity))
                    } else {
                        micHint(enabled: enabled)
                            .transition(.opacity)
                    }
                }
                .padding(.leading, YBSpace.s4)
                .padding(.trailing, 6)
                .frame(minHeight: YBSize.controlMd)
                .glassEffect(.regular, in: RoundedRectangle(cornerRadius: 22, style: .continuous))
                .animation(reduceMotion ? nil : .snappy(duration: 0.2), value: hasText)
            }
        }
    }

    /// `YbAttach`: sistem menüsü (ikon sağda, alt satırlı "Dosya seç").
    private func attachMenu(enabled: Bool) -> some View {
        Menu {
            Button {
                router.presentFullScreen(.camera)
            } label: {
                Label("Fotoğraf çek", systemImage: "camera")
            }
            Button {
                showPhotoPicker = true
            } label: {
                Label("Fotoğraf seç", systemImage: "photo")
            }
            Button {
                showFileImporter = true
            } label: {
                Label {
                    Text("Dosya seç")
                    Text("PDF fatura, ekstre")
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
        .accessibilityLabel("Ek ekle")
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
        .accessibilityLabel("Sesle yaz")
        .accessibilityHint("Klavyedeki mikrofonla dikte edebilirsin")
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
                .frame(height: YBSize.controlMd)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel("Gönder")
    }
}

#Preview {
    NavigationStack {
        AssistantView()
    }
    .environment(AppStore(mode: .demo))
    .environment(Router())
    .environment(AssistantModel())
}
