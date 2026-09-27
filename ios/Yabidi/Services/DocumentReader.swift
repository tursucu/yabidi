import CoreGraphics
import Foundation
import ImageIO
import os
import PDFKit
import UIKit
import UniformTypeIdentifiers
import Vision

// Fiş, ekstre ve belge okuma (api/README.md › Sohbet protokolü › Ekler). Görsel ve dosya telefondan çıkmaz: metin
// telefonda okunur, maskelenir (`DocumentMasker`) ve yalnızca bu metin sohbet isteğine eklenir (`ChatAttachment`).
// - Görsel: Vision'ın iOS 26 belge tanıması (`RecognizeDocumentsRequest`), olmazsa metin tanıma (`RecognizeTextRequest`,
//   VNRecognizeTextRequest'in Swift karşılığı); doğru mod, dil düzeltmesi, tr/en/fr. Satır parçaları konumlarına göre
//   görsel satırlara dizilir (fişte ürün ve tutar, ekstrede tarih, işyeri ve tutar aynı satırda kalır).
// - PDF: PDFKit metni; metin katmanı olmayan (taranmış) sayfa görüntüye çizilip okunur.
// - Fotoğrafın üst verisi (konum, cihaz, tarih) okunmaz: görüntü ImageIO ile yalnızca piksel olarak, yönü uygulanmış
//   ve küçültülmüş açılır. Hiçbir şey diske yazılmaz; veri bellektedir, iş bitince bırakılır.
// - Sınırlar: en çok 10 sayfa ve 30.000 karakter (Unicode skaler; sunucu da aynı sınırı uygular).

/// Ek sınırları (sunucu: api/internal/chat/attachments.go).
nonisolated enum DocumentLimits {
    static let maxPages = 10
    static let maxCharacters = 30_000
    /// Okuma için görselin uzun kenarı (piksel): küçük yazı için yeterli, belleği korur.
    static let maxPixelSize = 3_200
}

/// Belge okunamadığında. Kullanıcıya gösterilecek metni arayüz seçer.
nonisolated enum DocumentReadError: Error, Equatable, Sendable {
    /// 10 sayfadan uzun (sayfa sayısı).
    case tooManyPages(Int)
    /// Metin 30.000 karakterden uzun (karakter sayısı).
    case tooLong(Int)
    /// Okunacak yazı yok (boş, çok bulanık ya da yazısız görsel).
    case noText
    /// Parolalı PDF.
    case locked
    /// Dosya açılamadı ya da desteklenmeyen tür.
    case unreadable
}

/// Okunmuş ek: sohbete yalnızca `attachment` gider.
nonisolated struct ReadDocument: Equatable, Sendable {
    var source: ChatAttachment.Source
    var pages: Int
    /// Maskelenmiş, gönderilecek metin.
    var text: String
    /// Maskelenen bilgiler (kaç kart numarası, IBAN…).
    var masked: [DocumentMasker.Kind: Int]

    var attachment: ChatAttachment { ChatAttachment(source: source, pages: pages, text: text) }
    var characterCount: Int { text.unicodeScalars.count }
}

