package config

import (
	"errors"
	"testing"
	"time"
)

// A keychain that never answers costs a command KeyringTimeout, never the command.
func TestBoundedKeychainCall(t *testing.T) {
	was := KeyringTimeout
	t.Cleanup(func() { KeyringTimeout = was })
	KeyringTimeout = 20 * time.Millisecond
	block := make(chan struct{})
	defer close(block)
	if _, err := bounded(func() (string, error) { <-block; return "", nil }); !errors.Is(err, ErrKeyringSlow) {
		t.Fatalf("a keychain that never answers: %v", err)
	}
	if v, err := bounded(func() (string, error) { return "tok", nil }); v != "tok" || err != nil {
		t.Fatalf("a keychain that answers: %q %v", v, err)
	}
}
