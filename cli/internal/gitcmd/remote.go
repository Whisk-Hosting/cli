package gitcmd

import (
	"net/url"
	"strings"
)

func RemoteDisagrees(remote, gitURL string) bool {
	norm := func(u string) string { return strings.TrimSuffix(strings.TrimSpace(u), "/") }
	return norm(remote) != "" && norm(remote) != norm(gitURL)
}

func Redact(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.User == nil {
		return raw
	}
	u.User = nil
	return u.String()
}
