package apitypes

import "time"

// HeldEmail is a message a preview held from everyone outside the business's team, kept for the
// team to open: GET /v1/orgs/{org}/apps/{app}/email/held lists them without their bodies, and
// GET …/email/held/{id} answers one with them. Held are the recipients it was not sent to;
// Attachments counts the files it carried, which are not kept.
type HeldEmail struct {
	ID          string    `json:"id"`
	Environment string    `json:"environment"`
	Held        []string  `json:"held"`
	From        string    `json:"from"`
	Subject     string    `json:"subject"`
	Text        string    `json:"text,omitempty"`
	HTML        string    `json:"html,omitempty"`
	Attachments int       `json:"attachments"`
	KeptAt      time.Time `json:"kept_at"`
}

var _ = more.addWire(HeldEmail{})
