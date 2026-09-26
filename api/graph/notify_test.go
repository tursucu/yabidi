package graph

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/tursucu/yabidi/api/internal/store"
)

const registerMutation = `mutation($in: DeviceInput!) { registerDevice(input: $in) }`

func device(token string) map[string]any {
	return map[string]any{"token": token, "platform": "ios", "environment": "sandbox", "locale": "tr-TR"}
}

func errorCode(res gqlResp) any {
	if len(res.Errors) == 0 {
		return nil
	}
	return res.Errors[0].Extensions["code"]
}

func TestPhoneVerificationRequired(t *testing.T) {
	h, st, _, _ := setup(t, false)
	ctx := context.Background()
	u, _ := st.UpsertUser(ctx, store.ProviderEmail, "yeni@ornek.com", store.Profile{Email: "yeni@ornek.com", EmailVerified: true}, now)

	for _, q := range []string{financeQuery, syncMutation} {
		vars := map[string]any{"c": map[string]any{"profile": map[string]any{"onboarded": true}}}
		res := query(t, h, u.ID, q, vars)
		if errorCode(res) != "PHONE_VERIFICATION_REQUIRED" {
			t.Fatalf("telefonsuz kullanıcı: %+v", res)
		}
	}
	// Serbest kalanlar: me, registerDevice, unregisterDevice, deleteMyAccount.
	res := query(t, h, u.ID, `{ me { provider email emailVerified phone phoneVerified } }`, nil)
	me := res.Data["me"].(map[string]any)
	if len(res.Errors) > 0 || me["provider"] != "EMAIL" || me["email"] != "yeni@ornek.com" || me["emailVerified"] != true ||
		me["phone"] != nil || me["phoneVerified"] != false {
		t.Fatalf("me: %+v", res)
	}
	if res := query(t, h, u.ID, registerMutation, map[string]any{"in": device(strings.Repeat("ab", 32))}); res.Data["registerDevice"] != true {
		t.Fatalf("registerDevice telefonsuz çalışmalı: %+v", res)
	}
	if res := query(t, h, u.ID, `mutation { unregisterDevice(token: "`+strings.Repeat("ab", 32)+`") }`, nil); res.Data["unregisterDevice"] != true {
		t.Fatalf("unregisterDevice: %+v", res)
	}

	// Doğrulayınca açılır; eşitlemeden önce hiçbir şey yazılmamıştır.
	verifyPhone(t, st, u.ID, "+905551112233")
	fin := finance(t, h, u.ID)
	if fin["profile"].(map[string]any)["onboarded"] != false {
		t.Fatal("reddedilen eşitleme yazılmamalı")
	}
	res = query(t, h, u.ID, `{ me { phone phoneVerified } }`, nil)
	if me := res.Data["me"].(map[string]any); me["phone"] != "+905551112233" || me["phoneVerified"] != true {
		t.Fatalf("me doğrulanmış: %+v", me)
	}
	if res := query(t, h, u.ID, `mutation { deleteMyAccount }`, nil); res.Data["deleteMyAccount"] != true {
		t.Fatalf("deleteMyAccount: %+v", res)
	}

	// Dev token kullanıcısı doğrulanmış sayılır.
	dev, _ := st.UpsertUser(ctx, store.ProviderDev, "dev-user", store.Profile{}, now)
	finance(t, h, dev.ID)
	res = query(t, h, dev.ID, `{ me { provider phone phoneVerified emailVerified } }`, nil)
	if me := res.Data["me"].(map[string]any); me["provider"] != "DEV" || me["phoneVerified"] != true || me["phone"] != nil || me["emailVerified"] != false {
		t.Fatalf("dev me: %+v", me)
	}
	// Silinmiş kullanıcının token'ı: oturum gerekli.
	gone := store.NewID()
	if res := query(t, h, gone, financeQuery, nil); errorCode(res) != "UNAUTHENTICATED" {
		t.Fatalf("olmayan kullanıcı: %+v", res)
	}
}

