package apitypes

import (
	"time"
)

type FeedbackKind string

const (
	FeedbackBug        FeedbackKind = "bug"
	FeedbackDifficulty FeedbackKind = "difficulty"
	FeedbackIdea       FeedbackKind = "idea"
	FeedbackPraise     FeedbackKind = "praise"
)

type FeedbackStatus string

const (
	FeedbackOpen     FeedbackStatus = "open"
	FeedbackResolved FeedbackStatus = "resolved"
)

type OwnFeedback struct {
	ID         string            `json:"id"`
	Kind       FeedbackKind      `json:"kind"`
	Message    string            `json:"message"`
	Status     FeedbackStatus    `json:"status"`
	Org        string            `json:"org,omitempty"`
	App        string            `json:"app,omitempty"`
	SentByYou  bool              `json:"sent_by_you"`
	Context    map[string]string `json:"context"`
	Redacted   int               `json:"redacted"`
	CreatedAt  time.Time         `json:"created_at"`
	ResolvedAt *time.Time        `json:"resolved_at,omitempty"`
	Note       string            `json:"note,omitempty"`
}

type OwnFeedbackPage struct {
	Items      []OwnFeedback `json:"items"`
	NextCursor string        `json:"next_cursor"`
}

type FeedbackReceipt struct {
	ID        string       `json:"id"`
	Kind      FeedbackKind `json:"kind"`
	Org       string       `json:"org,omitempty"`
	App       string       `json:"app,omitempty"`
	Redacted  int          `json:"redacted"`
	CreatedAt time.Time    `json:"created_at"`
	Message   string       `json:"message"`
}
