package apitypes

import (
	"encoding/json"
	"time"
)

type MySecurity struct {
	Email           string      `json:"email"`
	Company         bool        `json:"company"`
	Confirmed       bool        `json:"confirmed"`
	Passkeys        []MyPasskey `json:"passkeys"`
	Password        bool        `json:"password"`
	App             bool        `json:"app"`
	RecoveryCodes   int         `json:"recovery_codes"`
	RecoveryPending *time.Time  `json:"recovery_pending,omitempty"`
}

type MyPasskey struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	AddedAt    time.Time  `json:"added_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

type PasskeyAddStart struct {
	Ceremony string          `json:"ceremony"`
	Options  json.RawMessage `json:"options"`
}

type PasskeyAddRequest struct {
	Ceremony   string          `json:"ceremony"`
	Credential json.RawMessage `json:"credential"`
}

type RenamePasskeyRequest struct {
	Name string `json:"name"`
}

type SetPasswordRequest struct {
	Password string `json:"password"`
}

type AppSetup struct {
	QR  string `json:"qr"`
	URI string `json:"uri"`
	Key string `json:"key"`
}

type AppCodeRequest struct {
	Code string `json:"code"`
	For  string `json:"for,omitempty"`
}

type RecoveryCodes struct {
	Codes []string `json:"codes"`
}

var _ = more.addWire(MySecurity{}, MyPasskey{}, PasskeyAddStart{}, PasskeyAddRequest{}, RenamePasskeyRequest{},
	SetPasswordRequest{}, AppSetup{}, AppCodeRequest{}, RecoveryCodes{})
