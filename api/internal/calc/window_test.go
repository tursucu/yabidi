package calc

import "testing"

// TestSpecSnapshotWindows spec/fixtures/snapshot.json: son 30 gün (en çok
// harcanan 8 yer dahil), bu hafta ve geçen hafta (Pazartesi başlangıçlı).
func TestSpecSnapshotWindows(t *testing.T) {
	type window struct {
		From, To, Total string
		SpendByCategory []struct{ CategoryKey, Amount string } `json:"spendByCategory"`
		TopMerchants    []struct {
			Name, Amount string
			Count        int
		} `json:"topMerchants"`
	}
	var fx struct {
		Last30Days window `json:"last30Days"`
		Weeks      struct {
			Current, Previous window
		} `json:"weeks"`
	}
	readJSON(t, specPath("fixtures/snapshot.json"), &fx)
	_, st := loadMock(t)
	clk := refClock()
	today := clk.Today()
	week := clk.WeekStart(today)
	check := func(name string, w SpendWindow, want window) {
		t.Helper()
		if w.From != want.From || w.To != want.To || string(w.Total) != want.Total || len(w.ByCategory) != len(want.SpendByCategory) ||
			len(w.TopMerchants) != len(want.TopMerchants) {
			t.Fatalf("%s: %+v, beklenen %+v", name, w, want)
		}
		for i, c := range want.SpendByCategory {
			if w.ByCategory[i].Category != c.CategoryKey || string(w.ByCategory[i].Amount) != c.Amount {
				t.Errorf("%s kategori %d: %+v, beklenen %+v", name, i, w.ByCategory[i], c)
			}
		}
		for i, m := range want.TopMerchants {
			g := w.TopMerchants[i]
			if g.Name != m.Name || string(g.Amount) != m.Amount || g.Count != m.Count {
				t.Errorf("%s yer %d: %+v, beklenen %+v", name, i, g, m)
			}
		}
	}
	check("son 30 gün", SpendWindowOf(st.Transactions, clk.AddDays(-29, today), today, 8, clk, nil), fx.Last30Days)
	check("bu hafta", SpendWindowOf(st.Transactions, week, clk.AddDays(6, week), 0, clk, nil), fx.Weeks.Current)
	check("geçen hafta", SpendWindowOf(st.Transactions, clk.AddDays(-7, week), clk.AddDays(-1, week), 0, clk, nil), fx.Weeks.Previous)
	if got := CleanName("  Kira   <ödeme>  ", "x"); got != "Kira ödeme" {
		t.Errorf("CleanName %q", got)
	}
	// Sekme ve satır sonu kontrol karakteridir: Swift'teki gibi boşluğa değil hiçliğe dönüşür.
	if got := CleanName("Kira\tödeme\n", "x"); got != "Kiraödeme" {
		t.Errorf("CleanName kontrol %q", got)
	}
	if got := CleanName(" \n<>", "Hedef"); got != "Hedef" {
		t.Errorf("CleanName boş %q", got)
	}
}
