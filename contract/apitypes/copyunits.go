package apitypes

import "time"

// CopyUnitsRequest is how many units a copy of a product priced per unit keeps now, such as the
// entities a business's books hold (MANAGED-APPS.md §7). The copy itself says so, with its own
// token, whenever the number changes.
type CopyUnitsRequest struct {
	Units int `json:"units"`
}

// CopyUnits is what a copy is billed for: Units from its next month, Paid until BilledUntil, and
// what adding units charged now, in cents.
type CopyUnits struct {
	Units        int        `json:"units"`
	Paid         int        `json:"paid"`
	BilledUntil  *time.Time `json:"billed_until,omitempty"`
	ChargedCents int64      `json:"charged_cents"`
}

var _ = more.addWire(CopyUnitsRequest{}, CopyUnits{})
