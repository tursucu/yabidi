import SwiftUI

// MARK: - Onay (`ConfirmDialog`)

/// `ConfirmDialog`: geri alınamaz ya da etkisi büyük bir işlemden önce alttan açılan onay sayfası.
/// Kurucu kararı (26 Eylül): onay, düğmeden açılan küçük pencere ya da ortada uyarı kutusu değil, sayfa olarak sorulur.
/// Başlık soru; gövde neyin etkileneceğini somut söyler. Fiil yıkıcı düğmede, "Cancel" ("Vazgeç") nötr; "Evet/Hayır"
/// kullanılmaz.
struct YBConfirmDialog: View {
    let title: Text
    let message: Text
    let confirmTitle: LocalizedStringResource
    var cancelTitle: LocalizedStringResource = .commonCancel
    var systemImage: String = "exclamationmark.triangle"
    let onConfirm: () -> Void
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        VStack(spacing: YBSpace.s5) {
            Image(systemName: systemImage)
                .font(.system(size: 22, weight: .semibold))
                .foregroundStyle(.ybNegative)
                .frame(width: 56, height: 56)
                .background(.ybNegativeSoft, in: Circle())
                .accessibilityHidden(true)
            VStack(spacing: YBSpace.s2) {
                title
                    .font(.ybTitle3)
                    .foregroundStyle(.ybText)
                    .accessibilityAddTraits(.isHeader)
                message
                    .font(.subheadline)
                    .foregroundStyle(.ybTextSecondary)
            }
            .multilineTextAlignment(.center)
            VStack(spacing: YBSpace.s3) {
                Button(confirmTitle, role: .destructive, action: onConfirm)
                    .buttonStyle(.yb(.destructive, size: .block))
                Button(cancelTitle) { dismiss() }
                    .buttonStyle(.yb(.neutral, size: .block))
            }
            .padding(.top, YBSpace.s1)
        }
        .padding(.horizontal, YBSpace.s5)
        .padding(.top, YBSpace.s8)
        .padding(.bottom, YBSpace.s3)
    }
}

extension View {
    /// `ConfirmDialog` sunar; sayfa yüksekliği içeriğe göre ayarlanır, büyük yazı boyutunda kaydırılır.
    /// Onaylanan işlem sayfa kapandıktan sonra çalışır: çıkış kök görünümü değiştirir, arşiv ekranı kapatır; sayfa açıkken
    /// yapılırsa sunumlar çakışır. İşlem, kapanırken temizlenen bir duruma bağlı olmamalı.
    func ybConfirmDialog(_ title: Text, isPresented: Binding<Bool>, message: Text,
                         confirmTitle: LocalizedStringResource, cancelTitle: LocalizedStringResource = .commonCancel,
                         systemImage: String = "exclamationmark.triangle",
                         action: @escaping () -> Void) -> some View {
        modifier(YBConfirmDialogPresenter(title: title, isPresented: isPresented, message: message,
                                          confirmTitle: confirmTitle, cancelTitle: cancelTitle,
                                          systemImage: systemImage, action: action))
    }
}

private struct YBConfirmDialogPresenter: ViewModifier {
    let title: Text
    @Binding var isPresented: Bool
    let message: Text
    let confirmTitle: LocalizedStringResource
    let cancelTitle: LocalizedStringResource
    let systemImage: String
    let action: () -> Void
    @State private var confirmed = false
    @State private var height: CGFloat = 340

    func body(content: Content) -> some View {
        content.sheet(isPresented: $isPresented, onDismiss: {
            guard confirmed else { return }
            confirmed = false
            action()
        }) {
            ScrollView {
                YBConfirmDialog(title: title, message: message, confirmTitle: confirmTitle, cancelTitle: cancelTitle,
                                systemImage: systemImage) {
                    confirmed = true
                    isPresented = false
                }
                .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = ceil($0) }
            }
            .scrollBounceBehavior(.basedOnSize)
            .ybSheet(detents: [.height(height)])
        }
    }
}

#Preview {
    @Previewable @State var shown = true
    Button("Çıkış yap") { shown = true }
        .ybConfirmDialog(Text("Çıkış yapılsın mı?"), isPresented: $shown,
                         message: Text("Verilerin bu cihazda kalır; tekrar giriş yaptığında kaldığın yerden devam edersin."),
                         confirmTitle: "Çıkış yap", systemImage: "rectangle.portrait.and.arrow.right") {}
}
