package apitypes

type CLIMissKind string

const (
	MissUnknownCommand CLIMissKind = "unknown_command"
	MissUnknownFlag    CLIMissKind = "unknown_flag"
	MissMissingFlag    CLIMissKind = "missing_flag"
	MissFlagValue      CLIMissKind = "flag_value"
	MissFlagGroup      CLIMissKind = "flag_group"
	MissArgs           CLIMissKind = "args"
)

type CLIMissStatus string

const (
	MissOpen     CLIMissStatus = "open"
	MissResolved CLIMissStatus = "resolved"
	MissWontFix  CLIMissStatus = "wont_fix"
)

type CLIMiss struct {
	Kind     CLIMissKind `json:"kind"`
	Command  string      `json:"command"`
	Word     string      `json:"word,omitempty"`
	Flags    []string    `json:"flags"`
	Args     int         `json:"args"`
	Version  string      `json:"version"`
	OS       string      `json:"os"`
	Arch     string      `json:"arch"`
	Agent    string      `json:"agent,omitempty"`
	Terminal bool        `json:"terminal"`
}

type CLIMissReceipt struct {
	Kept bool `json:"kept"`
}

var (
	_ = more.addWire(CLIMiss{}, CLIMissReceipt{})
	_ = more.addEnum(enumOf("CLIMissKind", "CLI_MISS_KINDS", MissUnknownCommand, MissUnknownFlag, MissMissingFlag, MissFlagValue, MissFlagGroup, MissArgs))
	_ = more.addEnum(enumOf("CLIMissStatus", "CLI_MISS_STATUSES", MissOpen, MissResolved, MissWontFix))
)
