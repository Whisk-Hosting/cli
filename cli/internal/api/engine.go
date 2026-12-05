package api

import (
	"context"
	"io"
	"net/http"

	"github.com/whisk-run/contract/run/runhttp"
)

const EngineDigestHeader = "X-Whisk-Sha256"

type Engine struct {
	Body    io.ReadCloser
	Digest  string
	Current bool
}

func (c *Client) DownloadEngine(ctx context.Context, goos, goarch, have string) (Engine, error) {
	return c.DownloadEngineAt(ctx, "commerce-engine", goos, goarch, have)
}

func (c *Client) DownloadEngineAt(ctx context.Context, which, goos, goarch, have string) (Engine, error) {
	return c.DownloadProgram(ctx, "/v1/"+pathSeg(which)+"/"+pathSeg(goos)+"/"+pathSeg(goarch), have)
}

func (c *Client) DownloadProgram(ctx context.Context, path, have string) (Engine, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Base+path, nil)
	if err != nil {
		return Engine{}, err
	}
	req.Header.Set("Accept", "application/octet-stream")
	req.Header.Set("User-Agent", c.UserAgent)
	if have != "" {
		req.Header.Set("If-None-Match", `"`+have+`"`)
	}
	c.authorize(req, nil)
	streaming := runhttp.StreamClient(streamFirstByte)
	streaming.CheckRedirect = c.HTTP.CheckRedirect
	resp, err := streaming.Do(req)
	if err != nil {
		return Engine{}, &Unavailable{Err: err}
	}
	c.noteCLIVersion(resp)
	switch {
	case resp.StatusCode == http.StatusNotModified:
		resp.Body.Close()
		return Engine{Digest: have, Current: true}, nil
	case resp.StatusCode >= 300:
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		return Engine{}, parseError(resp.StatusCode, raw)
	}
	return Engine{Body: resp.Body, Digest: resp.Header.Get(EngineDigestHeader)}, nil
}
