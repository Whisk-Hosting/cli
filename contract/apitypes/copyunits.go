package apitypes

import "time"

type CopyUnitsRequest struct {
	Units int `json:"units"`
}

type CopyUnits struct {
	Units        int        `json:"units"`
	Paid         int        `json:"paid"`
	BilledUntil  *time.Time `json:"billed_until,omitempty"`
	ChargedCents int64      `json:"charged_cents"`
}

var _ = more.addWire(CopyUnitsRequest{}, CopyUnits{})
