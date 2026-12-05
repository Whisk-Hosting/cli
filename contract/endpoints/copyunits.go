package endpoints

import "github.com/whisk-run/contract/apitypes"

var SetCopyUnits = New[apitypes.CopyUnitsRequest, apitypes.CopyUnits]("POST /v1/orgs/{org}/apps/{app}/units")
