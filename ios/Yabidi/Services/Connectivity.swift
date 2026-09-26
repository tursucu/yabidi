import Network
import Observation

/// Cihazın internet yolu (`NWPathMonitor`). Veri yalnızca sunucuda olduğu için bağlantı yokken uygulama kullanılamaz
/// (`ConnectionRequiredView`). İlk bilgi gelene kadar bağlı sayılır.
@Observable
final class Connectivity {
    private(set) var isOnline = true

    @ObservationIgnored private var monitorTask: Task<Void, Never>?

    /// İzlemeyi başlatır (gerçek mod). Tekrar çağrılınca bir şey yapmaz.
    func start() {
        guard monitorTask == nil else { return }
        monitorTask = Task { [weak self] in
            for await path in NWPathMonitor() {
                guard let self else { return }
                self.update(path.status == .satisfied)
            }
        }
    }

    /// Bir istek sunucuya ulaştı: yol bilgisi geride kalmış olsa da bağlı sayılır (bir sonraki yol değişikliğine kadar).
    func markReachable() {
        update(true)
    }

    private func update(_ online: Bool) {
        guard isOnline != online else { return }
        isOnline = online
    }
}
