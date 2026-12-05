package apitypes

import "time"

type EmailSent struct {
	ID         string    `json:"id"`
	ProviderID string    `json:"provider_id,omitempty"`
	Recipients int       `json:"recipients"`
	Held       []string  `json:"held,omitempty"`
	HeldID     string    `json:"held_id,omitempty"`
	SentAt     time.Time `json:"sent_at"`
}

type SendEmailRequest struct {
	To          any               `json:"to"`
	From        string            `json:"from"`
	Subject     string            `json:"subject"`
	HTML        string            `json:"html"`
	Text        string            `json:"text"`
	ReplyTo     string            `json:"reply_to"`
	Attachments []EmailAttachment `json:"attachments"`
}

var _ = more.addWire(EmailSent{}, SendEmailRequest{})
