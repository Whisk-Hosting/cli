package apitypes

import "time"

type CdnStatus string

const (
	CdnOff       CdnStatus = "off"
	CdnStarting  CdnStatus = "starting"
	CdnSwitching CdnStatus = "switching"
	CdnLive      CdnStatus = "live"
	CdnStopping  CdnStatus = "stopping"
)

type CdnDirectReason string

const (
	CdnThrough  CdnDirectReason = ""
	CdnBare     CdnDirectReason = "bare"
	CdnBusiness CdnDirectReason = "business"
	CdnPreview  CdnDirectReason = "preview"
)

type CdnHostname struct {
	Hostname   string          `json:"hostname"`
	ThroughCDN bool            `json:"through_cdn"`
	Reason     CdnDirectReason `json:"reason"`
}

type AppCdn struct {
	Included        bool          `json:"included"`
	Available       bool          `json:"available"`
	On              bool          `json:"on"`
	Status          CdnStatus     `json:"status"`
	Error           string        `json:"error"`
	Since           *time.Time    `json:"since,omitempty"`
	ZoneHost        string        `json:"zone_host"`
	Hostnames       []CdnHostname `json:"hostnames"`
	TrafficBytes    int64         `json:"traffic_bytes"`
	OrgTrafficBytes int64         `json:"org_traffic_bytes"`
	AllowanceBytes  int64         `json:"allowance_bytes"`
}

type GitHubRepo struct {
	ID        int64  `json:"id"`
	FullName  string `json:"full_name"`
	Private   bool   `json:"private"`
	HTMLURL   string `json:"html_url"`
	LinkedApp string `json:"linked_app,omitempty"`
}

type GitHubInstallation struct {
	ID           int64        `json:"id"`
	Account      string       `json:"account"`
	AccountType  string       `json:"account_type"`
	SettingsURL  string       `json:"settings_url"`
	Repositories []GitHubRepo `json:"repositories"`
	Problem      string       `json:"problem,omitempty"`
}

type GitHubOverview struct {
	SetUp         bool                 `json:"set_up"`
	Installations []GitHubInstallation `json:"installations"`
}

type GitHubBranchState string

const (
	BranchInSync  GitHubBranchState = "in_sync"
	BranchWaiting GitHubBranchState = "waiting"
	BranchRefused GitHubBranchState = "refused"
)

type GitHubBranch struct {
	Name   string            `json:"name"`
	Whisk  string            `json:"whisk,omitempty"`
	GitHub string            `json:"github,omitempty"`
	State  GitHubBranchState `json:"state"`
}

type GitHubLinkStatus string

const (
	GitHubLinkActive GitHubLinkStatus = "active"
	GitHubLinkBroken GitHubLinkStatus = "broken"
)

type GitHubLink struct {
	Repo      string           `json:"repo"`
	HTMLURL   string           `json:"html_url"`
	Status    GitHubLinkStatus `json:"status"`
	Problem   string           `json:"problem,omitempty"`
	SyncedAt  *time.Time       `json:"synced_at,omitempty"`
	CreatedAt time.Time        `json:"created_at"`
	Branches  []GitHubBranch   `json:"branches"`
}
