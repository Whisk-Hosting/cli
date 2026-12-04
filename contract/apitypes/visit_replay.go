package apitypes

// ReplayChunk names one piece of the recording of one page load of the public site, sent to
// POST /v1/visits/replay with the piece as the body: a JSON array of the recorder's events,
// gzipped or plain. ID is made by the page for the load and kept nowhere else, Seq numbers the
// pieces from 0, Path is the page the load began on and Width and Height the window's size in
// CSS pixels. Every input is masked before it is recorded.
type ReplayChunk struct {
	ID     string `query:"id"`
	Seq    string `query:"seq"`
	Path   string `query:"path"`
	Width  string `query:"width"`
	Height string `query:"height"`
}

// ReplayReceipt answers a piece of a recording: Recording is false when the load is not recorded
// (a person signed in to Whisk, a robot, another site, or the day's or the load's allowance
// spent), and then the page sends no more.
type ReplayReceipt struct {
	Recording bool   `json:"recording"`
	Reason    string `json:"reason,omitempty"`
}

var _ = more.addWire(ReplayChunk{}, ReplayReceipt{})
