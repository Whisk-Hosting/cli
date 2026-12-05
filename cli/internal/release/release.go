package release

import (
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

func AssetName(goos, goarch string) string {
	name := "whisk_" + goos + "_" + goarch
	if goos == "windows" {
		name += ".exe"
	}
	return name
}

func ParseSums(text string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		out[strings.TrimPrefix(fields[1], "*")] = strings.ToLower(fields[0])
	}
	return out
}

func Digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func Newer(current, served string) bool {
	served = strings.TrimSpace(served)
	return served != "" && served != strings.TrimSpace(current)
}

type Stamp struct {
	Version  string
	Released int64
}

func StampLine(st Stamp) string {
	return fmt.Sprintf("# whisk %s released %d", st.Version, st.Released)
}

func ParseStamp(sums string) (Stamp, bool) {
	for _, line := range strings.Split(sums, "\n") {
		f := strings.Fields(line)
		if len(f) != 5 || f[0] != "#" || f[1] != "whisk" || f[3] != "released" {
			continue
		}
		var t int64
		if _, err := fmt.Sscan(f[4], &t); err != nil || t <= 0 {
			continue
		}
		return Stamp{Version: f[2], Released: t}, true
	}
	return Stamp{}, false
}

type Refusal string

const (
	RefuseUnstamped Refusal = "unstamped"
	RefuseOlder     Refusal = "older"
)

func CheckStamp(released int64, signed bool, st Stamp, stamped, force bool) Refusal {
	switch {
	case signed && !stamped:
		return RefuseUnstamped
	case stamped && released > 0 && st.Released < released && !force:
		return RefuseOlder
	}
	return ""
}

type Keypair struct {
	Private string
	Public  string
}

func GenerateKey() (Keypair, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return Keypair{}, err
	}
	return Keypair{Private: base64.StdEncoding.EncodeToString(priv), Public: base64.StdEncoding.EncodeToString(pub)}, nil
}

func PublicKey(privateB64 string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(privateB64))
	if err != nil || len(raw) != ed25519.PrivateKeySize {
		return "", errors.New("the release key is not a base64 Ed25519 private key; run make release-key")
	}
	return base64.StdEncoding.EncodeToString(ed25519.PrivateKey(raw).Public().(ed25519.PublicKey)), nil
}

func Sign(privateB64 string, data []byte) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(privateB64))
	if err != nil || len(raw) != ed25519.PrivateKeySize {
		return "", errors.New("the release key is not a base64 Ed25519 private key; run make release-key")
	}
	return base64.StdEncoding.EncodeToString(ed25519.Sign(ed25519.PrivateKey(raw), data)), nil
}

var ErrBadSignature = errors.New("SHA256SUMS.sig does not match SHA256SUMS under the embedded release key")

func Verify(publicB64 string, data []byte, signatureB64 string) (verified bool, err error) {
	if strings.TrimSpace(publicB64) == "" {
		return false, nil
	}
	pub, err := base64.StdEncoding.DecodeString(strings.TrimSpace(publicB64))
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return false, fmt.Errorf("the embedded release public key is not a base64 Ed25519 key")
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(signatureB64))
	if err != nil || len(sig) != ed25519.SignatureSize {
		return false, ErrBadSignature
	}
	if !ed25519.Verify(ed25519.PublicKey(pub), data, sig) {
		return false, ErrBadSignature
	}
	return true, nil
}

const mldsaMark = "# whisk-mldsa65 "

var mldsaContext = &mldsa.Options{Context: "whisk release SHA256SUMS"}

func GenerateMLDSAKey() (Keypair, error) {
	k, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		return Keypair{}, err
	}
	return Keypair{Private: base64.StdEncoding.EncodeToString(k.Bytes()), Public: base64.StdEncoding.EncodeToString(k.PublicKey().Bytes())}, nil
}

func mldsaKey(privateB64 string) (*mldsa.PrivateKey, error) {
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(privateB64))
	if err == nil {
		var k *mldsa.PrivateKey
		if k, err = mldsa.NewPrivateKey(mldsa.MLDSA65(), seed); err == nil {
			return k, nil
		}
	}
	return nil, errors.New("the release key is not a base64 ML-DSA-65 seed; run whisk-sign keygen-mldsa")
}

func PublicKeyMLDSA(privateB64 string) (string, error) {
	k, err := mldsaKey(privateB64)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(k.PublicKey().Bytes()), nil
}

func SignMLDSA(privateB64 string, sums []byte) (string, error) {
	k, err := mldsaKey(privateB64)
	if err != nil {
		return "", err
	}
	sig, err := k.Sign(rand.Reader, sums, mldsaContext)
	if err != nil {
		return "", err
	}
	return mldsaMark + base64.StdEncoding.EncodeToString(sig) + "\n", nil
}

func VerifyMLDSA(publicB64 string, sums []byte) error {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(publicB64))
	if err != nil {
		return errors.New("the embedded ML-DSA release public key is not base64")
	}
	pub, err := mldsa.NewPublicKey(mldsa.MLDSA65(), raw)
	if err != nil {
		return errors.New("the embedded ML-DSA release public key is not an ML-DSA-65 key")
	}
	text := strings.TrimSuffix(string(sums), "\n")
	i := strings.LastIndex(text, "\n"+mldsaMark)
	if i < 0 {
		return ErrBadSignature
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(text[i+1+len(mldsaMark):]))
	if err != nil || mldsa.Verify(pub, []byte(text[:i+1]), sig, mldsaContext) != nil {
		return ErrBadSignature
	}
	return nil
}
