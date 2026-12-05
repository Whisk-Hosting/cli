package platformpage

import (
	"html"
	"strconv"
	"strings"
)

type Page struct {
	Heading   string
	App       string
	Lines     []string
	Code      string
	RequestID string
	Waiting   bool
	Offer     *Offer
	Account   *Account
	Script    string
	NoScript  string
	Retry     *Retry
	Plain     bool
}

type Retry struct {
	After    int
	AfterJS  string
	Hidden   bool
	Sentence string
}

const (
	ReloadFlag      = "__whisk_reload"
	PlainReloadFlag = "__reload"
)

func healScript(flag string) string {
	return `var whiskKey='whisk_reload:'+location.pathname+location.search;` +
		`function whiskMay(){` +
		`if(/[?&]` + flag + `=1(&|$)/.test(location.search))return '';` +
		`try{var s=window.sessionStorage,t=Number(s.getItem(whiskKey))||0;` +
		`if(Date.now()-t<300000)return '';` +
		`s.setItem(whiskKey,String(Date.now()));if(s.getItem(whiskKey))return 'reload';}catch(e){}` +
		`return 'flag';}` +
		`function whiskGiveUp(){var s=document.querySelector('.spin');if(s)s.style.display='none';` +
		`var r=document.getElementById('whisk-retry');if(r)r.hidden=false;}` +
		`function whiskHeal(after){var how=whiskMay();if(!how){whiskGiveUp();return;}` +
		`setTimeout(function(){if(how==='reload'){location.reload();return;}` +
		`var u=location.href.replace(/#.*$/,'');` +
		`location.replace(u+(u.indexOf('?')<0?'?':'&')+'` + flag + `=1');},after*1000);}`
}

func (p Page) script() string {
	r := p.Retry
	if r == nil {
		return p.Script
	}
	flag := ReloadFlag
	if p.Plain {
		flag = PlainReloadFlag
	}
	out := healScript(flag)
	switch {
	case r.AfterJS != "":
		out += `whiskHeal(Math.min(Math.max(parseInt(` + r.AfterJS + `,10)||5,1),120));`
	case r.After > 0:
		out += `whiskHeal(` + strconv.Itoa(r.After) + `);`
	}
	return out + p.Script
}

type Account struct {
	Email     string
	SwitchURL string
}

type Offer struct {
	Link string
	URL  string
	Rest string
}

const style = `:root{color-scheme:light}*{box-sizing:border-box}` +
	`body{margin:0;min-height:100vh;display:flex;flex-direction:column;background:#faf8f3;color:#14213d;` +
	`font:16px/1.5 ui-sans-serif,system-ui,-apple-system,"Segoe UI",Roboto,sans-serif}` +
	`header,footer{padding:1.25rem 1.5rem}` +
	`.mark{display:inline-flex;align-items:center;gap:.45rem;color:#14213d;text-decoration:none;` +
	`font-family:Georgia,"Times New Roman",serif;font-size:1.3rem;letter-spacing:-.01em}` +
	`.dot{width:.6rem;height:.6rem;border-radius:50%;background:#e3a92b;display:inline-block}` +
	`main{flex:1;display:flex;align-items:center;justify-content:center;padding:1.5rem}` +
	`.card{width:100%;max-width:34rem;background:#fff;border:1px solid #e6e1d3;border-radius:10px;padding:2rem}` +
	`.kicker{margin:0 0 .5rem;font:500 .75rem/1.4 ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;` +
	`letter-spacing:.08em;text-transform:uppercase;color:#8a5a00}` +
	`h1{margin:0 0 .75rem;font:400 1.75rem/1.2 Georgia,"Times New Roman",serif;letter-spacing:-.01em}` +
	`p{margin:.5rem 0;color:#4c5670}` +
	`.small{margin-top:1.25rem;padding-top:1rem;border-top:1px solid #e6e1d3;font-size:.8rem}` +
	`.offer{margin:1.25rem 0 0;padding:.75rem 1rem;background:#fdf6e3;border-left:3px solid #e3a92b;` +
	`border-radius:6px;color:#14213d;font-size:.95rem}.offer a{color:#8a5a00;font-weight:600}` +
	`code{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:.9em;color:#14213d}` +
	`.account{margin-top:1.25rem;color:#14213d}.account a{color:#8a5a00;font-weight:600}` +
	`.spin{width:2rem;height:2rem;margin:0 0 1.25rem;border:3px solid #f3e2b0;border-top-color:#e3a92b;` +
	`border-radius:50%;animation:s 1s linear infinite}@keyframes s{to{transform:rotate(360deg)}}` +
	`@media (prefers-reduced-motion:reduce){.spin{animation-duration:3s}}` +
	`footer{background:#14213d;color:#fff;font-size:.85rem}footer .mark{color:#fff;font-size:1.05rem}` +
	`.retry a{display:inline-block;min-height:2.75rem;margin-top:.5rem;padding:.6rem 1.25rem;` +
	`background:#14213d;color:#fff;border-radius:6px;text-decoration:none;font-weight:600}` +
	`.retry a:focus-visible{outline:3px solid #e3a92b;outline-offset:2px}` +
	`@media (max-width:480px){.card{padding:1.5rem}h1{font-size:1.5rem}}`

