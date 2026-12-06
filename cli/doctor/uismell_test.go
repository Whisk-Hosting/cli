package doctor

import "testing"

func TestUISmells(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  bool
	}{
		{"hype in a page", map[string]string{"src/views/home.tsx": "export const Home = () => <h1>Supercharge your sales</h1>;\n"}, true},
		{"aurora behind the hero", map[string]string{"public/site.css": ".hero::after { filter: blur(60px); }\n"}, true},
		{"gradient text", map[string]string{"src/App.tsx": "<span className=\"bg-clip-text text-transparent\">Fast</span>\n"}, true},
		{"template indigo accent", map[string]string{"public/app.css": ":root { --accent: #6366f1; }\n"}, true},
		{"plain page", map[string]string{"src/views/home.tsx": "export const Home = () => <h1>Orders</h1>;\n", "public/site.css": ".fade { background: linear-gradient(180deg, transparent, #fff); }\n"}, false},
		{"only in a test", map[string]string{"src/home.test.tsx": "expect(screen.getByText('Supercharge')).toBeNull();\n"}, false},
		{"only in server code", map[string]string{"main.go": "const tagline = \"Supercharge\"\n"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rep := runDoctor(t, with(passing, c.files), false)
			if got := has(rep, "W181"); got != c.want {
				t.Errorf("W181 = %v, want %v; findings %+v", got, c.want, rep.Findings)
			}
		})
	}
}
