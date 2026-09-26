import SwiftUI
import UIKit

/// Kod adımı (e-postayla giriş ve telefon doğrulaması): 6 haneli kod, altı hane dolunca kendiliğinden gönderilir.
/// Kod klavyenin önerisinden (Mail, Mesajlar; `.oneTimeCode`) ya da yapıştırılarak da gelir. Yeni kod 60 saniyede bir
/// (ya da sunucunun `Retry-After` süresinden sonra) istenebilir. Başarıda üst akış ekranı değiştirir.
struct CodeEntryView: View {
    enum Channel {
        case email, sms
    }

    let channel: Channel
    /// Kodun gittiği adres ya da numara, gösterim biçiminde.
    let destination: String
    let verify: (String) async throws -> Void
    let resend: () async throws -> Void
    /// Kod tüketildi ve baştan başlanmalı (numara başka hesapta): önceki adıma hata metniyle dönülür.
    var onRestart: ((String) -> Void)?

    @State private var code = ""
    @State private var verifying = false
    @State private var resending = false
    /// Beş yanlış denemeden sonra: yeni kod istenene kadar alan kapalı.
    @State private var locked = false
    @State private var error: String?
    @State private var notice: String?
    @State private var resendAt: Date
    @State private var failTick = 0
    @State private var successTick = 0
    @FocusState private var focused: Bool

    private static let codeLength = 6
    private static let resendInterval: TimeInterval = 60

    init(channel: Channel, destination: String, resendAt: Date, verify: @escaping (String) async throws -> Void,
         resend: @escaping () async throws -> Void, onRestart: ((String) -> Void)? = nil) {
        self.channel = channel
        self.destination = destination
        self.verify = verify
        self.resend = resend
        self.onRestart = onRestart
        _resendAt = State(initialValue: resendAt)
    }

    var body: some View {
        OnbStepPage(spacing: YBSpace.s5, topPadding: YBSpace.s4) {
            OnbTitleBlock(title: Text("Kodu yaz"), message: message)
            VStack(alignment: .leading, spacing: YBSpace.s3) {
                // Kontrol sürerken alan kapanmaz (klavye inip çıkmasın); yazılan yok sayılır.
                VerificationCodeField(code: $code, length: Self.codeLength, isError: error != nil,
                                      acceptsInput: !verifying, focused: $focused)
                    .disabled(locked)
                status
            }
            resendRow
            if channel == .email {
                Text("Kod birkaç dakika içinde gelmezse gereksiz (spam) klasörüne de bak.")
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
        } dock: {
            Button("Doğrula", action: submit)
                .buttonStyle(.yb(.primary, size: .block))
                .disabled(code.count < Self.codeLength || locked || verifying)
        }
        .onChange(of: code) { _, new in
            // Yeni kod yazılmaya başlanınca önceki hata ya da bilgi kalkar.
            if !new.isEmpty {
                error = nil
                notice = nil
            }
            if new.count == Self.codeLength { submit() }
        }
        .task {
            // Sayfa geçişi bitince klavye açılır (geçiş sırasında odak tutmayabilir).
            try? await Task.sleep(for: .milliseconds(450))
            if !locked { focused = true }
        }
        .sensoryFeedback(.error, trigger: failTick)
        .sensoryFeedback(.success, trigger: successTick)
    }

    private var message: Text {
        let target = Text(verbatim: destination).fontWeight(.semibold).foregroundStyle(.ybText)
        switch channel {
        case .email: return Text("\(target) adresine gönderdiğimiz 6 haneli kodu yaz.")
        case .sms: return Text("\(target) numarasına SMS ile gönderdiğimiz 6 haneli kodu yaz.")
        }
    }

    /// Hata, kontrol ya da bilgi satırı.
    @ViewBuilder
    private var status: some View {
        if let error {
            Label(error, systemImage: "exclamationmark.circle.fill")
                .font(.footnote)
                .foregroundStyle(.ybNegative)
        } else if verifying {
            HStack(spacing: YBSpace.s2) {
                ProgressView().controlSize(.small)
                Text("Kontrol ediliyor")
            }
            .font(.footnote)
            .foregroundStyle(.ybTextSecondary)
            .accessibilityElement(children: .combine)
        } else if let notice {
            Label(notice, systemImage: "checkmark.circle.fill")
                .font(.footnote)
                .foregroundStyle(.ybPositive)
        }
    }

    /// "Kodu tekrar gönder" ya da kalan süre.
    private var resendRow: some View {
        TimelineView(.periodic(from: .now, by: 1)) { context in
            let remaining = Int(resendAt.timeIntervalSince(context.date).rounded(.up))
            if remaining > 0 {
                Text("Yeni kodu \(VerificationError.waitText(remaining)) sonra isteyebilirsin.")
                    .font(.subheadline)
                    .monospacedDigit()
                    .foregroundStyle(.ybTextSecondary)
            } else {
                Button(action: resendCode) {
                    Text("Kodu tekrar gönder")
                        .opacity(resending ? 0 : 1)
                        .overlay {
                            if resending { ProgressView().controlSize(.small) }
                        }
                }
                .buttonStyle(.yb(.text, size: .compact))
                .allowsHitTesting(!resending && !verifying)
                .padding(.leading, -YBSpace.s3)
                .accessibilityLabel(resending ? Text("Kod gönderiliyor") : Text("Kodu tekrar gönder"))
            }
        }
    }

    // MARK: - İşlemler

    private func submit() {
        guard code.count == Self.codeLength, !verifying, !locked else { return }
        let entered = code
        verifying = true
        error = nil
        notice = nil
        Task {
            do {
                try await verify(entered)
                // Oturum açıldı ya da telefon doğrulandı; üst akış ekranı değiştirir. Gösterge o ana kadar döner.
                successTick += 1
            } catch {
                verifying = false
                show(error)
            }
        }
    }

    private func resendCode() {
        guard !resending, !verifying else { return }
        resending = true
        error = nil
        notice = nil
        Task {
            do {
                try await resend()
                resendAt = Date().addingTimeInterval(Self.resendInterval)
                locked = false
                code = ""
                let sent = String(localized: "Yeni kod gönderildi.")
                notice = sent
                UIAccessibility.post(notification: .announcement, argument: sent)
                focused = true
            } catch VerificationError.tooManyRequests(let seconds) {
                resendAt = Date().addingTimeInterval(TimeInterval(seconds ?? Int(Self.resendInterval)))
                show(VerificationError.tooManyRequests(retryAfter: seconds))
            } catch {
                show(error)
            }
            resending = false
        }
    }

    /// Hata metni alanın altında durur; yanlış kod silinir, ekran okuyucu duyurur.
    private func show(_ failure: any Error) {
        if case APIError.cancelled = failure { return }
        let text = (failure as? LocalizedError)?.errorDescription ?? String(localized: "Doğrulama tamamlanamadı. Tekrar dene.")
        switch failure {
        case VerificationError.phoneInUse:
            if let onRestart {
                onRestart(text)
                return
            }
        case VerificationError.attemptsExceeded:
            locked = true
            code = ""
        case VerificationError.codeInvalid:
            code = ""
        default:
            break
        }
        error = text
        failTick += 1
        if !locked { focused = true }
        UIAccessibility.post(notification: .announcement, argument: text)
    }
}

// MARK: - Kod alanı

/// Tek kullanımlık kod alanı: `TextField` görünümündeki kutular (`surface-2`, 12 pt köşe; odakta 2 pt `primary`,
/// hatada 2 pt `negative`). Üstte görünmez bir metin alanı durur: dokununca klavye açılır, basılı tutunca "Yapıştır"
/// çıkar, `.oneTimeCode` önerisi gelir. Yapıştırılan ya da önerilen metnin rakamları alınır ("123 456" → "123456").
struct VerificationCodeField: View {
    @Binding var code: String
    var length = 6
    var isError = false
    /// false iken yazılan yok sayılır (kod kontrol edilirken); alan odakta kalır.
    var acceptsInput = true
    var focused: FocusState<Bool>.Binding

