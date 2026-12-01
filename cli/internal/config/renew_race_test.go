package config

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// A renewal keeps its expiry only while the profile still holds the token it renewed: a login or
// logout another whisk ran during the renewal stands (TLA+ model CliRenew's counterexample).
func TestRenewed(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	old := Credential{Token: "whsk_a", PrivateKey: "k", ExpiresAt: now}
	later := now.Add(30 * 24 * time.Hour)
	for _, tc := range []struct {
		name   string
		stored Credential
		held   bool
		expiry time.Time
		want   bool
	}{
		{"still the token renewed", old, true, later, true},
		{"signed in again meanwhile", Credential{Token: "whsk_b", PrivateKey: "k2", ExpiresAt: later}, true, later.Add(time.Hour), false},
		{"signed out meanwhile", Credential{}, false, later, false},
		{"no later expiry", old, true, now, false},
	} {
		got, ok := renewed(tc.stored, tc.held, "whsk_a", tc.expiry)
		if ok != tc.want {
			t.Errorf("%s: renewed ok = %v, want %v", tc.name, ok, tc.want)
		}
		if ok && (got.Token != "whsk_a" || !got.ExpiresAt.Equal(tc.expiry)) {
			t.Errorf("%s: renewed = %+v", tc.name, got)
		}
		if !ok && (got.Token != tc.stored.Token || !got.ExpiresAt.Equal(tc.stored.ExpiresAt)) {
			t.Errorf("%s: an unchanged credential changed: %+v", tc.name, got)
		}
	}
}

func TestRenewDoesNotPutBackAReplacedLogin(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	for name, s := range map[string]Store{
		"file":   fileStore{path: filepath.Join(t.TempDir(), "credentials.json")},
		"memory": NewMemoryStore("other", Credential{}),
	} {
		if err := s.Set("default", Credential{Token: "whsk_a", ExpiresAt: now}); err != nil {
			t.Fatal(err)
		}
		// whisk login ran while the renewal was on its way.
		if err := s.Set("default", Credential{Token: "whsk_b", ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
		if kept, err := Renew(s, "default", "whsk_a", now.Add(30*24*time.Hour)); err != nil || kept {
			t.Errorf("%s: Renew = %v, %v; want false", name, kept, err)
		}
		if c, _, _ := s.Get("default"); c.Token != "whsk_b" {
			t.Errorf("%s: the new login was replaced by %q", name, c.Token)
		}
		if kept, err := Renew(s, "default", "whsk_b", now.Add(30*24*time.Hour)); err != nil || !kept {
			t.Errorf("%s: Renew of the held token = %v, %v; want true", name, kept, err)
		}
	}
}

// Many whisk processes changing different profiles of one credentials file at once lose none of
// them (TLA+ model CliCredFile's counterexample: each read the file before the other wrote it).
func TestFileStoreKeepsEveryProfileUnderConcurrentChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credentials.json")
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// A store of its own, as a separate process would have.
			if err := (fileStore{path: path}).Set(fmt.Sprintf("p%02d", i), Credential{Token: fmt.Sprintf("whsk_%d", i)}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	names, err := fileStore{path: path}.List()
	if err != nil || len(names) != 20 {
		t.Fatalf("List = %d profiles (%v), want 20: %v", len(names), err, names)
	}
}
