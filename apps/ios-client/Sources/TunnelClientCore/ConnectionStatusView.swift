import Foundation

#if canImport(SwiftUI)
import SwiftUI

public struct ConnectionStatusView: View {
    public let model: ConnectionStatusModel

    public init(model: ConnectionStatusModel) {
        self.model = model
    }

    public var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Tunnel Session")
                .font(.headline)
            Text(model.state.rawValue)
                .font(.title3.weight(.semibold))
            Text(model.detail)
                .font(.subheadline)
                .foregroundStyle(.secondary)
            Text(model.lastUpdatedAt, style: .time)
                .font(.caption.monospacedDigit())
                .foregroundStyle(.secondary)
        }
        .padding()
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(
            RoundedRectangle(cornerRadius: 14)
                .fill(Color.gray.opacity(0.12))
        )
    }
}
#endif
