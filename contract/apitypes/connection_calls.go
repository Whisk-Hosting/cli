package apitypes

// ConnectionCallRequest is one call a person, or the assistant or agent acting for them, makes
// through an app's connection (CONTROL-PLANE.md §6.8 "A person's own calls"): the method, the
// path below the connection's address, the query without its "?", the headers the outside system
// needs, and the body. The broker signs it as it signs the app's own calls, so it may make only
// the calls the app's production grant allows.
type ConnectionCallRequest struct {
	Method  string            `json:"method"`
	Path    string            `json:"path"`
	Query   string            `json:"query,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
}

// ConnectionCallResult is the outside system's answer: its status, its headers, and its body as
// text (encoding utf8) or, when it is not text, base64. Truncated says the body was longer than
// the part answered; Bytes is how much of it was read.
type ConnectionCallResult struct {
	Status    int               `json:"status"`
	Headers   map[string]string `json:"headers"`
	Body      string            `json:"body"`
	Encoding  string            `json:"encoding"`
	Truncated bool              `json:"truncated"`
	Bytes     int               `json:"bytes"`
}

var _ = more.addWire(ConnectionCallRequest{}, ConnectionCallResult{})
