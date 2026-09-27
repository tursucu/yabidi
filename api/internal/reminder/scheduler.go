package reminder

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/jobs"
	"github.com/tursucu/yabidi/api/internal/push"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Store zamanlayıcının depo yöntemleri.
type Store interface {
	ReminderUserIDs(ctx context.Context, after store.ID, limit int) ([]store.ID, error)
	ReminderData(ctx context.Context, userID store.ID, from, to time.Time) (store.ReminderData, error)
	ClaimReminder(ctx context.Context, userID store.ID, key string, now time.Time) (bool, error)
	ReleaseReminder(ctx context.Context, userID store.ID, key string) error
	ApplyFinanceChanges(ctx context.Context, userID store.ID, ch store.FinanceChanges, now time.Time) (int, int, error)
	ListDevices(ctx context.Context, userID store.ID) ([]store.Device, error)
	UnregisterDevice(ctx context.Context, userID store.ID, token string) (bool, error)
}

// Tur ayarları.
const (
	pageSize    = 200
	userTimeout = 30 * time.Second
	// Hareket penceresi: bu ay (en çok 31 gün geri, ay sonuna 31 gün ileri) ve
	// önceki hafta; her saat diliminde yeter. Plan kesin aralığı calc ile süzer.
	windowBack    = 40 * 24 * time.Hour
	windowForward = 32 * 24 * time.Hour
)

// Jobs kullanıcı başına zamanlı işlerdir (internal/jobs): ay başı sıfırlama,
// ödenmeden tarihi geçen tekrarlayan ödemenin ertelenmesi, ay sonu net değer
// kaydı. data turun okuduğu hatırlatma verisidir.
type Jobs interface {
	RunUser(ctx context.Context, userID store.ID, now time.Time, data store.ReminderData) ([]jobs.Done, error)
}

// Scheduler hatırlatmaları ve zamanlı işleri API sürecinde çalıştırır:
// Interval'de bir tüm kullanıcıları dolaşır (tek sunucu varsayılır). Interval
// 0 ise döngü kapalıdır (testler ya da REMINDER_INTERVAL=0); RunUser yine elle çağrılabilir.
type Scheduler struct {
	Store    Store
	Push     push.Sender // nil ise yalnızca bildirim listesine yazılır
	Interval time.Duration
	Logger   *slog.Logger
	Now      func() time.Time
	// Jobs her kullanıcıda hatırlatmalardan önce çalışır; nil ise yalnızca hatırlatmalar.
	Jobs Jobs
	// Rates kur tablosu; nil ise calc.PhoneRates (taban her kullanıcının profile.baseCurrency'si).
	Rates calc.Rates
}

// Result gönderilmiş bir hatırlatmadır.
type Result struct {
	Reminder
	NotificationID string
	Devices        int // gönderim denenen cihaz
	Pushed         int // APNs'in kabul ettiği
}

func (s *Scheduler) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Scheduler) log() *slog.Logger {
	if s.Logger != nil {
		return s.Logger
	}
	return slog.Default()
}

// Start döngüyü arka planda başlatır: hemen bir tur (kapalı kalınan sürenin
// 24 saat içindeki hatırlatmaları), sonra her Interval'de bir. ctx bitince durur.
func (s *Scheduler) Start(ctx context.Context) {
	if s.Interval <= 0 {
		return
	}
	go func() {
		s.RunAll(ctx, s.now())
		t := time.NewTicker(s.Interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				s.RunAll(ctx, s.now())
			}
		}
	}()
}

// RunAll tüm kullanıcılar için bir tur çalıştırır. Bir kullanıcının hatası
// diğerlerini durdurmaz; sonraki tur yeniden dener.
func (s *Scheduler) RunAll(ctx context.Context, now time.Time) (users, sent int) {
	start := time.Now()
	jobsDone := 0
	var after store.ID
	for ctx.Err() == nil {
		ids, err := s.Store.ReminderUserIDs(ctx, after, pageSize)
		if err != nil {
			s.log().Error("hatırlatma: kullanıcılar okunamadı", "err", err)
			break
		}
		for _, id := range ids {
			if ctx.Err() != nil {
				break
			}
			uctx, cancel := context.WithTimeout(ctx, userTimeout)
			res, done, err := s.runUser(uctx, id, now)
			cancel()
			users++
			sent += len(res)
			jobsDone += len(done)
			if err != nil {
				s.log().Error("hatırlatma", "userId", id.Hex(), "err", err)
			}
		}
		if len(ids) < pageSize {
			break
		}
		after = ids[len(ids)-1]
	}
	s.log().Info("hatırlatma turu", "users", users, "sent", sent, "jobs", jobsDone, "durationMs", time.Since(start).Milliseconds())
	return users, sent
}

// RunUser kullanıcının now anındaki hatırlatmalarını gönderir. Her hatırlatma
// önce sentReminders'ta tutulur (tekillik), sonra bildirim listesine yazılır
// (yazılamazsa kayıt bırakılır, sonraki tur yeniden dener), sonra cihazlara
// iletilir. Anlık bildirim hatası hatırlatmayı geri almaz. Zamanlı işler
// (Jobs) önce çalışır.
func (s *Scheduler) RunUser(ctx context.Context, userID store.ID, now time.Time) ([]Result, error) {
	results, _, err := s.runUser(ctx, userID, now)
	return results, err
}

