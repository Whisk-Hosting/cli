package endpoints

import "github.com/whisk-run/contract/apitypes"

// SetCopyUnits is a copy of a product priced per unit saying how many it keeps (MANAGED-APPS.md §7).
var SetCopyUnits = New[apitypes.CopyUnitsRequest, apitypes.CopyUnits]("POST /v1/orgs/{org}/apps/{app}/units")
