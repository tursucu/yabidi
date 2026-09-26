import Foundation

/// Finans görünümü ve işlemlerinin GraphQL uçları (api/graph/schema/finance_views.graphqls; belgeler
/// `FinanceDocuments`'ta). Telefon hesap yapmaz: `financeView` sunucunun hesapladığı her şeyi getirir, her kullanıcı
/// eylemi bir işlem mutasyonudur ve aynı görünümü döndürür. Tutarlar ondalık metin, tarihler RFC 3339 gider ve gelir.
struct FinanceAPI {
    let client: APIClient

    /// Oturumdaki kullanıcının görünümü (arşivdeki hesaplar dahil).
    func financeView() async throws -> FinanceView {
        try await client.graphQL(query: FinanceDocuments.financeViewQuery, as: FinanceViewData.self).financeView
    }

    /// Bir kullanıcı eylemi; yeniden hesaplanan görünümü döndürür.
    func perform(_ operation: FinanceOperation) async throws -> FinanceView {
        let request = try Self.encoded { try FinanceDocuments.mutation(operation) }
        return try await client.graphQL(query: request.document, variables: request.variables, as: OperationData.self).result
    }

    /// Borç planı simülasyonu (yazmaz).
    func debtPlan(_ request: DebtPlanRequest) async throws -> DebtPlan {
        let encoded = try Self.encoded { try FinanceDocuments.debtPlan(request) }
        return try await client.graphQL(query: encoded.document, variables: encoded.variables, as: DebtPlanData.self).debtPlan
    }

    /// Form önizlemesi ya da süzülmüş liste toplamı (yazmaz).
    func preview(_ request: FinancePreviewRequest) async throws -> FinancePreview {
        let encoded = try Self.encoded { try FinanceDocuments.preview(request) }
        switch request {
        case .transaction:
            let data = try await client.graphQL(query: encoded.document, variables: encoded.variables, as: TransactionPreviewData.self)
            return .transaction(data.transactionPreview)
        case .payment:
            let data = try await client.graphQL(query: encoded.document, variables: encoded.variables, as: PaymentPreviewData.self)
            return .payment(data.paymentPreview)
        case .goal:
            let data = try await client.graphQL(query: encoded.document, variables: encoded.variables, as: GoalPreviewData.self)
            return .goal(data.goalPreview)
        case .transactionTotals:
            let data = try await client.graphQL(query: encoded.document, variables: encoded.variables, as: TransactionTotalsData.self)
            return .transactionTotals(data.financeView.transactionTotals)
        }
    }

    /// Kullanıcının tüm verisini (finans, sohbet, hafıza, oturumlar) ve hesabını siler.
    func deleteMyAccount() async throws -> Bool {
        try await client.graphQL(query: FinanceDocuments.deleteMyAccountMutation, as: DeleteMyAccountData.self).deleteMyAccount
    }

    /// Sunucuya ulaşılabiliyor mu (kimliksiz `GET /healthz`); herhangi bir HTTP yanıtı yeter.
    func ping() async throws {
        let transport = client.transport
        _ = try await transport.data(for: transport.request("healthz", method: "GET"))
    }

    /// Belge ve değişkenler (`JSONValue` nesnesi); kodlanamazsa istek gönderilmez.
    private static func encoded(_ build: () throws -> FinanceDocuments.Request) throws
        -> (document: String, variables: [String: JSONValue]) {
        do {
            let request = try build()
            let variables = try JSONDecoder().decode([String: JSONValue].self, from: request.variables)
            return (request.document, variables)
        } catch {
            throw APIError.invalidResponse
        }
    }
}

private struct FinanceViewData: Decodable { let financeView: FinanceView }
private struct OperationData: Decodable { let result: FinanceView }
private struct DebtPlanData: Decodable { let debtPlan: DebtPlan }
private struct TransactionPreviewData: Decodable { let transactionPreview: TransactionPreview }
private struct PaymentPreviewData: Decodable { let paymentPreview: PaymentPreview }
private struct GoalPreviewData: Decodable { let goalPreview: GoalPreview }
private struct DeleteMyAccountData: Decodable { let deleteMyAccount: Bool }

private struct TransactionTotalsData: Decodable {
    struct View: Decodable { let transactionTotals: TransactionTotals }
    let financeView: View
}
