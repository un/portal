import XCTest
@testable import TunnelClientCore

final class OnDemandTunnelTests: XCTestCase {
    func testFirstOpenTransitionsFromDisconnectedThroughConnectingToActive() {
        let coordinator = OnDemandTunnelCoordinator(warmIdleWindow: 900)
        let routeKey = MappingRouteKey(orgID: "org_tidy-planet", networkID: "net_core", serverNodeID: "node_api", remotePort: 8443)

        let opened = coordinator.openStream(for: routeKey)

        XCTAssertEqual(
            opened.transitions,
            [
                OnDemandTransition(from: .disconnected, to: .connecting),
                OnDemandTransition(from: .connecting, to: .active),
            ]
        )
        XCTAssertFalse(opened.reusedWarmIdle)
        XCTAssertEqual(opened.activeStreamCount, 1)
        XCTAssertEqual(coordinator.state(for: routeKey), .active)

        let closed = coordinator.closeStream(for: routeKey)
        XCTAssertEqual(closed.activeStreamCount, 0)
        XCTAssertEqual(closed.state, .warmIdle)
    }

    func testWarmIdleReuseSkipsConnectingTransitionWithinWindow() {
        let coordinator = OnDemandTunnelCoordinator(warmIdleWindow: 900)
        let routeKey = MappingRouteKey(orgID: "org_tidy-planet", networkID: "net_core", serverNodeID: "node_api", remotePort: 443)
        let start = Date(timeIntervalSince1970: 1_700_000_000)

        _ = coordinator.openStream(for: routeKey, now: start)
        _ = coordinator.closeStream(for: routeKey, now: start.addingTimeInterval(5))

        let reopened = coordinator.openStream(for: routeKey, now: start.addingTimeInterval(20))
        XCTAssertEqual(reopened.transitions, [OnDemandTransition(from: .warmIdle, to: .active)])
        XCTAssertTrue(reopened.reusedWarmIdle)
        XCTAssertEqual(reopened.activeStreamCount, 1)
    }

    func testExpiredWarmIdleRequiresFreshConnect() {
        let coordinator = OnDemandTunnelCoordinator(warmIdleWindow: 30)
        let routeKey = MappingRouteKey(orgID: "org_tidy-planet", networkID: "net_core", serverNodeID: "node_api", remotePort: 15432)
        let start = Date(timeIntervalSince1970: 1_700_000_000)

        _ = coordinator.openStream(for: routeKey, now: start)
        _ = coordinator.closeStream(for: routeKey, now: start.addingTimeInterval(2))
        let evicted = coordinator.sweepExpiredWarmIdle(now: start.addingTimeInterval(40))

        XCTAssertEqual(evicted, [routeKey])
        XCTAssertEqual(coordinator.state(for: routeKey), .disconnected)

        let reopened = coordinator.openStream(for: routeKey, now: start.addingTimeInterval(41))
        XCTAssertEqual(
            reopened.transitions,
            [
                OnDemandTransition(from: .disconnected, to: .connecting),
                OnDemandTransition(from: .connecting, to: .active),
            ]
        )
        XCTAssertFalse(reopened.reusedWarmIdle)
    }
}
