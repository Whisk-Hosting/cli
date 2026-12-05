package dbtunnel

import (
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"sync"
	"time"

	"github.com/whisk-run/contract/run"
)

const (
	sslRequest = 80877103
	gssRequest = 80877104
)

const maxStartup = 10000

func Local(remote, addr string) (string, error) {
	u, err := url.Parse(remote)
	if err != nil {
		return "", err
	}
	u.Host = addr
	u.RawQuery = url.Values{"sslmode": {"disable"}}.Encode()
	return u.String(), nil
}

func Remote(remote string) (addr, name string, err error) {
	u, err := url.Parse(remote)
	if err != nil {
		return "", "", err
	}
	if u.Hostname() == "" {
		return "", "", errors.New("the connection string names no host")
	}
	port := u.Port()
	if port == "" {
		port = "5432"
	}
	return net.JoinHostPort(u.Hostname(), port), u.Hostname(), nil
}

func Startup(conn io.ReadWriter) ([]byte, error) {
	for range 3 {
		head := make([]byte, 8)
		if _, err := io.ReadFull(conn, head); err != nil {
			return nil, err
		}
		n := binary.BigEndian.Uint32(head[:4])
		code := binary.BigEndian.Uint32(head[4:])
		if n == 8 && (code == sslRequest || code == gssRequest) {
			if _, err := conn.Write([]byte{'N'}); err != nil {
				return nil, err
			}
			continue
		}
		if n < 8 || n > maxStartup {
			return nil, fmt.Errorf("a startup message of %d bytes", n)
		}
		rest := make([]byte, n-8)
		if _, err := io.ReadFull(conn, rest); err != nil {
			return nil, err
		}
		return append(head, rest...), nil
	}
	return nil, errors.New("the client asked for encryption three times")
}

type Options struct {
	Listener    net.Listener
	Proxy, Name string
	TLS         *tls.Config
	Until       time.Time
	Opened      func(from string)
}

func Serve(ctx context.Context, o Options) (int, error) {
	ctx, cancel := context.WithDeadline(ctx, o.Until)
	defer cancel()
	stop := context.AfterFunc(ctx, func() { _ = o.Listener.Close() })
	defer stop()
	var wg sync.WaitGroup
	var open sync.Map
	defer func() {
		open.Range(func(k, _ any) bool { _ = k.(net.Conn).Close(); return true })
		wg.Wait()
	}()
	n := 0
	for {
		conn, err := o.Listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return n, nil
			}
			return n, err
		}
		n++
		if o.Opened != nil {
			o.Opened(conn.RemoteAddr().String())
		}
		open.Store(conn, true)
		wg.Add(1)
		run.Spawn(ctx, "db connect: a connection", func(ctx context.Context) error {
			defer wg.Done()
			defer open.Delete(conn)
			defer func() { _ = conn.Close() }()
			_ = carry(ctx, conn, o)
			return nil
		})
	}
}

func carry(ctx context.Context, local net.Conn, o Options) error {
	_ = local.SetDeadline(time.Now().Add(30 * time.Second))
	startup, err := Startup(local)
	if err != nil {
		return err
	}
	d := net.Dialer{Timeout: 10 * time.Second}
	raw, err := d.DialContext(ctx, "tcp", o.Proxy)
	if err != nil {
		return err
	}
	defer func() { _ = raw.Close() }()
	_ = raw.SetDeadline(time.Now().Add(30 * time.Second))
	req := make([]byte, 8)
	binary.BigEndian.PutUint32(req[:4], 8)
	binary.BigEndian.PutUint32(req[4:], sslRequest)
	if _, err := raw.Write(req); err != nil {
		return err
	}
	answer := make([]byte, 1)
	if _, err := io.ReadFull(raw, answer); err != nil {
		return err
	}
	if answer[0] != 'S' {
		return errors.New("the database proxy would not use TLS")
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS12}
	if o.TLS != nil {
		cfg = o.TLS.Clone()
	}
	cfg.ServerName = o.Name
	remote := tls.Client(raw, cfg)
	if err := remote.HandshakeContext(ctx); err != nil {
		return err
	}
	if _, err := remote.Write(startup); err != nil {
		return err
	}
	_ = local.SetDeadline(time.Time{})
	_ = raw.SetDeadline(time.Time{})
	done := make(chan struct{}, 2)
	run.Spawn(ctx, "db connect: to the proxy", func(context.Context) error { _, _ = io.Copy(remote, local); done <- struct{}{}; return nil })
	run.Spawn(ctx, "db connect: from the proxy", func(context.Context) error { _, _ = io.Copy(local, remote); done <- struct{}{}; return nil })
	select {
	case <-done:
	case <-ctx.Done():
	}
	return nil
}