/// Belgeyi okur ve maskeler. Ağır iş ana iş parçacığının dışında çalışır (`@concurrent`).
nonisolated struct DocumentReader: Sendable {
    var masker: DocumentMasker
    /// Metin tanıma dilleri, öncelik sırasıyla (uygulama dili önde).
    var languages: [Locale.Language]

    private static let log = Logger(subsystem: "com.yabidi.app", category: "documents")

    /// `preferred`: arayüz ya da asistan dili ("tr", "en", "fr"); tr, en ve fr hep okunur.
    init(masker: DocumentMasker = DocumentMasker(), preferred: String? = nil) {
        self.masker = masker
        var codes = ["tr", "en", "fr"]
        if let preferred, let code = Locale(identifier: preferred).language.languageCode?.identifier,
           let index = codes.firstIndex(of: code) {
            codes.insert(codes.remove(at: index), at: 0)
        }
        let regions = ["tr": "tr-TR", "en": "en-US", "fr": "fr-FR"]
        languages = codes.map { Locale.Language(identifier: regions[$0] ?? $0) }
    }

    // MARK: - Girişler

    /// Kameranın çektiği sayfalar (belge tarayıcı birden çok sayfa verebilir).
    @concurrent
    func read(images: [CGImage], source: ChatAttachment.Source) async throws -> ReadDocument {
        guard !images.isEmpty else { throw DocumentReadError.unreadable }
        guard images.count <= DocumentLimits.maxPages else { throw DocumentReadError.tooManyPages(images.count) }
        var pages: [String] = []
        for image in images {
            try Task.checkCancellation()
            pages.append(try await recognizeLayout(image))
        }
        return try finish(pages, pageCount: images.count, source: source)
    }

    /// Galeriden ya da Dosyalar'dan gelen görsel verisi (HEIC, JPEG, PNG…): üst verisi okunmadan açılır.
    @concurrent
    func read(imageData: Data, source: ChatAttachment.Source) async throws -> ReadDocument {
        guard let image = Self.cgImage(from: imageData) else { throw DocumentReadError.unreadable }
        return try finish([try await recognizeLayout(image)], pageCount: 1, source: source)
    }

    /// PDF: metin katmanı okunur; metni olmayan sayfa görüntüden okunur.
    @concurrent
    func read(pdfData: Data) async throws -> ReadDocument {
        guard let document = PDFDocument(data: pdfData) else { throw DocumentReadError.unreadable }
        if document.isLocked { throw DocumentReadError.locked }
        let count = document.pageCount
        guard count > 0 else { throw DocumentReadError.noText }
        guard count <= DocumentLimits.maxPages else { throw DocumentReadError.tooManyPages(count) }
        var pages: [String] = []
        for index in 0..<count {
            try Task.checkCancellation()
            guard let page = document.page(at: index) else { continue }
            let text = Self.pageText(page)
            if Self.hasText(text) {
                pages.append(text)
            } else if let image = Self.render(page) {
                // Taranmış sayfa: metin katmanı yok.
                pages.append(try await recognizeLayout(image))
            }
        }
        return try finish(pages, pageCount: count, source: .file)
    }

    /// Dosyalar'dan seçilen dosya (güvenlik kapsamlı URL): bellek eşlemeli okunur, kopyası diske yazılmaz.
    @concurrent
    func read(fileAt url: URL) async throws -> ReadDocument {
        let access = url.startAccessingSecurityScopedResource()
        defer { if access { url.stopAccessingSecurityScopedResource() } }
        let data: Data
        do {
            data = try Data(contentsOf: url, options: .mappedIfSafe)
        } catch {
            throw DocumentReadError.unreadable
        }
        return try await read(fileData: data, type: UTType(filenameExtension: url.pathExtension))
    }

    /// Dosyalar'dan seçilen dosya: PDF ya da görsel.
    @concurrent
    func read(fileData: Data, type: UTType?) async throws -> ReadDocument {
        if type?.conforms(to: .pdf) == true || fileData.starts(with: Data("%PDF".utf8)) {
            return try await read(pdfData: fileData)
        }
        if type == nil || type?.conforms(to: .image) == true {
            return try await read(imageData: fileData, source: .file)
        }
        throw DocumentReadError.unreadable
    }

    // MARK: - Metin

    /// Sayfaları birleştirir, temizler, maskeler ve sınırı denetler.
    private func finish(_ pages: [String], pageCount: Int, source: ChatAttachment.Source) throws -> ReadDocument {
        let texts = pages.map(DocumentText.normalize)
        guard texts.contains(where: Self.hasText) else { throw DocumentReadError.noText }
        let joined: String
        if texts.count == 1 {
            joined = texts[0]
        } else {
            joined = texts.enumerated().map { index, text in
                "--- page \(index + 1)/\(texts.count) ---\n" + text
            }.joined(separator: "\n\n")
        }
        let result = masker.mask(joined)
        let length = result.text.unicodeScalars.count
        guard length <= DocumentLimits.maxCharacters else { throw DocumentReadError.tooLong(length) }
        Self.log.info("belge okundu: \(pageCount) sayfa, \(length) karakter, \(result.total) bilgi maskelendi")
        return ReadDocument(source: source, pages: min(DocumentLimits.maxPages, max(1, pageCount)), text: result.text,
                            masked: result.counts)
    }

    /// En az birkaç harf ya da rakam.
    private static func hasText(_ text: String) -> Bool {
        text.unicodeScalars.lazy.filter { CharacterSet.alphanumerics.contains($0) }.prefix(3).count >= 3
    }

    /// PDF sayfasının metni. Taranmış sayfada boş ya da birkaç rastgele karakterdir.
    private static func pageText(_ page: PDFPage) -> String {
        let text = page.string ?? ""
        let meaningful = text.unicodeScalars.filter { CharacterSet.alphanumerics.contains($0) }.count
        return meaningful >= 20 ? text : ""
    }

    // MARK: - Görsel

    /// Görseli üst verisi olmadan, yönü uygulanmış ve en çok `maxPixelSize` kenarla açar.
    static func cgImage(from data: Data) -> CGImage? {
        guard let source = CGImageSourceCreateWithData(data as CFData, [kCGImageSourceShouldCache: false] as CFDictionary),
              CGImageSourceGetCount(source) > 0 else { return nil }
        let options: [CFString: Any] = [
            kCGImageSourceCreateThumbnailFromImageAlways: true,
            kCGImageSourceCreateThumbnailWithTransform: true,
            kCGImageSourceShouldCacheImmediately: true,
            kCGImageSourceThumbnailMaxPixelSize: DocumentLimits.maxPixelSize,
        ]
        return CGImageSourceCreateThumbnailAtIndex(source, 0, options as CFDictionary)
    }

    /// Yazma alanındaki ve sohbetteki önizleme: küçük, yönü uygulanmış, üst verisiz (yalnızca bellekte).
    static func thumbnail(from data: Data, maxPixelSize: Int = 440) -> UIImage? {
        guard let source = CGImageSourceCreateWithData(data as CFData, [kCGImageSourceShouldCache: false] as CFDictionary),
              CGImageSourceGetCount(source) > 0 else { return nil }
        let options: [CFString: Any] = [
            kCGImageSourceCreateThumbnailFromImageAlways: true,
            kCGImageSourceCreateThumbnailWithTransform: true,
            kCGImageSourceThumbnailMaxPixelSize: maxPixelSize,
        ]
        return CGImageSourceCreateThumbnailAtIndex(source, 0, options as CFDictionary).map { UIImage(cgImage: $0) }
    }

    /// `thumbnail(from:)` ana iş parçacığının dışında.
    @concurrent
    static func makeThumbnail(from data: Data) async -> UIImage? {
        thumbnail(from: data)
    }

    /// Kameranın çektiği sayfanın önizlemesi.
    static func thumbnail(from image: CGImage, maxPixelSize: CGFloat = 440) -> UIImage? {
        let scale = min(1, maxPixelSize / CGFloat(max(image.width, image.height, 1)))
        let size = CGSize(width: (CGFloat(image.width) * scale).rounded(), height: (CGFloat(image.height) * scale).rounded())
        guard size.width >= 1, size.height >= 1 else { return nil }
        let format = UIGraphicsImageRendererFormat()
        format.scale = 1
        return UIGraphicsImageRenderer(size: size, format: format).image { _ in
            UIImage(cgImage: image).draw(in: CGRect(origin: .zero, size: size))
        }
    }

    /// PDF sayfasını beyaz zeminde, uzun kenarı ~2.400 piksel olacak biçimde çizer (sayfanın döndürmesi uygulanır).
    static func render(_ page: PDFPage) -> CGImage? {
        let bounds = page.bounds(for: .mediaBox)
        let rotated = page.rotation % 180 != 0
        let width = rotated ? bounds.height : bounds.width, height = rotated ? bounds.width : bounds.height
        guard width > 0, height > 0 else { return nil }
        let scale = min(4, 2_400 / max(width, height))
        let size = CGSize(width: (width * scale).rounded(), height: (height * scale).rounded())
        let thumbnail = page.thumbnail(of: size, for: .mediaBox)
        let format = UIGraphicsImageRendererFormat()
        format.scale = 1
        format.opaque = true
        let image = UIGraphicsImageRenderer(size: size, format: format).image { context in
            UIColor.white.setFill()
            context.fill(CGRect(origin: .zero, size: size))
            thumbnail.draw(in: CGRect(origin: .zero, size: size))
        }
        return image.cgImage
    }

    /// Görseldeki metni satır satır okur.
    private func recognizeLayout(_ image: CGImage) async throws -> String {
        DocumentText.layout(try await recognize(image))
    }

    /// Önce iOS 26 belge tanıma; hata verir ya da boş dönerse metin tanıma (doğru mod).
    func recognize(_ image: CGImage) async throws -> [DocumentText.Line] {
        do {
            var request = RecognizeDocumentsRequest()
            request.textRecognitionOptions.recognitionLanguages = supported(request.supportedRecognitionLanguages)
            request.textRecognitionOptions.useLanguageCorrection = true
            request.textRecognitionOptions.automaticallyDetectLanguage = false
            let observations = try await request.perform(on: image)
            let lines = observations.flatMap { $0.document.text.lines }.compactMap(Self.line)
            if !lines.isEmpty { return lines }
        } catch is CancellationError {
            throw CancellationError()
        } catch {
            Self.log.notice("belge tanıma çalışmadı, metin tanımaya geçiliyor: \(String(describing: error), privacy: .public)")
        }
        var request = RecognizeTextRequest()
        request.recognitionLevel = .accurate
        request.recognitionLanguages = supported(request.supportedRecognitionLanguages)
        request.usesLanguageCorrection = true
        request.automaticallyDetectsLanguage = false
        let observations = try await request.perform(on: image)
        return observations.compactMap(Self.line)
    }

    /// İstenen dillerden cihazın desteklediği (sıra korunur); hiçbiri yoksa İngilizce.
    private func supported(_ available: [Locale.Language]) -> [Locale.Language] {
        let codes = Set(available.compactMap { $0.languageCode?.identifier })
        let chosen = languages.filter { $0.languageCode.map { codes.contains($0.identifier) } ?? false }
        return chosen.isEmpty ? [Locale.Language(identifier: "en-US")] : chosen
    }

    private static func line(_ observation: RecognizedTextObservation) -> DocumentText.Line? {
        guard let text = observation.topCandidates(1).first?.string, !text.trimmingCharacters(in: .whitespaces).isEmpty else {
            return nil
        }
        // Taban çizgisinin eğimi (eğik çekilmiş fotoğraf): normalleştirilmiş koordinatlarda dy/dx.
        let dx = observation.bottomRight.x - observation.bottomLeft.x
        let slope = dx > 0.0001 ? (observation.bottomRight.y - observation.bottomLeft.y) / dx : 0
        return DocumentText.Line(text: text, box: observation.boundingBox.cgRect, slope: slope)
    }
}

