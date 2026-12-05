package apitypes

import "time"

type FlagKind string

const (
	FlagRelease    FlagKind = "release"
	FlagKillSwitch FlagKind = "kill-switch"
	FlagPermission FlagKind = "permission"
)

type FlagGroup struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type AppFlag struct {
	Name     string      `json:"name"`
	Kind     FlagKind    `json:"kind"`
	RemoveBy string      `json:"remove_by,omitempty"`
	Overdue  bool        `json:"overdue"`
	People   []string    `json:"people"`
	Groups   []FlagGroup `json:"groups"`
	Team     bool        `json:"team"`
	Percent  int         `json:"percent"`
	Previews bool        `json:"previews"`
	SetBy    string      `json:"set_by,omitempty"`
	SetAt    *time.Time  `json:"set_at,omitempty"`
}

type AppFlagList struct {
	Items    []AppFlag `json:"items"`
	Included bool      `json:"included"`
}

type AppFlagRequest struct {
	People   []string `json:"people"`
	Groups   []string `json:"groups"`
	Team     bool     `json:"team"`
	Percent  int      `json:"percent"`
	Previews bool     `json:"previews"`
}

type FlagsOn struct {
	Flags []string `json:"flags"`
}

type VisitorFlags struct {
	Flags []string `json:"flags"`
}

var (
	_ = more.addWire(FlagGroup{}, AppFlag{}, AppFlagList{}, AppFlagRequest{}, FlagsOn{}, VisitorFlags{})
	_ = more.addEnum(enumOf("FlagKind", "FLAG_KINDS", FlagRelease, FlagKillSwitch, FlagPermission))
)
