package apitypes

type ClientErrorReport struct {
	Message string `json:"message"`
	Stack   string `json:"stack"`
	Page    string `json:"page"`
	Digest  string `json:"digest"`
}

var _ = more.addWire(ClientErrorReport{})
