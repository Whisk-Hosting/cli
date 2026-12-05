package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func renewed(stored Credential, held bool, token string, expires time.Time) (Credential, bool) {
	if !held || token == "" || stored.Token != token || !expires.After(stored.ExpiresAt) {
		return stored, false
	}
	stored.ExpiresAt = expires
	return stored, true
}

type updater interface {
	update(profile string, change func(Credential, bool) (Credential, bool)) error
}

func Renew(s Store, profile, token string, expires time.Time) (bool, error) {
	kept := false
	change := func(c Credential, held bool) (Credential, bool) {
		next, ok := renewed(c, held, token, expires)
		kept = ok
		return next, ok
	}
	if u, ok := s.(updater); ok {
		return kept, u.update(profile, change)
	}
	c, held, err := s.Get(profile)
	if err != nil {
		return false, err
	}
	next, ok := change(c, held)
	if !ok {
		return false, nil
	}
	return true, s.Set(profile, next)
}

func (s *MemoryStore) update(profile string, change func(Credential, bool) (Credential, bool)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, held := s.m[profile]
	if next, ok := change(c, held); ok {
		s.m[profile] = next
	}
	return nil
}

func (f fileStore) update(profile string, change func(Credential, bool) (Credential, bool)) error {
	return f.locked(func() error {
		cf, err := f.read()
		if err != nil {
			return err
		}
		c, held := cf.Profiles[profile]
		next, ok := change(c, held)
		if !ok {
			return nil
		}
		cf.Profiles[profile] = next
		return f.write(cf)
	})
}

var (
	lockWait  = 5 * time.Second
	lockStale = 30 * time.Second
)

func (f fileStore) locked(change func() error) error {
	lock := f.path + ".lock"
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return err
	}
	deadline := time.Now().Add(lockWait)
	for {
		h, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			h.Close()
			defer os.Remove(lock)
			return change()
		}
		if !errors.Is(err, os.ErrExist) {
			return err
		}
		if st, serr := os.Stat(lock); serr == nil && time.Since(st.ModTime()) > lockStale {
			_ = os.Remove(lock)
			continue
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%s is held by another whisk; if none is running, delete it", lock)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
