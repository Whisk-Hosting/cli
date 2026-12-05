package tokensig

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const Header = "Whisk-Signature"

const MaxSkew = 300 * time.Second

const version = "whisk-signature-v1"

var (
	ErrMissing   = errors.New("no Whisk-Signature header")
	ErrMalformed = errors.New("the Whisk-Signature header is not t=<unix seconds>, sig=<base64>")
	ErrStale     = errors.New("the signed time is more than five minutes from the server's clock")
	ErrBad       = errors.New("the signature does not match this request and the token's key")
)

func Canonical(method, requestURI string, t int64, body []byte, token string) []byte {
	return CanonicalSum(method, requestURI, t, BodySum(body), token)
}

func CanonicalSum(method, requestURI string, t int64, bodySum, token string) []byte {
	tokenSum := sha256.Sum256([]byte(token))
	return []byte(strings.Join([]string{
		version,
		strings.ToUpper(method),
		requestURI,
		strconv.FormatInt(t, 10),
		strings.ToLower(bodySum),
		hex.EncodeToString(tokenSum[:]),
	}, "\n"))
}

func BodySum(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

func Sign(key ed25519.PrivateKey, method, requestURI string, now time.Time, body []byte, token string) string {
	t := now.Unix()
	sig := ed25519.Sign(key, Canonical(method, requestURI, t, body, token))
	return fmt.Sprintf("t=%d, sig=%s", t, base64.StdEncoding.EncodeToString(sig))
}

func Parse(header string) (int64, []byte, error) {
	header = strings.TrimSpace(header)
	if header == "" {
		return 0, nil, ErrMissing
	}
	var t int64
	var sig []byte
	var haveT, haveSig bool
	for _, part := range strings.Split(header, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			return 0, nil, ErrMalformed
		}
		switch k {
		case "t":
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return 0, nil, ErrMalformed
			}
			t, haveT = n, true
		case "sig":
			b, err := base64.StdEncoding.DecodeString(v)
			if err != nil || len(b) != ed25519.SignatureSize {
				return 0, nil, ErrMalformed
			}
			sig, haveSig = b, true
		}
	}
	if !haveT || !haveSig {
		return 0, nil, ErrMalformed
	}
	return t, sig, nil
}

func Verify(pub ed25519.PublicKey, header, method, requestURI string, body []byte, token string, now time.Time) error {
	return VerifySum(pub, header, method, requestURI, BodySum(body), token, now)
}

func VerifySum(pub ed25519.PublicKey, header, method, requestURI, bodySum, token string, now time.Time) error {
	t, sig, err := Parse(header)
	if err != nil {
		return err
	}
	skew := now.Sub(time.Unix(t, 0))
	if skew > MaxSkew || skew < -MaxSkew {
		return ErrStale
	}
	if len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, CanonicalSum(method, requestURI, t, bodySum, token), sig) {
		return ErrBad
	}
	return nil
}

func NewKey() (publicKey, privateKey string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	return EncodePublic(pub), base64.StdEncoding.EncodeToString(priv.Seed()), nil
}

func EncodePublic(pub ed25519.PublicKey) string {
	return base64.StdEncoding.EncodeToString(pub)
}

func ParsePublic(s string) (ed25519.PublicKey, error) {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil || len(b) != ed25519.PublicKeySize {
		return nil, errors.New("the public key is not 32 bytes of standard base64")
	}
	return ed25519.PublicKey(b), nil
}

func ParsePrivate(s string) (ed25519.PrivateKey, error) {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil || len(b) != ed25519.SeedSize {
		return nil, errors.New("the stored private key is not a 32-byte seed in standard base64")
	}
	return ed25519.NewKeyFromSeed(b), nil
}
