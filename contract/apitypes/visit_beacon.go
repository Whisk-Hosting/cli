package apitypes

// VisitBeacon is what the public site sends for each page a visitor opens, and, with an action, for
// a call to action a visitor used on that page (CONTROL-PLANE.md §6.25).
type VisitBeacon struct {
	Path string `json:"path"`
	// Entry marks the first page of a load of the site, the one a full page load showed, so a
	// load the CDN answered from its copy, which the edge never logs, is still counted.
	Entry    bool   `json:"entry,omitempty"`
	Referrer string `json:"referrer,omitempty"`
	Source   string `json:"source,omitempty"`
	Campaign string `json:"campaign,omitempty"`
	Action   string `json:"action,omitempty"`
	// Target is the page on another site a link led to, sent with the action outbound.
	Target string `json:"target,omitempty"`
	// Screen is the screen's width in CSS pixels and Language the browser's first language,
	// sent with each page.
	Screen   int    `json:"screen,omitempty"`
	Language string `json:"language,omitempty"`
	// ScreenHeight is the screen's height, and Automated is true when the browser says
	// automation drives it (navigator.webdriver); both only tell a headless browser apart and
	// are not kept.
	ScreenHeight int  `json:"screen_height,omitempty"`
	Automated    bool `json:"automated,omitempty"`
	// Leave marks a reading of the page the visitor is leaving or hiding, not a page view:
	// seconds in view, how far down it was scrolled (percent), and for the first page of a load
	// how long it took to show.
	Leave   bool `json:"leave,omitempty"`
	Seconds int  `json:"seconds,omitempty"`
	Scroll  int  `json:"scroll,omitempty"`
	LoadMS  int  `json:"load_ms,omitempty"`
	// Seen is, with Leave, the seconds each twentieth of the page's height was in view, top
	// first, so the numbers can show where on a page people looked.
	Seen []int `json:"seen,omitempty"`
	// Sections are, with Leave, the parts of the page that were in view, each named by its
	// heading, with its seconds in view; LastSection is the part in the middle of the window
	// when the page was left. INP is the slowest answer to a click or key in milliseconds, and
	// CLS how far the layout shifted, in thousandths.
	Sections    []VisitSection `json:"sections,omitempty"`
	LastSection string         `json:"last_section,omitempty"`
	INP         int            `json:"inp,omitempty"`
	CLS         int            `json:"cls,omitempty"`
	// Field is a visitor starting a field of a form on the page, or sending the form.
	Field *VisitField `json:"field,omitempty"`
	// Tap is where a click landed, sent with every click on a page; Action is set too when the
	// click was on a call to action.
	Tap *VisitTap `json:"tap,omitempty"`
}

// VisitTap is where on a page a visitor clicked: the button or link it landed in (Element, the
// text it shows and the part of the page it is in; empty when it was no button or link), the
// element it is anchored to (Selector, a CSS path from the page's body), the spot within that
// element in thousandths of its width and height (X, Y), the spot's height on the whole page
// in thousandths (PageY), and the window's width in CSS pixels (Width).
type VisitTap struct {
	Element  string `json:"element,omitempty"`
	Selector string `json:"selector"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	PageY    int    `json:"page_y"`
	Width    int    `json:"width,omitempty"`
	// Dead is a click on something that looked clickable and did nothing: the page neither
	// changed nor went anywhere.
	Dead bool `json:"dead,omitempty"`
}

// VisitSection is one part of a page and its seconds in view.
type VisitSection struct {
	Name    string `json:"name"`
	Seconds int    `json:"seconds"`
}

// VisitField is a form's field a visitor started (Step focus) or the form sent (Step submit,
// Field empty), each named as the page shows it. What was typed is never sent.
type VisitField struct {
	Form  string `json:"form"`
	Field string `json:"field,omitempty"`
	Step  string `json:"step"`
}

var _ = more.addWire(VisitBeacon{}, VisitTap{}, VisitSection{}, VisitField{})
