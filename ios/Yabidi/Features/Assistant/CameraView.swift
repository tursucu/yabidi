import SwiftUI

/// `YbCamera`: fiş ve belge çekimi (tam ekran). VisionKit'in belge tarayıcısı açılır: kenarları bulur, perspektifi düzeltir,
/// birden çok sayfa çekilebilir. Çekilen sayfalar yalnızca bellekte okunur (`DocumentReader`); galeriye ya da diske
/// yazılmaz. Sonuç asistanın yazma alanına ek olarak düşer ("Okunuyor…"), kullanıcı isterse bir not yazıp gönderir.
/// Kamera yoksa ya da açılamazsa ekran kapanır ve neden alttan açılan sayfada söylenir.
struct CameraView: View {
    @Environment(Router.self) private var router
    @Environment(AssistantModel.self) private var model
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        Group {
            if DocumentCameraView.isAvailable {
                DocumentCameraView { pages in
                    model.attachScan(pages)
                    finish()
                } onCancel: {
                    dismiss()
                } onError: { _ in
                    finish(issue: .cameraUnavailable)
                }
                .ignoresSafeArea()
            } else {
                Color.black
                    .ignoresSafeArea()
                    .task { finish(issue: .cameraUnavailable) }
            }
        }
        .statusBarHidden()
    }

    /// Asistana döner; sorun varsa asistan ekranında alttan açılan sayfada söylenir.
    private func finish(issue: AsstAttachmentIssue? = nil) {
        router.tab = .assistant
        dismiss()
        guard let issue else { return }
        let model = model
        Task {
            // Tam ekran kapanırken açılan sayfa görünmeyebilir: kapanma bitince.
            try? await Task.sleep(for: .milliseconds(450))
            model.showAttachmentIssue(issue)
        }
    }
}
