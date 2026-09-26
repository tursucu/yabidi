// QR kodunu Apple'ın Vision çatısıyla okur (iPhone kamerasının kullandığı algılayıcı ailesi). Yalnızca macOS.
//
//   swift scripts/qr-verify.swift <png> [beklenen içerik]
//
// Görüntüdeki bütün QR kodlarını yazar; beklenen içerik verildiyse biri tam eşleşmezse çıkış kodu 1.
// npm run qr önce canlı sürümü (APP_STORE_LIVE=true) derleyip ana sayfanın ekran görüntüsünü alır, sonra bunu çalıştırır.
import AppKit
import Foundation
import Vision

let args = CommandLine.arguments
guard args.count >= 2 else {
    FileHandle.standardError.write("kullanım: swift qr-verify.swift <png> [beklenen]\n".data(using: .utf8)!)
    exit(2)
}
guard let image = NSImage(contentsOfFile: args[1]),
      let cgImage = image.cgImage(forProposedRect: nil, context: nil, hints: nil) else {
    FileHandle.standardError.write("görüntü açılamadı: \(args[1])\n".data(using: .utf8)!)
    exit(2)
}

let request = VNDetectBarcodesRequest()
request.symbologies = [.qr]
try VNImageRequestHandler(cgImage: cgImage, options: [:]).perform([request])
let payloads = (request.results ?? []).compactMap { $0.payloadStringValue }
for p in payloads { print("qr: \(p)") }
if payloads.isEmpty { print("qr: bulunamadı") }
if args.count >= 3 {
    exit(payloads.contains(args[2]) ? 0 : 1)
}