const plainStyle = `:root{color-scheme:light}*{box-sizing:border-box}` +
	`body{margin:0;min-height:100vh;display:flex;flex-direction:column;background:#f5f6f8;color:#1f2328;` +
	`font:16px/1.5 ui-sans-serif,system-ui,-apple-system,"Segoe UI",Roboto,sans-serif}` +
	`header{padding:1.25rem 1.5rem}` +
	`.name{font-weight:600;font-size:1.05rem;color:#1f2328}` +
	`main{flex:1;display:flex;align-items:center;justify-content:center;padding:1.5rem}` +
	`.card{width:100%;max-width:34rem;background:#fff;border:1px solid #d8dee4;border-radius:10px;padding:2rem}` +
	`h1{margin:0 0 .75rem;font:600 1.5rem/1.25 ui-sans-serif,system-ui,-apple-system,"Segoe UI",Roboto,sans-serif}` +
	`p{margin:.5rem 0;color:#57606a}` +
	`.small{margin-top:1.25rem;padding-top:1rem;border-top:1px solid #d8dee4;font-size:.8rem}` +
	`code{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:.9em;color:#1f2328}` +
	`.account{margin-top:1.25rem;color:#1f2328}.account a{color:#1f2328;font-weight:600}` +
	`.spin{width:2rem;height:2rem;margin:0 0 1.25rem;border:3px solid #d8dee4;border-top-color:#57606a;` +
	`border-radius:50%;animation:s 1s linear infinite}@keyframes s{to{transform:rotate(360deg)}}` +
	`@media (prefers-reduced-motion:reduce){.spin{animation-duration:3s}}` +
	`.retry a{display:inline-block;min-height:2.75rem;margin-top:.5rem;padding:.6rem 1.25rem;` +
	`background:#1f2328;color:#fff;border-radius:6px;text-decoration:none;font-weight:600}` +
	`.retry a:focus-visible{outline:3px solid #57606a;outline-offset:2px}` +
	`@media (max-width:480px){.card{padding:1.5rem}h1{font-size:1.35rem}}`

func Render(p Page) string {
	esc := html.EscapeString
	title := p.Heading
	if p.App != "" {
		title = p.Heading + " · " + p.App
	}
	css := style
	if p.Plain {
		css = plainStyle
	}
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="en"><head><meta charset="utf-8">`)
	b.WriteString(`<meta name="viewport" content="width=device-width,initial-scale=1"><meta name="robots" content="noindex">`)
	b.WriteString(`<title>` + esc(title) + `</title><style>` + css + `</style></head><body>`)
	switch {
	case !p.Plain:
		b.WriteString(`<header><span class="mark"><span class="dot" aria-hidden="true"></span>whisk</span></header>`)
	case p.App != "":
		b.WriteString(`<header><span class="name">` + esc(p.App) + `</span></header>`)
	}
	b.WriteString(`<main><div class="card">`)
	if p.Waiting {
		b.WriteString(`<div class="spin" role="presentation"></div>`)
	}
	if p.App != "" && !p.Plain {
		b.WriteString(`<p class="kicker">` + esc(p.App) + `</p>`)
	}
	b.WriteString(`<h1>` + esc(p.Heading) + `</h1>`)
	for _, l := range p.Lines {
		if l != "" {
			b.WriteString(`<p>` + esc(l) + `</p>`)
		}
	}
	if o := p.Offer; o != nil && o.Link != "" && strings.HasPrefix(o.URL, "https://") {
		b.WriteString(`<p class="offer"><a href="` + esc(o.URL) + `">` + esc(o.Link) + `</a>`)
		if o.Rest != "" {
			b.WriteString(` ` + esc(o.Rest))
		}
		b.WriteString(`</p>`)
	}
	if a := p.Account; a != nil && a.Email != "" {
		b.WriteString(`<p class="account">Signed in as <strong>` + esc(a.Email) + `</strong>`)
		if strings.HasPrefix(a.SwitchURL, "https://") {
			b.WriteString(` · <a href="` + esc(a.SwitchURL) + `">Switch account</a>`)
		}
		b.WriteString(`</p>`)
	}
	if r := p.Retry; r != nil {
		b.WriteString(`<p class="retry" id="whisk-retry"`)
		if r.Hidden {
			b.WriteString(` hidden`)
		}
		b.WriteString(`>`)
		if r.Sentence != "" {
			b.WriteString(esc(r.Sentence) + `<br>`)
		}
		b.WriteString(`<a href="">Retry</a></p>`)
	}
	if p.NoScript != "" {
		b.WriteString(`<noscript><p>` + esc(p.NoScript) + `</p></noscript>`)
	}
	if small := smallPrint(p); small != "" {
		b.WriteString(`<p class="small">` + small + `</p>`)
	}
	b.WriteString(`</div></main>`)
	if !p.Plain {
		b.WriteString(`<footer>` + esc(hosted(p.App)) + `</footer>`)
	}
	if js := p.script(); js != "" {
		b.WriteString(`<script>` + js + `</script>`)
	}
	b.WriteString(`</body></html>` + "\n")
	return b.String()
}

func smallPrint(p Page) string {
	var parts []string
	if p.Code != "" {
		parts = append(parts, `<code>`+html.EscapeString(p.Code)+`</code>`)
	}
	if p.RequestID != "" {
		parts = append(parts, `request <code>`+html.EscapeString(p.RequestID)+`</code>`)
	}
	return strings.Join(parts, " · ")
}

func PlainLines(message string, status int) []string {
	var out []string
	if message != "" && !strings.Contains(strings.ToLower(message), "whisk") {
		out = append(out, message)
	}
	return append(out, plainNext(status))
}

func plainNext(status int) string {
	switch {
	case status >= 500:
		return "Try again in a moment."
	case status == 401:
		return "Open the app again to sign in."
	case status == 403:
		return "If you think you should have access, ask whoever gave you this address."
	case status == 429:
		return "Wait a moment, then try again."
	}
	return "Go back and try again."
}

func hosted(app string) string {
	if app == "" {
		return "Whisk hosts business apps built with AI."
	}
	return app + " is hosted on Whisk."
}
