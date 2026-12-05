package config

import "sync"

// LazyStore opens the credential store the first time a command asks it for something. Opening
// one asks the OS keychain whether it answers, and a command given its token in WHISK_TOKEN never
// needs the store, so it never waits on a keychain: on 4 December a desktop keyring on the build
// server that never answered held every release's whisk before its first request.
func LazyStore(open func() Store) Store {
	return &lazyStore{open: sync.OnceValue(open)}
}

type lazyStore struct{ open func() Store }

func (l *lazyStore) Get(profile string) (Credential, bool, error) { return l.open().Get(profile) }
func (l *lazyStore) Set(profile string, c Credential) error       { return l.open().Set(profile, c) }
func (l *lazyStore) Delete(profile string) error                  { return l.open().Delete(profile) }
func (l *lazyStore) List() ([]string, error)                      { return l.open().List() }
func (l *lazyStore) Where() string                                { return l.open().Where() }
