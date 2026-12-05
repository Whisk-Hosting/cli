package apitypes

import "time"

type AppManaged struct {
	Product  string            `json:"product"`
	Name     string            `json:"name"`
	Variant  string            `json:"variant,omitempty"`
	Release  *ManagedRelease   `json:"release,omitempty"`
	Settings map[string]string `json:"settings"`
	Links    map[string]string `json:"links"`
	Held     bool              `json:"held"`
}

type AppFork struct {
	Product             string `json:"product"`
	Name                string `json:"name"`
	Branch              string `json:"branch"`
	Release             int    `json:"release"`
	Newest              int    `json:"newest"`
	Behind              int    `json:"behind"`
	Version             string `json:"version,omitempty"`
	NewestVersion       string `json:"newest_version,omitempty"`
	Changed             bool   `json:"changed"`
	Channel             string `json:"channel"`
	HostingIncluded     bool   `json:"hosting_included,omitempty"`
	IncludedMemoryBytes int64  `json:"included_memory_bytes,omitempty"`
}

type ForkUpdate struct {
	App     App     `json:"app"`
	Deploy  *Deploy `json:"deploy,omitempty"`
	Updated bool    `json:"updated"`
}

type ForkChanges struct {
	Commit     string           `json:"commit"`
	Release    int              `json:"release"`
	Changes    []ForkChange     `json:"changes"`
	Unreadable []ForkUnreadable `json:"unreadable"`
	Uncovered  []string         `json:"uncovered"`
}

type ForkChange struct {
	Name      string   `json:"name"`
	Asked     string   `json:"asked"`
	Touches   []string `json:"touches"`
	Checks    []string `json:"checks"`
	Unchanged []string `json:"unchanged"`
}

type ForkUnreadable struct {
	File     string        `json:"file"`
	Problems []ForkProblem `json:"problems"`
}

type ForkProblem struct {
	Line    int    `json:"line,omitempty"`
	Message string `json:"message"`
}

type ForkSuggestion struct {
	ID          string            `json:"id"`
	Change      string            `json:"change"`
	Asked       string            `json:"asked"`
	Files       []string          `json:"files"`
	Release     int               `json:"release"`
	Commit      string            `json:"commit"`
	Licence     SuggestionLicence `json:"licence"`
	Status      SuggestionStatus  `json:"status"`
	Reason      string            `json:"reason,omitempty"`
	TakenIn     int               `json:"taken_in,omitempty"`
	Moves       string            `json:"moves,omitempty"`
	SuggestedAt time.Time         `json:"suggested_at"`
	DecidedAt   *time.Time        `json:"decided_at,omitempty"`
}

type ForkSuggestions struct {
	Suggestions []ForkSuggestion `json:"suggestions"`
}

type ForkSuggestRequest struct {
	Change string `json:"change"`
}

type ForkDetail struct {
	File string `json:"file"`
	Line int    `json:"line,omitempty"`
	What string `json:"what"`
}

type SuggestionLicence string

const SuggestionMIT SuggestionLicence = "MIT"

type SuggestionStatus string

const (
	SuggestionOpen     SuggestionStatus = "open"
	SuggestionReplaced SuggestionStatus = "replaced"
	SuggestionDeclined SuggestionStatus = "declined"
	SuggestionTaken    SuggestionStatus = "taken"
)

type ManagedRelease struct {
	ID     string    `json:"id"`
	Commit string    `json:"commit"`
	LiveAt time.Time `json:"live_at"`
}

type ManagedVariant struct {
	Name     string   `json:"name"`
	Title    string   `json:"title"`
	Settings []string `json:"settings"`
}

type ProductKind string

const (
	ProductManaged ProductKind = "managed"
	ProductForks   ProductKind = "forks"
)

type ManagedProduct struct {
	Slug        string           `json:"slug"`
	Name        string           `json:"name"`
	Kind        ProductKind      `json:"kind,omitempty"`
	Variants    []ManagedVariant `json:"variants"`
	Settings    []string         `json:"settings"`
	Links       []string         `json:"links"`
	LinkKey     string           `json:"link_key,omitempty"`
	MonthCents  *int64           `json:"month_cents,omitempty"`
	FreeMonth   bool             `json:"free_month,omitempty"`
	Available   bool             `json:"available"`
	Unavailable string           `json:"unavailable,omitempty"`
}

type Managed struct {
	Products []ManagedProduct `json:"products"`
	Copies   []App            `json:"copies"`
	Forks    []App            `json:"forks"`
}

type ManagedAddRequest struct {
	Product  string            `json:"product"`
	Variant  string            `json:"variant,omitempty"`
	Links    map[string]string `json:"links"`
	Settings map[string]string `json:"settings,omitempty"`
	Channel  string            `json:"channel,omitempty"`
}

type ForkChannelRequest struct {
	Channel string `json:"channel"`
}

type ManagedSettingsRequest struct {
	Settings map[string]string `json:"settings"`
}

type LinkRequest struct {
	App string `json:"app"`
}
