package apitypes

type OrgVisits struct {
	Total  int         `json:"total"`
	Apps   []AppVisits `json:"apps"`
	Unread int         `json:"unread"`
}

type AppVisits struct {
	App      string `json:"app"`
	Visits   int    `json:"visits"`
	Views    int    `json:"views"`
	Visitors int    `json:"visitors"`
	Source   string `json:"source,omitempty"`
}
