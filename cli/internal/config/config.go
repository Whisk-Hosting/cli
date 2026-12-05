package config

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/zalando/go-keyring"

	"github.com/whisk-run/contract/run"

	"github.com/whisk-run/cli/internal/safefile"
)

const DefaultAPI = "https://api.whisk.run"

type Config struct {
	API       string `json:"api"`
	Profile   string `json:"profile"`
	Telemetry bool   `json:"telemetry"`
	Dashboard string `json:"dashboard,omitempty"`
}

func Dir(getenv func(string) string) string {
	if x := getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "whisk")
	}
	if d, err := os.UserConfigDir(); err == nil && d != "" {
		return filepath.Join(d, "whisk")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "whisk")
}

func Load(dir string) (Config, error) {
	cfg := Config{API: DefaultAPI, Profile: "default"}
	src, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(src, &cfg); err != nil {
		return cfg, fmt.Errorf("%s: %v", filepath.Join(dir, "config.json"), err)
	}
	if cfg.API == "" {
		cfg.API = DefaultAPI
	}
	if cfg.Profile == "" {
		cfg.Profile = "default"
	}
	return cfg, nil
}

func Save(dir string, cfg Config) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	out, _ := json.MarshalIndent(cfg, "", "  ")
	return safefile.WriteFile(filepath.Join(dir, "config.json"), append(out, '\n'), 0o600)
}

type Credential struct {
	Token       string    `json:"token"`
	API         string    `json:"api"`
	Org         string    `json:"org,omitempty"`
	OrgID       string    `json:"org_id,omitempty"`
	User        string    `json:"user,omitempty"`
	Scopes      []string  `json:"scopes,omitempty"`
	ExpiresAt   time.Time `json:"expires_at,omitempty"`
	PrivateKey  string    `json:"private_key,omitempty"`
	PendingCode string    `json:"pending_code,omitempty"`
}

const RenewWithin = 7 * 24 * time.Hour

func RenewDue(c Credential, now time.Time) bool {
	if c.Token == "" || c.PrivateKey == "" || c.PendingCode != "" || c.ExpiresAt.IsZero() {
		return false
	}
	left := c.ExpiresAt.Sub(now)
	return left > 0 && left < RenewWithin
}

func PendingProfile(profile string) string { return profile + ":pending" }

type Store interface {
	Get(profile string) (Credential, bool, error)
	Set(profile string, c Credential) error
	Delete(profile string) error
	List() ([]string, error)
	Where() string
}

const keyringService = "whisk"

const keyringIndex = ":profiles"

var KeyringTimeout = 3 * time.Second

var ErrKeyringSlow = errors.New("the OS keychain did not answer in time")

func bounded[T any](call func() (T, error)) (T, error) {
	type answer struct {
		v   T
		err error
	}
	got := make(chan answer, 1)
	run.Spawn(context.Background(), "keychain", func(context.Context) error {
		v, err := call()
		got <- answer{v, err}
		return nil
	})
	select {
	case a := <-got:
		return a.v, a.err
	case <-time.After(KeyringTimeout):
		var zero T
		return zero, ErrKeyringSlow
	}
}

func keyringGet(service, user string) (string, error) {
	return bounded(func() (string, error) { return keyring.Get(service, user) })
}

func keyringSet(service, user, value string) error {
	_, err := bounded(func() (struct{}, error) { return struct{}{}, keyring.Set(service, user, value) })
	return err
}

func keyringDelete(service, user string) error {
	_, err := bounded(func() (struct{}, error) { return struct{}{}, keyring.Delete(service, user) })
	return err
}

func OpenStore(dir string) Store {
	if _, err := keyringGet(keyringService, "whisk-probe"); err == nil || errors.Is(err, keyring.ErrNotFound) {
		return keyringStore{}
	}
	return fileStore{path: filepath.Join(dir, "credentials.json")}
}

type keyringStore struct{}

func (keyringStore) Where() string { return "os keychain" }

func (k keyringStore) Get(profile string) (Credential, bool, error) {
	raw, err := keyringGet(keyringService, profile)
	if errors.Is(err, keyring.ErrNotFound) {
		return Credential{}, false, nil
	}
	if err != nil {
		return Credential{}, false, err
	}
	var c Credential
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return Credential{}, false, err
	}
	if names, err := k.List(); err == nil && !slices.Contains(names, profile) {
		_ = k.index(func(names []string) []string { return withProfile(names, profile) })
	}
	return c, true, nil
}

func (k keyringStore) Set(profile string, c Credential) error {
	raw, _ := json.Marshal(c)
	if err := keyringSet(keyringService, profile, string(raw)); err != nil {
		return err
	}
	return k.index(func(names []string) []string { return withProfile(names, profile) })
}

