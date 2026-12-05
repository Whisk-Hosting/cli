package api

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"strings"

	"github.com/whisk-run/contract/endpoints"
	"github.com/whisk-run/contract/status"
)

func Terminal(s status.Deploy) bool { return s.Finished() }

func appPath(org, app string) string {
	return "/orgs/" + pathSeg(org) + "/apps/" + pathSeg(app)
}

func (c *Client) ListDeploys(ctx context.Context, org, app string, limit int) ([]Deploy, error) {
	return c.ListEnvDeploys(ctx, org, app, "", limit)
}

func (c *Client) ListEnvDeploys(ctx context.Context, org, app, env string, limit int) ([]Deploy, error) {
	out, err := Send(ctx, c, endpoints.ListDeploys, endpoints.ListDeploysQuery{Env: env, Limit: max(limit, 0)}, org, app)
	if out.Items == nil {
		out.Items = []Deploy{}
	}
	return out.Items, err
}

func (c *Client) RestartApp(ctx context.Context, org, app string) error {
	_, err := Call(ctx, c, endpoints.RestartOwnApp, org, app)
	return err
}

func (c *Client) DeployEvents(ctx context.Context, org, app, id string, fn func(DeployEvent) error) (done bool, err error) {
	err = c.stream(ctx, appPath(org, app)+"/deploys/"+pathSeg(id)+"/events", func(r io.Reader) error {
		var rerr error
		done, rerr = readSSE(r, fn)
		return rerr
	})
	return done, err
}

func readSSE(r io.Reader, fn func(DeployEvent) error) (bool, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	var data []string
	flush := func() (bool, error) {
		if len(data) == 0 {
			return false, nil
		}
		raw := strings.Join(data, "\n")
		data = nil
		var ev DeployEvent
		if err := json.Unmarshal([]byte(raw), &ev); err != nil {
			return false, nil
		}
		if err := fn(ev); err != nil {
			return ev.Done, err
		}
		return ev.Done, nil
	}
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		switch {
		case line == "":
			if done, err := flush(); done || err != nil {
				return done, err
			}
		case strings.HasPrefix(line, "data:"):
			data = append(data, strings.TrimPrefix(strings.TrimPrefix(line, "data:"), " "))
		}
	}
	if done, err := flush(); done || err != nil {
		return done, err
	}
	if err := sc.Err(); err != nil {
		return false, &Unavailable{Err: err}
	}
	return false, nil
}

func (c *Client) BuildLog(ctx context.Context, org, app, buildID string) (string, error) {
	resp, err := c.open(ctx, appPath(org, app)+"/builds/"+pathSeg(buildID)+"/log", "text/plain")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return string(raw), &Unavailable{Err: err}
	}
	return string(raw), nil
}

func (c *Client) StreamBuildLog(ctx context.Context, org, app, buildID string, w io.Writer) error {
	resp, err := c.open(ctx, appPath(org, app)+"/builds/"+pathSeg(buildID)+"/log", "text/plain")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if _, err := io.Copy(w, resp.Body); err != nil {
		return &Unavailable{Err: err}
	}
	return nil
}
