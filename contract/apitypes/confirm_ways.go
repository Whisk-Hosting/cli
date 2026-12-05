package apitypes

import "encoding/json"

type ConfirmWays struct {
	Passkey  bool   `json:"passkey"`
	App      bool   `json:"app"`
	Password bool   `json:"password"`
	Code     bool   `json:"code"`
	Company  bool   `json:"company"`
	Email    string `json:"email"`
	SignIn   string `json:"sign_in,omitempty"`
}

type ConfirmWaysQuery struct {
	For string `query:"for"`
}

type ConfirmPasswordRequest struct {
	Password string `json:"password"`
	For      string `json:"for,omitempty"`
}

type ConfirmPasskeyStartRequest struct {
	For string `json:"for,omitempty"`
}

type ConfirmPasskeyStart struct {
	Ceremony string          `json:"ceremony"`
	Options  json.RawMessage `json:"options"`
}

type ConfirmPasskeyRequest struct {
	Ceremony   string          `json:"ceremony"`
	Credential json.RawMessage `json:"credential"`
	For        string          `json:"for,omitempty"`
}

var _ = more.addWire(ConfirmWays{}, ConfirmWaysQuery{}, ConfirmPasswordRequest{}, ConfirmPasskeyStartRequest{}, ConfirmPasskeyStart{}, ConfirmPasskeyRequest{})
