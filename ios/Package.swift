// swift-tools-version: 6.2
// Model katmanının (Shared/Model) testleri için paket. Xcode projesi bu pakete bağlı değil;
// uygulama ve widget aynı dosyaları kendi hedeflerinde derler. Çalıştırma: `cd ios && swift test`.

import PackageDescription

let package = Package(
    name: "YabidiModel",
    // macOS 15: kısa para biçimi (ChartAxis, `.notation(.compactName)`).
    platforms: [.macOS(.v15), .iOS(.v26)],
    products: [
        .library(name: "YabidiModel", targets: ["YabidiModel"]),
    ],
    targets: [
        // Testler örnek verilerle çalışır (26 Eylül 2026); uygulama varsayılan olarak kullanıcının verisiyle açılır.
        // Örnek görünüm (DemoData/mock-view.json) uygulamada olduğu gibi paketten okunur.
        .target(name: "YabidiModel", path: "Shared/Model", resources: [.copy("DemoData/mock-view.json")],
                swiftSettings: [.define("YB_DEMO_DEFAULT")]),
        .testTarget(name: "YabidiModelTests", dependencies: ["YabidiModel"], path: "Tests/YabidiModelTests"),
    ],
    swiftLanguageModes: [.v5]
)
