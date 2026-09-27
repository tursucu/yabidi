import Foundation
import Observation
import UIKit
import os

/// Oturumdaki kişinin profili: ad, soyadı, e-posta ve fotoğraf (docs/decisions/auth-and-notifications.md §1).
/// Veri sunucudadır (`me`, `/v1/me/photo`); burada yalnızca bellekte durur, telefona yazılmaz. Fotoğraf Bearer ile iner ve
/// sürümü (`me.photoVersion`) değişince yeniden indirilir; Google'dan resim yüklenmez.
/// - Gerçek mod: `FinanceSync.load` finans görünümüyle birlikte yükler, öne gelişte ve aşağı çekmede yenilenir; çıkışta
///   boşalır.
/// - Örnek mod: setin kişisi (Türkiye Ayşe Yılmaz, ABD Emily Carter, Kanada Sophie Tremblay; fotoğrafsız); değişiklik
///   kaydedilmez.
@Observable
final class ProfileService {
    enum State: Equatable {
        /// Oturum yok ya da yükleme başlamadı.
        case idle
        case loading
        case loaded
        /// İlk yükleme başarısız; sonraki öne gelişte yeniden denenir.
        case failed
    }

    let mode: DataMode
    private(set) var user: UserProfile?
    /// Sunucunun kare JPEG'i (bellekte).
    private(set) var photo: UIImage?
    private(set) var state: State = .idle
    /// Fotoğraf yükleniyor ya da kaldırılıyor.
    private(set) var isUpdatingPhoto = false

    /// Bellekteki fotoğrafın sürümü.
    @ObservationIgnored private var loadedPhotoVersion: String?
    /// Oturum kuşağı: çıkışta artar; eski isteklerin sonucu yok sayılır.
    @ObservationIgnored private var generation = 0

    private static let log = Logger(subsystem: "com.yabidi.app", category: "profile")

    /// Örnek verideki kişi (ekran görüntüleri ve tanıtım): ad, setin görünümündeki addır (spec/mock-data*.json userName).
    static var demoUser: UserProfile {
        let (given, family, email): (String, String, String) = switch DemoMarket.current {
        case .tr: (MockData.userName, "Yılmaz", "ad@ornek.com")
        case .us: ("Emily", "Carter", "emily@example.com")
        case .ca: ("Sophie", "Tremblay", "sophie@example.com")
        }
        return UserProfile(id: "demo", displayName: given + " " + family, givenName: given, familyName: family, email: email,
                           emailVerified: true, provider: .email)
    }

    /// Önizlemeler için örnek profil.
    static let preview = ProfileService(mode: .demo)

    init(mode: DataMode = .current) {
        self.mode = mode
        if mode == .demo {
            user = Self.demoUser
            state = .loaded
        }
    }

    private var api: APIClient { .shared }

    // MARK: - Görünüm

    /// "Ad Soyad"; ad yoksa nil.
    var fullName: String? {
        if let name = PersonName.clean(user?.displayName), !name.isEmpty { return name }
        return PersonName.full(given: user?.givenName, family: user?.familyName)
    }

    /// Avatarın baş harfleri ("MT"); ad yoksa e-postadan, o da yoksa nil (kişi ikonu).
    var initials: String? {
        PersonName.initials(given: user?.givenName, family: user?.familyName, email: user?.email)
    }

    var email: String? { user?.email }

    /// Sunucuda ad ve soyadı ikisi de boş (Apple'ın ikinci yetkilendirmesi, e-postayla giriş): kurulum adı sorar.
    var needsName: Bool { state == .loaded && fullName == nil }

    // MARK: - Yükleme

