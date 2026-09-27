// Apple Vision ile PNG'lerdeki metni okur; mağaza ve web görsellerinin denetimi bunu kullanır
// (ios/scripts/appstore-check.py).
// Kullanım: swift ios/scripts/appstore-ocr.swift <png>...
// Her dosya için bir JSON satırı: {"file", "width", "height", "lines": [{"text", "confidence", "box": [x, y, w, h]}]}.
// Kutular piksel cinsinden, sol üst köşeden. Dil düzeltmesi kapalı: simgeler ($, ₺) olduğu gibi okunur.
import Foundation
import ImageIO
import Vision

func recognize(_ path: String) throws -> [String: Any] {
    let url = URL(fileURLWithPath: path)
    guard let source = CGImageSourceCreateWithURL(url as CFURL, nil),
          let image = CGImageSourceCreateImageAtIndex(source, 0, nil) else {
        throw NSError(domain: "ocr", code: 1, userInfo: [NSLocalizedDescriptionKey: "görüntü okunamadı: \(path)"])
    }
    let request = VNRecognizeTextRequest()
    request.recognitionLevel = .accurate
    request.usesLanguageCorrection = false
    request.minimumTextHeight = 0.004
    let wanted = ["tr-TR", "en-US"]
    let supported = (try? request.supportedRecognitionLanguages()) ?? []
    request.recognitionLanguages = wanted.filter { supported.contains($0) }
    try VNImageRequestHandler(cgImage: image, options: [:]).perform([request])
    let width = Double(image.width), height = Double(image.height)
    var lines: [[String: Any]] = []
    for observation in request.results ?? [] {
        guard let candidate = observation.topCandidates(1).first else { continue }
        let box = observation.boundingBox
        let rect = [box.minX * width, (1 - box.maxY) * height, box.width * width, box.height * height]
        lines.append([
            "text": candidate.string,
            "confidence": (Double(candidate.confidence) * 100).rounded() / 100,
            "box": rect.map { $0.rounded() },
        ])
    }
    return ["file": path, "width": image.width, "height": image.height, "lines": lines,
            "languages": request.recognitionLanguages]
}

var failed = false
for path in CommandLine.arguments.dropFirst() {
    do {
        let data = try JSONSerialization.data(withJSONObject: try recognize(path), options: [.sortedKeys])
        print(String(decoding: data, as: UTF8.self))
    } catch {
        FileHandle.standardError.write(Data("\(error.localizedDescription)\n".utf8))
        failed = true
    }
}
exit(failed ? 1 : 0)
