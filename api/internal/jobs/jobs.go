// Package jobs kullanıcı başına zamanlı işlerdir (docs/decisions/server-calculations.md,
// "Düzenli kurallar"). Hatırlatma zamanlayıcısı (internal/reminder) her turda
// her kullanıcı için RunUser'ı çağırır; işler kullanıcının yerel saatiyle
// hesaplanır, tekrar çağrılabilir ve sentReminders gibi anahtarla tekilleşir
// ("job:…"). Yazmalar hedefli ve koşulludur (store.Jobs): aynı anda çalışan bir
// işlem mutasyonunun yazdığını silmez.
//
//	ay başı          job:month:<YYYY-MM>                 hedeflerin "bu ay biriktirilen"i ve sohbet sayacı 0
//	tekrarlayan      job:recurring:<kayıt>:<YYYY-MM-DD>  ödenmeden günü biten seri bir sonraki tarihe geçer
//	ay sonu          (ayın kaydı yoksa)                   ayın son günü net değer kaydı (calc.RecordNetWorthSnapshot)
//
// Ay başı işi ayın ilk turunda çalışır (sunucu kapalı kaldıysa ilk açılışta):
// yalnızca başka aya ait birikimi ve sayacı sıfırlar, bu ay yazılanlara dokunmaz.
// Tekrarlayan ödeme, eşleşen hareketle ilerler (işlem katmanı, internal/ledger);
// bu iş yalnızca ödenmeyen dönemi atlar: tarihi gün bitiminde (yerel) bir
// sonraki tarihe, sunucu kapalı kaldıysa bugünden sonraki ilk tarihe alır.
package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/ledger"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Store işlerin depo yöntemleri.
type Store interface {
	store.Jobs
	LedgerState(ctx context.Context, userID store.ID) (store.LedgerState, error)
	ClaimReminder(ctx context.Context, userID store.ID, key string, now time.Time) (bool, error)
	ReleaseReminder(ctx context.Context, userID store.ID, key string) error
}

// Done yapılmış bir iştir.
type Done struct {
	Key    string `json:"key"`
	Detail string `json:"detail"`
}

// Runner işleri çalıştırır. Sıfır değeri kullanılmaz; Store gerekir.
type Runner struct {
	Store Store
	// Rates TRY dışı tutarların çevrimi; nil ise calc.PhoneRates.
	Rates  calc.Rates
	Logger *slog.Logger

	// months bu süreçte ay başı işi yapılmış (ya da daha önce yapıldığı görülmüş)
	// kullanıcılar: kullanıcı → YYYY-MM. Her turda depoya sormamak içindir;
	// tekillik depodaki anahtarla korunur.
	months sync.Map
}

func (r *Runner) log() *slog.Logger {
	if r.Logger != nil {
		return r.Logger
	}
	return slog.Default()
}

// RunUser now anında gelmiş işleri çalıştırır. data zamanlayıcının bu tur
// okuduğu hatırlatma verisidir (profil, hesaplar, tekrarlayanlar); bütün
// hareketler yalnızca bir iş gerçekten gerektiğinde okunur. Bir işin hatası
// diğerlerini durdurmaz; hepsi döner, sonraki tur yeniden dener.
func (r *Runner) RunUser(ctx context.Context, userID store.ID, now time.Time, data store.ReminderData) ([]Done, error) {
	clk := calc.NewClock(now, calc.LoadLocation(data.Profile.TimeZone))
	var done []Done
	var errs []error
	var book *ledger.Book
	derive := func() (*ledger.Book, error) {
		if book != nil {
			return book, nil
		}
		raw, err := r.Store.LedgerState(ctx, userID)
		if err != nil {
			return nil, err
		}
		book = ledger.Derive(userID, raw, now, r.Rates)
		// Ay sonu net değeri kullanıcının taban para biriminde (görünümlerle aynı).
		book.Rates = r.Rates.In(raw.Profile.BaseCurrency)
		return book, nil
	}
	for _, job := range []func() ([]Done, error){
		func() ([]Done, error) { return r.monthStart(ctx, userID, clk) },
		func() ([]Done, error) { return r.overdueRecurring(ctx, userID, clk, data, derive) },
		func() ([]Done, error) { return r.monthEndNetWorth(ctx, userID, clk, data, derive) },
	} {
		d, err := job()
		done = append(done, d...)
		if err != nil {
			errs = append(errs, err)
		}
	}
	return done, errors.Join(errs...)
}

// claim işin anahtarını açar; iş yapılmamış sayılırsa release ile bırakılır.
func (r *Runner) claim(ctx context.Context, userID store.ID, key string, now time.Time) (bool, error) {
	return r.Store.ClaimReminder(ctx, userID, key, now)
}

func (r *Runner) release(ctx context.Context, userID store.ID, key string) {
	if err := r.Store.ReleaseReminder(context.WithoutCancel(ctx), userID, key); err != nil {
		r.log().Error("iş anahtarı bırakılamadı", "userId", userID.Hex(), "key", key, "err", err)
	}
}

