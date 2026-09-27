import Foundation
import ImageIO
import PDFKit
import Testing
import UIKit
import UniformTypeIdentifiers
@testable import Yabidi

/// Belge okuma: satır düzeni, metin temizliği, PDF (metin katmanı ve taranmış sayfa), fotoğraf, sınırlar ve hatalar.
/// Görüntü tanıma testleri simülatörde Vision'la gerçekten okur.
@MainActor
@Suite struct DocumentReaderTests {
    let reader = DocumentReader(masker: DocumentMasker(fullNames: ["Ayşe Yılmaz"]), preferred: "tr")

    // MARK: Düzen ve temizlik

    @Test func layoutKeepsRowsAndColumns() {
        typealias Line = DocumentText.Line
        let lines = [
            Line(text: "32,50", box: CGRect(x: 0.80, y: 0.705, width: 0.15, height: 0.03)),
            Line(text: "MIGROS", box: CGRect(x: 0.35, y: 0.90, width: 0.30, height: 0.04)),
            Line(text: "SÜT 1L", box: CGRect(x: 0.05, y: 0.70, width: 0.20, height: 0.03)),
            // Hafif eğik satır: tutar biraz aşağıda.
            Line(text: "244,90", box: CGRect(x: 0.80, y: 0.488, width: 0.15, height: 0.03)),
            Line(text: "TOPLAM", box: CGRect(x: 0.05, y: 0.50, width: 0.20, height: 0.03)),
            // Yakın parçalar tek boşlukla: kart numarası bölünmez (maskelenebilir).
            Line(text: "1111 1111", box: CGRect(x: 0.31, y: 0.30, width: 0.20, height: 0.03)),
            Line(text: "4111 1111", box: CGRect(x: 0.10, y: 0.30, width: 0.20, height: 0.03)),
        ]
        #expect(DocumentText.layout(lines) == "MIGROS\nSÜT 1L  32,50\nTOPLAM  244,90\n4111 1111 1111 1111")
        #expect(DocumentText.layout([]) == "")
    }

    /// Eğik çekilmiş fiş: sağdaki tutar soldaki üründen belirgin yukarıda olsa da aynı satırdadır.
    @Test func layoutStraightensTiltedPhoto() {
        typealias Line = DocumentText.Line
        let slope: CGFloat = 0.06
        func line(_ text: String, x: CGFloat, width: CGFloat, y: CGFloat) -> Line {
            // y: düz satırın yüksekliği; eğim x'e göre yükseltir.
            Line(text: text, box: CGRect(x: x, y: y + slope * (x + width / 2), width: width, height: 0.03), slope: slope)
        }
        let lines = [
            line("SÜT 1L TAM YAĞLI", x: 0.05, width: 0.40, y: 0.70), line("*32,50", x: 0.80, width: 0.15, y: 0.70),
            line("EKMEK", x: 0.05, width: 0.20, y: 0.65), line("*15,00", x: 0.80, width: 0.15, y: 0.65),
            line("TOPLAM", x: 0.05, width: 0.20, y: 0.60), line("*47,50", x: 0.80, width: 0.15, y: 0.60),
        ]
        #expect(DocumentText.layout(lines) == "SÜT 1L TAM YAĞLI  *32,50\nEKMEK  *15,00\nTOPLAM  *47,50")
    }

    @Test func normalizeCleansText() {
        let input = "  Başlık\r\n\r\n\r\nSÜT\u{00A0}1L\t\t32,50   \nE\u{0301}PICERIE     12\u{202F}345,67\n\u{202E}gizli\u{200B}\u{E0041}\u{0007}\n\n\n\nSon  "
        #expect(DocumentText.normalize(input) == "Başlık\n\nSÜT 1L  32,50\nÉPICERIE  12 345,67\ngizli\n\nSon")
    }

    // MARK: PDF

