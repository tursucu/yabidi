// Package seed örnek veri setini bir hesaba yükler (App Review inceleme
// hesabı; docs/launch/app-review.md §4).
//
// Veri seti spec/mock-data.json biçimindedir (spec/mock-data.<ad>.json; "tr"
// için spec/mock-data.json). Yükleme uygulamanın kullandığı yollardan geçer,
// depoya doğrudan yazılmaz:
//
//  1. Kayıtlar syncFinance ile (GraphQL, aynı doğrulama) yazılır.
//  2. updateProfile işlem mutasyonu çalışır: sunucu hesap tabanlarını, borç
//     takvimlerini, tekrarlayanların sonraki tarihini ve bu ayın net değer
//     kaydını kendisi türetir (ledger, calc). Bakiyeler veri setindeki
//     "bugünkü" değerlerdir; taban onlardan geriye doğru kurulur.
//
// Tarihler bugüne göredir: veri setinin günü (referenceDay) bugüne kayar,
// bütün tarihler aynı gün sayısı kadar (saat, veri setinin saat diliminde
// korunur); geçmiş aylar (history) aynı ay sayısı kadar kayar ve net değer
// geçmişi olur. Böylece "bu ay" hiçbir zaman boş kalmaz.
package seed

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Dataset spec/mock-data.json biçimindeki örnek veri. Kayıtlar ham JSON
// nesneleridir: GraphQL girdisiyle aynı alan adları; sunucunun tanımadığı
// alan varsa syncFinance reddeder.
type Dataset struct {
	Name          string
	ReferenceDay  string
	TimeZone      string
	UserName      string
	Profile       map[string]any
	Accounts      []map[string]any
	Transactions  []map[string]any
	Budgets       []map[string]any
	Goals         []map[string]any
	Recurring     []map[string]any
	Notifications []map[string]any
	History       []map[string]any

	loc *time.Location
	ref time.Time
}

// Records kayıt sayısı (profil ve geçmiş hariç).
func (d Dataset) Records() int {
	return len(d.Accounts) + len(d.Transactions) + len(d.Budgets) + len(d.Goals) + len(d.Recurring) + len(d.Notifications)
}

var nameRE = regexp.MustCompile(`^[a-z]{2,8}$`)

// Files veri setinin aranan dosyaları (spec klasörüne göre). "tr" ilk Türkçe
// settir (mock-data.json); diğerleri mock-data.<ad>.json ya da demo/<ad>.json.
func Files(name string) []string {
	files := []string{"mock-data." + name + ".json", filepath.Join("demo", name+".json")}
	if name == "tr" {
		files = append([]string{"mock-data.json"}, files...)
	}
	return files
}

// FindDataDir veri setlerinin klasörüdür. explicit verilmişse (REVIEW_DATA_DIR)
// o; yoksa çalışma klasöründen yukarı doğru içinde mock-data.json olan ilk spec/.
func FindDataDir(explicit string) (string, error) {
	if explicit != "" {
		if st, err := os.Stat(explicit); err != nil || !st.IsDir() {
			return "", fmt.Errorf("seed: veri klasörü yok: %s", explicit)
		}
		return explicit, nil
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		candidate := filepath.Join(dir, "spec")
		if _, err := os.Stat(filepath.Join(candidate, "mock-data.json")); err == nil {
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("seed: spec/ bulunamadı; REVIEW_DATA_DIR ver")
		}
		dir = parent
	}
}

// Library veri setlerini klasörden okur ve önbellekte tutar.
type Library struct {
	Dir string

	mu    sync.Mutex
	cache map[string]Dataset
}

// Load adı verilen seti okur ve doğrular (önbellekli).
func (l *Library) Load(name string) (Dataset, error) {
	if !nameRE.MatchString(name) {
		return Dataset{}, fmt.Errorf("seed: geçersiz veri seti adı %q", name)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if d, ok := l.cache[name]; ok {
		return d, nil
	}
	for _, f := range Files(name) {
		raw, err := os.ReadFile(filepath.Join(l.Dir, f))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return Dataset{}, err
		}
		d, err := Parse(name, raw)
		if err != nil {
			return Dataset{}, fmt.Errorf("seed: %s: %w", f, err)
		}
		if l.cache == nil {
			l.cache = map[string]Dataset{}
		}
		l.cache[name] = d
		return d, nil
	}
	return Dataset{}, fmt.Errorf("seed: %q veri seti yok (%s içinde %s)", name, l.Dir, strings.Join(Files(name), " ya da "))
}

// Parse veri setini çözer ve doğrular: referenceDay (YYYY-MM-DD), timeZone (IANA),
// en az bir hesap. Sayılar json.Number olarak kalır (ondalıklar kaymaz).
func Parse(name string, raw []byte) (Dataset, error) {
	var file struct {
		ReferenceDay  string           `json:"referenceDay"`
		TimeZone      string           `json:"timeZone"`
		UserName      string           `json:"userName"`
		Profile       map[string]any   `json:"profile"`
		Accounts      []map[string]any `json:"accounts"`
		Transactions  []map[string]any `json:"transactions"`
		Budgets       []map[string]any `json:"budgets"`
		Goals         []map[string]any `json:"goals"`
		Recurring     []map[string]any `json:"recurring"`
		Notifications []map[string]any `json:"notifications"`
		History       []map[string]any `json:"history"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&file); err != nil {
		return Dataset{}, err
	}
	d := Dataset{Name: name, ReferenceDay: file.ReferenceDay, TimeZone: file.TimeZone, UserName: file.UserName,
		Profile: file.Profile, Accounts: file.Accounts, Transactions: file.Transactions, Budgets: file.Budgets,
		Goals: file.Goals, Recurring: file.Recurring, Notifications: file.Notifications, History: file.History}
	if d.TimeZone == "" {
		if tz, ok := d.Profile["timeZone"].(string); ok {
			d.TimeZone = tz
		}
	}
	loc, err := time.LoadLocation(d.TimeZone)
	if err != nil || d.TimeZone == "" {
		return Dataset{}, fmt.Errorf("timeZone geçersiz: %q", d.TimeZone)
	}
	ref, err := time.ParseInLocation("2006-01-02", d.ReferenceDay, loc)
	if err != nil {
		return Dataset{}, fmt.Errorf("referenceDay YYYY-MM-DD olmalı: %q", d.ReferenceDay)
	}
	if len(d.Accounts) == 0 {
		return Dataset{}, errors.New("en az bir hesap olmalı")
	}
	d.loc, d.ref = loc, ref
	return d, nil
}
