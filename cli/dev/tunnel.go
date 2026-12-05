package dev

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/whisk-run/contract/run"
)

type Delivery struct {
	ID         string
	ReceivedAt time.Time
	Verified   bool
	Headers    map[string]string
	Body       string
}

type TunnelOptions struct {
	Source     string
	Handler    string
	Target     string
	Lifetime   time.Duration
	Every      time.Duration
	Deliveries func(ctx context.Context) ([]Delivery, error)
	Post       func(ctx context.Context, d Delivery) (int, error)
	Log        io.Writer
}

const (
	TunnelLifetime = time.Hour
	TunnelInterval = 2 * time.Second
	TunnelBacklog  = 100
)

func Tunnel(ctx context.Context, o TunnelOptions) (int, error) {
	lifetime, every := o.Lifetime, o.Every
	if lifetime <= 0 {
		lifetime = TunnelLifetime
	}
	if every <= 0 {
		every = TunnelInterval
	}
	ctx, cancel := context.WithTimeout(ctx, lifetime)
	defer cancel()

	known, err := o.Deliveries(ctx)
	if err != nil {
		return 0, err
	}
	seen := map[string]bool{}
	for _, d := range known {
		seen[d.ID] = true
	}

	forwarded := 0
	run.Every(ctx, "webhook tunnel", every, tunnelRun, func(ctx context.Context) error {
		list, err := o.Deliveries(ctx)
		if err != nil {
			if ctx.Err() == nil {
				fmt.Fprintf(o.Log, "tunnel: reading deliveries: %v\n", err)
			}
			return nil
		}
		for _, d := range NewDeliveries(list, seen) {
			seen[d.ID] = true
			status, err := o.Post(ctx, d)
			switch {
			case err != nil && ctx.Err() != nil:
				return nil
			case err != nil:
				fmt.Fprintf(o.Log, "tunnel: %s -> %s: %v\n", d.ID, o.Handler, err)
			default:
				forwarded++
				fmt.Fprintf(o.Log, "tunnel: %s -> %s %d\n", d.ID, o.Handler, status)
			}
		}
		return nil
	})
	return forwarded, nil
}

const tunnelRun = 10 * time.Minute

func NewDeliveries(list []Delivery, seen map[string]bool) []Delivery {
	var out []Delivery
	for _, d := range list {
		if seen[d.ID] || !d.Verified {
			continue
		}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ReceivedAt.Equal(out[j].ReceivedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].ReceivedAt.Before(out[j].ReceivedAt)
	})
	return out
}

func PostDelivery(ctx context.Context, client *http.Client, target, handler string, d Delivery) (int, error) {
	url := strings.TrimRight(target, "/") + "/" + strings.TrimLeft(handler, "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader([]byte(d.Body)))
	if err != nil {
		return 0, err
	}
	for k, v := range d.Headers {
		req.Header.Set(k, v)
	}
	req.Header.Set("X-Whisk-Webhook-Id", d.ID)
	req.Header.Set("X-Whisk-Delivery", "tunnel")
	if req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
	return res.StatusCode, nil
}
