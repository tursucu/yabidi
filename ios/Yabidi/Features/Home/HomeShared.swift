import SwiftUI

/// Profil › Yardım ve destek (push). Kullanım koşulları ve gizlilik politikası yabidi.com'daki tam metne açılır
/// (App Review 3.1.2 ve 5.1.1); uygulamada özet sayfaları yok.
struct HomeHelpPage: View {
    @Environment(Router.self) private var router

    var body: some View {
        YBPage(spacing: YBSpace.s6) {
            block(.settingsHelpAddTransactionHeading, .settingsHelpAddTransactionBody)
            block(.settingsHelpHideAmountsHeading, .settingsHelpHideAmountsBody)
            block(.settingsHelpDataHeading, .settingsHelpDataBody)
            Button(.homeAskAssistant) { router.tab = .assistant }
                .buttonStyle(.yb(.secondary, size: .block))
        }
        .navigationTitle(Text(.settingsSupportHelp))
        .navigationBarTitleDisplayMode(.inline)
        .toolbar(.visible, for: .navigationBar)
    }

    private func block(_ heading: LocalizedStringResource, _ text: LocalizedStringResource) -> some View {
        VStack(alignment: .leading, spacing: YBSpace.s1) {
            Text(heading)
                .font(.headline)
                .foregroundStyle(.ybText)
                .accessibilityAddTraits(.isHeader)
            Text(text)
                .font(.body)
                .foregroundStyle(.ybTextSecondary)
                .fixedSize(horizontal: false, vertical: true)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

#Preview {
    NavigationStack { HomeHelpPage() }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
