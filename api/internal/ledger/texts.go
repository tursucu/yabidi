package ledger

import (
	"strings"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/i18n"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Kullanıcı verisine dile bağlı metin yazılmaz (docs/decisions/markets-and-localization.md
// §3): boş bırakılan hareket başlığı boş saklanır, hesap formunun varsayılan
// kurum adı ve notu hiç saklanmaz. Kullanıcı gördüğü yerde (GraphQL, rapor,
// tekrarlayan ödeme, sohbet) başlık kullanıcının dilinde doldurulur
// (TransactionTitle); hesap varsayılanlarını uygulama kendi dilinde gösterir.
//
// Eski kayıtlar: eski sunucu ve uygulama bu metinleri Türkçe sakladı. Saklanan
// başlık o hareketin eski Türkçe varsayılanıyla birebir aynıysa
// (calc.DefaultTransactionTitle) boş sayılır; hesapların Türkçe varsayılanları
// API'ye verilirken temizlenir (StripLegacyDefaults). Başka her metin
// kullanıcınındır, olduğu gibi kalır.

// TransactionTitle hareketin gösterilen başlığıdır: kullanıcının yazdığı
// başlık olduğu gibi; boşsa ya da eski Türkçe varsayılansa l dilinde
// varsayılan başlık (DefaultTitle). accounts transfer hedefinin adı ve türü
// içindir (hedef bulunmazsa hedefsiz sayılır).
func TransactionTitle(tx store.Transaction, accounts []store.Account, l i18n.Locale) string {
	dest := Destination(tx, accounts)
	if IsDefaultTitle(tx.Title, tx, dest, l) {
		return DefaultTitle(tx.Kind, tx.Category, dest, l)
	}
	return tx.Title
}

// IsDefaultTitle başlık kullanıcının yazdığı bir metin değil mi: boş, eski
// Türkçe varsayılan (calc.DefaultTransactionTitle) ya da l dilindeki
// varsayılan (DefaultTitle; uygulamanın gösterip geri gönderdiği başlık).
// Böyle başlık boş saklanır, gösterirken kullanıcının dilinde doldurulur.
func IsDefaultTitle(title string, tx store.Transaction, destination *store.Account, l i18n.Locale) bool {
	return title == "" || title == calc.DefaultTransactionTitle(tx.Kind, tx.Category, destination) ||
		title == DefaultTitle(tx.Kind, tx.Category, destination, l)
}

// DefaultTitle boş başlıklı hareketin l dilindeki başlığıdır: gider →
// kategori adı (api.category.*), gelir → api.tx.defaultIncomeTitle, borca
// (kart, kredi, kişi) transfer → api.tx.debtPaymentTitle ("Chase payment"),
// diğer transfer → api.tx.transferTitle ("Transfer to Savings"), hedefsiz
// transfer → api.tx.defaultTransferTitle. Türkçesi eski sunucunun sakladığı
// metnin aynısıdır (calc.DefaultTransactionTitle).
func DefaultTitle(kind, category string, destination *store.Account, l i18n.Locale) string {
	switch kind {
	case calc.KindIncome:
		return l.Text("api.tx.defaultIncomeTitle", nil)
	case calc.KindTransfer:
		switch {
		case destination == nil:
			return l.Text("api.tx.defaultTransferTitle", nil)
		case calc.IsLiability(destination.Kind):
			return l.Text("api.tx.debtPaymentTitle", i18n.Args{"name": destination.Name})
		}
		return l.Text("api.tx.transferTitle", i18n.Args{"name": destination.Name})
	}
	return l.Category(calc.TransactionCategory(kind, category))
}

// Destination transferin hedef hesabı (başlık için); transfer değilse ya da
// hesap yoksa nil.
func Destination(tx store.Transaction, accounts []store.Account) *store.Account {
	if tx.Kind != calc.KindTransfer || tx.ToAccountID == nil {
		return nil
	}
	for i := range accounts {
		if strings.EqualFold(accounts[i].ID, *tx.ToAccountID) {
			return &accounts[i]
		}
	}
	return nil
}

// ShowTitles hareketlerin gösterilen başlıklarla kopyasıdır (TransactionTitle).
func ShowTitles(txs []store.Transaction, accounts []store.Account, l i18n.Locale) []store.Transaction {
	out := make([]store.Transaction, len(txs))
	for i, tx := range txs {
		tx.Title = TransactionTitle(tx, accounts, l)
		out[i] = tx
	}
	return out
}

// Eski sunucunun hesap formunda sakladığı Türkçe varsayılanlar (graph accountFromForm).
const (
	legacyCashInstitution   = "Nakit"
	legacyCashNote          = "Elle güncelleniyor"
	legacyBrokerage         = "Aracı kurum"
	legacyPersonInstitution = "Kişisel"
	legacyPersonNotePrefix  = "Faizsiz · "
	legacyPersonNoDate      = "tarih yok"
)

// StripLegacyDefaults hesabın eski Türkçe varsayılanlarını temizler; API her
// istemciye yeni biçimi verir, varsayılanı uygulama kendi dilinde gösterir.
// Yalnızca ilgili hesap türünde ve birebir aynı metinde:
//
//	nakit    kurum "Nakit" → "", not "Elle güncelleniyor" → nil
//	yatırım  kurum "Aracı kurum" → ""
//	kişi     kurum "Kişisel" → "", not "Faizsiz · X" → "X", "Faizsiz · tarih yok" ve "tarih yok" → nil
//
// Kullanıcının yazdığı başka her metne dokunulmaz.
func StripLegacyDefaults(a store.Account) store.Account {
	switch a.Kind {
	case calc.AccountCash:
		if a.Institution == legacyCashInstitution {
			a.Institution = ""
		}
		if a.Note != nil && *a.Note == legacyCashNote {
			a.Note = nil
		}
	case calc.AccountInvestment:
		if a.Institution == legacyBrokerage {
			a.Institution = ""
		}
	case calc.AccountPerson:
		if a.Institution == legacyPersonInstitution {
			a.Institution = ""
		}
		if a.Note != nil {
			note, prefixed := strings.CutPrefix(*a.Note, legacyPersonNotePrefix)
			switch {
			case note == legacyPersonNoDate || (prefixed && note == ""):
				a.Note = nil
			case prefixed:
				a.Note = &note
			}
		}
	}
	return a
}
