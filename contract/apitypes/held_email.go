package apitypes

import "time"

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
