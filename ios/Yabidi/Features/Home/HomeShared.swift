import SwiftUI

/// Kart ve satır sonundaki ok (`yb-chev`).
struct HomeChevron: View {
    var body: some View {
        Image(systemName: "chevron.right")
            .font(.footnote.weight(.semibold))
            .foregroundStyle(.ybTextTertiary)
            .accessibilityHidden(true)
    }
}

/// Profil ve Premium ekranlarından açılan bilgi sayfaları.
enum HomeInfoTopic: Hashable {
    case help, terms, privacy
}

/// Yardım, kullanım koşulları ve gizlilik metni (push).
struct HomeInfoPage: View {
    @Environment(Router.self) private var router
    let topic: HomeInfoTopic

    var body: some View {
        YBPage(spacing: YBSpace.s6) {
            switch topic {
            case .help:
                block("Hareket nasıl eklenir?",
                      "Sağ üstteki + düğmesine dokun ya da asistana “85 lira kahve” gibi yaz. Asistan her kaydı bir onay kartıyla sorar.")
                block("Fiş ya da ekstre nasıl okutulur?",
                      "Asistan sekmesinde + düğmesinden fotoğraf çek ya da dosya seç. Zaten kayıtlı olan hareketler tekrar eklenmez.")
                block("Tutarları nasıl gizlerim?",
                      "Özet’teki göz düğmesi tüm tutarları •••• yapar; uygulama değiştiricide de gizli kalır.")
                block("Verilerim nerede?",
                      "Tüm hesapların ve hareketlerin Profil > Veri bölümünden dışa aktarılabilir.")
                Button("Asistana sor") { router.tab = .assistant }
                    .buttonStyle(.yb(.secondary, size: .block))
            case .terms:
                block("Hizmet",
                      "yabidi; gelir ve giderlerini kaydetmen, bütçe, hedef ve borç planı kurman için bir araçtır. Finansal, hukuki ya da vergi tavsiyesi vermez.")
                block("Hesaplamalar",
                      "Borç, hedef ve yatırım hesapları simülasyondur; gerçek faiz, kur ve ödeme tarihleri farklı olabilir. Kararlarını kendi değerlendirmenle ver.")
                block("Abonelik",
                      "Premium, App Store hesabın üzerinden yenilenir. Dönem bitmeden iptal etmezsen otomatik uzar; iptal ve iadeler App Store kurallarına tabidir.")
                block("Hesabın",
                      "Hesabını ve tüm verilerini istediğin zaman Profil > Veri bölümünden silebilirsin.")
            case .privacy:
                block("Verilerin",
                      "Hareketlerin, hesapların ve planların yalnızca sana hizmet vermek için işlenir; reklam için kullanılmaz, satılmaz.")
                block("Belgeler",
                      "Fiş, fatura ve ekstreler yalnızca okunmak için işlenir; okuma bitince görüntüler saklanmaz.")
                block("Face ID",
                      "Yüz verilerin cihazından çıkmaz; yabidi yalnızca doğrulamanın sonucunu görür.")
                block("Kontrol sende",
                      "Verilerini Profil > Veri > Verilerimi dışa aktar ile indirebilir, hesabını ve tüm verilerini aynı bölümden silebilirsin.")
            }
        }
        .navigationTitle(title)
        .navigationBarTitleDisplayMode(.inline)
        .toolbar(.visible, for: .navigationBar)
    }

    private var title: Text {
        switch topic {
        case .help: Text("Yardım ve destek")
        case .terms: Text("Kullanım koşulları")
        case .privacy: Text("Gizlilik politikası")
        }
    }

    private func block(_ heading: LocalizedStringKey, _ text: LocalizedStringKey) -> some View {
        VStack(alignment: .leading, spacing: YBSpace.s1) {
            Text(heading)
                .font(.headline)
                .foregroundStyle(.ybText)
                .accessibilityAddTraits(.isHeader)
            Text(text)
                .font(.body)
                .foregroundStyle(.ybTextSecondary)
                .fixedSize(horizontal: false, vertical: true)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

#Preview {
    NavigationStack { HomeInfoPage(topic: .terms) }
        .environment(AppStore())
        .environment(Router())
}
