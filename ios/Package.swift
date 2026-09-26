// swift-tools-version: 6.2
// Model katmanının (Shared/Model) testleri için paket. Xcode projesi bu pakete bağlı değil;
// uygulama ve widget aynı dosyaları kendi hedeflerinde derler. Çalıştırma: `cd ios && swift test`.

import PackageDescription

let package = Package(
    name: "YabidiModel",
    platforms: [.macOS(.v14), .iOS(.v26)],
    products: [
        .library(name: "YabidiModel", targets: ["YabidiModel"]),
    ],
    targets: [
        .target(name: "YabidiModel", path: "Shared/Model"),
        .testTarget(name: "YabidiModelTests", dependencies: ["YabidiModel"], path: "Tests/YabidiModelTests"),
    ],
    swiftLanguageModes: [.v5]
)
