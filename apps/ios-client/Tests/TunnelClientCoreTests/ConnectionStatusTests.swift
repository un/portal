import XCTest
@testable import TunnelClientCore

final class ConnectionStatusTests: XCTestCase {
    func testViewModelStartsDisconnected() {
        let model = ConnectionStatusViewModel()

        XCTAssertEqual(model.status.state, .disconnected)
        XCTAssertEqual(model.status.detail, "Waiting for session start")
    }

    func testViewModelUpdatesState() {
        let model = ConnectionStatusViewModel()

        model.update(state: .connecting, detail: "Opening control stream")
        XCTAssertEqual(model.status.state, .connecting)
        XCTAssertEqual(model.status.detail, "Opening control stream")

        model.update(state: .active, detail: "Forwarding 2 local streams")
        XCTAssertEqual(model.status.state, .active)
        XCTAssertEqual(model.status.detail, "Forwarding 2 local streams")
    }
}