    /// `me` ve (sürümü değiştiyse) fotoğraf. Hata sessizdir: bellekteki profil kalır.
    func load() async {
        guard mode == .live, AuthService.shared.isSignedIn else { return }
        let generation = self.generation
        if user == nil { state = .loading }
        do {
            let me = try await api.me()
            guard generation == self.generation else { return }
            user = me
            state = .loaded
            await loadPhoto(version: me.photoVersion, generation: generation)
        } catch {
            guard generation == self.generation else { return }
            Self.log.notice("profil yüklenemedi: \(String(describing: error), privacy: .public)")
            if user == nil { state = .failed }
        }
    }

    private func loadPhoto(version: String?, generation: Int) async {
        guard let version else {
            photo = nil
            loadedPhotoVersion = nil
            return
        }
        guard version != loadedPhotoVersion else { return }
        do {
            let data = try await api.profilePhoto()
            guard generation == self.generation else { return }
            photo = data.flatMap { UIImage(data: $0) }
            loadedPhotoVersion = photo == nil ? nil : version
        } catch {
            // Eski fotoğraf (varsa) kalır; sonraki yüklemede yeniden denenir.
            Self.log.notice("profil fotoğrafı indirilemedi: \(String(describing: error), privacy: .public)")
        }
    }

    /// Çıkış: bellek boşalır.
    func clear() {
        generation += 1
        user = mode == .demo ? Self.demoUser : nil
        state = mode == .demo ? .loaded : .idle
        photo = nil
        loadedPhotoVersion = nil
        isUpdatingPhoto = false
    }

    // MARK: - Değişiklikler (sunucuya gider)

    /// Adı ve soyadı yazar (sunucu kırpar; her biri en çok 50 karakter, ikisi birden boş olamaz). Selamlama adı sunucuda
    /// yeni adı izler: çağıran finans görünümünü yeniler.
    func updateName(given: String, family: String) async throws {
        guard mode == .live else { throw FinanceOperationError.demoReadOnly }
        let me = try await api.updateMyName(given: PersonName.clean(given) ?? "", family: PersonName.clean(family) ?? "")
        user = me
    }

    /// Galeriden seçilen resmi kare 512 JPEG'e çevirip yükler; resim hemen gösterilir.
    func setPhoto(from data: Data) async throws {
        guard mode == .live else { throw FinanceOperationError.demoReadOnly }
        isUpdatingPhoto = true
        defer { isUpdatingPhoto = false }
        let jpeg = await Task.detached(priority: .userInitiated) { ProfilePhotoProcessor.squareJPEG(from: data) }.value
        guard let jpeg, let image = UIImage(data: jpeg) else { throw ProfilePhotoError.unreadable }
        let version = try await api.uploadProfilePhoto(jpeg)
        photo = image
        loadedPhotoVersion = version
        user?.photoVersion = version
    }

    /// Fotoğrafı kaldırır; avatar baş harflere döner. Google'ın resmi bir daha gelmez.
    func removePhoto() async throws {
        guard mode == .live else { throw FinanceOperationError.demoReadOnly }
        isUpdatingPhoto = true
        defer { isUpdatingPhoto = false }
        try await api.deleteProfilePhoto()
        photo = nil
        loadedPhotoVersion = nil
        user?.photoVersion = nil
    }

    /// Yeni adrese 6 haneli kod gönderir (`VerificationError` ya da `APIError`).
    func startEmailChange(_ email: String) async throws {
        guard mode == .live else { throw FinanceOperationError.demoReadOnly }
        try await api.startEmailChange(email: email)
    }

    /// Kodu doğrular; adres hemen güncellenir.
    func verifyEmailChange(email: String, code: String) async throws {
        guard mode == .live else { throw FinanceOperationError.demoReadOnly }
        let address = try await api.verifyEmailChange(email: email, code: code)
        user?.email = address
        user?.emailVerified = true
    }
}

/// Profil fotoğrafının telefondaki hataları.
enum ProfilePhotoError: LocalizedError {
    /// Seçilen dosya resim olarak okunamadı.
    case unreadable

    var errorDescription: String? {
        String(localized: .errorPhotoUnreadable)
    }
}