// monthStart ay başı: başka aya ait "bu ay biriktirilen" ve sohbet sayacı 0.
func (r *Runner) monthStart(ctx context.Context, userID store.ID, clk calc.Clock) ([]Done, error) {
	month := clk.MonthKey(clk.Now())
	if m, ok := r.months.Load(userID); ok && m.(string) == month {
		return nil, nil
	}
	key := "job:month:" + month
	now := clk.Now()
	claimed, err := r.claim(ctx, userID, key, now)
	if err != nil {
		return nil, err
	}
	if !claimed {
		r.months.Store(userID, month)
		return nil, nil
	}
	goals, err := r.Store.ResetGoalsSavedThisMonth(ctx, userID, month, clk.CurrentMonth(), now)
	if err != nil {
		r.release(ctx, userID, key)
		return nil, fmt.Errorf("ay başı hedefler: %w", err)
	}
	ai, err := r.Store.ResetAIMessages(ctx, userID, month, now)
	if err != nil {
		r.release(ctx, userID, key)
		return nil, fmt.Errorf("ay başı sohbet sayacı: %w", err)
	}
	r.months.Store(userID, month)
	return []Done{{Key: key, Detail: fmt.Sprintf("hedef=%d sohbetSayacı=%t", goals, ai)}}, nil
}

// maxSteps tekrarlayan ödemenin bir işte atlanabilecek en çok dönemi
// (haftalıkta ~20 yıl); bozuk veride döngüyü sınırlar.
const maxSteps = 1040

// overdueRecurring ödenmeden günü biten serileri bir sonraki tarihe alır.
// Tarih işlem katmanının türetmesidir (taban + tabana yansımamış eşleşen
// hareketler, ledger.Derive): ödeme girilmişse zaten ilerlemiştir. Yeni
// taban, eski tabandan dönem adımlarıyla bulunur (gün korunur, kısa ayda ayın
// sonu; calc.RecurringStep) ve seriyle eşleşen bütün hareketler ona yansımış
// sayılır: geç girilen ödeme ertelenen dönemi bir daha ilerletmez.
func (r *Runner) overdueRecurring(ctx context.Context, userID store.ID, clk calc.Clock, data store.ReminderData,
	derive func() (*ledger.Book, error)) ([]Done, error) {
	today := clk.Today()
	overdue := false
	for _, x := range data.Recurring {
		if !x.IsPaused && clk.DaysBetween(x.NextDate, today) > 0 {
			overdue = true
			break
		}
	}
	if !overdue {
		return nil, nil
	}
	b, err := derive()
	if err != nil {
		return nil, fmt.Errorf("tekrarlayan: %w", err)
	}
	var done []Done
	var errs []error
	for i, stored := range b.Raw.Recurring {
		due := b.State.Recurring[i].NextDate
		if stored.IsPaused || clk.DaysBetween(due, today) <= 0 {
			continue
		}
		base := *b.RecurringBases[i].NextDateBase
		next, ok := nextOnOrAfter(stored.Frequency, base, today, clk)
		if !ok {
			continue
		}
		key := fmt.Sprintf("job:recurring:%s:%s", stored.ID, due.In(clk.Location()).Format("2006-01-02"))
		claimed, err := r.claim(ctx, userID, key, clk.Now())
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if !claimed {
			continue
		}
		ok, err = r.Store.RebaseRecurring(ctx, userID, store.RecurringRebase{
			ID: stored.ID, ExpectNextDate: stored.NextDate, ExpectBase: stored.NextDateBase,
			NextDate: next, Reflected: b.MatchingIDs(stored.RecurringPayment),
		}, clk.Now())
		if err != nil || !ok {
			// Kayıt bu arada değişti (ya da yazılamadı): sonraki tur yeniden bakar.
			r.release(ctx, userID, key)
			if err != nil {
				errs = append(errs, fmt.Errorf("tekrarlayan %s: %w", stored.ID, err))
			}
			continue
		}
		done = append(done, Done{Key: key, Detail: "sonraki " + next.In(clk.Location()).Format("2006-01-02")})
	}
	return done, errors.Join(errs...)
}

// nextOnOrAfter tabandan dönem adımlarıyla (calc.RecurringStep) bugün ya da
// sonraki ilk tarih. Bilinmeyen sıklıkta false.
func nextOnOrAfter(frequency string, base, today time.Time, clk calc.Clock) (time.Time, bool) {
	switch frequency {
	case calc.FrequencyWeekly, calc.FrequencyMonthly, calc.FrequencyYearly:
	default:
		return time.Time{}, false
	}
	for n := 1; n <= maxSteps; n++ {
		if next := calc.RecurringStep(frequency, base, n, clk); clk.DaysBetween(today, next) >= 0 {
			return next, true
		}
	}
	return time.Time{}, false
}

// monthEndNetWorth ayın son günü (yerel), ayın net değer kaydı yoksa yazar.
// İşlem katmanı her işlemden sonra bu ayın kaydını günceller; bu iş hiç işlem
// olmayan ayın da kaydı olsun diye vardır. Hesabı olmayan kullanıcıda yazılmaz.
func (r *Runner) monthEndNetWorth(ctx context.Context, userID store.ID, clk calc.Clock, data store.ReminderData,
	derive func() (*ledger.Book, error)) ([]Done, error) {
	now := clk.Now()
	if clk.Day(now) != clk.DaysInMonth(now) || len(data.Accounts) == 0 {
		return nil, nil
	}
	month := clk.MonthKey(now)
	for _, s := range data.Profile.NetWorthSnapshots {
		if s.Month == month {
			return nil, nil
		}
	}
	b, err := derive()
	if err != nil {
		return nil, fmt.Errorf("net değer: %w", err)
	}
	net := calc.NetWorthOf(b.State.Accounts, b.Rates).Net
	snaps, _ := calc.RecordNetWorthSnapshot(data.Profile.NetWorthSnapshots, clk, net)
	for _, s := range snaps {
		if s.Month != month {
			continue
		}
		added, err := r.Store.AddNetWorthSnapshot(ctx, userID, s, now)
		if err != nil || !added {
			return nil, err
		}
		return []Done{{Key: "job:networth:" + month, Detail: "net " + string(s.Value)}}, nil
	}
	return nil, nil
}
