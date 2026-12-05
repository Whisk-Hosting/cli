package whisk

import (
	"context"
	"net"
	"net/url"
	"runtime"

	"github.com/whisk-run/contract/run"
)

func openBrowser(raw string) {
	if !webAddress(raw) {
		return
	}
	name, args := opener(runtime.GOOS, raw)
	_ = run.Process(context.Background(), name, args...).Start()
}

func opener(goos, raw string) (string, []string) {
	switch goos {
	case "darwin":
		return "open", []string{raw}
	case "windows":
		return "rundll32", []string{"url.dll,FileProtocolHandler", raw}
	}
	return "xdg-open", []string{raw}
}

func webAddress(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil {
		return false
	}
	switch u.Scheme {
	case "https":
		return true
	case "http":
		host := u.Hostname()
		ip := net.ParseIP(host)
		return host == "localhost" || (ip != nil && ip.IsLoopback())
	}
	return false
}
