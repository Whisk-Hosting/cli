package webpush

import (
	"encoding/json"
	"strings"

	"github.com/whisk-run/contract/signinlook"
)

const InstallPath = "/.whisk/manifest.webmanifest"

type Install struct {
	Name       string `json:"name"`
	Colour     string `json:"colour,omitempty"`
	Background string `json:"background,omitempty"`
	Icon       string `json:"icon,omitempty"`
	IconType   string `json:"icon_type,omitempty"`
}

func Manifest(in Install) []byte {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = "App"
	}
	short := name
	if r := []rune(short); len(r) > 12 {
		short = strings.TrimSpace(string(r[:12]))
	}
	theme := colourOr(in.Colour, signinlook.DefaultColour)
	background := colourOr(in.Background, signinlook.DefaultBackground)
	m := map[string]any{
		"name": name, "short_name": short, "start_url": "/", "scope": "/", "display": "standalone",
		"theme_color": theme, "background_color": background,
	}
	if in.Icon != "" {
		m["icons"] = []map[string]string{{"src": in.Icon, "sizes": "any", "type": in.IconType, "purpose": "any"}}
	}
	b, _ := json.Marshal(m)
	return b
}

func colourOr(v, or string) string {
	c, ok := signinlook.Parse(v)
	if !ok {
		return or
	}
	return c.Hex()
}
