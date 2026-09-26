// Bu dosya üretildi; elle düzenleme.
// Kaynak: design/system/tokens.json (Claude Design). Yeniden üretmek için: node design/scripts/tokens.mjs
// Kategori renkleri (cat-*) burada yok; CategoryTint.fg ve .bg üzerinden kullanılır.

import SwiftUI

// MARK: - Renk tokenları
// Her renk Asset Catalog'da (Any + Dark). Kod her zaman token adını kullanır, değer yazmaz.

extension ShapeStyle where Self == Color {
    /// `bg` · Ekran zemini. Her ekranın en altındaki katman.
    nonisolated static var ybBg: Color { Color("bg") }
    /// `surface` · Kartlar, gruplu listeler, sohbet asistan balonu. bg üzerinde.
    nonisolated static var ybSurface: Color { Color("surface") }
    /// `surface-2` · Form alanı dolgusu, segment kontrol izi, ikincil yüzey, iskelet yükleme blokları.
    nonisolated static var ybSurface2: Color { Color("surface2") }
    /// `surface-pressed` · Basılı liste satırı ve kart vurgusu (derived).
    nonisolated static var ybSurfacePressed: Color { Color("surfacePressed") }
    /// `surface-inverse` · Bildirim bandı (toast) zemini. Üstünde on-inverse (derived).
    nonisolated static var ybSurfaceInverse: Color { Color("surfaceInverse") }
    /// `border` · Dekoratif ayraç ve kart çizgisi (0.5–1 pt). Tek başına bir kontrolü tanımlamaz.
    nonisolated static var ybBorder: Color { Color("border") }
    /// `border-strong` · Kontrolü tanımlayan çizgi: kapalı onay kutusu halkası, çip çerçevesi, odaklanmamış arama alanı kenarı. bg, surface ve surface-2 üzerinde en az 3:1 (derived).
    nonisolated static var ybBorderStrong: Color { Color("borderStrong") }
    /// `text-primary` · Ana metin ve tüm gider tutarları. bg, surface, surface-2, primary-soft ve tüm -soft zeminlerde AA.
    nonisolated static var ybText: Color { Color("textPrimary") }
    /// `text-secondary` · İkincil metin, etiket, meta veri. bg, surface, surface-2 ve primary-soft üzerinde AA.
    nonisolated static var ybTextSecondary: Color { Color("textSecondary") }
    /// `text-tertiary` · Yalnızca placeholder ve pasif ipucu. bg, surface ve surface-2 üzerinde AA. Brief değeri (#8A919C / #6B727D) surface-2 üzerinde 4,5:1 altında kaldığı için ayarlandı; özgün değerler text-disabled olarak duruyor.
    nonisolated static var ybTextTertiary: Color { Color("textTertiary") }
    /// `text-disabled` · Yalnızca pasif (disabled) kontrol etiketleri; WCAG kontrast şartından muaf. Okunması gereken içerikte kullanma.
    nonisolated static var ybTextDisabled: Color { Color("textDisabled") }
    /// `primary` · yabidi mavisi: birincil buton, seçili öğe, bağlantı, odak, grafiklerde ana seri. Metin olarak bg, surface, surface-2 ve primary-soft üzerinde AA.
    nonisolated static var ybPrimary: Color { Color("primary") }
    /// `primary-pressed` · Birincil butonun basılı hali (derived). Üstünde on-primary.
    nonisolated static var ybPrimaryPressed: Color { Color("primaryPressed") }
    /// `on-primary` · primary ve primary-pressed dolgu üstündeki yazı ve ikon. Koyu temada koyu yazı.
    nonisolated static var ybOnPrimary: Color { Color("onPrimary") }
    /// `on-negative` · negative dolgulu yıkıcı butonun yazısı (derived). Takma ad: `on-primary`.
    nonisolated static var ybOnNegative: Color { Color("onPrimary") }
    /// `control-thumb` · Segment kontrolün seçili parçası (derived). Üstünde text-primary.
    nonisolated static var ybControlThumb: Color { Color("controlThumb") }
    /// `primary-soft` · Seçili arka plan: seçili satır, ikincil buton, AI öneri çipi. Üstünde primary veya text-primary.
    nonisolated static var ybPrimarySoft: Color { Color("primarySoft") }
    /// `primary-soft-pressed` · İkincil butonun ve seçili çipin basılı hali (derived).
    nonisolated static var ybPrimarySoftPressed: Color { Color("primarySoftPressed") }
    /// `on-inverse` · surface-inverse üstündeki metin (derived).
    nonisolated static var ybOnInverse: Color { Color("onInverse") }
    /// `on-inverse-accent` · surface-inverse üstündeki eylem bağlantısı, ör. bantta "Geri al" (derived).
    nonisolated static var ybOnInverseAccent: Color { Color("onInverseAccent") }
    /// `positive` · Gelir (+ işaretiyle), birikim, hedef ilerlemesi, başarı. Metin olarak bg, surface ve positive-soft üzerinde AA.
    nonisolated static var ybPositive: Color { Color("positive") }
    /// `positive-soft` · positive metin ve ikon zemini; ilerleme çubuğu izi. Açık değer brief'teki #E6F4EC'den AA için hafif açıldı.
    nonisolated static var ybPositiveSoft: Color { Color("positiveSoft") }
    /// `negative` · Yalnızca bütçe aşımı, geciken ödeme, hata ve yıkıcı eylem. Metin olarak bg, surface, surface-2 ve negative-soft üzerinde AA.
    nonisolated static var ybNegative: Color { Color("negative") }
    /// `negative-soft` · negative metin ve ikon zemini. Açık değer brief'teki #FBEAE8'den AA için hafif açıldı.
    nonisolated static var ybNegativeSoft: Color { Color("negativeSoft") }
    /// `warning` · Bütçe %80 uyarısı, yaklaşan son ödeme. Metin olarak bg, surface, surface-2 ve warning-soft üzerinde AA.
    nonisolated static var ybWarning: Color { Color("warning") }
    /// `warning-soft` · warning metin ve ikon zemini.
    nonisolated static var ybWarningSoft: Color { Color("warningSoft") }
    /// `chart-neutral` · Grafiklerde gider serisi ve "Diğer" dilimi: nötr gri, surface üzerinde en az 3:1 (derived).
    nonisolated static var ybChartNeutral: Color { Color("chartNeutral") }
    /// `focus` · Klavye, Tam Klavye Erişimi ve Switch Control odağı; focus-ring gölgesiyle çizilir. Takma ad: `primary`.
    nonisolated static var ybFocus: Color { Color("primary") }
    /// `glass-tinted` · iOS 27 Liquid Glass kaydırıcısı "tam renkli" konumdayken ve Şeffaflığı Azalt açıkken camın yerini alan opak yüzey.
    nonisolated static var ybGlassTinted: Color { Color("glassTinted") }
    /// `glass-edge` · Cam öğelerin üst kenar parlaması (specular) için ince çizgi.
    nonisolated static var ybGlassEdge: Color { Color("glassEdge") }
    /// `glass-shade` · Cam öğelerin koyulaşan dış kenarı (iOS 27).
    nonisolated static var ybGlassShade: Color { Color("glassShade") }
    /// `scrim` · Sheet ve diyalog arkasındaki karartma.
    nonisolated static var ybScrim: Color { Color("scrim") }
}

// Swift sabiti olmayan renkler:
// - glass: yalnızca web önizleme; uygulamada sistem camı (.glassEffect) kullanılır
