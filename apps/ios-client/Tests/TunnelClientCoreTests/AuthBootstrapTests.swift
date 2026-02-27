import XCTest
@testable import TunnelClientCore

final class AuthBootstrapTests: XCTestCase {
    func testBootstrapProducesScopedCredentials() throws {
        let coordinator = BootstrapCoordinator(exchanger: MockBootstrapExchanger())

        let credentials = try coordinator.bootstrap(
            operatorToken: "operator-token",
            orgID: "org_tidy-planet",
            deviceName: "iPhone 16"
        )

        XCTAssertEqual(credentials.nodeID, "node_iphone-16")
        XCTAssertTrue(credentials.sessionToken.contains("org_tidy-planet"))
    }

    func testBootstrapValidatesOrgPrefix() {
        let coordinator = BootstrapCoordinator(exchanger: MockBootstrapExchanger())

        XCTAssertThrowsError(
            try coordinator.bootstrap(operatorToken: "token", orgID: "tidy-planet", deviceName: "Test")
        ) { error in
            XCTAssertEqual(error as? BootstrapError, .invalidOrganization)
        }
    }
}
