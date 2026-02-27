import XCTest
@testable import TunnelClientCore

final class LifecycleConstraintsTests: XCTestCase {
    func testForegroundActiveAllowsNewStreams() {
        let validator = LifecycleConstraintValidator()

        let report = validator.validate(phase: .foregroundActive, backgroundDuration: 0, hasActiveStreams: false)

        XCTAssertTrue(report.canAcceptNewStreams)
        XCTAssertEqual(report.keepaliveMode, .full)
    }

    func testBackgroundWithinGraceWindowKeepsLimitedMode() {
        let validator = LifecycleConstraintValidator(backgroundGraceWindow: 30)

        let report = validator.validate(phase: .background, backgroundDuration: 12, hasActiveStreams: true)

        XCTAssertFalse(report.canAcceptNewStreams)
        XCTAssertEqual(report.keepaliveMode, .limited)
        XCTAssertEqual(report.operationalLimit, "Allow brief drain/warm-idle only")
    }

    func testBackgroundAfterGraceWindowUsesFallback() {
        let validator = LifecycleConstraintValidator(backgroundGraceWindow: 30)

        let report = validator.validate(phase: .background, backgroundDuration: 45, hasActiveStreams: true)

        XCTAssertEqual(report.keepaliveMode, .none)
        XCTAssertTrue(report.fallbackUX.contains("reopen app"))
    }

    func testSuspendedRequiresReconnectFallback() {
        let validator = LifecycleConstraintValidator()

        let report = validator.validate(phase: .suspended, backgroundDuration: 120, hasActiveStreams: false)

        XCTAssertFalse(report.canAcceptNewStreams)
        XCTAssertEqual(report.keepaliveMode, .none)
        XCTAssertTrue(report.operationalLimit.contains("No runtime execution"))
    }
}
