//purity:shell
package shell

import (
	"crypto/rand"
	"encoding/hex"
)

type Random interface {
	Bytes(n int) ([]byte, error)
	ID() (string, error)
}

type systemRandom struct{}

func (systemRandom) Bytes(n int) ([]byte, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	return b, nil
}

func (r systemRandom) ID() (string, error) {
	b, err := r.Bytes(16)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func SystemRandom() Random { return systemRandom{} }
