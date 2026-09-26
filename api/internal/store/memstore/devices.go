package memstore

import (
	"context"
	"slices"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

func (s *Store) RegisterDevice(_ context.Context, userID store.ID, d store.Device, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now = ms(now)
	// Token başka kullanıcıdaysa oradan silinir: son kaydeden sahibidir.
	for other, list := range s.devices {
		if other == userID {
			continue
		}
		kept := slices.DeleteFunc(slices.Clone(list), func(x store.Device) bool { return x.Token == d.Token })
		if len(kept) == 0 {
			delete(s.devices, other)
		} else if len(kept) != len(list) {
			s.devices[other] = kept
		}
	}
	list := slices.Clone(s.devices[userID])
	d.UserID, d.UpdatedAt = userID, now
	if i := slices.IndexFunc(list, func(x store.Device) bool { return x.Token == d.Token }); i >= 0 {
		d.CreatedAt = list[i].CreatedAt
		list[i] = d
	} else {
		d.CreatedAt = now
		list = append(list, d)
	}
	for len(list) > store.MaxDevicesPerUser {
		oldest := 0
		for i, x := range list {
			if x.UpdatedAt.Before(list[oldest].UpdatedAt) {
				oldest = i
			}
		}
		list = slices.Delete(list, oldest, oldest+1)
	}
	s.devices[userID] = list
	return nil
}

func (s *Store) UnregisterDevice(_ context.Context, userID store.ID, token string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.devices[userID]
	i := slices.IndexFunc(list, func(x store.Device) bool { return x.Token == token })
	if i < 0 {
		return false, nil
	}
	list = slices.Delete(slices.Clone(list), i, i+1)
	if len(list) == 0 {
		delete(s.devices, userID)
	} else {
		s.devices[userID] = list
	}
	return true, nil
}

func (s *Store) ListDevices(_ context.Context, userID store.ID) ([]store.Device, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]store.Device{}, s.devices[userID]...), nil
}
