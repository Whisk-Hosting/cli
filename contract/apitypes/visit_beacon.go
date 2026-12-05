package apitypes

type VisitBeacon struct {
	Path         string         `json:"path"`
	Entry        bool           `json:"entry,omitempty"`
	Referrer     string         `json:"referrer,omitempty"`
	Source       string         `json:"source,omitempty"`
	Campaign     string         `json:"campaign,omitempty"`
	Action       string         `json:"action,omitempty"`
	Target       string         `json:"target,omitempty"`
	Screen       int            `json:"screen,omitempty"`
	Language     string         `json:"language,omitempty"`
	ScreenHeight int            `json:"screen_height,omitempty"`
	Automated    bool           `json:"automated,omitempty"`
	Leave        bool           `json:"leave,omitempty"`
	Seconds      int            `json:"seconds,omitempty"`
	Scroll       int            `json:"scroll,omitempty"`
	LoadMS       int            `json:"load_ms,omitempty"`
	Seen         []int          `json:"seen,omitempty"`
	Sections     []VisitSection `json:"sections,omitempty"`
	LastSection  string         `json:"last_section,omitempty"`
	INP          int            `json:"inp,omitempty"`
	CLS          int            `json:"cls,omitempty"`
	Field        *VisitField    `json:"field,omitempty"`
	Tap          *VisitTap      `json:"tap,omitempty"`
}

type VisitTap struct {
	Element  string `json:"element,omitempty"`
	Selector string `json:"selector"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	PageY    int    `json:"page_y"`
	Width    int    `json:"width,omitempty"`
	Dead     bool   `json:"dead,omitempty"`
}

type VisitSection struct {
	Name    string `json:"name"`
	Seconds int    `json:"seconds"`
}

type VisitField struct {
	Form  string `json:"form"`
	Field string `json:"field,omitempty"`
	Step  string `json:"step"`
}

var _ = more.addWire(VisitBeacon{}, VisitTap{}, VisitSection{}, VisitField{})
