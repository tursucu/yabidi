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
        // Örnek görünümler (DemoData/mock-view*.json: TR, ABD, Kanada) uygulamada olduğu gibi paketten okunur.
        .target(name: "YabidiModel", path: "Shared/Model",
                resources: [.copy("DemoData/mock-view.json"), .copy("DemoData/mock-view.us.json"),
                            .copy("DemoData/mock-view.ca.json")],
                swiftSettings: [.define("YB_DEMO_DEFAULT")]),
        .testTarget(name: "YabidiModelTests", dependencies: ["YabidiModel"], path: "Tests/YabidiModelTests"),
    ],
    swiftLanguageModes: [.v5]
)
