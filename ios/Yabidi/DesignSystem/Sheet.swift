import SwiftUI
import UIKit

// MARK: - Sheet (`yb-sheet`)

extension View {
    /// Sheet görünümü: köşe 32, sürükleme tutamağı görünür; zemin varsayılan `surface`.
    func ybSheet(detents: Set<PresentationDetent> = [.large], background: Color = .ybSurface) -> some View {
        presentationDetents(detents)
            .presentationCornerRadius(YBRadius.sheet)
            .presentationBackground(background)
            .presentationDragIndicator(.visible)
    }

    /// Kaydedilmemiş veri varken sheet'in aşağı çekilerek kapanmasını engeller. Onay "Vazgeç" düğmesine
    /// `ybDiscardDialog` ile bağlanır.
    func ybDiscardGuard(isDirty: Bool) -> some View {
        interactiveDismissDisabled(isDirty)
    }

    /// "Değişiklikleri at" / "Düzenlemeye devam et" onayı; `message` nil ise açıklama satırı olmaz.
    /// Onayı açan düğmeye bağlanır: iOS 26'da onay bağlandığı görünümden açılır, sayfaya bağlanırsa oku ekranın ortasını gösterir.
    @ViewBuilder
    func ybDiscardDialog(isPresented: Binding<Bool>,
                         title: LocalizedStringKey = "Değişiklikler kaydedilmedi",
                         message: LocalizedStringKey? = "Çıkarsan girdiğin bilgiler silinir.",
                         onDiscard: @escaping () -> Void) -> some View {
        if let message {
            confirmationDialog(title, isPresented: isPresented, titleVisibility: .visible) {
                Button("Değişiklikleri at", role: .destructive, action: onDiscard)
                Button("Düzenlemeye devam et", role: .cancel) {}
            } message: {
                Text(message)
            }
        } else {
            confirmationDialog(title, isPresented: isPresented, titleVisibility: .visible) {
                Button("Değişiklikleri at", role: .destructive, action: onDiscard)
                Button("Düzenlemeye devam et", role: .cancel) {}
            }
        }
    }

    /// Dönüş tuşu olmayan klavyeler (`.decimalPad`) için klavyenin üstünde kalın "Bitti"; klavyeyi kapatır.
    func ybKeyboardDone() -> some View {
        toolbar {
            ToolbarItemGroup(placement: .keyboard) {
                Spacer()
                Button("Bitti") {
                    UIApplication.shared.sendAction(#selector(UIResponder.resignFirstResponder), to: nil, from: nil, for: nil)
                }
                .fontWeight(.semibold)
            }
        }
    }
}