// MARK: - Metin düzeni

nonisolated enum DocumentText {
    /// Tanınan satır parçası: metin, normalleştirilmiş kutu (0…1, Vision'daki gibi sol alt köşe başlangıç) ve taban
    /// çizgisinin eğimi (dy/dx; düz çekimde 0).
    struct Line: Equatable, Sendable {
        var text: String
        var box: CGRect
        var slope: CGFloat = 0
    }

    /// Parçaları görsel satırlara dizer: dikeyde yarısından çoğu örtüşenler aynı satırdır, soldan sağa sıralanır.
    /// Eğik çekilmiş fotoğrafta satırların ortanca eğimi düzeltilir (sağdaki tutar soldaki ürünle aynı satırda kalır).
    /// Aralarında belirgin boşluk (genişliğin %2'sinden fazla) olan parçalar iki boşlukla ayrılır (sütun), diğerleri tek.
    static func layout(_ lines: [Line]) -> String {
        struct Row {
            var parts: [Line]
            var minY: CGFloat
            var maxY: CGFloat
        }
        // Ortanca eğim; y' = y − eğim × x ile satırlar yataya iner (kaydırma, en-boy oranından bağımsız).
        let slopes = lines.filter { $0.box.width > 0.05 }.map(\.slope).sorted()
        let skew = slopes.isEmpty ? 0 : slopes[slopes.count / 2]
        func span(_ line: Line) -> (minY: CGFloat, maxY: CGFloat) {
            let shift = abs(skew) > 0.002 ? skew * line.box.midX : 0
            return (line.box.minY - shift, line.box.maxY - shift)
        }
        var rows: [Row] = []
        for line in lines.sorted(by: { span($0).maxY + span($0).minY > span($1).maxY + span($1).minY }) {
            let (minY, maxY) = span(line)
            if let index = rows.indices.last(where: { index in
                let row = rows[index]
                let overlap = min(row.maxY, maxY) - max(row.minY, minY)
                return overlap > 0.5 * min(row.maxY - row.minY, maxY - minY)
            }) {
                rows[index].parts.append(line)
                rows[index].minY = min(rows[index].minY, minY)
                rows[index].maxY = max(rows[index].maxY, maxY)
            } else {
                rows.append(Row(parts: [line], minY: minY, maxY: maxY))
            }
        }
        return rows.sorted { $0.maxY > $1.maxY }.map { row in
            let parts = row.parts.sorted { $0.box.minX < $1.box.minX }
            var text = ""
            var previousMaxX: CGFloat?
            for part in parts {
                if let previousMaxX {
                    text += part.box.minX - previousMaxX > 0.02 ? "  " : " "
                }
                text += part.text.trimmingCharacters(in: .whitespaces)
                previousMaxX = max(previousMaxX ?? 0, part.box.maxX)
            }
            return text
        }.joined(separator: "\n")
    }

    /// Gönderilecek biçim: Unicode NFC, satır sonları "\n", kontrol ve görünmez biçim karakterleri atılır, bölünmez
    /// boşluklar ve sekmeler boşluk olur, üç ve daha çok boşluk iki boşluğa (sütun) iner, satır sonu boşlukları kırpılır,
    /// art arda boş satırlar teke iner.
    static func normalize(_ text: String) -> String {
        let unified = text.precomposedStringWithCanonicalMapping
            .replacingOccurrences(of: "\r\n", with: "\n")
        var scalars = String.UnicodeScalarView()
        for scalar in unified.unicodeScalars {
            switch scalar {
            case "\n":
                scalars.append(scalar)
            case "\r", "\u{2028}", "\u{2029}", "\u{0085}", "\u{000B}", "\u{000C}":
                scalars.append("\n")
            case "\t", "\u{00A0}", "\u{202F}", "\u{2007}", "\u{2009}", "\u{200A}", "\u{3000}":
                scalars.append(" ")
            default:
                let category = scalar.properties.generalCategory
                if category == .control || category == .format || category == .privateUse || category == .surrogate
                    || category == .unassigned {
                    continue
                }
                scalars.append(scalar)
            }
        }
        var lines: [String] = []
        var blank = false
        for raw in String(scalars).split(separator: "\n", omittingEmptySubsequences: false) {
            var line = String(raw)
            while line.contains("   ") { line = line.replacingOccurrences(of: "   ", with: "  ") }
            line = String(line.reversed().drop(while: { $0 == " " }).reversed())
            if line.trimmingCharacters(in: .whitespaces).isEmpty {
                if blank { continue }
                blank = true
                line = ""
            } else {
                blank = false
            }
            lines.append(line)
        }
        return lines.joined(separator: "\n").trimmingCharacters(in: .whitespacesAndNewlines)
    }
}