// runUser önce zamanlı işleri, sonra hatırlatmaları çalıştırır. İşin hatası
// günlüğe yazılır, hatırlatmaları durdurmaz; iş bir şey yaptıysa veri yeniden
// okunur (ertelenen tekrarlayanın hatırlatması yeni tarihle planlanır).
func (s *Scheduler) runUser(ctx context.Context, userID store.ID, now time.Time) ([]Result, []jobs.Done, error) {
	data, err := s.Store.ReminderData(ctx, userID, now.Add(-windowBack), now.Add(windowForward))
	if err != nil {
		return nil, nil, err
	}
	var done []jobs.Done
	if s.Jobs != nil {
		var jerr error
		if done, jerr = s.Jobs.RunUser(ctx, userID, now, data); jerr != nil {
			s.log().Error("zamanlı iş", "userId", userID.Hex(), "err", jerr)
		}
		if len(done) > 0 {
			if data, err = s.Store.ReminderData(ctx, userID, now.Add(-windowBack), now.Add(windowForward)); err != nil {
				return nil, done, err
			}
		}
	}
	results, err := s.remind(ctx, userID, now, data)
	return results, done, err
}

// remind hatırlatmaları planlar ve gönderir. Profilde dil yoksa metinler en
// son kaydolan cihazın dilindedir: cihazlar ilk gidecek (tutulan)
// hatırlatmada okunur ve metinler o dille yeniden yazılır (hangi
// hatırlatmanın gideceği dile bağlı değildir).
func (s *Scheduler) remind(ctx context.Context, userID store.ID, now time.Time, data store.ReminderData) ([]Result, error) {
	in := Input{Profile: data.Profile, Accounts: data.Accounts, Budgets: data.Budgets,
		Recurring: data.Recurring, Transactions: data.Transactions, Rates: s.Rates}
	planned := Plan(in, now)
	var results []Result
	var devices []store.Device
	loaded, localized := false, data.Profile.Locale != ""
	var deviceTexts map[string]Reminder // anahtar → cihazın dilindeki metin
	for _, r := range planned {
		ok, err := s.Store.ClaimReminder(ctx, userID, r.Key, now)
		if err != nil {
			return results, err
		}
		if !ok {
			continue
		}
		if !localized {
			localized, loaded = true, true
			if devices, err = s.Store.ListDevices(ctx, userID); err != nil {
				s.log().Error("cihazlar okunamadı", "userId", userID.Hex(), "err", err)
			}
			if in.DeviceLocale = store.NewestLocale(devices); in.DeviceLocale != "" {
				deviceTexts = map[string]Reminder{}
				for _, x := range Plan(in, now) {
					deviceTexts[x.Key] = x
				}
			}
		}
		if x, ok := deviceTexts[r.Key]; ok {
			r.Title, r.Body = x.Title, x.Body
		}
		n := store.Notification{ID: newUUID(), Title: r.Title, Body: r.Body, Date: now, Kind: r.Kind, IsRead: false, Tone: r.Tone}
		if r.Link != "" {
			link := r.Link // uygulama içi bildirim de dokununca aynı yere gider
			n.Link = &link
		}
		if _, _, err := s.Store.ApplyFinanceChanges(ctx, userID, store.FinanceChanges{UpsertNotifications: []store.Notification{n}}, now); err != nil {
			if rerr := s.Store.ReleaseReminder(context.WithoutCancel(ctx), userID, r.Key); rerr != nil {
				s.log().Error("hatırlatma kaydı bırakılamadı", "userId", userID.Hex(), "key", r.Key, "err", rerr)
			}
			return results, fmt.Errorf("bildirim yazılamadı: %w", err)
		}
		res := Result{Reminder: r, NotificationID: n.ID}
		if s.Push != nil {
			if !loaded {
				if devices, err = s.Store.ListDevices(ctx, userID); err != nil {
					s.log().Error("cihazlar okunamadı", "userId", userID.Hex(), "err", err)
				}
				loaded = true
			}
			devices = s.push(ctx, userID, devices, r, &res)
		}
		results = append(results, res)
	}
	return results, nil
}

// push hatırlatmayı cihazlara iletir; geçersiz token'lı cihazları siler ve kalanları döndürür.
func (s *Scheduler) push(ctx context.Context, userID store.ID, devices []store.Device, r Reminder, res *Result) []store.Device {
	msg := push.Message{Title: r.Title, Body: r.Body, Link: r.Link}
	kept := make([]store.Device, 0, len(devices))
	for _, d := range devices {
		err := s.Push.Send(ctx, d, msg)
		switch {
		case errors.Is(err, push.ErrUnsupported):
			kept = append(kept, d)
			continue
		case err == nil:
			res.Pushed++
			kept = append(kept, d)
		case errors.Is(err, push.ErrDeviceGone):
			if _, derr := s.Store.UnregisterDevice(ctx, userID, d.Token); derr != nil {
				s.log().Error("geçersiz cihaz silinemedi", "userId", userID.Hex(), "err", derr)
			} else {
				s.log().Info("geçersiz cihaz token'ı silindi", "userId", userID.Hex(), "reason", err.Error())
			}
		default:
			kept = append(kept, d)
			s.log().Warn("anlık bildirim gönderilemedi", "userId", userID.Hex(), "err", err)
		}
		res.Devices++
	}
	return kept
}

// newUUID rastgele (v4) UUID, büyük harf: bildirim kimliği.
func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return strings.ToUpper(fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]))
}
