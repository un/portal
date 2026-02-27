import Foundation

public struct BootstrapRequest: Equatable {
    public let operatorToken: String
    public let orgID: String
    public let deviceName: String

    public init(operatorToken: String, orgID: String, deviceName: String) {
        self.operatorToken = operatorToken
        self.orgID = orgID
        self.deviceName = deviceName
    }
}

public struct BootstrapCredentials: Equatable {
    public let nodeID: String
    public let sessionToken: String
    public let issuedAt: Date

    public init(nodeID: String, sessionToken: String, issuedAt: Date) {
        self.nodeID = nodeID
        self.sessionToken = sessionToken
        self.issuedAt = issuedAt
    }
}

public enum BootstrapError: Error, Equatable {
    case invalidToken
    case invalidOrganization
    case emptyDeviceName
}

public protocol BootstrapExchanging {
    func exchange(_ request: BootstrapRequest) throws -> BootstrapCredentials
}

public final class MockBootstrapExchanger: BootstrapExchanging {
    public init() {}

    public func exchange(_ request: BootstrapRequest) throws -> BootstrapCredentials {
        guard !request.operatorToken.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else {
            throw BootstrapError.invalidToken
        }
        guard request.orgID.hasPrefix("org_") else {
            throw BootstrapError.invalidOrganization
        }
        guard !request.deviceName.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else {
            throw BootstrapError.emptyDeviceName
        }

        let sanitizedDevice = request.deviceName
            .lowercased()
            .replacingOccurrences(of: " ", with: "-")

        return BootstrapCredentials(
            nodeID: "node_\(sanitizedDevice)",
            sessionToken: "session_\(request.orgID)_\(sanitizedDevice)",
            issuedAt: Date()
        )
    }
}

public final class BootstrapCoordinator {
    private let exchanger: BootstrapExchanging

    public init(exchanger: BootstrapExchanging) {
        self.exchanger = exchanger
    }

    public func bootstrap(operatorToken: String, orgID: String, deviceName: String) throws -> BootstrapCredentials {
        let request = BootstrapRequest(operatorToken: operatorToken, orgID: orgID, deviceName: deviceName)
        return try exchanger.exchange(request)
    }
}
