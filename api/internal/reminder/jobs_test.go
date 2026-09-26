package reminder

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/jobs"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

const courseID = "0E000000-0000-0000-0000-0000000000C1"

// seedCourse haftalık, ödenmemiş bir tekrarlayan gider: son tarihi 23 Eylül (Çarşamba).
func seedCourse(t *testing.T, st *memstore.Store) store.User {
	t.Helper()
	ctx := context.Background()
	u, err := st.UpsertUser(ctx, store.ProviderApple, "jobs", store.Profile{}, runAt)
	if err != nil {
		t.Fatal(err)
	}
	course := store.RecurringPayment{ID: courseID, Title: "Kurs", Amount: dec("400.00"), Category: "education",
		Frequency: "weekly", NextDate: time.Date(2026, 9, 23, 12, 0, 0, 0, istanbul)}
	if _, _, err := st.ApplyFinanceChanges(ctx, u.ID, store.FinanceChanges{UpsertRecurring: []store.RecurringPayment{course}}, runAt); err != nil {
		t.Fatal(err)
	}
	return u
}

// Zamanlı işler hatırlatmalardan önce çalışır ve hatırlatmalar yeni hâlle
// planlanır: ertelenen seri (30 Eylül) için "yarın" hatırlatması aynı turda gider.
func TestSchedulerRunsJobsBeforeReminders(t *testing.T) {
	st := memstore.New()
	u := seedCourse(t, st)
	s := &Scheduler{Store: st, Jobs: &jobs.Runner{Store: st}}
	users, sent := s.RunAll(context.Background(), runAt)
	if users != 1 || sent != 1 {
		t.Fatalf("tur: %d kullanıcı, %d hatırlatma", users, sent)
	}
	ns := notifications(t, st, u.ID)
	if len(ns) != 1 || ns[0].Title != "Kurs ödemesi yarın" || ns[0].Body != "400,00 ₺ · haftalık ödeme" {
		t.Fatalf("ertelenen serinin hatırlatması: %+v", ns)
	}
	fs, _ := st.FinanceState(context.Background(), u.ID)
	if !fs.Recurring[0].NextDate.Equal(time.Date(2026, 9, 30, 12, 0, 0, 0, istanbul)) {
		t.Fatalf("seri ertelenmeli: %v", fs.Recurring[0].NextDate)
	}
	// İşler kapalıyken (Jobs nil) yalnızca hatırlatmalar çalışır.
	other := memstore.New()
	seedCourse(t, other)
	if _, sent := (&Scheduler{Store: other}).RunAll(context.Background(), runAt); sent != 0 {
		t.Fatalf("iş yokken eski tarihin hatırlatması gitmemeli: %d", sent)
	}
}

func TestDevHandlerReportsJobs(t *testing.T) {
	st := memstore.New()
	u := seedCourse(t, st)
	h := &DevHandler{Scheduler: &Scheduler{Store: st, Jobs: &jobs.Runner{Store: st}}}
	req := httptest.NewRequest(http.MethodPost, "/v1/dev/notifications/run", strings.NewReader(`{"now":"2026-09-29T09:05:00+03:00"}`))
	req = req.WithContext(httpx.WithPrincipal(req.Context(), httpx.Principal{UserID: u.ID}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out devResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &out) != nil {
		t.Fatalf("dev: %d %s", rec.Code, rec.Body)
	}
	var keys []string
	for _, d := range out.Jobs {
		keys = append(keys, d.Key)
	}
	if strings.Join(keys, " ") != "job:month:2026-09 job:recurring:"+courseID+":2026-09-23" || len(out.Generated) != 1 {
		t.Fatalf("işler ve hatırlatmalar: %v %+v", keys, out.Generated)
	}
	// İkinci çağrı: iş de hatırlatma da tekrar etmez.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/v1/dev/notifications/run", strings.NewReader(`{"now":"2026-09-29T09:05:00+03:00"}`))
	h.ServeHTTP(rec, req.WithContext(httpx.WithPrincipal(req.Context(), httpx.Principal{UserID: u.ID})))
	if !strings.Contains(rec.Body.String(), `"generated":[]`) || !strings.Contains(rec.Body.String(), `"jobs":[]`) {
		t.Fatalf("ikinci çağrı boş dönmeli: %s", rec.Body)
	}
}
