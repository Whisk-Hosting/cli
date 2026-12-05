package whisk

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/whisk-run/cli/internal/api"
	"github.com/whisk-run/cli/internal/output"
)

const engineDownload = 10 * time.Minute

func engineName(goos string) string { return engineFile("engine", goos) }

func engineFile(name, goos string) string {
	if goos == "windows" {
		return name + ".exe"
	}
	return name
}

func keptEngine(path string) string {
	recorded, err := os.ReadFile(path + ".sha256")
	if err != nil {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	if got := hex.EncodeToString(h.Sum(nil)); got == strings.TrimSpace(string(recorded)) {
		return got
	}
	return ""
}

type devEngineKind struct {
	route, dir, file, what, needs string
}

var (
	commerceKind = devEngineKind{route: "commerce-engine", dir: "engine", file: "engine", what: "commerce engine", needs: "A shop runs on Whisk's commerce engine"}
	contentKind  = devEngineKind{route: "content-engine", dir: "content-engine", file: "content", what: "content engine", needs: "A site's editor runs on Whisk's content engine"}
)

func (s *session) devEngine() (string, error) { return s.devEngineOf(commerceKind) }

func (s *session) devContentEngine() (string, error) { return s.devEngineOf(contentKind) }

func (s *session) devEngineOf(k devEngineKind) (string, error) {
	dir := filepath.Join(s.cfgDir, k.dir)
	path := filepath.Join(dir, engineFile(k.file, runtime.GOOS))
	have := keptEngine(path)
	client, _, err := s.client()
	if err != nil {
		if have != "" {
			return path, nil
		}
		return "", output.New("AUTH_REQUIRED", k.needs+", which whisk dev downloads for people signed in to Whisk.",
			"Run whisk login (or set WHISK_TOKEN), then run whisk dev again.", nil)
	}
	ctx, cancel := context.WithTimeout(s.ctx, engineDownload)
	defer cancel()
	got, err := client.DownloadEngineAt(ctx, k.route, runtime.GOOS, runtime.GOARCH, have)
	if err != nil {
		var down *api.Unavailable
		if have != "" && errors.As(err, &down) {
			s.printer.Progress("the platform could not be reached; running the %s kept from before", k.what)
			return path, nil
		}
		return "", wrap(err)
	}
	if got.Current {
		return path, nil
	}
	defer got.Body.Close()
	s.printer.Progress("downloading Whisk's %s for %s/%s", k.what, runtime.GOOS, runtime.GOARCH)
	if err := keepEngine(dir, path, got, k.what); err != nil {
		return "", err
	}
	return path, nil
}

func keepEngine(dir, path string, got api.Engine, what string) error {
	failed := func(why string) error {
		return output.New("PLATFORM_UNAVAILABLE", "Whisk's "+what+" could not be downloaded: "+why, "Run whisk dev again; if it fails the same way, report it with whisk feedback --kind bug.", nil)
	}
	if got.Digest == "" {
		return failed("the platform named no digest for it.")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return failed(err.Error())
	}
	tmp, err := os.CreateTemp(dir, ".engine-")
	if err != nil {
		return failed(err.Error())
	}
	defer os.Remove(tmp.Name())
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(tmp, h), got.Body)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return failed(err.Error())
	}
	if hex.EncodeToString(h.Sum(nil)) != got.Digest {
		return failed("what arrived is not what the platform named.")
	}
	if err := os.Chmod(tmp.Name(), 0o755); err != nil {
		return failed(err.Error())
	}
	_ = os.Remove(path)
	if err := os.Rename(tmp.Name(), path); err != nil {
		return failed(err.Error())
	}
	if err := os.WriteFile(path+".sha256", []byte(got.Digest+"\n"), 0o600); err != nil {
		return failed(err.Error())
	}
	return nil
}
