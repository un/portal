import Foundation

public enum AppLifecyclePhase: String, Equatable {
    case foregroundActive
    case foregroundInactive
    case background
    case suspended
}

public enum KeepaliveMode: String, Equatable {
    case full
    case limited
    case none
}

public struct LifecycleConstraintReport: Equatable {
    public let phase: AppLifecyclePhase
    public let canAcceptNewStreams: Bool
    public let keepaliveMode: KeepaliveMode
    public let fallbackUX: String
    public let operationalLimit: String

    public init(
        phase: AppLifecyclePhase,
        canAcceptNewStreams: Bool,
        keepaliveMode: KeepaliveMode,
        fallbackUX: String,
        operationalLimit: String
    ) {
        self.phase = phase
        self.canAcceptNewStreams = canAcceptNewStreams
        self.keepaliveMode = keepaliveMode
        self.fallbackUX = fallbackUX
        self.operationalLimit = operationalLimit
    }
}

public final class LifecycleConstraintValidator {
    public let backgroundGraceWindow: TimeInterval

    public init(backgroundGraceWindow: TimeInterval = 30) {
        self.backgroundGraceWindow = backgroundGraceWindow
    }

    public func validate(
        phase: AppLifecyclePhase,
        backgroundDuration: TimeInterval,
        hasActiveStreams: Bool
    ) -> LifecycleConstraintReport {
        switch phase {
        case .foregroundActive:
            return LifecycleConstraintReport(
                phase: .foregroundActive,
                canAcceptNewStreams: true,
                keepaliveMode: .full,
                fallbackUX: "No fallback needed",
                operationalLimit: "Full client behavior available"
            )

        case .foregroundInactive:
            return LifecycleConstraintReport(
                phase: .foregroundInactive,
                canAcceptNewStreams: false,
                keepaliveMode: .limited,
                fallbackUX: "Show reconnect pending banner until active",
                operationalLimit: "Transient state; defer new opens"
            )

        case .background:
            if hasActiveStreams, backgroundDuration <= backgroundGraceWindow {
                return LifecycleConstraintReport(
                    phase: .background,
                    canAcceptNewStreams: false,
                    keepaliveMode: .limited,
                    fallbackUX: "Display foreground-required notice if session expands",
                    operationalLimit: "Allow brief drain/warm-idle only"
                )
            }

            return LifecycleConstraintReport(
                phase: .background,
                canAcceptNewStreams: false,
                keepaliveMode: .none,
                fallbackUX: "Prompt user to reopen app to resume tunnel",
                operationalLimit: "Background budget exceeded for on-demand session"
            )

        case .suspended:
            return LifecycleConstraintReport(
                phase: .suspended,
                canAcceptNewStreams: false,
                keepaliveMode: .none,
                fallbackUX: "Use local notification and reconnect on next foreground",
                operationalLimit: "No runtime execution while suspended"
            )
        }
    }
}
