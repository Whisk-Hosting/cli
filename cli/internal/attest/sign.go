//purity:shell

package attest

import (
	"crypto/ed25519"
	"slices"
)

func Envelope(statement []byte, privateB64 string) ([]byte, error) {
	key, err := privateKey(privateB64)
	if err != nil {
		return nil, err
	}
	return envelopeJSON(statement, key.Public().(ed25519.PublicKey), ed25519.Sign(key, pae(PayloadType, statement)))
}

func Open(env []byte, publicB64 string) ([]byte, error) {
	s, err := unseal(env, publicB64)
	if err != nil {
		return nil, err
	}
	return opened(s, slices.ContainsFunc(s.sigs, func(sig []byte) bool {
		return ed25519.Verify(s.pub, pae(PayloadType, s.payload), sig)
	}))
}
