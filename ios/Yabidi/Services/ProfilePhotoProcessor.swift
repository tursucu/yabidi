import Foundation
import ImageIO
import UIKit

/// Profil fotoğrafının telefondaki hazırlığı: galeriden seçilen resim (HEIC, JPEG, PNG) EXIF yönüyle çözülür, ortadan
/// kare kırpılır, 512 piksele küçültülür ve JPEG'e çevrilir. Büyük fotoğraf belleğe tam açılmaz (ImageIO küçük resmi).
/// Sunucu resmi ayrıca yeniden kodlar; EXIF ve konum bilgisi saklanmaz (docs/decisions/auth-and-notifications.md §1).
nonisolated enum ProfilePhotoProcessor {
    /// Yüklenen resmin kenarı (sunucu da en çok 512 saklar).
    static let side: CGFloat = 512

    /// Kare JPEG; resim çözülemezse nil. Ana iş parçacığını tutmamak için arka planda çalıştır.
    static func squareJPEG(from data: Data) -> Data? {
        guard let source = CGImageSourceCreateWithData(data as CFData, nil),
              let props = CGImageSourceCopyPropertiesAtIndex(source, 0, nil) as? [CFString: Any],
              let width = (props[kCGImagePropertyPixelWidth] as? NSNumber)?.doubleValue,
              let height = (props[kCGImagePropertyPixelHeight] as? NSNumber)?.doubleValue,
              width > 0, height > 0 else { return nil }
        // Küçük resmin uzun kenarı: kısa kenar en az 512 kalacak kadar (kırpmadan sonra kare 512 olur).
        let long = max(width, height), short = min(width, height)
        let options: [CFString: Any] = [
            kCGImageSourceCreateThumbnailFromImageAlways: true,
            kCGImageSourceCreateThumbnailWithTransform: true,
            kCGImageSourceShouldCacheImmediately: true,
            kCGImageSourceThumbnailMaxPixelSize: Int(min(long, (side * long / short).rounded(.up))),
        ]
        guard let thumbnail = CGImageSourceCreateThumbnailAtIndex(source, 0, options as CFDictionary) else { return nil }
        let square = min(thumbnail.width, thumbnail.height)
        let crop = CGRect(x: (thumbnail.width - square) / 2, y: (thumbnail.height - square) / 2, width: square, height: square)
        guard let cropped = thumbnail.cropping(to: crop) else { return nil }
        let out = min(side, CGFloat(square))
        let format = UIGraphicsImageRendererFormat()
        format.scale = 1
        format.opaque = true
        let rect = CGRect(x: 0, y: 0, width: out, height: out)
        let image = UIGraphicsImageRenderer(size: rect.size, format: format).image { context in
            // Saydam PNG beyaz zemine oturur (sunucu da beyaza çevirir).
            UIColor.white.setFill()
            context.fill(rect)
            UIImage(cgImage: cropped).draw(in: rect)
        }
        return image.jpegData(compressionQuality: 0.85)
    }
}
