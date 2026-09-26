package sender

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// TwilioURL Twilio REST API kökü.
const TwilioURL = "https://api.twilio.com"

// Twilio SMS'i Twilio Programmable Messaging ile gönderir: POST
// /2010-04-01/Accounts/{AccountSID}/Messages.json. Verify kullanılmaz; kodu
// sunucu üretir ve saklar (otp).
//
// Kimlik: API anahtarı (APIKeySID + APIKeySecret) tercih edilir, yoksa hesap
// SID'i + AuthToken. Gönderen: Messaging Service (MessagingServiceSID; "YABIDI"
// alfanümerik göndereni o tutar) tercih edilir, yoksa From ("YABIDI").
//
// Sırlar, kod ve tam numara hataya ve günlüğe yazılmaz. Twilio'nun hata metni
// de yazılmaz (numarayı içerebilir); yalnızca HTTP durumu ve Twilio hata kodu.
type Twilio struct {
	AccountSID          string
	APIKeySID           string
	APIKeySecret        string
	AuthToken           string
	MessagingServiceSID string
	From                string
	BaseURL             string       // boşsa TwilioURL (testler yerel sunucu verir)
	Client              *http.Client // boşsa 10 sn zaman aşımlı istemci
	Logger              *slog.Logger
}

// TwilioError Twilio'nun reddettiği istektir: HTTP durumu ve Twilio hata kodu
// (ör. 21211 geçersiz numara, 21408 bölge kapalı, 20003 kimlik doğrulanamadı).
type TwilioError struct {
	Status int
	Code   int
}

func (e *TwilioError) Error() string {
	return fmt.Sprintf("twilio: HTTP %d, hata kodu %d", e.Status, e.Code)
}

// SendSMS mesajı gönderir; to E.164 numaradır.
func (t *Twilio) SendSMS(ctx context.Context, to, text string) error {
	form := url.Values{"To": {to}, "Body": {text}}
	if t.MessagingServiceSID != "" {
		form.Set("MessagingServiceSid", t.MessagingServiceSID)
	} else {
		form.Set("From", t.From)
	}
	base := strings.TrimRight(t.BaseURL, "/")
	if base == "" {
		base = TwilioURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		base+"/2010-04-01/Accounts/"+url.PathEscape(t.AccountSID)+"/Messages.json", strings.NewReader(form.Encode()))
	if err != nil {
		return errors.New("twilio: istek kurulamadı")
	}
	user, pass := t.APIKeySID, t.APIKeySecret
	if user == "" {
		user, pass = t.AccountSID, t.AuthToken
	}
	req.SetBasicAuth(user, pass)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "yabidi-api")
	client := t.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		// url.Error adresi taşır; yalnızca alttaki neden (zaman aşımı, DNS…) yazılır.
		var uerr *url.Error
		if errors.As(err, &uerr) {
			err = uerr.Err
		}
		return fmt.Errorf("twilio: %w", err)
	}
	defer resp.Body.Close()
	var body struct {
		SID    string `json:"sid"`
		Status string `json:"status"`
		Code   int    `json:"code"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 16<<10)).Decode(&body)
	if resp.StatusCode/100 != 2 {
		return &TwilioError{Status: resp.StatusCode, Code: body.Code}
	}
	logger(t.Logger).Info("sms gönderildi", "sid", body.SID, "status", body.Status, "to", Mask(to))
	return nil
}
