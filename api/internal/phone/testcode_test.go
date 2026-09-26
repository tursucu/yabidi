package phone

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

// Test sunucusu (APP_ENV=staging + OTP_TEST_CODE): SMS gitmez, sağlayıcı
// gerekmez, sabit kod geçer; tekillik ve diğer kurallar sürer.
func TestStartTestMode(t *testing.T) {
	const code = "246810"
	e := newEnv(t)
	var logs bytes.Buffer
	e.svc.Logger = slog.New(slog.NewTextHandler(&logs, nil))
	e.svc.Codes.TestCode = code
	e.svc.SMS = nil // test sunucusunda SMS sağlayıcısı yok

	if rec := e.do(e.h.Start, e.a.ID, `{"phone":"+905321234567"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	out := logs.String()
	if !strings.Contains(out, "test modu: kod gönderilmedi") || !strings.Contains(out, "+90********67") ||
		strings.Contains(out, code) || strings.Contains(out, "+905321234567") {
		t.Fatalf("günlük: %s", out)
	}
	if rec := e.do(e.h.Verify, e.a.ID, `{"phone":"+905321234567","code":"135791"}`); errCode(rec) != "code_invalid" {
		t.Fatalf("yanlış kod: %d %s", rec.Code, rec.Body)
	}
	if rec := e.do(e.h.Verify, e.a.ID, `{"phone":"+905321234567","code":"`+code+`"}`); rec.Code != http.StatusOK {
		t.Fatalf("sabit kod: %d %s", rec.Code, rec.Body)
	}

	// Tekillik sürer: B aynı numarayı sabit kodla da alamaz.
	if rec := e.do(e.h.Start, e.b.ID, `{"phone":"+905321234567"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("B start: %d %s", rec.Code, rec.Body)
	}
	if rec := e.do(e.h.Verify, e.b.ID, `{"phone":"+905321234567","code":"`+code+`"}`); rec.Code != http.StatusConflict || errCode(rec) != "phone_in_use" {
		t.Fatalf("başka hesaptaki numara 409 olmalı: %d %s", rec.Code, rec.Body)
	}

	// Sağlayıcı bağlı olsa da SMS gitmez; bekleme süresi sürer.
	e.svc.SMS = e.sms
	if rec := e.do(e.h.Start, e.b.ID, `{"phone":"+905559876543"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	if len(e.sms.last) != 0 {
		t.Fatalf("test kipinde SMS gitmemeli: %v", e.sms.last)
	}
	if rec := e.do(e.h.Start, e.b.ID, `{"phone":"+905559876543"}`); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("bekleme süresi: %d %s", rec.Code, rec.Body)
	}
	// Kod isteyen kullanıcıya bağlıdır.
	if rec := e.do(e.h.Verify, e.a.ID, `{"phone":"+905559876543","code":"`+code+`"}`); errCode(rec) != "code_invalid" {
		t.Fatalf("başkasının isteği: %d %s", rec.Code, rec.Body)
	}

	// Test kipi kapalıyken sağlayıcısız uç eskisi gibi 503'tür.
	e.svc.Codes.TestCode, e.svc.SMS = "", nil
	if rec := e.do(e.h.Start, e.a.ID, `{"phone":"+905551112233"}`); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("sağlayıcı yok: %d %s", rec.Code, rec.Body)
	}
}
