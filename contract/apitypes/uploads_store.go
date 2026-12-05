package apitypes

import "time"

type UploadParts struct {
	UploadID     string            `json:"upload_id"`
	PartSize     int64             `json:"part_size"`
	Count        int               `json:"count"`
	Parts        []UploadPartState `json:"parts"`
	URLsExpireAt time.Time         `json:"urls_expire_at,omitzero"`
	Complete     bool              `json:"complete,omitempty"`
}

type UploadPartState struct {
	Number int    `json:"number"`
	Bytes  int64  `json:"bytes"`
	ETag   string `json:"etag,omitempty"`
	URL    string `json:"url,omitempty"`
}

type UploadAuthorisation struct {
	ID           string                    `json:"id"`
	Key          string                    `json:"key"`
	URL          string                    `json:"url,omitempty"`
	Method       string                    `json:"method,omitempty"`
	Fields       map[string]string         `json:"fields,omitempty"`
	MaxBytes     int64                     `json:"max_bytes"`
	ExpiresAt    time.Time                 `json:"expires_at"`
	ScanMaxBytes int64                     `json:"scan_max_bytes"`
	Parts        *UploadParts              `json:"parts,omitempty"`
	Stored       bool                      `json:"stored,omitempty"`
	Copies       map[string]UploadCopyForm `json:"copies,omitempty"`
}

type UploadCopyForm struct {
	URL         string            `json:"url"`
	Method      string            `json:"method"`
	Fields      map[string]string `json:"fields"`
	ContentType string            `json:"content_type"`
	MaxBytes    int64             `json:"max_bytes"`
}

var _ = more.addWire(UploadAuthorisation{}, UploadPartState{}, UploadParts{}, UploadCopyForm{})