    @Environment(\.isEnabled) private var isEnabled
    @ScaledMetric(relativeTo: .title2) private var cellHeight: CGFloat = 56

    var body: some View {
        ZStack {
            HStack(spacing: YBSpace.s2) {
                ForEach(0..<length, id: \.self) { index in
                    cell(index)
                }
            }
            .accessibilityHidden(true)

            TextField("", text: digitsOnly)
                .keyboardType(.numberPad)
                .textContentType(.oneTimeCode)
                .focused(focused)
                .foregroundStyle(.clear)
                .tint(.clear)
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .contentShape(Rectangle())
                .accessibilityLabel("Doğrulama kodu")
                .accessibilityValue(code.isEmpty ? Text("Boş") : Text(verbatim: code.map(String.init).joined(separator: " ")))
        }
        .frame(height: cellHeight)
    }

    private func cell(_ index: Int) -> some View {
        let digits = Array(code)
        let active = isEnabled && focused.wrappedValue && index == min(digits.count, length - 1)
        let shape = RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous)
        return Text(verbatim: index < digits.count ? String(digits[index]) : "")
            .font(.ybTitle2)
            .monospacedDigit()
            .foregroundStyle(isEnabled ? Color.ybText : Color.ybTextDisabled)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(.ybSurface2, in: shape)
            .overlay {
                shape.strokeBorder(isError ? Color.ybNegative : (active ? Color.ybPrimary : Color.clear), lineWidth: 2)
            }
    }

    /// Yazılan, yapıştırılan ya da önerilen metnin ilk `length` rakamı.
    private var digitsOnly: Binding<String> {
        Binding {
            code
        } set: { text in
            guard acceptsInput else { return }
            code = Self.merged(PhoneNumber.asciiDigits(text), previous: code, length: length)
        }
    }

    /// Yarım yazılmış kodun önüne ya da arkasına tam kod yapıştırılırsa (ya da öneri eklenirse) yalnızca eklenen kod
    /// alınır: "123" + "123456" → "123456". Tek tek yazmada ve silmede rakamlar olduğu gibi kalır.
    static func merged(_ digits: String, previous: String, length: Int) -> String {
        var inserted = digits
        if digits.count > previous.count {
            if digits.hasPrefix(previous) {
                inserted = String(digits.dropFirst(previous.count))
            } else if digits.hasSuffix(previous) {
                inserted = String(digits.dropLast(previous.count))
            }
        }
        return String((inserted.count >= length ? inserted : digits).prefix(length))
    }
}

#Preview {
    NavigationStack {
        CodeEntryView(channel: .email, destination: "ad@ornek.com", resendAt: Date().addingTimeInterval(42),
                      verify: { _ in throw VerificationError.codeInvalid }, resend: {})
    }
    .background(Color.ybSurface)
}
