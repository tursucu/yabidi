import SwiftUI

/// Bütçe durumunun dolgu ve iz renkleri (ilerleme çubuğu, halka, widget).
extension BudgetState {
    nonisolated var fill: Color {
        switch self {
        case .normal: .ybPrimary
        case .warning: .ybWarning
        case .over: .ybNegative
        case .done: .ybPositive
        }
    }

    nonisolated var track: Color { self == .done ? .ybPositiveSoft : .ybSurface2 }
}
