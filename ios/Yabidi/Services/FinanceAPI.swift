import Foundation

/// Finans verisinin GraphQL uçları (api/graph/schema/finance.graphqls). Seçimler tamdır: modellerin Codable'ı bütün
/// alanları ister. Tutarlar ondalık metin, tarihler RFC 3339 gider ve gelir (modellerin Codable biçimi, spec/mock-data.json).
struct FinanceAPI {
    let client: APIClient

    /// Oturumdaki kullanıcının tüm finans verisi (arşivdeki hesaplar dahil).
    func finance() async throws -> FinanceState {
        try await client.graphQL(query: Self.financeQuery, as: FinanceData.self).finance
    }

    /// Bir partiyi uygular. İdempotenttir; ağ hatasında aynı değişiklikler yeniden gönderilebilir.
    @discardableResult
    func sync(_ changes: FinanceChanges) async throws -> SyncResult {
        let variables: [String: JSONValue]
        do {
            variables = ["changes": try JSONValue(encoding: changes)]
        } catch {
            throw APIError.invalidResponse
        }
        return try await client.graphQL(query: Self.syncMutation, variables: variables, as: SyncFinanceData.self).syncFinance
    }

    /// Kullanıcının tüm verisini (finans, sohbet, hafıza, oturumlar) ve hesabını siler.
    func deleteMyAccount() async throws -> Bool {
        try await client.graphQL(query: Self.deleteMutation, as: DeleteMyAccountData.self).deleteMyAccount
    }

    /// Sunucuya ulaşılabiliyor mu (kimliksiz `GET /healthz`); herhangi bir HTTP yanıtı yeter.
    func ping() async throws {
        let transport = client.transport
        _ = try await transport.data(for: transport.request("healthz", method: "GET"))
    }

    // MARK: - Belgeler

    static let financeQuery = """
    query Finance {
      finance {
        profile {
          userName onboarded debtStrategy debtMonthlyBudget aiMessagesUsed amountsHidden
          netWorthSnapshots { month value }
        }
        accounts {
          id name institution lastFour kind balance currency note monthChangePercent connectionBroken isManual isArchived
          cardLimit statementDay monthlyInterestPercent minimumPayment minimumPaymentPercent nextPaymentAmount
          nextPaymentDate originalBalance installmentsPaid installmentsTotal
        }
        transactions {
          id title amount kind category accountID toAccountID date note source isRecurring installmentCurrent
          installmentTotal needsReview receiptMatched currency approxTRY
        }
        budgets { id category limit isFixed }
        goals { id name symbol target saved deadline savedThisMonth completedAt accountID }
        recurring { id title amount category accountID frequency nextDate isSubscription isIncome isPaused }
        notifications { id title body date kind isRead tone }
        serverTime
      }
    }
    """

    static let syncMutation = """
    mutation SyncFinance($changes: FinanceChanges!) {
      syncFinance(changes: $changes) { upserted deleted serverTime }
    }
    """

    static let deleteMutation = "mutation DeleteMyAccount { deleteMyAccount }"
}

/// `SyncResult` (GraphQL). Saat çözümlenmez; yalnızca tanı için tutulur.
struct SyncResult: Decodable {
    /// Eklenen ya da değiştirilen kayıt sayısı.
    let upserted: Int
    /// Silinen kayıt sayısı (olmayanlar sayılmaz).
    let deleted: Int
    let serverTime: String?
}

private struct FinanceData: Decodable { let finance: FinanceState }
private struct SyncFinanceData: Decodable { let syncFinance: SyncResult }
private struct DeleteMyAccountData: Decodable { let deleteMyAccount: Bool }
