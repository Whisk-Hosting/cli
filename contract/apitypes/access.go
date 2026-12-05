package apitypes

type AccessChoice struct {
	All    bool          `json:"all,omitempty"`
	OrgIDs []string      `json:"org_ids,omitempty"`
	AppID  string        `json:"app_id,omitempty"`
	NewOrg *NewAccessOrg `json:"new_org,omitempty"`
}

type NewAccessOrg struct {
	Name string `json:"name"`
}

type ConnectInfo struct {
	Client     string `json:"client"`
	ClientHost string `json:"client_host"`
	Orgs       []Org  `json:"orgs"`
}

type ConnectRequest struct {
	Params map[string]string `json:"params"`
	Access AccessChoice      `json:"access"`
	Deny   bool              `json:"deny,omitempty"`
}

type ConnectDecision struct {
	Redirect string `json:"redirect"`
	Org      *Org   `json:"org,omitempty"`
}

var _ = more.addWire(AccessChoice{}, NewAccessOrg{}, ConnectInfo{}, ConnectRequest{}, ConnectDecision{})
