import SwiftUI

// MARK: - Gezinme çubuğu düğmeleri

/// Kök ekranların sağ üstündeki birincil "+" (cam, `primary`). VoiceOver etiketi eylemi söyler ("Hareket ekle").
struct YBToolbarAddButton: View {
    let label: Text
    let action: () -> Void

    init(_ label: LocalizedStringResource, action: @escaping () -> Void) {
        self.label = Text(label)
        self.action = action
    }

    @_disfavoredOverload
    init(_ label: some StringProtocol, action: @escaping () -> Void) {
        self.label = Text(label)
        self.action = action
    }

    var body: some View {
        Button(action: action) {
            Image(systemName: "plus")
        }
        .buttonStyle(.glassProminent)
        .tint(.ybPrimary)
        .accessibilityLabel(label)
    }
}

/// Tutarları gizle / göster (göz) düğmesi. `onToggle` her dokunuşta tutarlar değiştikten sonra çağrılır.
struct YBHideAmountsButton: View {
    @Environment(AppStore.self) private var store
    var onToggle: () -> Void = {}

    var body: some View {
        Button {
            store.amountsHidden.toggle()
            onToggle()
        } label: {
            Image(systemName: store.amountsHidden ? "eye" : "eye.slash")
        }
        .accessibilityLabel(store.amountsHidden ? Text(.dsHideAmountsShow) : Text(.dsHideAmountsHide))
    }
}
