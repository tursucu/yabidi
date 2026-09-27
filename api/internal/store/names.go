package store

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Ad kuralları (docs/decisions/auth-and-notifications.md §1). Ad ve soyadı
// ayrı saklanır; DisplayName ikisinin birleşimidir. Kişinin adı için tek
// kaynak kullanıcı kaydıdır: selamlama adı (FinanceProfile.userName) ayrıca
// yazılmadıysa FirstName'dir.

// MaxNameLen ad ve soyadının her birinin en çok karakter (rune) sayısı.
const MaxNameLen = 50

// CleanName adı sadeleştirir: kontrol karakterleri atılır, boşluklar teke
// iner, baş ve sondaki boşluk kırpılır. En çok MaxNameLen karaktere kısaltır;
// uzunluğu reddetmek çağıranın işidir (NameTooLong).
func CleanName(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && !unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > MaxNameLen {
		s = strings.TrimSpace(string([]rune(s)[:MaxNameLen]))
	}
	return s
}

// NameTooLong temizlenmiş ad MaxNameLen'den uzunsa true (kısaltmadan önce denetlenir).
func NameTooLong(s string) bool {
	return utf8.RuneCountInString(strings.Join(strings.Fields(s), " ")) > MaxNameLen
}

// JoinName "Ad Soyad".
func JoinName(given, family string) string {
	return strings.TrimSpace(given + " " + family)
}

// SplitName tam adı ad ve soyadına ayırır: son kelime soyadı, öncekiler ad
// ("Ayşe Nur Yılmaz" → "Ayşe Nur", "Yılmaz"); tek kelime yalnızca addır.
// Parçaları bilinmeyen tam adlar içindir (eski kayıtlar, Google'ın yalnızca
// name verdiği hesaplar, geliştirici kullanıcısı).
func SplitName(full string) (given, family string) {
	words := strings.Fields(full)
	switch len(words) {
	case 0:
		return "", ""
	case 1:
		return CleanName(words[0]), ""
	default:
		return CleanName(strings.Join(words[:len(words)-1], " ")), CleanName(words[len(words)-1])
	}
}

// NameParts kaydın adı ve soyadıdır; eski kayıtta yalnızca DisplayName varsa
// ondan türetilir (SplitName).
func (u User) NameParts() (given, family string) {
	if u.GivenName != "" || u.FamilyName != "" {
		return u.GivenName, u.FamilyName
	}
	return SplitName(u.DisplayName)
}

// FirstName selamlamada ve bildirimlerde kullanılan addır: kaydın adı (yoksa boş).
func (u User) FirstName() string {
	given, _ := u.NameParts()
	return given
}

// ApplyProfile girişte gelen bilgileri kayda uygular; kayıt değiştiyse true.
//
//   - E-posta: doluysa yazılır (EmailVerified onunla birlikte); kullanıcı
//     iletişim adresini kendisi seçtiyse (EmailSetByUser) yazılmaz.
//   - İnceleme hesabı: ReviewAccount nil değilse aynen yazılır.
//   - Ad: kullanıcı adını uygulamada değiştirdiyse (NameSetByUser) hiç
//     yazılmaz. Değiştirmediyse yalnızca boş parçalar doldurulur; dolu ad
//     sağlayıcıdaki değişiklikle ezilmez. Parçalar gelmediyse tam ad
//     (DisplayName) SplitName ile ayrılır.
func ApplyProfile(u *User, p Profile) bool {
	changed := false
	if p.Email != "" && !u.EmailSetByUser && (u.Email != p.Email || u.EmailVerified != p.EmailVerified) {
		u.Email, u.EmailVerified = p.Email, p.EmailVerified
		changed = true
	}
	// İnceleme hesabı işareti her e-posta girişinde izin listesine göre yazılır.
	if p.ReviewAccount != nil && u.ReviewAccount != *p.ReviewAccount {
		u.ReviewAccount = *p.ReviewAccount
		changed = true
	}
	if u.NameSetByUser {
		return changed
	}
	given, family := CleanName(p.GivenName), CleanName(p.FamilyName)
	if given == "" && family == "" {
		given, family = SplitName(p.DisplayName)
	}
	curGiven, curFamily := u.NameParts()
	newGiven, newFamily := curGiven, curFamily
	if newGiven == "" {
		newGiven = given
	}
	if newFamily == "" {
		newFamily = family
	}
	if newGiven == curGiven && newFamily == curFamily {
		return changed
	}
	u.GivenName, u.FamilyName = newGiven, newFamily
	u.DisplayName = JoinName(newGiven, newFamily)
	return true
}
