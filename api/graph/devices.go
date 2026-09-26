package graph

import (
	"regexp"

	"github.com/tursucu/yabidi/api/graph/model"
	"github.com/tursucu/yabidi/api/internal/store"
)

var (
	// APNs cihaz token'ı: bugün 32 bayt (64 hex); Apple uzunluğun değişebileceğini söyler.
	apnsTokenRE = regexp.MustCompile(`^[0-9a-fA-F]{32,200}$`)
	fcmTokenRE  = regexp.MustCompile(`^[A-Za-z0-9_:.\-]{20,512}$`)
	localeRE    = regexp.MustCompile(`^[A-Za-z]{2,3}([_-][A-Za-z0-9]{2,8}){0,3}$`)
)

// maxTokenLen unregisterDevice'ta kabul edilen en uzun token.
const maxTokenLen = 512

// toDevice cihaz girdisini doğrular ve depo biçimine çevirir.
func toDevice(in model.DeviceInput) (store.Device, *fieldError) {
	c := &checker{}
	switch in.Platform {
	case model.DevicePlatformIos:
		if !apnsTokenRE.MatchString(in.Token) {
			c.fail("input.token", "APNs token'ı 32–200 karakterlik hex olmalı")
		}
	default:
		if !fcmTokenRE.MatchString(in.Token) {
			c.fail("input.token", "FCM token'ı geçersiz")
		}
	}
	if !localeRE.MatchString(in.Locale) {
		c.fail("input.locale", "dil etiketi olmalı (ör. tr-TR)")
	}
	return store.Device{
		Token: in.Token, Platform: string(in.Platform), Environment: string(in.Environment), Locale: in.Locale,
	}, c.err
}
