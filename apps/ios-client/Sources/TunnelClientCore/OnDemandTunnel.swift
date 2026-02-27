import Foundation

public struct OnDemandTransition: Equatable {
    public let from: TunnelSessionState
    public let to: TunnelSessionState

    public init(from: TunnelSessionState, to: TunnelSessionState) {
        self.from = from
        self.to = to
    }
}

public struct OnDemandOpenResult: Equatable {
    public let routeKey: MappingRouteKey
    public let transitions: [OnDemandTransition]
    public let activeStreamCount: Int
    public let reusedWarmIdle: Bool

    public init(routeKey: MappingRouteKey, transitions: [OnDemandTransition], activeStreamCount: Int, reusedWarmIdle: Bool) {
        self.routeKey = routeKey
        self.transitions = transitions
        self.activeStreamCount = activeStreamCount
        self.reusedWarmIdle = reusedWarmIdle
    }
}

public struct OnDemandCloseResult: Equatable {
    public let routeKey: MappingRouteKey
    public let activeStreamCount: Int
    public let state: TunnelSessionState

    public init(routeKey: MappingRouteKey, activeStreamCount: Int, state: TunnelSessionState) {
        self.routeKey = routeKey
        self.activeStreamCount = activeStreamCount
        self.state = state
    }
}

private struct RouteSessionContext {
    var state: TunnelSessionState
    var activeStreamCount: Int
    var warmIdleStartedAt: Date?
}

public final class OnDemandTunnelCoordinator {
    public let warmIdleWindow: TimeInterval
    private var contexts: [MappingRouteKey: RouteSessionContext]

    public init(warmIdleWindow: TimeInterval = 15 * 60) {
        self.warmIdleWindow = warmIdleWindow
        self.contexts = [:]
    }

    @discardableResult
    public func openStream(for routeKey: MappingRouteKey, now: Date = Date()) -> OnDemandOpenResult {
        var context = contexts[routeKey] ?? RouteSessionContext(state: .disconnected, activeStreamCount: 0, warmIdleStartedAt: nil)
        var transitions: [OnDemandTransition] = []
        var reusedWarmIdle = false

        if context.state == .warmIdle,
           let startedAt = context.warmIdleStartedAt,
           now.timeIntervalSince(startedAt) <= warmIdleWindow {
            transitions.append(OnDemandTransition(from: .warmIdle, to: .active))
            context.state = .active
            context.warmIdleStartedAt = nil
            reusedWarmIdle = true
        } else if context.state == .active {
            reusedWarmIdle = true
        } else {
            transitions.append(OnDemandTransition(from: context.state, to: .connecting))
            transitions.append(OnDemandTransition(from: .connecting, to: .active))
            context.state = .active
            context.warmIdleStartedAt = nil
        }

        context.activeStreamCount += 1
        contexts[routeKey] = context

        return OnDemandOpenResult(
            routeKey: routeKey,
            transitions: transitions,
            activeStreamCount: context.activeStreamCount,
            reusedWarmIdle: reusedWarmIdle
        )
    }

    @discardableResult
    public func closeStream(for routeKey: MappingRouteKey, now: Date = Date()) -> OnDemandCloseResult {
        guard var context = contexts[routeKey] else {
            return OnDemandCloseResult(routeKey: routeKey, activeStreamCount: 0, state: .disconnected)
        }

        context.activeStreamCount = max(0, context.activeStreamCount - 1)
        if context.activeStreamCount == 0 {
            context.state = .warmIdle
            context.warmIdleStartedAt = now
        }

        contexts[routeKey] = context

        return OnDemandCloseResult(
            routeKey: routeKey,
            activeStreamCount: context.activeStreamCount,
            state: context.state
        )
    }

    public func sweepExpiredWarmIdle(now: Date = Date()) -> [MappingRouteKey] {
        var evicted: [MappingRouteKey] = []

        for (routeKey, context) in contexts {
            guard context.state == .warmIdle,
                  let startedAt = context.warmIdleStartedAt,
                  now.timeIntervalSince(startedAt) > warmIdleWindow
            else {
                continue
            }

            contexts[routeKey] = RouteSessionContext(state: .disconnected, activeStreamCount: 0, warmIdleStartedAt: nil)
            evicted.append(routeKey)
        }

        return evicted.sorted { lhs, rhs in
            if lhs.orgID != rhs.orgID { return lhs.orgID < rhs.orgID }
            if lhs.networkID != rhs.networkID { return lhs.networkID < rhs.networkID }
            if lhs.serverNodeID != rhs.serverNodeID { return lhs.serverNodeID < rhs.serverNodeID }
            return lhs.remotePort < rhs.remotePort
        }
    }

    public func state(for routeKey: MappingRouteKey) -> TunnelSessionState {
        contexts[routeKey]?.state ?? .disconnected
    }
}
