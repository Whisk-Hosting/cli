package dbtunnel

import (
	"cmp"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"slices"
	"time"
)

const (
	sslRequest = 80877103
	gssRequest = 80877104
)

const maxStartup = 10000

const startupTries = 3

type Options struct {
	Listener    net.Listener
	Proxy, Name string
	TLS         *tls.Config
	Until       time.Time
	Opened      func(from string)
}

type startupStep struct {
	refuse bool
	again  bool
	rest   int
	err    error
}

func localOf(u *url.URL, addr string) string {
	local := url.URL{Scheme: u.Scheme, User: u.User, Host: addr, Path: u.Path, RawPath: u.RawPath,
		RawQuery: url.Values{"sslmode": {"disable"}}.Encode(), Fragment: u.Fragment}
	return local.String()
}

func remoteOf(u *url.URL) (addr, name string, err error) {
	if u.Hostname() == "" {
		return "", "", errors.New("the connection string names no host")
	}
	return net.JoinHostPort(u.Hostname(), cmp.Or(u.Port(), "5432")), u.Hostname(), nil
}

func stepOf(head []byte, triesLeft int) startupStep {
	if len(head) < 8 {
		return startupStep{err: io.ErrUnexpectedEOF}
	}
	n := binary.BigEndian.Uint32(head[:4])
	code := binary.BigEndian.Uint32(head[4:])
	asksEncryption := n == 8 && (code == sslRequest || code == gssRequest)
	switch {
	case asksEncryption && triesLeft > 1:
		return startupStep{refuse: true, again: true}
	case asksEncryption:
		return startupStep{refuse: true, err: errors.New("the client asked for encryption three times")}
	case n < 8 || n > maxStartup:
		return startupStep{err: fmt.Errorf("a startup message of %d bytes", n)}
	}
	return startupStep{rest: int(n) - 8}
}

func startupMessage(head, rest []byte, want int) ([]byte, error) {
	if len(rest) < want {
		return nil, io.ErrUnexpectedEOF
	}
	return slices.Concat(head, rest), nil
}

func sslRequestMessage() []byte {
	return []byte{0, 0, 0, 8, 0x04, 0xd2, 0x16, 0x2f}
}

func proxyAccepted(answer []byte) error {
	if len(answer) != 1 || answer[0] != 'S' {
		return errors.New("the database proxy would not use TLS")
	}
	return nil
}

func clientConfig(base *tls.Config, name string) *tls.Config {
	if base == nil {
		return &tls.Config{MinVersion: tls.VersionTLS12, ServerName: name}
	}
	return &tls.Config{MinVersion: base.MinVersion, MaxVersion: base.MaxVersion, RootCAs: base.RootCAs,
		Certificates: base.Certificates, NextProtos: base.NextProtos, CipherSuites: base.CipherSuites,
		CurvePreferences: base.CurvePreferences, InsecureSkipVerify: base.InsecureSkipVerify,
		VerifyPeerCertificate: base.VerifyPeerCertificate, VerifyConnection: base.VerifyConnection,
		ServerName: name}
}

func acceptEnded(ctxErr, err error) error {
	if ctxErr != nil {
		return nil
	}
	return err
}
