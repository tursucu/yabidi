package chat

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Ekler (fiş, ekstre, belge). Uygulama belgeyi telefonda okur (fotoğrafta
// Vision metin tanıma; PDF'te PDFKit, metin katmanı olmayan sayfada görüntü
// tanıma), kart numarasını ("•••• 1234"), IBAN'ı, kimlik numarasını (TCKN,
// SSN), e-postayı ve kullanıcının adını telefonda maskeler; yalnızca bu metni
// gönderir. Görsel ve dosya telefondan çıkmaz.
//
// Sunucu eki doğrular (tür, kaynak, sayfa, uzunluk), metni temizler ve
// kullanıcı turuna <document> bloğu olarak koyar: güvenilmeyen veridir,
// talimat değildir. Metindeki "<" ve ">" (ve benzerleri) "‹" ve "›" olur;
// belge bloğu içeriden kapatılamaz, başka etiket taklit edilemez. Görünmez
// biçim karakterleri (yön değiştiriciler, etiket karakterleri) atılır.
//
// Blok mesajla birlikte saklanır (store.OriginDocument), ama metni en çok 24
// saat (store.DocumentTextTTL): model bu sürede belgeyi geçmişte görür (kalan
// satırlar için "devam"). Sonra silme turu (retention.go; açılışta ve saatte
// bir) metni sabit notla değiştirir (store.PurgedDocumentText). Blok kalır:
// yalnızca belgeyle açılan tur boşalmaz, model belgenin silindiğini görür ve
// devam için belgenin yeniden eklenmesini ister (istemdeki kural). Sohbet
// geçmişi ekranı ve hafıza çıkarımı yalnızca kullanıcının yazdığını okur,
// belgeyi hiç görmez; bildirim (report.go) yalnızca asistanın metnini
// kopyalar; günlüğe yalnızca ek sayısı yazılır. Ekli mesaj tek mesaj sayılır
// (kota).

// Eklerin sınırları (istemci de aynı sınırları uygular).
const (
	AttachmentDocument = "document"
	MaxAttachments     = 3
	MaxAttachmentPages = 10
	MaxAttachmentRunes = 30_000
)

// attachmentSources ekin nereden geldiği: kamerayla çekilen, galeriden seçilen
// fotoğraf ya da dosya (PDF veya görsel).
var attachmentSources = map[string]bool{"camera": true, "photo": true, "file": true}

// validateAttachments ekleri doğrular ve metinlerini temizler; boş kod geçerli
// demektir. Uzunluk gelen metnin rune sayısıyla ölçülür (istemci Unicode
// skaler sayısıyla ölçer).
func validateAttachments(list []Attachment) (string, string) {
	if len(list) > MaxAttachments {
		return "invalid_request", "En çok 3 ek gönderilebilir."
	}
	for i := range list {
		a := &list[i]
		if a.Kind != AttachmentDocument {
			return "invalid_request", "attachments[].kind document olmalı."
		}
		if !attachmentSources[a.Source] {
			return "invalid_request", "attachments[].source camera, photo ya da file olmalı."
		}
		if a.Pages < 1 {
			return "invalid_request", "attachments[].pages en az 1 olmalı."
		}
		if a.Pages > MaxAttachmentPages {
			return "attachment_too_large", "Bir ek en çok 10 sayfa olabilir."
		}
		a.Text = strings.ToValidUTF8(a.Text, "")
		if utf8.RuneCountInString(a.Text) > MaxAttachmentRunes {
			return "attachment_too_large", "Bir ekin metni en çok 30.000 karakter olabilir."
		}
		// Telefonun atladığı kart numarası da maskelenir (cardmask.go).
		a.Text, _ = maskCardNumbers(cleanDocumentText(a.Text))
		if a.Text == "" {
			return "invalid_request", "attachments[].text boş olamaz."
		}
	}
	return "", ""
}

// cleanDocumentText belge metnini modele gidecek biçime getirir: satır sonları
// "\n", açılı parantezler "‹" "›", kontrol ve görünmez biçim karakterleri
// atılır (sekme ve satır sonu kalır), satır sonundaki boşluklar kırpılır,
// art arda birden çok boş satır teke iner.
func cleanDocumentText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\n' || r == '\t':
			b.WriteRune(r)
		case r == '\r' || r == ' ' || r == ' ' || r == '\u0085':
			b.WriteByte('\n')
		case isOpenAngle(r):
			b.WriteRune('‹')
		case isCloseAngle(r):
			b.WriteRune('›')
		case unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Co, r) || r == utf8.RuneError:
			// Görünmez karakterlerle gizlenmiş komut ve yön değiştirme olmasın.
		default:
			b.WriteRune(r)
		}
	}
	lines := strings.Split(b.String(), "\n")
	out := make([]string, 0, len(lines))
	blank := false
	for _, line := range lines {
		line = strings.TrimRightFunc(line, unicode.IsSpace)
		if strings.TrimSpace(line) == "" {
			if blank {
				continue
			}
			blank = true
			line = ""
		} else {
			blank = false
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// isOpenAngle "<" ve modelin etiket sanabileceği benzerleri.
func isOpenAngle(r rune) bool {
	switch r {
	case '<', '＜', '﹤', '〈', '〈', '⟨', '‹':
		return true
	}
	return false
}

func isCloseAngle(r rune) bool {
	switch r {
	case '>', '＞', '﹥', '〉', '〉', '⟩', '›':
		return true
	}
	return false
}

// documentBlock eki modele giden <document> bloğuna çevirir. Öznitelikler
// doğrulanmış değerlerdir (sıra, kaynak, sayfa, sabit not); metin
// temizlenmiştir, blok içeriden kapatılamaz.
func documentBlock(a Attachment, index int, note string) string {
	var b strings.Builder
	b.Grow(len(a.Text) + len(note) + 96)
	b.WriteString(`<document index="`)
	b.WriteString(strconv.Itoa(index))
	b.WriteString(`" source="`)
	b.WriteString(a.Source)
	b.WriteString(`" pages="`)
	b.WriteString(strconv.Itoa(a.Pages))
	b.WriteString(`" note="`)
	b.WriteString(note)
	b.WriteString("\">\n")
	b.WriteString(a.Text)
	b.WriteString("\n</document>")
	return b.String()
}

// documentBlocks mesajın eklerini saklanacak kullanıcı bloklarına çevirir.
func documentBlocks(list []Attachment, note string) []store.Block {
	out := make([]store.Block, 0, len(list))
	for i, a := range list {
		out = append(out, store.Block{Type: store.BlockText, Text: documentBlock(a, i+1, note), Origin: store.OriginDocument})
	}
	return out
}
