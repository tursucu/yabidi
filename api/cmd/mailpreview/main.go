// mailpreview kodlu e-postaları tarayıcıda bakmak için HTML dosyalarına yazar:
// her tür (giriş kodu, e-posta değişikliği) ve dil (en, tr, fr, fr-CA) için bir
// dosya, gömülü görseller yanında. Koyu tema tarayıcının ya da sistemin koyu
// görünümüyle açılır.
//
//	go run ./cmd/mailpreview -out /tmp/yabidi-mail
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/tursucu/yabidi/api/internal/i18n"
	"github.com/tursucu/yabidi/api/internal/sender"
)

func main() {
	out := flag.String("out", "mail-preview", "çıktı klasörü")
	code := flag.String("code", "482913", "e-postadaki kod")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	kinds := []struct {
		name string
		make func(string, i18n.Lang) (sender.Message, error)
	}{{"code", sender.CodeEmail}, {"change", sender.EmailChangeEmail}}
	for _, k := range kinds {
		for _, lang := range []i18n.Lang{i18n.EN, i18n.TR, i18n.FR, i18n.FRCA} {
			m, err := k.make(*code, lang)
			if err != nil {
				log.Fatal(err)
			}
			html := m.HTML
			for _, in := range m.Inline {
				if err := os.WriteFile(filepath.Join(*out, in.Filename), in.Data, 0o644); err != nil {
					log.Fatal(err)
				}
				html = strings.ReplaceAll(html, "cid:"+in.ContentID, in.Filename)
			}
			name := filepath.Join(*out, fmt.Sprintf("%s-%s.html", k.name, lang))
			if err := os.WriteFile(name, []byte(html), 0o644); err != nil {
				log.Fatal(err)
			}
			fmt.Println(name)
		}
	}
}
