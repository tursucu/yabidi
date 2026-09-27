import Foundation
import Testing
@testable import YabidiModel

/// Profil başlığındaki tam ad ve avatarın baş harfleri (`PersonName`).
@Suite("Kişi adı ve baş harfler")
struct PersonNameTests {
    @Test("Tam ad: boşluklar kırpılır, boş parça atlanır")
    func fullName() {
        #expect(PersonName.full(given: " Mehmet ", family: "Tursucu") == "Mehmet Tursucu")
        #expect(PersonName.full(given: "Mehmet", family: nil) == "Mehmet")
        #expect(PersonName.full(given: "", family: "Tursucu") == "Tursucu")
        #expect(PersonName.full(given: "  ", family: nil) == nil)
        #expect(PersonName.clean("  Ayşe \n  Nur ") == "Ayşe Nur")
    }

    @Test("Baş harfler addan: ilk kelimelerin ilk harfi, Türkçe büyük harf")
    func initialsFromName() {
        #expect(PersonName.initials(given: "Mehmet", family: "Tursucu", email: "x@ornek.com") == "MT")
        #expect(PersonName.initials(given: "Ayşe Nur", family: "Yılmaz", email: nil) == "AY")
        #expect(PersonName.initials(given: "ilker", family: "ışık", email: nil, locale: Locale(identifier: "tr_TR")) == "İI")
        #expect(PersonName.initials(given: "ilker", family: "ışık", email: nil, locale: Locale(identifier: "en_US")) == "II")
        #expect(PersonName.initials(given: "Mehmet", family: nil, email: "baska@ornek.com") == "M")
        #expect(PersonName.initials(given: nil, family: "Tursucu", email: nil) == "T")
    }

    @Test("Ad yoksa e-postanın yerel kısmından; Apple'ın gizli adresinden değil")
    func initialsFromEmail() {
        #expect(PersonName.initials(given: nil, family: nil, email: "mehmet.tursucu@yabidi.com") == "MT")
        #expect(PersonName.initials(given: "", family: " ", email: "ayse@ornek.com") == "A")
        #expect(PersonName.initials(given: nil, family: nil, email: "can_demir+yabidi@ornek.com") == "CD")
        #expect(PersonName.initials(given: nil, family: nil, email: "a.b.c@ornek.com") == "AB")
        #expect(PersonName.initials(given: nil, family: nil, email: "12345@ornek.com") == nil)
        #expect(PersonName.initials(given: nil, family: nil, email: "x7k2q9@privaterelay.appleid.com") == nil)
        #expect(PersonName.initials(given: nil, family: nil, email: nil) == nil)
    }
}
