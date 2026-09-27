import SwiftUI
import UIKit
import VisionKit

/// Fiş ve belge çekimi: VisionKit'in belge tarayıcısı (kenar bulma, perspektif düzeltme, birden çok sayfa). Taranan
/// sayfalar yalnızca bellekte görüntü olarak gelir; hiçbir şey diske ya da galeriye yazılmaz. Cihazda kamera yoksa
/// (simülatör) `isAvailable` false'tur ve menü bunu söyler.
struct DocumentCameraView: UIViewControllerRepresentable {
    /// Çekilen sayfalar (en çok `DocumentLimits.maxPages` + 1: fazlası okuyucuda "çok uzun" olur).
    var onScan: ([CGImage]) -> Void
    var onCancel: () -> Void
    var onError: (any Error) -> Void

    static var isAvailable: Bool { VNDocumentCameraViewController.isSupported }

    func makeUIViewController(context: Context) -> VNDocumentCameraViewController {
        let controller = VNDocumentCameraViewController()
        controller.delegate = context.coordinator
        return controller
    }

    func updateUIViewController(_ controller: VNDocumentCameraViewController, context: Context) {}

    func makeCoordinator() -> Coordinator { Coordinator(self) }

    final class Coordinator: NSObject, VNDocumentCameraViewControllerDelegate {
        let parent: DocumentCameraView

        init(_ parent: DocumentCameraView) { self.parent = parent }

        func documentCameraViewController(_ controller: VNDocumentCameraViewController, didFinishWith scan: VNDocumentCameraScan) {
            let count = min(scan.pageCount, DocumentLimits.maxPages + 1)
            let pages = (0..<count).compactMap { scan.imageOfPage(at: $0).cgImage }
            parent.onScan(pages)
        }

        func documentCameraViewControllerDidCancel(_ controller: VNDocumentCameraViewController) {
            parent.onCancel()
        }

        func documentCameraViewController(_ controller: VNDocumentCameraViewController, didFailWithError error: any Error) {
            parent.onError(error)
        }
    }
}
