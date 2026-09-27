import SwiftUI
import PhotosUI

/// `YbCamera`: fiş tarama (tam ekran). Simülatörde de çalışan örnek vizör: fiş algılanınca köşeler `primary` olup
/// kilitlenir ve otomatik çeker. Çekim sonucu ortamdaki `AssistantModel`'e gider, sohbette okunur.
struct CameraView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(AssistantModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    @State private var mode: Mode = .receipt
    @State private var locked = false
    @State private var flashAuto = true
    @State private var shutterFlash = false
    @State private var captured = false
    @State private var cycle = 0
    @State private var showPicker = false
    @State private var pickerItem: PhotosPickerItem?

    private enum Mode: Hashable { case receipt, document }

    var body: some View {
        ZStack {
            Color.black.ignoresSafeArea()
            VStack(spacing: 0) {
                viewfinder
                controls
            }
            if shutterFlash {
                Color.white.ignoresSafeArea().allowsHitTesting(false).transition(.opacity)
            }
        }
        .overlay(alignment: .top) { topBar }
        .environment(\.colorScheme, .dark)
        .statusBarHidden()
        .task(id: showPicker ? -1 : cycle) { await lockSequence() }
        .onChange(of: mode) { cycle += 1 }
        .photosPicker(isPresented: $showPicker, selection: $pickerItem, matching: .images)
        .onChange(of: pickerItem) { _, item in
            guard let item else { return }
            captured = true
            let mode = mode
            Task {
                let image = await AsstAttachments.thumbnail(from: item)
                deliver(mode: mode, image: image)
            }
        }
        .sensoryFeedback(.impact(weight: .light), trigger: locked) { _, isLocked in isLocked }
        .sensoryFeedback(.impact(weight: .medium), trigger: captured) { _, didCapture in didCapture }
    }

    // MARK: - Vizör

    private var viewfinder: some View {
        ZStack {
            Color.ybSurface
            receiptPaper
                .overlay {
                    CornerBrackets()
                        .stroke(locked ? Color.ybPrimary : Color.ybText.opacity(0.7),
                                style: StrokeStyle(lineWidth: 4, lineCap: .round, lineJoin: .round))
                        .padding(locked ? -14 : -26)
                }
                .padding(.horizontal, 92)
                .padding(.top, 170)
                .padding(.bottom, 70)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .clipped()
        .ignoresSafeArea(edges: .top)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(locked ? scanTitle(locked: true) : scanTitle(locked: false))
    }

    /// Kadrajdaki fiş (yer tutucu).
    private var receiptPaper: some View {
        GeometryReader { geo in
            let width = geo.size.width
            VStack(alignment: .leading, spacing: 12) {
                bar(width * 0.6, height: 12).frame(maxWidth: .infinity)
                ForEach(Array([0.4, 0.8, 0.7, 0.76, 0.64, 0.72, 0.5, 0.8, 0.58].enumerated()), id: \.offset) { _, fraction in
                    bar(width * fraction, height: 7)
                }
                Spacer(minLength: 0)
                bar(width * 0.44, height: 10, fill: .ybTextDisabled).frame(maxWidth: .infinity, alignment: .trailing)
            }
        }
        .padding(.vertical, 26)
        .padding(.horizontal, 22)
        .background(Color.ybSurfaceInverse, in: RoundedRectangle(cornerRadius: 6, style: .continuous))
    }

    private func bar(_ width: CGFloat, height: CGFloat, fill: Color = .ybTextSecondary) -> some View {
        RoundedRectangle(cornerRadius: 3, style: .continuous)
            .fill(fill)
            .frame(width: max(0, width), height: height)
    }

    // MARK: - Üst çubuk

    private var topBar: some View {
        GlassEffectContainer(spacing: YBSpace.s2) {
            HStack(spacing: YBSpace.s2) {
                Button {
                    captured = true
                    dismiss()
                } label: {
                    Image(systemName: "xmark")
                        .font(.system(size: 17, weight: .semibold))
                        .frame(width: YBSize.touchMin, height: YBSize.touchMin)
                        .contentShape(Circle())
                }
                .buttonStyle(.plain)
                .glassEffect(.regular.interactive(), in: .circle)
                .accessibilityLabel(.commonClose)

                Spacer(minLength: 0)

                Label {
                    scanTitle(locked: locked)
                } icon: {
                    Image(systemName: locked ? "sparkles" : "viewfinder")
                }
                .font(.subheadline.weight(.semibold))
                .padding(.horizontal, 14)
                .frame(height: YBSize.touchMin)
                .glassEffect(.regular, in: .capsule)
                .contentTransition(.opacity)
                .accessibilityAddTraits(.updatesFrequently)

                Spacer(minLength: 0)

                Button {
                    flashAuto.toggle()
                } label: {
                    Image(systemName: flashAuto ? "bolt" : "bolt.slash")
                        .font(.system(size: 17, weight: .semibold))
                        .frame(width: YBSize.touchMin, height: YBSize.touchMin)
                        .contentShape(Circle())
                }
                .buttonStyle(.plain)
                .glassEffect(.regular.interactive(), in: .circle)
                .accessibilityLabel(flashAuto ? Text(.cameraFlashAutoA11yLabel) : Text(.cameraFlashOffA11yLabel))
            }
            .foregroundStyle(.ybText)
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.top, YBSpace.s2)
    }

    private func scanTitle(locked: Bool) -> Text {
        switch (mode, locked) {
        case (.receipt, true): Text(.cameraScanReceiptDetected)
        case (.receipt, false): Text(.cameraScanFrameReceipt)
        case (.document, true): Text(.cameraScanDocumentDetected)
        case (.document, false): Text(.cameraScanFrameDocument)
        }
    }

    // MARK: - Alt kontroller

    private var controls: some View {
        VStack(spacing: 18) {
            Picker(.cameraModePickerLabel, selection: $mode) {
                Text(.cameraModeReceipt).tag(Mode.receipt)
                Text(.cameraModeDocument).tag(Mode.document)
            }
            .pickerStyle(.segmented)
            .frame(width: 180)
            .sensoryFeedback(.selection, trigger: mode)

            HStack {
                Button {
                    showPicker = true
                } label: {
                    Image(systemName: "photo")
                        .font(.system(size: 18, weight: .semibold))
                        .foregroundStyle(.ybText)
                        .frame(width: YBSize.touchMin, height: YBSize.touchMin)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .glassEffect(.regular.interactive(), in: .rect(cornerRadius: YBRadius.md))
                .accessibilityLabel(.cameraChooseFromLibraryA11yLabel)

                Spacer()

                Button {
                    capture()
                } label: {
                    ZStack {
                        Circle().strokeBorder(Color.white, lineWidth: 4).frame(width: 76, height: 76)
                        Circle().fill(Color.white).frame(width: 62, height: 62)
                    }
                    .contentShape(Circle())
                }
                .buttonStyle(ShutterStyle())
                .accessibilityLabel(.cameraShutterA11yLabel)

                Spacer()

                Button {
                    enterManually()
                } label: {
                    Text(.cameraManualButton)
                        .font(.subheadline.weight(.semibold))
                        .foregroundStyle(.ybText)
                        .frame(minWidth: YBSize.touchMin, minHeight: YBSize.touchMin)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel(.assistantActionEnterManually)
            }
            .padding(.horizontal, 56)
        }
        .padding(.top, YBSpace.s4)
        .padding(.bottom, YBSpace.s3)
        .frame(maxWidth: .infinity)
        .background(Color.black)
    }

    // MARK: - Akış

    /// ~1,2 sn sonra fiş "algılanır", köşeler kilitlenir; 0,8 sn sonra otomatik çekilir.
    private func lockSequence() async {
        guard !captured else { return }
        locked = false
        guard !showPicker else { return }
        try? await Task.sleep(for: .seconds(1.2))
        guard !Task.isCancelled, !captured else { return }
        withAnimation(reduceMotion ? .easeInOut(duration: 0.2) : .spring(response: 0.35, dampingFraction: 0.72)) {
            locked = true
        }
        UIAccessibility.post(notification: .announcement,
                             argument: mode == .receipt ? String(localized: .cameraScanReceiptDetected) : String(localized: .cameraScanDocumentDetected))
        try? await Task.sleep(for: .seconds(0.8))
        guard !Task.isCancelled else { return }
        capture()
    }

    private func capture() {
        guard !captured else { return }
        captured = true
        let mode = mode
        Task {
            if !reduceMotion {
                withAnimation(.easeOut(duration: 0.08)) { shutterFlash = true }
                try? await Task.sleep(for: .milliseconds(90))
                withAnimation(.easeIn(duration: 0.2)) { shutterFlash = false }
            }
            try? await Task.sleep(for: .milliseconds(160))
            deliver(mode: mode, image: nil)
        }
    }

    /// Sonucu asistana verir, Asistan sekmesine geçer ve kapanır.
    private func deliver(mode: Mode, image: UIImage?) {
        switch mode {
        case .receipt: model.receiveReceipt(image: image, store: store)
        case .document: model.receiveDocumentPhoto(image: image, store: store)
        }
        router.tab = .assistant
        dismiss()
    }

    /// "Elle": kamera kapanır, ardından Hareket ekle açılır.
    private func enterManually() {
        captured = true
        dismiss()
        let router = router
        Task {
            try? await Task.sleep(for: .milliseconds(600))
            router.present(.addTransaction())
        }
    }
}

/// Dört köşe braketi (40 pt kol, 14 pt köşe yarıçapı).
private struct CornerBrackets: Shape {
    var arm: CGFloat = 40
    var radius: CGFloat = 14

    func path(in rect: CGRect) -> Path {
        var path = Path()
        let corners: [(CGPoint, CGPoint, CGPoint)] = [
            (CGPoint(x: rect.minX, y: rect.minY + arm), CGPoint(x: rect.minX, y: rect.minY), CGPoint(x: rect.minX + arm, y: rect.minY)),
            (CGPoint(x: rect.maxX - arm, y: rect.minY), CGPoint(x: rect.maxX, y: rect.minY), CGPoint(x: rect.maxX, y: rect.minY + arm)),
            (CGPoint(x: rect.maxX, y: rect.maxY - arm), CGPoint(x: rect.maxX, y: rect.maxY), CGPoint(x: rect.maxX - arm, y: rect.maxY)),
            (CGPoint(x: rect.minX + arm, y: rect.maxY), CGPoint(x: rect.minX, y: rect.maxY), CGPoint(x: rect.minX, y: rect.maxY - arm)),
        ]
        for (start, corner, end) in corners {
            path.move(to: start)
            path.addArc(tangent1End: corner, tangent2End: end, radius: radius)
            path.addLine(to: end)
        }
        return path
    }
}

/// Deklanşör: basılıyken küçülür.
private struct ShutterStyle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .scaleEffect(configuration.isPressed ? 0.92 : 1)
            .animation(.easeOut(duration: 0.12), value: configuration.isPressed)
    }
}

#Preview {
    CameraView()
        .environment(AppStore(mode: .demo))
        .environment(Router())
        .environment(AssistantModel())
}
