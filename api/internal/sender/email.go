package sender

import (
	"bytes"
	_ "embed"
	"html/template"
	"strings"

	"github.com/tursucu/yabidi/api/internal/i18n"
)

// Kodlu e-postaların tasarımı (email/code.html.tmpl) design/system renkleriyle:
// - Üstte uygulama ikonu (mavi zemin, beyaz işaret), kartta başlık, kod kutusu,
//   süre ve güvenlik notu; altta künye, gizlilik ve destek bağlantıları.
// - Koyu tema prefers-color-scheme destekleyen istemcilerde (Apple Mail,
//   Outlook iOS ve macOS) açılır. Gmail renkleri kendi çevirir; ikonun zemini
//   kendinde olduğu için iki temada da aynı görünür.
// - İkon e-postaya gömülüdür (cid:yabidi-icon). Uzaktan görsel yüklenmez,
//   "görselleri göster" izni beklemez, site kapalıyken de görünür.
// İkonu design/brand/render.sh üretir. Önizleme: go run ./cmd/mailpreview -out <klasör>.

// Message gönderilecek e-postadır.
type Message struct {
	Subject string
	Text    string
	HTML    string
	// Inline HTML'in cid: ile gösterdiği gömülü görsellerdir.
	Inline []Inline
}

// Inline e-postaya gömülü görseldir; HTML'de src="cid:<ContentID>".
type Inline struct {
	ContentID   string
	Filename    string
	ContentType string
	Data        []byte
}

// IconContentID uygulama ikonunun e-postadaki kimliğidir.
const IconContentID = "yabidi-icon"

// SiteURL gizlilik ve destek bağlantılarının sitesidir. İngilizce kökte,
// Türkçe /tr altında; sitede henüz olmayan diller İngilizce sayfaya gider.
const SiteURL = "https://yabidi.com"

//go:embed email/code.html.tmpl
var codeHTML string

//go:embed email/yabidi-icon.png
var iconPNG []byte

// html/template yorumları sildiği için Outlook'un (Windows) koşullu yorumları
// şablona fonksiyonla girer.
var codeTemplate = template.Must(template.New("code").Funcs(template.FuncMap{
	"msoHead": func() template.HTML {
		return `<!--[if mso]><noscript><xml><o:OfficeDocumentSettings><o:PixelsPerInch>96</o:PixelsPerInch></o:OfficeDocumentSettings></xml></noscript><style>body,table,td,h1,p,a,div,strong{font-family:Arial,Helvetica,sans-serif !important;}.code{font-family:Consolas,'Courier New',monospace !important;}</style><![endif]-->`
	},
	"msoOpen": func() template.HTML {
		return `<!--[if mso]><table role="presentation" align="center" width="520" cellpadding="0" cellspacing="0" border="0"><tr><td><![endif]-->`
	},
	"msoClose": func() template.HTML { return `<!--[if mso]></td></tr></table><![endif]-->` },
	// Gelen kutusu özeti önizleme metninde biter; gövde metni özete sızmaz.
	"preheaderFill": func() template.HTML { return template.HTML(strings.Repeat("&#847;&zwnj;&nbsp;", 60)) },
}).Parse(codeHTML))

type codeView struct {
	Lang, Subject, Preheader                    string
	Title, Lead, Code, Expiry, NoShare, Ignore  string
	Tagline, Reason, PrivacyLabel, SupportLabel string
	PrivacyURL, SupportURL                      string
	IconSrc                                     template.URL
}

// CodeEmail giriş kodu e-postasıdır, lang dilinde (api.email.code.*). Kod
// yalnızca rakamdır.
func CodeEmail(code string, lang i18n.Lang) (Message, error) {
	return codeEmail(lang, "api.email.code", code)
}

// EmailChangeEmail e-posta değişikliği doğrulama e-postasıdır: oturumdaki
// kullanıcı bu adresi hesabına eklemek istiyor (api.email.change.*; selamlama,
// süre ve paylaşma notu girişteki gibi). Kod yalnızca rakamdır.
func EmailChangeEmail(code string, lang i18n.Lang) (Message, error) {
	return codeEmail(lang, "api.email.change", code)
}

// codeEmail kodlu e-postayı kurar. prefix'ten: subject, codeLine (düz metinde
// kodlu satır), title, lead, ignore ve reason; api.email.code.*'dan: greeting,
// validity (düz metin), expiry ve noShare (HTML); künye api.email.footer.*.
// HTML'in lang özniteliği metnin dilidir.
func codeEmail(lang i18n.Lang, prefix, code string) (Message, error) {
	l := i18n.Locale{Lang: lang}
	if l.Lang == "" {
		l.Lang = i18n.EN
	}
	t := func(id string) string { return l.Text(id, nil) }
	args := i18n.Args{"code": code}
	subject := l.Text(prefix+".subject", args)
	text := t("api.email.code.greeting") + "\n\n" +
		l.Text(prefix+".codeLine", args) + "\n\n" +
		t("api.email.code.validity") + "\n\n" +
		t(prefix+".ignore") + "\n"
	v := codeView{
		Lang:         string(l.Lang),
		Subject:      subject,
		Title:        t(prefix + ".title"),
		Lead:         t(prefix + ".lead"),
		Code:         code,
		Expiry:       t("api.email.code.expiry"),
		NoShare:      t("api.email.code.noShare"),
		Ignore:       t(prefix + ".ignore"),
		Tagline:      t("api.email.footer.tagline"),
		Reason:       t(prefix + ".reason"),
		PrivacyLabel: t("api.email.footer.privacy"),
		SupportLabel: t("api.email.footer.support"),
		PrivacyURL:   sitePage(l.Lang, "privacy"),
		SupportURL:   sitePage(l.Lang, "support"),
		IconSrc:      template.URL("cid:" + IconContentID),
	}
	v.Preheader = v.Lead + " " + v.Expiry
	var b bytes.Buffer
	if err := codeTemplate.Execute(&b, v); err != nil {
		return Message{}, err
	}
	return Message{
		Subject: subject,
		Text:    text,
		HTML:    b.String(),
		Inline:  []Inline{{ContentID: IconContentID, Filename: "yabidi.png", ContentType: "image/png", Data: iconPNG}},
	}, nil
}

// sitePage sitedeki sayfanın adresidir: Türkçe /tr altında, diğer diller
// İngilizce sayfada (web/src/i18n/locales.ts'de yalnızca en ve tr açık).
func sitePage(lang i18n.Lang, page string) string {
	if lang == i18n.TR {
		return SiteURL + "/tr/" + page
	}
	return SiteURL + "/" + page
}
