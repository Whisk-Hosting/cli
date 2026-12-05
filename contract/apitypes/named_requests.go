package apitypes

import (
	"time"
)

type ChangePlanRequest struct {
	Plan     string    `json:"plan"`
	Interval string    `json:"interval"`
	QuotedAt time.Time `json:"quoted_at"`
	Reason   string    `json:"reason,omitempty"`
	Note     string    `json:"note,omitempty"`
}

type DeviceTokenRequest struct {
	DeviceCode string `json:"device_code"`
}

type StartRestoreRequest struct {
	At          time.Time `json:"at,omitzero"`
	Import      string    `json:"import,omitempty"`
	Before      string    `json:"before,omitempty"`
	Swap        bool      `json:"swap"`
	Environment string    `json:"environment"`
}

type AuthoriseImportRequest struct {
	Bytes int64 `json:"bytes"`
}

type DbQueryRequest struct {
	SQL         string `json:"sql"`
	Environment string `json:"environment"`
	Database    string `json:"database"`
	Confirm     string `json:"confirm"`
	Limit       int    `json:"limit"`
}

type DbSchemaRequest struct {
	Environment string `json:"environment"`
	Database    string `json:"database"`
}

type CreateAgentTokenRequest struct {
	Label  string   `json:"label"`
	Scopes []string `json:"scopes"`
	AppID  string   `json:"app_id"`
}

type GithubInstallRequest struct {
	App string `json:"app"`
}

type GithubLinkAppRequest struct {
	Repo string `json:"repo"`
}

type DecideApprovalRequest struct {
	Decision string `json:"decision"`
	Note     string `json:"note"`
}

type SetErrorStatusRequest struct {
	Status string `json:"status"`
}

type AuthoriseUploadRequest struct {
	Filename    string   `json:"filename"`
	ContentType string   `json:"content_type"`
	MaxBytes    int64    `json:"max_bytes"`
	Visibility  string   `json:"visibility"`
	Parts       bool     `json:"parts"`
	SHA256      string   `json:"sha256,omitempty"`
	Copies      []string `json:"copies,omitempty"`
}

type LinkUploadsRequest struct {
	Paths     []string `json:"paths"`
	ExpiresIn int64    `json:"expires_in"`
}

type RotateLinkKeyRequest struct {
	Immediately bool `json:"immediately"`
}

type PatchUploadRequest struct {
	Visibility string  `json:"visibility,omitempty"`
	Canonical  *string `json:"canonical,omitempty"`
	Path       *string `json:"path,omitempty"`
}

type InviteCustomerRequest struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

type SetCustomerSignupRequest struct {
	Signup bool `json:"signup"`
}

type PatchCustomerRequest struct {
	Status string `json:"status"`
}

type AddEmailDomainRequest struct {
	Domain string `json:"domain"`
}

type CreateDeployKeyRequest struct {
	Label string `json:"label"`
}

type DbEnvironmentRequest struct {
	Environment string `json:"environment"`
}

type UploadPartsRequest struct {
	UploadID string `json:"upload_id"`
}

var _ = more.addWire(DbEnvironmentRequest{}, UploadPartsRequest{}, ChangePlanRequest{}, DeviceTokenRequest{}, StartRestoreRequest{}, AuthoriseImportRequest{}, DbQueryRequest{}, DbSchemaRequest{}, CreateAgentTokenRequest{}, GithubInstallRequest{}, GithubLinkAppRequest{}, DecideApprovalRequest{}, SetErrorStatusRequest{}, AuthoriseUploadRequest{}, LinkUploadsRequest{}, RotateLinkKeyRequest{}, PatchUploadRequest{}, InviteCustomerRequest{}, SetCustomerSignupRequest{}, PatchCustomerRequest{}, AddEmailDomainRequest{}, CreateDeployKeyRequest{})
