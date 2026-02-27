import Foundation

public enum MappingPolicyAction: String, Equatable {
    case allow
    case deny
}

public struct MappingRouteKey: Hashable, Equatable {
    public let orgID: String
    public let networkID: String
    public let serverNodeID: String
    public let remotePort: Int

    public init(orgID: String, networkID: String, serverNodeID: String, remotePort: Int) {
        self.orgID = orgID
        self.networkID = networkID
        self.serverNodeID = serverNodeID
        self.remotePort = remotePort
    }
}

public struct MappingAssignment: Equatable {
    public let routeKey: MappingRouteKey
    public let localPort: Int
    public let policyAction: MappingPolicyAction
    public let leaseExpiresAt: Date

    public init(routeKey: MappingRouteKey, localPort: Int, policyAction: MappingPolicyAction, leaseExpiresAt: Date) {
        self.routeKey = routeKey
        self.localPort = localPort
        self.policyAction = policyAction
        self.leaseExpiresAt = leaseExpiresAt
    }
}

public enum ListenerPreparationState: Equatable {
    case bound(localPort: Int)
    case blocked(reason: String)
}

public enum SessionPreparationState: Equatable {
    case ready
    case draining
}

public struct PreparedMappingState: Equatable {
    public let assignment: MappingAssignment
    public let listener: ListenerPreparationState
    public let session: SessionPreparationState

    public init(assignment: MappingAssignment, listener: ListenerPreparationState, session: SessionPreparationState) {
        self.assignment = assignment
        self.listener = listener
        self.session = session
    }
}

public enum MappingSyncEvent {
    case snapshot(assignments: [MappingAssignment], revision: Int)
    case upsert(assignment: MappingAssignment, revision: Int)
    case remove(routeKey: MappingRouteKey, revision: Int)
}

public struct MappingSyncResult: Equatable {
    public let revision: Int
    public let changedRouteKeys: [MappingRouteKey]
    public let ignoredAsStale: Bool

    public init(revision: Int, changedRouteKeys: [MappingRouteKey], ignoredAsStale: Bool) {
        self.revision = revision
        self.changedRouteKeys = changedRouteKeys
        self.ignoredAsStale = ignoredAsStale
    }
}

public final class MappingSyncCoordinator {
    public private(set) var currentRevision: Int
    private var preparedByRoute: [MappingRouteKey: PreparedMappingState]

    public init(currentRevision: Int = 0) {
        self.currentRevision = currentRevision
        self.preparedByRoute = [:]
    }

    @discardableResult
    public func apply(_ event: MappingSyncEvent) -> MappingSyncResult {
        switch event {
        case let .snapshot(assignments, revision):
            guard revision > currentRevision else {
                return MappingSyncResult(revision: currentRevision, changedRouteKeys: [], ignoredAsStale: true)
            }

            let nextState = Dictionary(
                uniqueKeysWithValues: assignments.map { ($0.routeKey, Self.prepare(from: $0)) }
            )
            let changedKeys = Array(Set(preparedByRoute.keys).union(nextState.keys)).sorted(by: Self.sortRouteKeys)

            preparedByRoute = nextState
            currentRevision = revision

            return MappingSyncResult(revision: revision, changedRouteKeys: changedKeys, ignoredAsStale: false)

        case let .upsert(assignment, revision):
            guard revision > currentRevision else {
                return MappingSyncResult(revision: currentRevision, changedRouteKeys: [], ignoredAsStale: true)
            }

            let prepared = Self.prepare(from: assignment)
            preparedByRoute[assignment.routeKey] = prepared
            currentRevision = revision

            return MappingSyncResult(
                revision: revision,
                changedRouteKeys: [assignment.routeKey],
                ignoredAsStale: false
            )

        case let .remove(routeKey, revision):
            guard revision > currentRevision else {
                return MappingSyncResult(revision: currentRevision, changedRouteKeys: [], ignoredAsStale: true)
            }

            preparedByRoute.removeValue(forKey: routeKey)
            currentRevision = revision

            return MappingSyncResult(
                revision: revision,
                changedRouteKeys: [routeKey],
                ignoredAsStale: false
            )
        }
    }

    public func preparedStates() -> [PreparedMappingState] {
        preparedByRoute.values.sorted { lhs, rhs in
            Self.sortRouteKeys(lhs.assignment.routeKey, rhs.assignment.routeKey)
        }
    }

    public func preparedState(for routeKey: MappingRouteKey) -> PreparedMappingState? {
        preparedByRoute[routeKey]
    }

    private static func prepare(from assignment: MappingAssignment) -> PreparedMappingState {
        switch assignment.policyAction {
        case .allow:
            return PreparedMappingState(
                assignment: assignment,
                listener: .bound(localPort: assignment.localPort),
                session: .ready
            )
        case .deny:
            return PreparedMappingState(
                assignment: assignment,
                listener: .blocked(reason: "policy_denied"),
                session: .draining
            )
        }
    }

    private static func sortRouteKeys(_ lhs: MappingRouteKey, _ rhs: MappingRouteKey) -> Bool {
        if lhs.orgID != rhs.orgID {
            return lhs.orgID < rhs.orgID
        }
        if lhs.networkID != rhs.networkID {
            return lhs.networkID < rhs.networkID
        }
        if lhs.serverNodeID != rhs.serverNodeID {
            return lhs.serverNodeID < rhs.serverNodeID
        }
        return lhs.remotePort < rhs.remotePort
    }
}
