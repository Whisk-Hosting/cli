package apitypes

type ReplayChunk struct {
	ID     string `query:"id"`
	Seq    string `query:"seq"`
	Path   string `query:"path"`
	Width  string `query:"width"`
	Height string `query:"height"`
}

type ReplayReceipt struct {
	Recording bool   `json:"recording"`
	Reason    string `json:"reason,omitempty"`
}

var _ = more.addWire(ReplayChunk{}, ReplayReceipt{})
