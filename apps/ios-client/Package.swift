// swift-tools-version: 6.0

import PackageDescription

let package = Package(
    name: "TidyTunnelClient",
    platforms: [
        .iOS(.v17),
        .macOS(.v14),
    ],
    products: [
        .library(
            name: "TunnelClientCore",
            targets: ["TunnelClientCore"]
        ),
    ],
    targets: [
        .target(
            name: "TunnelClientCore"
        ),
        .testTarget(
            name: "TunnelClientCoreTests",
            dependencies: ["TunnelClientCore"]
        ),
    ]
)
