import AuthenticationServices
import CryptoKit
import Foundation
import Security
import Synchronization
import UIKit

// Apple ve Google giriş akışları. AuthService bunları kullanır; ekranlar doğrudan çağırmaz.

// MARK: - Rastgele değer ve özet

nonisolated enum AuthCrypto {
    /// Kriptografik rastgele baytlar, base64url (dolgusuz). 32 bayt → 43 karakter.
    static func randomToken(byteCount: Int = 32) throws -> String {
        var bytes = [UInt8](repeating: 0, count: byteCount)
        guard SecRandomCopyBytes(kSecRandomDefault, byteCount, &bytes) == errSecSuccess else { throw APIError.signInFailed }
        return base64URL(Data(bytes))
    }

    /// Apple nonce'u: hex(SHA256(rawNonce)), küçük harf.
    static func sha256Hex(_ text: String) -> String {
        SHA256.hash(data: Data(text.utf8)).map { byte in
            let hex = String(byte, radix: 16)
            return byte < 16 ? "0" + hex : hex
        }.joined()
    }

    /// PKCE S256: base64url(SHA256(verifier)).
    static func pkceChallenge(for verifier: String) -> String {
        base64URL(Data(SHA256.hash(data: Data(verifier.utf8))))
    }

    static func base64URL(_ data: Data) -> String {
        data.base64EncodedString()
            .replacingOccurrences(of: "+", with: "-")
            .replacingOccurrences(of: "/", with: "_")
            .replacingOccurrences(of: "=", with: "")
    }
}

// MARK: - Sunum penceresi

enum PresentationAnchor {
    /// Öndeki sahnenin ana penceresi; giriş sayfaları bunun üstünde açılır.
    static func current() -> UIWindow? {
        let scenes = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
        let scene = scenes.first { $0.activationState == .foregroundActive } ?? scenes.first
        return scene?.keyWindow ?? scene?.windows.first
    }
}

// MARK: - Apple

/// `ASAuthorizationController` akışını async'e çevirir. Çağrı sürdükçe nesne yaşar.
final class AppleSignInFlow: NSObject, ASAuthorizationControllerDelegate, ASAuthorizationControllerPresentationContextProviding {
    private let anchor: ASPresentationAnchor
    private var controller: ASAuthorizationController?
    private var continuation: CheckedContinuation<ASAuthorizationAppleIDCredential, any Error>?

    init(anchor: ASPresentationAnchor) {
        self.anchor = anchor
    }

    /// `nonce`: hex(SHA256(rawNonce)). Ad ve e-posta yalnızca ilk girişte gelir.
    func run(nonce: String) async throws -> ASAuthorizationAppleIDCredential {
        let request = ASAuthorizationAppleIDProvider().createRequest()
        request.requestedScopes = [.fullName, .email]
        request.nonce = nonce
        let controller = ASAuthorizationController(authorizationRequests: [request])
        controller.delegate = self
        controller.presentationContextProvider = self
        self.controller = controller
        return try await withCheckedThrowingContinuation { continuation in
            self.continuation = continuation
            controller.performRequests()
        }
    }

    func authorizationController(controller: ASAuthorizationController, didCompleteWithAuthorization authorization: ASAuthorization) {
        if let credential = authorization.credential as? ASAuthorizationAppleIDCredential {
            finish(.success(credential))
        } else {
            finish(.failure(APIError.signInFailed))
        }
    }

    func authorizationController(controller: ASAuthorizationController, didCompleteWithError error: any Error) {
        finish(.failure(Self.map(error)))
    }

    func presentationAnchor(for controller: ASAuthorizationController) -> ASPresentationAnchor { anchor }

    private func finish(_ result: Result<ASAuthorizationAppleIDCredential, any Error>) {
        continuation?.resume(with: result)
        continuation = nil
        controller = nil
    }

    private static func map(_ error: any Error) -> APIError {
        guard let error = error as? ASAuthorizationError else { return .signInFailed }
        switch error.code {
        case .canceled: return .cancelled
        // Yetenek (entitlement) eksik ya da simülatörde Apple hesabı yok.
        case .unknown: return .notConfigured
        default: return .signInFailed
        }
    }
}

// MARK: - Google (ASWebAuthenticationSession + PKCE)

/// Google OAuth 2.0 yetkilendirme kodu akışı. iOS istemcisinin gizli anahtarı yoktur; kod PKCE ile değiştirilir.
final class GoogleSignInFlow: NSObject, ASWebAuthenticationPresentationContextProviding {
    private let anchor: ASPresentationAnchor
    private var session: ASWebAuthenticationSession?

    init(anchor: ASPresentationAnchor) {
        self.anchor = anchor
    }

