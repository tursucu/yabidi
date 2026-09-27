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

    /// Kaydedilmemiş veri varken sheet'in aşağı çekilerek kapanmasını engeller; `isAsking` açılınca
    /// "Discard changes" / "Keep editing" onayı alttan açılan sayfa olarak sorulur (`YBConfirmDialog`).
    func ybDiscardGuard(isDirty: Bool, isAsking: Binding<Bool>,
                        title: LocalizedStringResource = .dsDiscardGuardTitle,
                        message: LocalizedStringResource = .dsDiscardGuardMessage,
                        onDiscard: @escaping () -> Void) -> some View {
        interactiveDismissDisabled(isDirty)
            .ybConfirmDialog(Text(title), isPresented: isAsking, message: Text(message),
                             confirmTitle: .dsDiscardGuardDiscard, cancelTitle: .dsDiscardGuardKeepEditing,
                             systemImage: "trash", action: onDiscard)
    }

    /// Dönüş tuşu olmayan klavyeler (`.decimalPad`) için klavyenin üstünde kalın "Done" ("Bitti"); klavyeyi kapatır.
    func ybKeyboardDone() -> some View {
        toolbar {
            ToolbarItemGroup(placement: .keyboard) {
                Spacer()
                Button(.commonDone) {
                    UIApplication.shared.sendAction(#selector(UIResponder.resignFirstResponder), to: nil, from: nil, for: nil)
                }
                .fontWeight(.semibold)
            }
        }
    }
}