    @Test func readsTextPDFAndMasks() async throws {
        let pdf = Self.pdf(pages: [
            ["GARANTI BBVA HESAP OZETI", "Sayın AYŞE YILMAZ", "Kart No: 5400 6112 3456 7807",
             "IBAN: TR33 0006 1005 1978 6457 8413 26"],
            ["12.09.2026   MIGROS SANAL MARKET   1.245,90", "14.09.2026   SHELL ISTASYON   980,00"],
        ])
        let document = try await reader.read(fileData: pdf, type: .pdf)
        #expect(document.source == .file)
        #expect(document.pages == 2)
        let text = document.text
        #expect(text.hasPrefix("--- page 1/2 ---\n"))
        #expect(text.contains("--- page 2/2 ---"))
        #expect(text.contains("Sayın [name]"))
        #expect(text.contains("Kart No: •••• 7807"))
        #expect(text.contains("IBAN: TR•• •••• 1326"))
        #expect(text.contains("MIGROS SANAL MARKET"))
        #expect(text.contains("1.245,90"))
        #expect(!text.contains("5400") && !text.contains("YILMAZ") && !text.contains("0006"))
        #expect(document.masked == [.name: 1, .card: 1, .iban: 1])
        #expect(document.attachment == ChatAttachment(source: .file, pages: 2, text: text))
    }

    @Test func scannedPDFPageIsReadFromImage() async throws {
        let image = Self.receiptImage()
        let pdf = Self.pdf(images: [image])
        let document = try await reader.read(pdfData: pdf)
        #expect(document.pages == 1)
        #expect(Self.hasRow(document.text, "TOPLAM", "244,90"), "\(document.text)")
        #expect(document.text.contains("•••• 1111"))
    }