    /// Tarayıcı sayfasını açar, yönlendirme adresini döndürür.
    func authorize(url: URL, callbackScheme: String) async throws -> URL {
        try await withCheckedThrowingContinuation { (continuation: CheckedContinuation<URL, any Error>) in
            let once = ResumeOnce(continuation)
            let session = ASWebAuthenticationSession(url: url, callback: .customScheme(callbackScheme)) { @Sendable callbackURL, error in
                if let callbackURL {
                    once.resume(with: .success(callbackURL))
                } else {
                    once.resume(with: .failure(GoogleOAuth.map(error)))
                }
            }
            session.presentationContextProvider = self
            self.session = session
            if !session.start() {
                once.resume(with: .failure(APIError.signInFailed))
            }
        }
    }

    func presentationAnchor(for session: ASWebAuthenticationSession) -> ASPresentationAnchor { anchor }
}

/// Devamı bir kez sürdürür; tamamlama bloğu ile `start()` hatası çakışırsa ikinci çağrı yok sayılır.
private nonisolated final class ResumeOnce<Value: Sendable>: Sendable {
    private let continuation: Mutex<CheckedContinuation<Value, any Error>?>

    init(_ continuation: CheckedContinuation<Value, any Error>) {
        self.continuation = Mutex(continuation)
    }

    func resume(with result: Result<Value, any Error>) {
        let pending = continuation.withLock { value in
            defer { value = nil }
            return value
        }
        pending?.resume(with: result)
    }
}

nonisolated enum GoogleOAuth {
    static let authorizationEndpoint = URL(string: "https://accounts.google.com/o/oauth2/v2/auth")!
    static let tokenEndpoint = URL(string: "https://oauth2.googleapis.com/token")!

    static func authorizationURL(clientID: String, redirectURI: String, challenge: String, state: String) -> URL {
        var components = URLComponents(url: authorizationEndpoint, resolvingAgainstBaseURL: false)!
        components.queryItems = [
            URLQueryItem(name: "client_id", value: clientID),
            URLQueryItem(name: "redirect_uri", value: redirectURI),
            URLQueryItem(name: "response_type", value: "code"),
            URLQueryItem(name: "scope", value: "openid email profile"),
            URLQueryItem(name: "code_challenge", value: challenge),
            URLQueryItem(name: "code_challenge_method", value: "S256"),
            URLQueryItem(name: "state", value: state),
        ]
        return components.url!
    }

    /// Yönlendirme adresinden yetkilendirme kodu; `state` tutmazsa ya da Google hata döndürdüyse fırlatır.
    static func code(from callback: URL, expectedState: String) throws -> String {
        let items = URLComponents(url: callback, resolvingAgainstBaseURL: false)?.queryItems ?? []
        func value(_ name: String) -> String? { items.first { $0.name == name }?.value }
        if let error = value("error") {
            throw error == "access_denied" ? APIError.cancelled : APIError.signInFailed
        }
        guard value("state") == expectedState, let code = value("code"), !code.isEmpty else { throw APIError.signInFailed }
        return code
    }

    /// Kodu Google'ın token ucunda ID token'a çevirir (gizli anahtar yok, PKCE doğrulayıcısı var).
    static func exchange(code: String, clientID: String, redirectURI: String, verifier: String,
                         transport: HTTPTransport) async throws -> String {
        var request = URLRequest(url: tokenEndpoint)
        request.httpMethod = "POST"
        request.setValue("application/x-www-form-urlencoded", forHTTPHeaderField: "Content-Type")
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        request.httpBody = formBody([
            ("code", code),
            ("client_id", clientID),
            ("redirect_uri", redirectURI),
            ("grant_type", "authorization_code"),
            ("code_verifier", verifier),
        ])
        let (data, response) = try await transport.data(for: request)
        let decoded = try? JSONDecoder().decode(TokenReply.self, from: data)
        guard (200..<300).contains(response.statusCode) else {
            throw APIError.server(code: "google_" + (decoded?.error ?? "http_\(response.statusCode)"), status: response.statusCode)
        }
        guard let idToken = decoded?.idToken, !idToken.isEmpty else { throw APIError.invalidResponse }
        return idToken
    }

    static func map(_ error: (any Error)?) -> APIError {
        guard let error = error as? ASWebAuthenticationSessionError else { return .signInFailed }
        return error.code == .canceledLogin ? .cancelled : .signInFailed
    }

    private struct TokenReply: Decodable {
        let idToken: String?
        let error: String?

        enum CodingKeys: String, CodingKey {
            case idToken = "id_token"
            case error
        }
    }

    private static let formAllowed = CharacterSet(charactersIn: "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~")

    private static func formBody(_ pairs: [(String, String)]) -> Data {
        let encoded = pairs.map { name, value in
            name + "=" + (value.addingPercentEncoding(withAllowedCharacters: formAllowed) ?? "")
        }
        return Data(encoded.joined(separator: "&").utf8)
    }
}
