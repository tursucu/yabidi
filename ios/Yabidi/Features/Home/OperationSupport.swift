import SwiftUI

// Sunucu işlemlerinin (docs/decisions/server-calculations.md) ekrandaki ortak parçaları: düğmede bekleme göstergesi ve
// işlemi çalıştırıp sonucu bildiren yardımcı. Rakamlar sunucudan gelir; ekran yalnızca işlemi ister ve yanıtı gösterir.

extension View {
    /// İşlem sürerken etiket gizlenir, yerinde bekleme göstergesi döner ve düğmeye dokunulamaz.
    /// Düğmenin boyu değişmez (etiket saydam kalır).
    func ybBusy(_ busy: Bool, tint: Color = .ybOnPrimary) -> some View {
        opacity(busy ? 0 : 1)
            .overlay {
                if busy {
                    ProgressView()
                        .tint(tint)
                        .accessibilityLabel(Text(.operationSavingA11y))
                }
            }
            .allowsHitTesting(!busy)
    }
}

/// Araç çubuğundaki onay düğmesi: işlem sürerken onay işareti yerine bekleme göstergesi.
struct YBToolbarBusyIcon: View {
    let systemImage: String
    let busy: Bool

    var body: some View {
        if busy {
            ProgressView()
                .accessibilityLabel(Text(.operationSavingA11y))
        } else {
            Image(systemName: systemImage)
        }
    }
}

extension Router {
    /// Sunucu işlemini çalıştırır; başarılıysa true döner. Sunucu reddi, bağlantı ve oturum hataları `FinanceSync`
    /// tarafından bildirilir (bant, bağlantı ekranı, giriş); burada yalnızca örnek veri uyarısı gösterilir.
    @discardableResult
    func perform(_ work: () async throws -> Void) async -> Bool {
        do {
            try await work()
            return true
        } catch let error as FinanceOperationError {
            showToast(error.message, systemImage: "info.circle.fill")
            return false
        } catch {
            return false
        }
    }

    /// Arkada çalışan işlem ("Geri al", okundu işareti): sonucu beklenmez. Sunucu hataları `FinanceSync` tarafından
    /// bildirilir; örnek veride sessiz kalır, yalnızca kullanıcının istediği geri almada uyarı çıkar.
    func performInBackground(announceDemo: Bool = false, _ work: @escaping () async throws -> Void) {
        Task {
            do {
                try await work()
            } catch let error as FinanceOperationError where announceDemo {
                showToast(error.message, systemImage: "info.circle.fill")
            } catch {}
        }
    }

    /// "Geri al" bandının eylemi: işlem arkada çalışır; örnek veride uyarı gösterilir.
    func undo(_ work: @escaping () async throws -> Void) -> () -> Void {
        { [weak self] in self?.performInBackground(announceDemo: true, work) }
    }
}
