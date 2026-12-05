package main

import (
	"crypto/sha256"
	"debug/buildinfo"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"

	"github.com/whisk-run/cli/internal/attest"
)

func programs(dir string) ([]string, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "whisk_*"))
	if err != nil || len(paths) == 0 {
		return nil, fmt.Errorf("%s holds no whisk_* program", dir)
	}
	return paths, nil
}

func sbom(dir, version, released string) error {
	at, err := strconv.ParseInt(released, 10, 64)
	if err != nil {
		return fmt.Errorf("released %q is not a unix time", released)
	}
	paths, err := programs(dir)
	if err != nil {
		return err
	}
	infos := make([]*debug.BuildInfo, 0, len(paths))
	for _, p := range paths {
		bi, err := buildinfo.ReadFile(p)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		infos = append(infos, bi)
	}
	doc, err := attest.SBOM(version, at, infos)
	if err != nil {
		return err
	}
	fmt.Println(string(doc))
	return nil
}

func provenance(keyPath, dir, version, released string) error {
	at, err := strconv.ParseInt(released, 10, 64)
	if err != nil {
		return fmt.Errorf("released %q is not a unix time", released)
	}
	key, err := os.ReadFile(keyPath)
	if err != nil {
		return err
	}
	paths, err := programs(dir)
	if err != nil {
		return err
	}
	paths = append(paths, filepath.Join(dir, attest.SBOMName))
	files := map[string]string{}
	goVersion := ""
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		files[filepath.Base(p)] = hex.EncodeToString(sum[:])
		if bi, err := buildinfo.ReadFile(p); err == nil {
			goVersion = bi.GoVersion
		}
	}
	st, err := attest.Statement(version, at, goVersion, files)
	if err != nil {
		return err
	}
	env, err := attest.Envelope(st, string(key))
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(env)
	return err
}
