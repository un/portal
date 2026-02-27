import XCTest
@testable import TunnelClientCore

final class MappingSyncTests: XCTestCase {
    func testSnapshotUpsertAndRemoveApplyInRevisionOrder() {
        let coordinator = MappingSyncCoordinator()
        let route = MappingRouteKey(orgID: "org_tidy-planet", networkID: "net_payments", serverNodeID: "node_orders", remotePort: 5432)

        let snapshotResult = coordinator.apply(
            .snapshot(assignments: [
                MappingAssignment(
                    routeKey: route,
                    localPort: 15432,
                    policyAction: .allow,
                    leaseExpiresAt: Date().addingTimeInterval(60)
                )
            ], revision: 4)
        )

        XCTAssertEqual(snapshotResult.revision, 4)
        XCTAssertFalse(snapshotResult.ignoredAsStale)
        XCTAssertEqual(coordinator.preparedState(for: route)?.listener, .bound(localPort: 15432))
        XCTAssertEqual(coordinator.preparedState(for: route)?.session, .ready)

        let denyResult = coordinator.apply(
            .upsert(
                assignment: MappingAssignment(
                    routeKey: route,
                    localPort: 15432,
                    policyAction: .deny,
                    leaseExpiresAt: Date().addingTimeInterval(60)
                ),
                revision: 5
            )
        )

        XCTAssertEqual(denyResult.revision, 5)
        XCTAssertEqual(coordinator.preparedState(for: route)?.listener, .blocked(reason: "policy_denied"))
        XCTAssertEqual(coordinator.preparedState(for: route)?.session, .draining)

        let removeResult = coordinator.apply(.remove(routeKey: route, revision: 6))
        XCTAssertEqual(removeResult.revision, 6)
        XCTAssertNil(coordinator.preparedState(for: route))
        XCTAssertTrue(coordinator.preparedStates().isEmpty)
    }

    func testStaleEventsAreIgnored() {
        let coordinator = MappingSyncCoordinator()
        let route = MappingRouteKey(orgID: "org_tidy-planet", networkID: "net_payments", serverNodeID: "node_orders", remotePort: 443)

        _ = coordinator.apply(
            .upsert(
                assignment: MappingAssignment(
                    routeKey: route,
                    localPort: 10443,
                    policyAction: .allow,
                    leaseExpiresAt: Date().addingTimeInterval(300)
                ),
                revision: 10
            )
        )

        let stale = coordinator.apply(
            .upsert(
                assignment: MappingAssignment(
                    routeKey: route,
                    localPort: 10443,
                    policyAction: .deny,
                    leaseExpiresAt: Date().addingTimeInterval(300)
                ),
                revision: 9
            )
        )

        XCTAssertTrue(stale.ignoredAsStale)
        XCTAssertEqual(stale.revision, 10)
        XCTAssertEqual(coordinator.preparedState(for: route)?.session, .ready)
    }
}