func TestRegisterDevice(t *testing.T) {
	h, st, a, _ := setup(t, false)
	ctx := context.Background()
	b, _ := st.UpsertUser(ctx, store.ProviderGoogle, "b", store.Profile{}, now)
	token := strings.Repeat("0f", 32)
	if res := query(t, h, a.ID, registerMutation, map[string]any{"in": device(token)}); res.Data["registerDevice"] != true {
		t.Fatalf("kayıt: %+v", res)
	}
	android := map[string]any{"token": "fcm:" + strings.Repeat("x", 40), "platform": "android", "environment": "production", "locale": "en_US"}
	if res := query(t, h, a.ID, registerMutation, map[string]any{"in": android}); res.Data["registerDevice"] != true {
		t.Fatalf("android: %+v", res)
	}
	list, _ := st.ListDevices(ctx, a.ID)
	if len(list) != 2 || list[0].Token != token || list[0].Platform != "ios" || list[0].Environment != "sandbox" ||
		list[1].Platform != "android" || list[1].Environment != "production" || list[1].Locale != "en_US" {
		t.Fatalf("cihazlar: %+v", list)
	}
	// Aynı token B'ye geçer, A'dan silinir.
	query(t, h, b.ID, registerMutation, map[string]any{"in": device(token)})
	if la, _ := st.ListDevices(ctx, a.ID); len(la) != 1 || la[0].Platform != "android" {
		t.Fatalf("A'dan silinmeli: %+v", la)
	}
	if res := query(t, h, a.ID, `mutation($t: String!) { unregisterDevice(token: $t) }`, map[string]any{"t": token}); res.Data["unregisterDevice"] != false {
		t.Fatalf("A, B'nin cihazını silememeli: %+v", res)
	}
	if res := query(t, h, b.ID, `mutation($t: String!) { unregisterDevice(token: $t) }`, map[string]any{"t": token}); res.Data["unregisterDevice"] != true {
		t.Fatalf("B silebilmeli: %+v", res)
	}
	if res := query(t, h, b.ID, `mutation($t: String!) { unregisterDevice(token: $t) }`, map[string]any{"t": ""}); res.Data["unregisterDevice"] != false {
		t.Fatalf("boş token: %+v", res)
	}

	bad := []struct {
		in    map[string]any
		field string
	}{
		{device("xyz"), "input.token"},
		{device(strings.Repeat("g", 64)), "input.token"},
		{device(strings.Repeat("a", 30)), "input.token"},
		{map[string]any{"token": "kısa", "platform": "android", "environment": "production", "locale": "tr-TR"}, "input.token"},
		{map[string]any{"token": token, "platform": "ios", "environment": "sandbox", "locale": "Türkçe"}, "input.locale"},
		{map[string]any{"token": token, "platform": "ios", "environment": "sandbox", "locale": ""}, "input.locale"},
	}
	for _, c := range bad {
		res := query(t, h, a.ID, registerMutation, map[string]any{"in": c.in})
		if errorCode(res) != "INVALID_INPUT" || res.Errors[0].Extensions["field"] != c.field {
			t.Errorf("%v: %+v", c.in, res.Errors)
		}
	}
	if res := query(t, h, a.ID, registerMutation, map[string]any{"in": map[string]any{"token": token, "platform": "web", "environment": "sandbox", "locale": "tr"}}); len(res.Errors) == 0 {
		t.Fatal("bilinmeyen platform reddedilmeli")
	}
	if res := query(t, h, store.ID{}, registerMutation, map[string]any{"in": device(token)}); errorCode(res) != "UNAUTHENTICATED" {
		t.Fatalf("oturumsuz: %+v", res)
	}
}

const prefsQuery = `{ finance { profile { notifyPayments paymentReminderDays notifyBudget notifyWeekly timeZone onboarded } } }`

func prefs(t *testing.T, res gqlResp) map[string]any {
	t.Helper()
	if len(res.Errors) > 0 {
		t.Fatalf("finance: %+v", res.Errors)
	}
	return res.Data["finance"].(map[string]any)["profile"].(map[string]any)
}

func TestNotificationPreferences(t *testing.T) {
	h, _, u, _ := setup(t, false)
	defaults := map[string]any{"notifyPayments": true, "paymentReminderDays": float64(3), "notifyBudget": true,
		"notifyWeekly": false, "timeZone": "Europe/Istanbul", "onboarded": false}
	if got := prefs(t, query(t, h, u.ID, prefsQuery, nil)); !reflect.DeepEqual(got, defaults) {
		t.Fatalf("varsayılanlar:\n%v\n%v", got, defaults)
	}
	mustSync(t, h, u.ID, map[string]any{"profile": map[string]any{
		"notifyPayments": false, "paymentReminderDays": 0, "notifyWeekly": true, "timeZone": "America/New_York",
	}})
	mustSync(t, h, u.ID, map[string]any{"profile": map[string]any{"paymentReminderDays": 7, "onboarded": true}})
	want := map[string]any{"notifyPayments": false, "paymentReminderDays": float64(7), "notifyBudget": true,
		"notifyWeekly": true, "timeZone": "America/New_York", "onboarded": true}
	if got := prefs(t, query(t, h, u.ID, prefsQuery, nil)); !reflect.DeepEqual(got, want) {
		t.Fatalf("yalnızca gönderilenler yazılmalı:\n%v\n%v", got, want)
	}

	bad := []struct {
		field string
		value any
		msg   string
	}{
		{"paymentReminderDays", 8, "profile.paymentReminderDays: 0 ile 7 arasında olmalı"},
		{"paymentReminderDays", -1, "profile.paymentReminderDays: 0 ile 7 arasında olmalı"},
		{"timeZone", "Mars/Olympus", "profile.timeZone: IANA saat dilimi olmalı (ör. Europe/Istanbul)"},
		{"timeZone", "Local", "profile.timeZone: IANA saat dilimi olmalı (ör. Europe/Istanbul)"},
		{"timeZone", "", "profile.timeZone: IANA saat dilimi olmalı (ör. Europe/Istanbul)"},
		{"timeZone", "../../etc/passwd", "profile.timeZone: IANA saat dilimi olmalı (ör. Europe/Istanbul)"},
	}
	for _, c := range bad {
		res := sync(t, h, u.ID, map[string]any{"profile": map[string]any{c.field: c.value, "notifyBudget": false}})
		if errorCode(res) != "INVALID_INPUT" || res.Errors[0].Message != c.msg {
			t.Errorf("%s=%v: %+v", c.field, c.value, res.Errors)
		}
	}
	if got := prefs(t, query(t, h, u.ID, prefsQuery, nil)); !reflect.DeepEqual(got, want) {
		t.Fatalf("reddedilen parti yazılmamalı: %v", got)
	}
	// Eski istemci yeni alanları istemez; mevcut alanlar aynen döner (geriye uyum).
	fin := finance(t, h, u.ID)
	if p := fin["profile"].(map[string]any); p["userName"] != "Ayşe" || p["debtStrategy"] != "avalanche" {
		t.Fatalf("eski alanlar: %v", p)
	}
}
