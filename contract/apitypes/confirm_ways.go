package apitypes

import "encoding/json"

// Confirming it's you is one flow wherever it is asked (CONTROL-PLANE.md §4.2, "Confirming in
// place"): the dashboard's ConfirmIt, on the page that asked or on /confirm for the sign-in
// host. For is what the confirmation is for, sent on every confirm route: "" or "access" for a
// decision that needs a confirmed session, "change" for a change to how the person signs in,
// which takes a way other than the one the session signed in with when they have another.

// ConfirmWays is GET /me/confirm/ways?for=: the ways this person may confirm with now, the
// address a code goes to, and, for someone whose company signs them in, where to confirm.
type ConfirmWays struct {
	Passkey  bool   `json:"passkey"`
	App      bool   `json:"app"`
	Password bool   `json:"password"`
	Code     bool   `json:"code"`
	Company  bool   `json:"company"`
	Email    string `json:"email"`
	SignIn   string `json:"sign_in,omitempty"`
}

// ConfirmWaysQuery is what GET /me/confirm/ways?for= asks about.
type ConfirmWaysQuery struct {
	For string `query:"for"`
}

// ConfirmPasswordRequest is POST /me/confirm/password: the person's password, for a change to how
// they sign in. A password never confirms a decision.
type ConfirmPasswordRequest struct {
	Password string `json:"password"`
	For      string `json:"for,omitempty"`
}

// ConfirmPasskeyStartRequest is POST /me/confirm/passkey/begin.
type ConfirmPasskeyStartRequest struct {
	For string `json:"for,omitempty"`
}

// ConfirmPasskeyStart answers it: the ceremony and the WebAuthn request options, offering only
// the person's own passkeys.
type ConfirmPasskeyStart struct {
	Ceremony string          `json:"ceremony"`
	Options  json.RawMessage `json:"options"`
}

// ConfirmPasskeyRequest is POST /me/confirm/passkey/finish: the ceremony and the passkey's
// answer, as the browser gave it.
type ConfirmPasskeyRequest struct {
	Ceremony   string          `json:"ceremony"`
	Credential json.RawMessage `json:"credential"`
	For        string          `json:"for,omitempty"`
}

var _ = more.addWire(ConfirmWays{}, ConfirmWaysQuery{}, ConfirmPasswordRequest{}, ConfirmPasskeyStartRequest{}, ConfirmPasskeyStart{}, ConfirmPasskeyRequest{})
