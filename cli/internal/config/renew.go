package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Renewing a login is a compare-and-set (CLI.md §2): a command reads the profile's credential,
// renews it on the platform, and keeps the later expiry only when the profile still holds the
// token it renewed. Another whisk may have signed in again or out meanwhile, and a renewal never
// puts back a token that replaced or forgotten.

// renewed is the credential to store after renewing token to expires (pure): the stored one with
// the later expiry, when the profile still holds that token. ok is false when nothing changes.
func renewed(stored Credential, held bool, token string, expires time.Time) (Credential, bool) {
	if !held || token == "" || stored.Token != token || !expires.After(stored.ExpiresAt) {
		return stored, false
	}
	stored.ExpiresAt = expires
	return stored, true
}

// updater is a store that changes one profile's credential atomically.
type updater interface {
	update(profile string, change func(Credential, bool) (Credential, bool)) error
}

// Renew keeps a renewed expiry for profile when it still holds token, and reports whether it did.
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
	// The OS keychain has no transaction: read and write back at once, so the window is a
	// keychain round trip rather than the renewal's request.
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

// lockWait is how long a change to the credentials file waits for another whisk's change, and
// lockStale how old a lock file is when the whisk that made it was stopped before letting go.
var (
	lockWait  = 5 * time.Second
	lockStale = 30 * time.Second
)

// locked runs a read-change-write of the credentials file holding credentials.json.lock, so two
// whisk processes changing different profiles never write back the file without the other's
// change. A change takes milliseconds; a lock older than lockStale was left by a stopped whisk.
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
