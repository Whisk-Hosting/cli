package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	RestoreFiles = New[apitypes.RestoreFilesRequest, apitypes.FilesRestored]("POST /v1/orgs/{org}/apps/{app}/files/restore")

	_ = public.Add(RestoreFiles)
)
