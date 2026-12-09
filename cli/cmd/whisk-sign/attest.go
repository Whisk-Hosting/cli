//purity:shell
package main

import (
	"debug/buildinfo"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"

	"github.com/whisk-run/cli/internal/attest"
)

func programs(dir string) ([]string, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "whisk_*"))
	return found(dir, paths, err)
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
	infos, err := mapErr(paths, readBuildInfo)
	if err != nil {
		return err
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
	paths, err := programs(dir)
	if err != nil {
		return err
	}
	facts, err := mapErr(slices.Concat(paths, []string{filepath.Join(dir, attest.SBOMName)}), readFact)
	if err != nil {
		return err
	}
	files, goVersion := digests(facts)
	st, err := attest.Statement(version, at, goVersion, files)
	if err != nil {
		return err
	}
	env, err := envelope(keyPath, st)
	if err != nil {
		return err
	}
	_, written := os.Stdout.Write(env)
	return written
}

func envelope(keyPath string, st []byte) ([]byte, error) {
	if program, ok := signedElsewhere(keyPath); ok {
		return envelopeElsewhere(program, st)
	}
	key, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, err
	}
	return attest.Envelope(st, string(key))
}

func readBuildInfo(p string) (*debug.BuildInfo, error) {
	bi, err := buildinfo.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p, err)
	}
	return bi, nil
}

func readFact(p string) (fileFact, error) {
	data, err := os.ReadFile(p)
	if err != nil {
		return fileFact{}, err
	}
	bi, biErr := buildinfo.ReadFile(p)
	return fact(p, data, bi, biErr), nil
}
