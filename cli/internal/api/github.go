package api

import (
	"context"

	"github.com/whisk-run/contract/apitypes"
	"github.com/whisk-run/contract/endpoints"
)

type GitHubRepo = apitypes.GitHubRepo

type GitHubInstallation = apitypes.GitHubInstallation

type GitHubOverview = apitypes.GitHubOverview

type GitHubBranch = apitypes.GitHubBranch

type GitHubLink = apitypes.GitHubLink

func (c *Client) GitHubInstallURL(ctx context.Context, org, app string) (string, error) {
	out, err := Send(ctx, c, endpoints.GithubInstall, apitypes.GithubInstallRequest{App: app}, org)
	return out.InstallURL, err
}

func (c *Client) SyncGitHub(ctx context.Context, org, app string) error {
	_, err := Call(ctx, c, endpoints.GithubSync, org, app)
	return err
}
