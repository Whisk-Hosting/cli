package inbound

import (
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"time"
)

const PlanFeature = "inbox"

const (
	MaxMessageBytes = 25 << 20
	MaxAttachments  = 50
	MaxBodyBytes    = 1 << 20
	PerMinute       = 30
	PerDay          = 1000
	BytesPerDay     = 1 << 30
	MaxApps         = 5
)

const (
	ReasonTooLarge         = "too_large"
	ReasonRateLimited      = "rate_limited"
	ReasonDailyBytes       = "daily_size_limit"
	ReasonSenderNotAllowed = "sender_not_allowed"
	ReasonUnreadable       = "unreadable"
	ReasonPaused           = "business_paused"
	ReasonNotOnPlan        = "not_on_plan"
)

func Dropped(reason string) bool {
	switch reason {
	case ReasonTooLarge, ReasonRateLimited, ReasonDailyBytes, ReasonSenderNotAllowed, ReasonUnreadable, ReasonPaused, ReasonNotOnPlan:
		return true
	}
	return false
}

const SourceName = "inbox"

const Preset = "email"

func Address(app, org, domain string) string {
	return app + "." + org + "@" + strings.ToLower(domain)
}

type Target struct {
	Address  string
	Org, App string
	Domain   string
	Tag      string
}

var slug = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

func Route(recipients []string, receiving string) []Target {
	receiving = strings.ToLower(strings.TrimSuffix(receiving, "."))
	out := []Target{}
	for _, r := range recipients {
		addr := bare(r)
		at := strings.LastIndexByte(addr, '@')
		if at <= 0 || at == len(addr)-1 {
			continue
		}
		local, domain := addr[:at], addr[at+1:]
		tag := ""
		if plus := strings.IndexByte(local, '+'); plus >= 0 {
			local, tag = local[:plus], local[plus+1:]
		}
		t := Target{Address: addr, Tag: tag}
		if domain == receiving {
			app, org, ok := strings.Cut(local, ".")
			if !ok || !slug.MatchString(app) || !slug.MatchString(org) {
				continue
			}
			t.App, t.Org = app, org
		} else {
			t.Domain = domain
		}
		if slices.ContainsFunc(out, func(o Target) bool { return o.Address == t.Address }) {
			continue
		}
		out = append(out, t)
	}
	return out
}

func bare(s string) string {
	s = strings.TrimSpace(s)
	if a, err := mail.ParseAddress(s); err == nil {
		s = a.Address
	}
	return strings.ToLower(strings.Trim(s, "<>"))
}

func Allowed(allow []string, from, dmarc string) bool {
	if len(allow) == 0 {
		return true
	}
	if strings.EqualFold(dmarc, "fail") {
		return false
	}
	addr := bare(from)
	at := strings.LastIndexByte(addr, '@')
	if at <= 0 {
		return false
	}
	for _, a := range allow {
		a = strings.ToLower(strings.TrimSpace(a))
		if a == addr || (strings.HasPrefix(a, "@") && a == addr[at:]) {
			return true
		}
	}
	return false
}

type Counts struct {
	LastMinute int
	Today      int
	BytesToday int64
}

type Admission struct {
	Bytes     int64
	From      string
	DMARC     string
	AllowFrom []string
	Paused    bool
	NotOnPlan bool
	Counts    Counts
}

func Admit(a Admission) string {
	switch {
	case a.Bytes > MaxMessageBytes:
		return ReasonTooLarge
	case a.Paused:
		return ReasonPaused
	case a.NotOnPlan:
		return ReasonNotOnPlan
	case !Allowed(a.AllowFrom, a.From, a.DMARC):
		return ReasonSenderNotAllowed
	case a.Counts.LastMinute >= PerMinute, a.Counts.Today >= PerDay:
		return ReasonRateLimited
	case a.Counts.BytesToday+a.Bytes > BytesPerDay:
		return ReasonDailyBytes
	}
	return ""
}

type File struct {
	UploadID    string `json:"upload_id"`
	Key         string `json:"key"`
	Bytes       int64  `json:"bytes"`
	ContentType string `json:"content_type"`
}

type AttachmentFile struct {
	File
	Filename  string `json:"filename"`
	ContentID string `json:"content_id,omitempty"`
	Inline    bool   `json:"inline"`
}

type Delivery struct {
	MessageID          string            `json:"message_id"`
	From               string            `json:"from"`
	FromAddress        string            `json:"from_address"`
	To                 []string          `json:"to"`
	Cc                 []string          `json:"cc"`
	ReplyTo            string            `json:"reply_to,omitempty"`
	Recipient          string            `json:"recipient"`
	Tag                string            `json:"tag,omitempty"`
	Subject            string            `json:"subject"`
	Date               *time.Time        `json:"date,omitempty"`
	InReplyTo          string            `json:"in_reply_to,omitempty"`
	References         []string          `json:"references"`
	Text               string            `json:"text"`
	HTML               string            `json:"html"`
	TextTruncated      bool              `json:"text_truncated"`
	HTMLTruncated      bool              `json:"html_truncated"`
	Authentication     map[string]string `json:"authentication,omitempty"`
	Raw                File              `json:"raw"`
	Attachments        []AttachmentFile  `json:"attachments"`
	AttachmentsOmitted int               `json:"attachments_omitted,omitempty"`
	ReceivedAt         time.Time         `json:"received_at"`
}

func Build(m Message, t Target, raw File, files []File, auth map[string]string, receivedAt time.Time) Delivery {
	d := Delivery{
		MessageID: m.MessageID, From: m.From, FromAddress: bare(m.From), To: orEmpty(m.To), Cc: orEmpty(m.Cc),
		ReplyTo: m.ReplyTo, Recipient: t.Address, Tag: t.Tag, Subject: m.Subject, InReplyTo: m.InReplyTo,
		References: orEmpty(m.References), Raw: raw, Attachments: []AttachmentFile{}, ReceivedAt: receivedAt.UTC(),
	}
	if !m.Date.IsZero() {
		at := m.Date.UTC()
		d.Date = &at
	}
	d.Text, d.TextTruncated = cut(m.Text, MaxBodyBytes)
	d.HTML, d.HTMLTruncated = cut(m.HTML, MaxBodyBytes)
	for i, a := range m.Attachments {
		if i >= len(files) {
			d.AttachmentsOmitted = len(m.Attachments) - len(files)
			break
		}
		d.Attachments = append(d.Attachments, AttachmentFile{File: files[i], Filename: a.Filename, ContentID: a.ContentID, Inline: a.Inline})
	}
	if len(auth) > 0 {
		d.Authentication = auth
	}
	return d
}

func cut(s string, n int) (string, bool) {
	if len(s) <= n {
		return s, false
	}
	return s[:runeStart(s, n)], true
}

func runeStart(s string, n int) int {
	if n > 0 && n < len(s) && s[n]&0xC0 == 0x80 {
		return runeStart(s, n-1)
	}
	return n
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
