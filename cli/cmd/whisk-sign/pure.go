package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"runtime/debug"
	"slices"
)

type actions struct {
	keygen, pubkey, keygenMLDSA, pubkeyMLDSA func(string) error
	sign, signMLDSA, verifyMLDSA             func(string, string) error
	verify, sbom                             func(string, string, string) error
	provenance                               func(string, string, string, string) error
}

const usage = "usage: whisk-sign keygen <key file> | whisk-sign pubkey <key file> | whisk-sign sign <key file> <file to sign> | whisk-sign verify <public key> <file> <signature file> | whisk-sign sbom <dist dir> <version> <released> | whisk-sign provenance <key file> <dist dir> <version> <released> | whisk-sign keygen-mldsa <key file> | whisk-sign pubkey-mldsa <key file> | whisk-sign sign-mldsa <key file> <SHA256SUMS> | whisk-sign verify-mldsa <public key> <SHA256SUMS>"

func pick(args []string, a actions) (func() error, error) {
	switch {
	case len(args) == 2 && args[0] == "keygen":
		return func() error { return a.keygen(args[1]) }, nil
	case len(args) == 2 && args[0] == "pubkey":
		return func() error { return a.pubkey(args[1]) }, nil
	case len(args) == 4 && args[0] == "verify":
		return func() error { return a.verify(args[1], args[2], args[3]) }, nil
	case len(args) == 3 && args[0] == "sign":
		return func() error { return a.sign(args[1], args[2]) }, nil
	case len(args) == 4 && args[0] == "sbom":
		return func() error { return a.sbom(args[1], args[2], args[3]) }, nil
	case len(args) == 5 && args[0] == "provenance":
		return func() error { return a.provenance(args[1], args[2], args[3], args[4]) }, nil
	case len(args) == 2 && args[0] == "keygen-mldsa":
		return func() error { return a.keygenMLDSA(args[1]) }, nil
	case len(args) == 2 && args[0] == "pubkey-mldsa":
		return func() error { return a.pubkeyMLDSA(args[1]) }, nil
	case len(args) == 3 && args[0] == "sign-mldsa":
		return func() error { return a.signMLDSA(args[1], args[2]) }, nil
	case len(args) == 3 && args[0] == "verify-mldsa":
		return func() error { return a.verifyMLDSA(args[1], args[2]) }, nil
	}
	return nil, errors.New(usage)
}

func verified(ok bool) error {
	if !ok {
		return errors.New("no public key given")
	}
	return nil
}

func signed(data []byte, line string) []byte {
	return slices.Concat(data, []byte(line))
}

func found(dir string, paths []string, err error) ([]string, error) {
	if err != nil || len(paths) == 0 {
		return nil, fmt.Errorf("%s holds no whisk_* program", dir)
	}
	return paths, nil
}

func mapErr[T, U any](xs []T, f func(T) (U, error)) ([]U, error) {
	if len(xs) == 0 {
		return []U{}, nil
	}
	head, err := f(xs[0])
	if err != nil {
		return nil, err
	}
	rest, err := mapErr(xs[1:], f)
	if err != nil {
		return nil, err
	}
	return slices.Concat([]U{head}, rest), nil
}

type fileFact struct {
	name, sum, goVersion string
}

func fact(path string, data []byte, bi *debug.BuildInfo, biErr error) fileFact {
	sum := sha256.Sum256(data)
	return fileFact{name: filepath.Base(path), sum: hex.EncodeToString(sum[:]), goVersion: goVersionOf(bi, biErr)}
}

func goVersionOf(bi *debug.BuildInfo, err error) string {
	if err != nil || bi == nil {
		return ""
	}
	return bi.GoVersion
}

func digests(facts []fileFact) (map[string]string, string) {
	files := maps.Collect(func(yield func(string, string) bool) {
		for _, f := range facts {
			if !yield(f.name, f.sum) {
				return
			}
		}
	})
	return files, lastGoVersion(facts)
}

func lastGoVersion(facts []fileFact) string {
	for _, f := range slices.Backward(facts) {
		if f.goVersion != "" {
			return f.goVersion
		}
	}
	return ""
}

func publicKeyOf(b64 string) (ed25519.PublicKey, error) {
	pub, err := base64.StdEncoding.DecodeString(b64)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return nil, errors.New("a key signed elsewhere needs its public key in WHISK_RELEASE_PUBKEY")
	}
	return pub, nil
}