    /// Dosyalar'dan gelen URL okunur; önizlemeler küçük ve yönü uygulanmış.
    @Test func readsFileURLAndMakesThumbnails() async throws {
        let url = FileManager.default.temporaryDirectory.appending(path: "ekstre-\(UUID().uuidString).pdf")
        try Self.pdf(pages: [["12.09.2026   MIGROS SANAL MARKET   1.245,90"]]).write(to: url)
        defer { try? FileManager.default.removeItem(at: url) }
        let document = try await reader.read(fileAt: url)
        #expect(document.source == .file)
        #expect(document.text.contains("MIGROS SANAL MARKET"))
        await #expect(throws: DocumentReadError.unreadable) {
            try await reader.read(fileAt: url.deletingLastPathComponent().appending(path: "yok-\(UUID().uuidString).pdf"))
        }
        let photo = try #require(DocumentReader.thumbnail(from: Self.jpegWithLocation(Self.receiptImage())))
        #expect(max(photo.size.width, photo.size.height) <= 440)
        let scan = try #require(DocumentReader.thumbnail(from: Self.receiptImage().cgImage!))
        #expect(max(scan.size.width, scan.size.height) <= 440)
    }

    @Test func tooManyPages() async throws {
        let pdf = Self.pdf(pages: Array(repeating: ["MIGROS 12,50"], count: 11))
        await #expect(throws: DocumentReadError.tooManyPages(11)) {
            try await reader.read(pdfData: pdf)
        }
    }

    @Test func tooMuchText() async throws {
        // 10 sayfa × 45 satır × ~75 karakter ≈ 33.000 karakter.
        let line = "12.09.2026  MIGROS SANAL MARKET KADIKOY SUBESI ISTANBUL  1.245,90 TL ALISVERIS"
        let pdf = Self.pdf(pages: Array(repeating: Array(repeating: line, count: 45), count: 10), fontSize: 7)
        do {
            _ = try await reader.read(pdfData: pdf)
            Issue.record("sınır aşılmalıydı")
        } catch let DocumentReadError.tooLong(length) {
            #expect(length > DocumentLimits.maxCharacters)
        }
    }

    @Test func lockedPDF() async throws {
        let format = UIGraphicsPDFRendererFormat()
        format.documentInfo = [kCGPDFContextUserPassword as String: "1234", kCGPDFContextOwnerPassword as String: "1234"]
        let pdf = UIGraphicsPDFRenderer(bounds: CGRect(x: 0, y: 0, width: 300, height: 300), format: format).pdfData { context in
            context.beginPage()
            ("MIGROS 12,50" as NSString).draw(at: CGPoint(x: 20, y: 20), withAttributes: [.font: UIFont.systemFont(ofSize: 14)])
        }
        await #expect(throws: DocumentReadError.locked) {
            try await reader.read(pdfData: pdf)
        }
    }

    @Test func unreadableFiles() async throws {
        let garbage = Data("bu bir belge değil".utf8)
        await #expect(throws: DocumentReadError.unreadable) {
            try await reader.read(fileData: garbage, type: .pdf)
        }
        await #expect(throws: DocumentReadError.unreadable) {
            try await reader.read(imageData: garbage, source: .photo)
        }
        await #expect(throws: DocumentReadError.unreadable) {
            try await reader.read(fileData: garbage, type: .plainText)
        }
    }

    @Test func blankImageHasNoText() async throws {
        let blank = UIGraphicsImageRenderer(size: CGSize(width: 400, height: 400)).image { context in
            UIColor.white.setFill()
            context.fill(CGRect(x: 0, y: 0, width: 400, height: 400))
        }
        await #expect(throws: DocumentReadError.noText) {
            try await reader.read(imageData: blank.pngData()!, source: .photo)
        }
    }

    // MARK: Fotoğraf

    /// Galeriden gelen JPEG (konum üst verisiyle): yazı satır satır okunur, kart numarası maskelenir.
    @Test func readsReceiptPhoto() async throws {
        let jpeg = Self.jpegWithLocation(Self.receiptImage())
        let document = try await reader.read(imageData: jpeg, source: .photo)
        #expect(document.source == .photo)
        #expect(document.pages == 1)
        let text = document.text
        #expect(text.localizedCaseInsensitiveContains("MIGROS"), "\(text)")
        #expect(Self.hasRow(text, "TOPLAM", "244,90"), "\(text)")
        #expect(Self.hasRow(text, "EKMEK", "15,00"), "\(text)")
        #expect(text.contains("•••• 1111"), "\(text)")
        #expect(!text.contains("4111 1111"))
    }

    /// Masada eğik çekilmiş fiş: ürün ve tutar yine aynı satırda okunur.
    @Test func readsTiltedReceiptPhoto() async throws {
        let receipt = Self.receiptImage()
        let size = CGSize(width: 1_300, height: 1_600)
        let photo = UIGraphicsImageRenderer(size: size, format: Self.pixelFormat).image { context in
            UIColor(red: 0.48, green: 0.38, blue: 0.29, alpha: 1).setFill()
            context.fill(CGRect(origin: .zero, size: size))
            let cg = context.cgContext
            cg.translateBy(x: size.width / 2, y: size.height / 2)
            cg.rotate(by: -2.5 * .pi / 180)
            receipt.draw(in: CGRect(x: -receipt.size.width / 2, y: -receipt.size.height / 2,
                                    width: receipt.size.width, height: receipt.size.height))
        }
        let document = try await reader.read(imageData: photo.jpegData(compressionQuality: 0.85)!, source: .camera)
        #expect(document.source == .camera)
        #expect(Self.hasRow(document.text, "TOPLAM", "244,90"), "\(document.text)")
        #expect(Self.hasRow(document.text, "KAHVE", "197,40"), "\(document.text)")
    }

    /// Görsel EXIF yönüyle açılır; üst veri taşınmaz (CGImage yalnızca pikseldir), uzun kenar sınırlanır.
    @Test func imageIsDecodedWithOrientationAndLimit() throws {
        let wide = UIGraphicsImageRenderer(size: CGSize(width: 400, height: 200), format: Self.pixelFormat).image { context in
            UIColor.white.setFill()
            context.fill(CGRect(x: 0, y: 0, width: 400, height: 200))
        }
        let rotated = Self.jpeg(wide.cgImage!, properties: [kCGImagePropertyOrientation: 6])
        let image = try #require(DocumentReader.cgImage(from: rotated))
        #expect(image.width == 200 && image.height == 400)
        let huge = UIGraphicsImageRenderer(size: CGSize(width: 5_000, height: 1_000), format: Self.pixelFormat).image { _ in }
        let decoded = try #require(DocumentReader.cgImage(from: huge.pngData()!))
        #expect(max(decoded.width, decoded.height) == DocumentLimits.maxPixelSize)
    }

    // MARK: Protokol

    @Test func requestCarriesAttachments() throws {
        let attachment = ChatAttachment(source: .camera, pages: 1, text: "MIGROS\nTOPLAM 244,90")
        let request = ChatRequest(conversationId: "c1", message: nil, attachments: [attachment], locale: "tr-TR", appVersion: "1.0")
        let json = try #require(JSONSerialization.jsonObject(with: JSONEncoder().encode(request)) as? [String: Any])
        let message = try #require(json["message"] as? [String: Any])
        #expect(message["text"] as? String == "")
        let sent = try #require((message["attachments"] as? [[String: Any]])?.first)
        #expect(sent["kind"] as? String == "document")
        #expect(sent["source"] as? String == "camera")
        #expect(sent["pages"] as? Int == 1)
        #expect(sent["text"] as? String == "MIGROS\nTOPLAM 244,90")
        // Eksiz mesajda alan yok; mesajsız istekte mesaj yok.
        let plain = try JSONSerialization.jsonObject(with: JSONEncoder().encode(ChatRequest(message: "selam"))) as? [String: Any]
        #expect((plain?["message"] as? [String: Any])?.keys.sorted() == ["text"])
        #expect(ChatRequest(conversationId: "c1", events: []).message == nil)
    }

    // MARK: Yardımcılar

    static let pixelFormat: UIGraphicsImageRendererFormat = {
        let format = UIGraphicsImageRendererFormat()
        format.scale = 1
        return format
    }()

    /// Aynı satırda iki parça (araları ne olursa olsun).
    static func hasRow(_ text: String, _ left: String, _ right: String) -> Bool {
        text.split(separator: "\n").contains { line in
            guard let l = line.range(of: left, options: .caseInsensitive), let r = line.range(of: right) else { return false }
            return l.upperBound <= r.lowerBound
        }
    }

    /// Fiş görseli: ürün adı solda, tutar sağa yaslı; en altta kart numarası.
    static func receiptImage() -> UIImage {
        let size = CGSize(width: 1_000, height: 1_300)
        let rows: [(String, String?)] = [
            ("MIGROS", nil), ("KADIKOY SUBESI", nil), ("26.09.2026 14:32", nil), ("", nil),
            ("SUT 1L", "32,50"), ("EKMEK", "15,00"), ("KAHVE 250G", "197,40"), ("", nil),
            ("TOPLAM", "244,90"), ("KART NO 4111 1111 1111 1111", nil),
        ]
        return UIGraphicsImageRenderer(size: size, format: pixelFormat).image { context in
            UIColor.white.setFill()
            context.fill(CGRect(origin: .zero, size: size))
            let attributes: [NSAttributedString.Key: Any] = [
                .font: UIFont.monospacedSystemFont(ofSize: 44, weight: .semibold), .foregroundColor: UIColor.black,
            ]
            for (index, row) in rows.enumerated() {
                let y = 60 + CGFloat(index) * 115
                (row.0 as NSString).draw(at: CGPoint(x: 60, y: y), withAttributes: attributes)
                if let amount = row.1 {
                    let width = (amount as NSString).size(withAttributes: attributes).width
                    (amount as NSString).draw(at: CGPoint(x: size.width - 60 - width, y: y), withAttributes: attributes)
                }
            }
        }
    }

    /// Metin katmanlı PDF (A4), her sayfada verilen satırlar.
    static func pdf(pages: [[String]], fontSize: CGFloat = 14) -> Data {
        let bounds = CGRect(x: 0, y: 0, width: 595, height: 842)
        return UIGraphicsPDFRenderer(bounds: bounds).pdfData { context in
            let attributes: [NSAttributedString.Key: Any] = [.font: UIFont.systemFont(ofSize: fontSize)]
            for lines in pages {
                context.beginPage()
                for (index, line) in lines.enumerated() {
                    (line as NSString).draw(at: CGPoint(x: 36, y: 40 + CGFloat(index) * fontSize * 1.6), withAttributes: attributes)
                }
            }
        }
    }

    /// Yalnızca görselden oluşan (taranmış) PDF.
    static func pdf(images: [UIImage]) -> Data {
        let bounds = CGRect(x: 0, y: 0, width: 500, height: 650)
        return UIGraphicsPDFRenderer(bounds: bounds).pdfData { context in
            for image in images {
                context.beginPage()
                image.draw(in: bounds)
            }
        }
    }

    static func jpeg(_ image: CGImage, properties: [CFString: Any]) -> Data {
        let data = NSMutableData()
        let destination = CGImageDestinationCreateWithData(data, UTType.jpeg.identifier as CFString, 1, nil)!
        CGImageDestinationAddImage(destination, image, properties as CFDictionary)
        CGImageDestinationFinalize(destination)
        return data as Data
    }

    /// Konum ve cihaz bilgisi taşıyan JPEG (galeriden gelen fotoğraf gibi).
    static func jpegWithLocation(_ image: UIImage) -> Data {
        jpeg(image.cgImage!, properties: [
            kCGImagePropertyGPSDictionary: [kCGImagePropertyGPSLatitude: 40.99, kCGImagePropertyGPSLatitudeRef: "N",
                                            kCGImagePropertyGPSLongitude: 29.02, kCGImagePropertyGPSLongitudeRef: "E"],
            kCGImagePropertyTIFFDictionary: [kCGImagePropertyTIFFModel: "iPhone 17 Pro"],
        ])
    }
}
