package apitypes

import "time"

type RestoreFilesRequest struct {
	Since  time.Time `json:"since"`
	Prefix string    `json:"prefix,omitempty"`
}

type FilesRestored struct {
	Restored  int       `json:"restored"`
	Newer     int       `json:"newer"`
	More      bool      `json:"more"`
	KeptSince time.Time `json:"kept_since"`
}

var _ = more.addWire(RestoreFilesRequest{}, FilesRestored{})
