package apitypes

type SourceRequest struct {
	Files      []SourceFile `json:"files"`
	Delete     []string     `json:"delete"`
	Title      string       `json:"title,omitempty"`
	Changes    []string     `json:"changes,omitempty"`
	Message    string       `json:"message,omitempty"`
	BaseCommit string       `json:"base_commit"`
}

var _ = more.addWire(SourceRequest{})