func (k keyringStore) Delete(profile string) error {
	err := keyringDelete(keyringService, profile)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return err
	}
	return k.index(func(names []string) []string { return withoutProfile(names, profile) })
}

func (keyringStore) List() ([]string, error) {
	raw, err := keyringGet(keyringService, keyringIndex)
	if errors.Is(err, keyring.ErrNotFound) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	if err := json.Unmarshal([]byte(raw), &names); err != nil {
		return nil, err
	}
	return withoutProfile(names, ""), nil
}

func (k keyringStore) index(change func([]string) []string) error {
	names, err := k.List()
	if err != nil {
		names = []string{}
	}
	raw, _ := json.Marshal(change(names))
	return keyringSet(keyringService, keyringIndex, string(raw))
}

func withProfile(names []string, profile string) []string {
	if strings.HasSuffix(profile, ":pending") {
		return withoutProfile(names, "")
	}
	return withoutProfile(append(slices.Clone(names), profile), "")
}

func withoutProfile(names []string, profile string) []string {
	out := []string{}
	for _, n := range names {
		if n != "" && n != profile && !strings.HasSuffix(n, ":pending") {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

type MemoryStore struct {
	mu sync.Mutex
	m  map[string]Credential
}

func NewMemoryStore(profile string, c Credential) *MemoryStore {
	return &MemoryStore{m: map[string]Credential{profile: c}}
}

func (s *MemoryStore) Where() string { return "memory" }

func (s *MemoryStore) Get(profile string) (Credential, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.m[profile]
	return c, ok, nil
}

func (s *MemoryStore) Set(profile string, c Credential) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[profile] = c
	return nil
}

func (s *MemoryStore) Delete(profile string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, profile)
	return nil
}

func (s *MemoryStore) List() ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return withoutProfile(slices.Collect(maps.Keys(s.m)), ""), nil
}

type fileStore struct{ path string }

type credentialsFile struct {
	Profiles map[string]Credential `json:"profiles"`
}

func (f fileStore) Where() string { return f.path }

func (f fileStore) read() (credentialsFile, error) {
	var cf credentialsFile
	src, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return credentialsFile{Profiles: map[string]Credential{}}, nil
	}
	if err != nil {
		return cf, err
	}
	if err := json.Unmarshal(src, &cf); err != nil {
		return cf, fmt.Errorf("%s: %v", f.path, err)
	}
	if cf.Profiles == nil {
		cf.Profiles = map[string]Credential{}
	}
	return cf, nil
}

func (f fileStore) write(cf credentialsFile) error {
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return err
	}
	out, _ := json.MarshalIndent(cf, "", "  ")
	return safefile.WriteFile(f.path, append(out, '\n'), 0o600)
}

func (f fileStore) Get(profile string) (Credential, bool, error) {
	cf, err := f.read()
	if err != nil {
		return Credential{}, false, err
	}
	c, ok := cf.Profiles[profile]
	return c, ok, nil
}

func (f fileStore) Set(profile string, c Credential) error {
	return f.locked(func() error {
		cf, err := f.read()
		if err != nil {
			return err
		}
		cf.Profiles[profile] = c
		return f.write(cf)
	})
}

func (f fileStore) List() ([]string, error) {
	cf, err := f.read()
	if err != nil {
		return nil, err
	}
	return withoutProfile(slices.Collect(maps.Keys(cf.Profiles)), ""), nil
}

func (f fileStore) Delete(profile string) error {
	return f.locked(func() error {
		cf, err := f.read()
		if err != nil {
			return err
		}
		delete(cf.Profiles, profile)
		return f.write(cf)
	})
}

type Binding struct {
	Org string `json:"org"`
	App string `json:"app"`
	API string `json:"api"`
}

const BindingPath = ".whisk/app.json"

func LoadBinding(dir string) (Binding, bool, error) {
	src, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(BindingPath)))
	if errors.Is(err, os.ErrNotExist) {
		return Binding{}, false, nil
	}
	if err != nil {
		return Binding{}, false, err
	}
	var b Binding
	if err := json.Unmarshal(src, &b); err != nil {
		return Binding{}, false, fmt.Errorf("%s: %v", BindingPath, err)
	}
	if b.Org == "" || b.App == "" {
		return Binding{}, false, fmt.Errorf("%s: org and app are required", BindingPath)
	}
	return b, true, nil
}

func SaveBinding(dir string, b Binding) error {
	out, _ := json.MarshalIndent(b, "", "  ")
	return safefile.Write(dir, BindingPath, append(out, '\n'), 0o644)
}

func ParseRef(ref string) (org, app string, err error) {
	org, app, ok := strings.Cut(ref, "/")
	if !ok || org == "" || app == "" || strings.Contains(app, "/") {
		return "", "", fmt.Errorf("%q is not <org>/<app>", ref)
	}
	return org, app, nil
}
