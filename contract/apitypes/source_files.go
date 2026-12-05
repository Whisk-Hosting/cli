package apitypes

type SourceFile struct {
	Path     string `json:"path"`
	Content  string `json:"content"`
	Encoding string `json:"encoding,omitempty"`
}

var _ = more.addWire(SourceFile{})
