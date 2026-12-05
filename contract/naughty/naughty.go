package naughty

import (
	_ "embed"
	"encoding/json"
	"os"
)

//go:embed blns.json
var raw []byte

var list = func() []string {
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		panic("naughty: blns.json is not a JSON list of strings: " + err.Error())
	}
	return out
}()

func Strings() []string {
	return pick(os.Getenv("WHISK_TESTS") == "full")
}

const sampleEvery = 25

func pick(full bool) []string {
	out := make([]string, 0, len(list)+len(Extra))
	for i, s := range list {
		if full || i%sampleEvery == 0 {
			out = append(out, s)
		}
	}
	return append(out, Extra...)
}

var Extra = []string{
	"",
	" ",
	"\x00",
	"a\x00b",
	"\r\n",
	"\xff\xfe",
	"\xc3\x28",
	"../../../../etc/passwd",
	"..\\..\\..\\windows\\win.ini",
	"%2e%2e%2f%2e%2e%2f",
	"/",
	"//",
	"~",
	"-",
	"--help",
	"$(id)",
	"`id`",
	"${HOME}",
	"{{.}}",
	"%s%s%s%n",
	"null",
	"undefined",
	"__proto__",
	"constructor",
	"admin",
	"api",
	"www",
	"xn--80ak6aa92e",
	"a.b.c.d.e.f.g",
	longString(70000),
}

func longString(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'a' + byte(i%26)
	}
	return string(b)
}
