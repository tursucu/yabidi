import SwiftUI

/// Profil ve Premium ekranlarından açılan bilgi sayfaları.
enum HomeInfoTopic: Hashable {
    case help, terms, privacy
}

/// Yardım, kullanım koşulları ve gizlilik metni (push).
struct HomeInfoPage: View {
    @Environment(Router.self) private var router
    let topic: HomeInfoTopic

    var body: some View {
        YBPage(spacing: YBSpace.s6) {
            switch topic {
            case .help:
                block(.settingsHelpAddTransactionHeading,
                      .settingsHelpAddTransactionBody)
                block(.settingsHelpScanHeading,
                      .settingsHelpScanBody)
                block(.settingsHelpHideAmountsHeading,
                      .settingsHelpHideAmountsBody)
                block(.settingsHelpDataHeading,
                      .settingsHelpDataBody)
                Button(.homeAskAssistant) { router.tab = .assistant }
                    .buttonStyle(.yb(.secondary, size: .block))
            case .terms:
                block(.settingsTermsServiceHeading,
                      .settingsTermsServiceBody)
                block(.settingsTermsCalculationsHeading,
                      .settingsTermsCalculationsBody)
                block(.settingsTermsSubscriptionHeading,
                      .settingsTermsSubscriptionBody)
                block(.settingsTermsAccountHeading,
                      .settingsTermsAccountBody)
            case .privacy:
                block(.settingsPrivacyDataHeading,
                      .settingsPrivacyDataBody)
                block(.settingsPrivacyDocumentsHeading,
                      .settingsPrivacyDocumentsBody)
                block(.settingsPrivacyFaceIDHeading,
                      .settingsPrivacyFaceIDBody)
                block(.settingsPrivacyControlHeading,
                      .settingsPrivacyControlBody)
            }
        }
        .navigationTitle(title)
        .navigationBarTitleDisplayMode(.inline)
        .toolbar(.visible, for: .navigationBar)
    }

    private var title: Text {
        switch topic {
        case .help: Text(.settingsSupportHelp)
        case .terms: Text(.settingsSupportTerms)
        case .privacy: Text(.settingsSupportPrivacy)
        }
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
    NavigationStack { HomeInfoPage(topic: .terms) }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
