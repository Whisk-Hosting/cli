package apitypes

// AccessChoice is what a person chose on the one screen that asks which of their businesses
// something may act in (CONTROL-PLANE.md §4.4, "Choosing businesses"). Every flow that asks sends
// it: whisk login's device approval and a chat assistant's connection alike. All is all their
// businesses, and ones they join later; OrgIDs are the businesses ticked; NewOrg also makes a new
// business; AppID narrows the one business ticked to one app, where the flow offers that.
type AccessChoice struct {
	All    bool          `json:"all,omitempty"`
	OrgIDs []string      `json:"org_ids,omitempty"`
	AppID  string        `json:"app_id,omitempty"`
	NewOrg *NewAccessOrg `json:"new_org,omitempty"`
}

// NewAccessOrg is the new business a choice makes, by name.
type NewAccessOrg struct {
	Name string `json:"name"`
}

// ConnectInfo is GET /v1/connect (session): the chat assistant asking to connect, the host it
// sends the person back to, and the person's businesses to choose from. The query is the
// authorization request as the auth host passed it on.
type ConnectInfo struct {
	Client     string `json:"client"`
	ClientHost string `json:"client_host"`
	Orgs       []Org  `json:"orgs"`
}

// ConnectRequest is POST /v1/connect (session): the authorization request's parameters, and the
// person's decision on it.
type ConnectRequest struct {
	Params map[string]string `json:"params"`
	Access AccessChoice      `json:"access"`
	Deny   bool              `json:"deny,omitempty"`
}

// ConnectDecision answers POST /v1/connect: where the browser goes next, back to the assistant
// with its code or with access_denied, and the new business when the choice made one.
type ConnectDecision struct {
	Redirect string `json:"redirect"`
	Org      *Org   `json:"org,omitempty"`
}

var _ = more.addWire(AccessChoice{}, NewAccessOrg{}, ConnectInfo{}, ConnectRequest{}, ConnectDecision{})
