package apitypes

import (
	"encoding/json"
	"time"
)

// Sign-in and security (CONTROL-PLANE.md §4.1): the signed-in person's own ways in, changed on
// the dashboard with the person confirming it's them in place. A change asked for without a
// recent confirmation is refused with REAUTH_REQUIRED.

// MySecurity is GET /me/security: how the signed-in person signs in. Company is someone whose
// company signs them in, who has nothing to change here. Confirmed is whether they may change
// their ways in now. RecoveryCodes is how many unused recovery codes they hold;
// RecoveryPending is when a reset Whisk support started takes effect, unless they cancel it.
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

// MyPasskey is one of the person's passkeys.
type MyPasskey struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	AddedAt    time.Time  `json:"added_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

// PasskeyAddStart is POST /me/passkeys/begin: the browser's options for making a passkey, and
// the ceremony to finish it with.
type PasskeyAddStart struct {
	Ceremony string          `json:"ceremony"`
	Options  json.RawMessage `json:"options"`
}

// PasskeyAddRequest is POST /me/passkeys/finish: the new passkey the browser made.
type PasskeyAddRequest struct {
	Ceremony   string          `json:"ceremony"`
	Credential json.RawMessage `json:"credential"`
}

// RenamePasskeyRequest is POST /me/passkeys/{id}/name.
type RenamePasskeyRequest struct {
	Name string `json:"name"`
}

// SetPasswordRequest is PUT /me/password: at least ten characters.
type SetPasswordRequest struct {
	Password string `json:"password"`
}

// AppSetup is POST /me/app: a new authenticator app's QR code (an SVG), the link it holds, and
// the key to type into an app that cannot scan it. The app is set up once a code from it is
// sent to POST /me/app/code.
type AppSetup struct {
	QR  string `json:"qr"`
	URI string `json:"uri"`
	Key string `json:"key"`
}

// AppCodeRequest is a code from the person's authenticator app: POST /me/app/code to finish
// setting it up, and POST /me/confirm/app with For to confirm it's them.
type AppCodeRequest struct {
	Code string `json:"code"`
	For  string `json:"for,omitempty"`
}

// RecoveryCodes is POST /me/recovery-codes: a new set, shown once, replacing any older ones.
type RecoveryCodes struct {
	Codes []string `json:"codes"`
}

var _ = more.addWire(MySecurity{}, MyPasskey{}, PasskeyAddStart{}, PasskeyAddRequest{}, RenamePasskeyRequest{},
	SetPasswordRequest{}, AppSetup{}, AppCodeRequest{}, RecoveryCodes{})
