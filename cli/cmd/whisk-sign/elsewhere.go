//purity:shell

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/whisk-run/cli/internal/attest"
	"github.com/whisk-run/cli/internal/release"
	crun "github.com/whisk-run/contract/run"
)

const elsewhere = "exec:"

const signTimeout = 2 * time.Minute

func signedElsewhere(keyArg string) (string, bool) {
	return strings.CutPrefix(keyArg, elsewhere)
}

func signWith(program, kind string, data []byte) ([]byte, error) {
	cmd := crun.Command(context.Background(), signTimeout, program, kind)
	cmd.Stdin = bytes.NewReader(data)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", program, kind, err)
	}
	return base64.StdEncoding.DecodeString(strings.TrimSpace(string(out)))
}

func signElsewhere(program, file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	sig, err := signWith(program, "ed25519", data)
	if err != nil {
		return err
	}
	fmt.Println(base64.StdEncoding.EncodeToString(sig))
	return nil
}

func signMLDSAElsewhere(program, file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	sig, err := signWith(program, "mldsa", data)
	if err != nil {
		return err
	}
	return os.WriteFile(file, signed(data, release.MLDSASignatureLine(sig)), 0o644)
}

func envelopeElsewhere(program string, statement []byte) ([]byte, error) {
	pub, err := publicKeyOf(os.Getenv("WHISK_RELEASE_PUBKEY"))
	if err != nil {
		return nil, err
	}
	return attest.EnvelopeSignedBy(statement, pub, func(b []byte) ([]byte, error) { return signWith(program, "ed25519", b) })
}
