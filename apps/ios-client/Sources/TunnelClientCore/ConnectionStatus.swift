import Foundation

public enum TunnelSessionState: String, CaseIterable {
    case disconnected = "Disconnected"
    case connecting = "Connecting"
    case active = "Active"
    case warmIdle = "Warm Idle"
    case draining = "Draining"
    case errorBackoff = "Error Backoff"
}

public struct ConnectionStatusModel: Equatable {
    public let state: TunnelSessionState
    public let detail: String
    public let lastUpdatedAt: Date

    public init(state: TunnelSessionState, detail: String, lastUpdatedAt: Date) {
        self.state = state
        self.detail = detail
        self.lastUpdatedAt = lastUpdatedAt
    }
}

public final class ConnectionStatusViewModel {
    public private(set) var status: ConnectionStatusModel

    public init(initial: ConnectionStatusModel = ConnectionStatusModel(
        state: .disconnected,
        detail: "Waiting for session start",
        lastUpdatedAt: Date()
    )) {
        self.status = initial
    }

    public func update(state: TunnelSessionState, detail: String, at date: Date = Date()) {
        status = ConnectionStatusModel(state: state, detail: detail, lastUpdatedAt: date)
    }
}
