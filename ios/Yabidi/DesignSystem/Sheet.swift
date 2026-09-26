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

    /// Kaydedilmemiş veri varken aşağı çekmeyi kapatır; `isAsking` açılınca "Değişiklikleri at" / "Düzenlemeye devam et"
    /// onayı sorar. `message` nil ise açıklama satırı olmaz.
    @ViewBuilder
    func ybDiscardGuard(isDirty: Bool, isAsking: Binding<Bool>,
                        title: LocalizedStringKey = "Değişiklikler kaydedilmedi",
                        message: LocalizedStringKey? = "Çıkarsan girdiğin bilgiler silinir.",
                        onDiscard: @escaping () -> Void) -> some View {
        let guarded = interactiveDismissDisabled(isDirty)
        if let message {
            guarded.confirmationDialog(title, isPresented: isAsking, titleVisibility: .visible) {
                Button("Değişiklikleri at", role: .destructive, action: onDiscard)
                Button("Düzenlemeye devam et", role: .cancel) {}
            } message: {
                Text(message)
            }
        } else {
            guarded.confirmationDialog(title, isPresented: isAsking, titleVisibility: .visible) {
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
