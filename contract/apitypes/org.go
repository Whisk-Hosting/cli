package apitypes

import (
	"encoding/json"
	"time"

	werrors "github.com/whisk-run/contract/errors"
)

type DeletedApp struct {
	ID        string    `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	DeletedAt time.Time `json:"deleted_at"`
	ReleaseAt time.Time `json:"release_at"`
}

type Branch struct {
	Name    string `json:"name"`
	Commit  string `json:"commit"`
	Default bool   `json:"default"`
	Preview string `json:"preview,omitempty"`
}

type StartPreviewRequest struct {
	Branch string `json:"branch"`
}

type StartedPreview struct {
	Environment Environment `json:"environment"`
	Deploy      Deploy      `json:"deploy"`
}

type OrgDomain struct {
	ID          string         `json:"id"`
	Domain      string         `json:"domain"`
	Verified    bool           `json:"verified"`
	TXTRecord   string         `json:"txt_record,omitempty"`
	TXTValue    string         `json:"txt_value,omitempty"`
	CNAMERecord string         `json:"cname_record,omitempty"`
	CNAMETarget string         `json:"cname_target,omitempty"`
	Addresses   []string       `json:"addresses,omitempty"`
	Apps        []OrgDomainApp `json:"apps"`
	CreatedAt   time.Time      `json:"created_at"`
}

type OrgDomainApp struct {
	App      string `json:"app"`
	Hostname string `json:"hostname"`
	URL      string `json:"url"`
}

type OrgDomainRequest struct {
	Domain string `json:"domain"`
}

type MintedToken struct {
	Token Token  `json:"token"`
	Value string `json:"value"`
}

type Demo struct {
	ID           string       `json:"id"`
	Org          string       `json:"org"`
	App          string       `json:"app"`
	AppName      string       `json:"app_name"`
	AppURL       string       `json:"app_url"`
	Company      string       `json:"company"`
	Domain       string       `json:"domain"`
	EndsAt       *time.Time   `json:"ends_at,omitempty"`
	OnceCents    int64        `json:"once_cents"`
	MonthlyCents int64        `json:"monthly_cents"`
	PaidCents    int64        `json:"paid_cents"`
	URL          string       `json:"url"`
	MadeBy       string       `json:"made_by"`
	MadeAt       time.Time    `json:"made_at"`
	People       []DemoPerson `json:"people"`
	Copies       []DemoCopy   `json:"copies"`
}

type DemoRequest struct {
	Company      string `json:"company"`
	Domain       string `json:"domain"`
	EndsAt       string `json:"ends_at,omitempty"`
	OnceCents    int64  `json:"once_cents,omitempty"`
	MonthlyCents int64  `json:"monthly_cents,omitempty"`
}

type DemoPeopleRequest struct {
	Email string `json:"email"`
}

type DemoPerson struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Status    string    `json:"status"`
	InvitedAt time.Time `json:"invited_at"`
	InviteURL string    `json:"invite_url,omitempty"`
}

type DemoCopyStatus string

const (
	DemoCopyPaying  DemoCopyStatus = "paying"
	DemoCopyExpired DemoCopyStatus = "expired"
	DemoCopyQueued  DemoCopyStatus = "queued"
	DemoCopyRunning DemoCopyStatus = "running"
	DemoCopyDone    DemoCopyStatus = "done"
	DemoCopyFailed  DemoCopyStatus = "failed"
)

type DemoLicence string

const (
	LicenceActive  DemoLicence = "active"
	LicencePastDue DemoLicence = "past_due"
	LicenceEnding  DemoLicence = "ending"
	LicenceEnded   DemoLicence = "ended"
)

type DemoCopyStep string

const (
	DemoStepApp      DemoCopyStep = "app"
	DemoStepCode     DemoCopyStep = "code"
	DemoStepSecrets  DemoCopyStep = "secrets"
	DemoStepFiles    DemoCopyStep = "files"
	DemoStepDatabase DemoCopyStep = "database"
	DemoStepDone     DemoCopyStep = "done"
)

type DemoCopy struct {
	ID         string          `json:"id"`
	Org        string          `json:"org"`
	OrgName    string          `json:"org_name"`
	App        string          `json:"app,omitempty"`
	AppURL     string          `json:"app_url,omitempty"`
	MadeBy     string          `json:"made_by"`
	Data       bool            `json:"data"`
	Keep       bool            `json:"keep"`
	Status     DemoCopyStatus  `json:"status"`
	Step       DemoCopyStep    `json:"step"`
	Error      *werrors.Detail `json:"error,omitempty"`
	SecretsURL string          `json:"secrets_url,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
	DoneAt     *time.Time      `json:"done_at,omitempty"`

	CheckoutURL  string      `json:"checkout_url,omitempty"`
	OnceCents    int64       `json:"once_cents,omitempty"`
	MonthlyCents int64       `json:"monthly_cents,omitempty"`
	PaidCents    int64       `json:"paid_cents,omitempty"`
	Licence      DemoLicence `json:"licence,omitempty"`
	LicenceUntil *time.Time  `json:"licence_until,omitempty"`
}

type DemoOffer struct {
	App          string          `json:"app"`
	AppName      string          `json:"app_name"`
	AppURL       string          `json:"app_url"`
	Business     string          `json:"business"`
	Company      string          `json:"company"`
	CompanySlug  string          `json:"company_slug"`
	Domain       string          `json:"domain"`
	MadeBy       string          `json:"made_by"`
	Email        string          `json:"email"`
	OnceCents    int64           `json:"once_cents"`
	MonthlyCents int64           `json:"monthly_cents"`
	Owned        []DemoBusiness  `json:"owned"`
	CanCopy      bool            `json:"can_copy"`
	Refusal      *werrors.Detail `json:"refusal,omitempty"`
}

type DemoBusiness struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
	Free bool   `json:"free,omitempty"`
}

type DemoCopyRequest struct {
	Org      string           `json:"org,omitempty"`
	Business *NewDemoBusiness `json:"business,omitempty"`
	Data     bool             `json:"data"`
	Keep     bool             `json:"keep"`
}

type NewDemoBusiness struct {
	Name string `json:"name"`
	Slug string `json:"slug,omitempty"`
}

type NotificationChannel string

const (
	ChannelEmail   NotificationChannel = "email"
	ChannelSlack   NotificationChannel = "slack"
	ChannelWebhook NotificationChannel = "webhook"
)

type OrgSettings struct {
	Notifications    map[string][]NotificationChannel `json:"notifications"`
	SlackWebhookSet  bool                             `json:"slack_webhook_set"`
	WebhookURL       string                           `json:"webhook_url,omitempty"`
	InvoiceEmail     string                           `json:"invoice_email,omitempty"`
	SSO              SSOSettings                      `json:"sso"`
	PasskeysRequired bool                             `json:"passkeys_required"`
	DBAccess         bool                             `json:"db_access"`
	SpendCapCents    int64                            `json:"spend_cap_cents"`
	NotEmailed       []string                         `json:"not_emailed,omitempty"`
	LogHiding        LogHiding                        `json:"log_hiding"`
}

type LogHiding struct {
	Fields         []string `json:"fields"`
	Patterns       []string `json:"patterns"`
	CardNumbers    bool     `json:"card_numbers"`
	EmailAddresses bool     `json:"email_addresses"`
}

type SSOSettings struct {
	Enabled     bool       `json:"enabled"`
	Issuer      string     `json:"issuer,omitempty"`
	ClientID    string     `json:"client_id,omitempty"`
	Domain      string     `json:"domain,omitempty"`
	Verified    bool       `json:"verified"`
	Record      *DNSRecord `json:"record,omitempty"`
	CallbackURL string     `json:"callback_url"`
}

type DNSRecord struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Value string `json:"value"`
	Host  string `json:"host,omitempty"`
}

type OrgSettingsRequest struct {
	Notifications    map[string][]NotificationChannel `json:"notifications,omitempty"`
	SlackWebhookURL  *string                          `json:"slack_webhook_url,omitempty"`
	WebhookURL       *string                          `json:"webhook_url,omitempty"`
	InvoiceEmail     *string                          `json:"invoice_email,omitempty"`
	SSO              *SSORequest                      `json:"sso,omitempty"`
	DBAccess         *bool                            `json:"db_access,omitempty"`
	PasskeysRequired *bool                            `json:"passkeys_required,omitempty"`
	SpendCapCents    *int64                           `json:"spend_cap_cents,omitempty"`
	LogHiding        *LogHiding                       `json:"log_hiding,omitempty"`
}

type SSORequest struct {
	Enabled      bool   `json:"enabled"`
	Issuer       string `json:"issuer"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret,omitempty"`
	Domain       string `json:"domain"`
}

type Preferences struct {
	Notifications    map[string]bool `json:"notifications"`
	TimeZone         string          `json:"time_zone"`
	DetectedTimeZone string          `json:"detected_time_zone,omitempty"`
	NotEmailed       []string        `json:"not_emailed,omitempty"`
}

type Trust struct {
	Statement       string       `json:"statement"`
	StatementPDFURL string       `json:"statement_pdf_url,omitempty"`
	Backups         TrustBackups `json:"backups"`
	Access          TrustAccess  `json:"access"`
	Status          TrustStatus  `json:"status"`
}

type TrustBackups struct {
	LastContinuousAt *time.Time `json:"last_continuous_at,omitempty"`
}

type TrustAccess struct {
	Members int `json:"members"`
	Guests  int `json:"guests"`
}

type TrustStatus struct {
	URL string `json:"url,omitempty"`
}

type ExportStatus string

const (
	ExportQueued  ExportStatus = "queued"
	ExportRunning ExportStatus = "running"
	ExportDone    ExportStatus = "done"
	ExportFailed  ExportStatus = "failed"
	ExportExpired ExportStatus = "expired"
)

type Export struct {
	ID           string          `json:"id"`
	Status       ExportStatus    `json:"status"`
	RequestedBy  string          `json:"requested_by"`
	CreatedAt    time.Time       `json:"created_at"`
	StartedAt    time.Time       `json:"started_at,omitzero"`
	FinishedAt   time.Time       `json:"finished_at,omitzero"`
	ExpiresAt    time.Time       `json:"expires_at,omitzero"`
	Bytes        int64           `json:"bytes"`
	Contents     map[string]any  `json:"contents"`
	Error        *werrors.Detail `json:"error,omitempty"`
	URL          string          `json:"url,omitempty"`
	URLExpiresAt time.Time       `json:"url_expires_at,omitzero"`
}

type AccountExport struct {
	ExportedAt  time.Time          `json:"exported_at"`
	Profile     ExportProfile      `json:"profile"`
	Memberships []ExportMembership `json:"memberships"`
	Sessions    []ExportSession    `json:"sessions"`
	Passkeys    []ExportPasskey    `json:"passkeys"`
	Tokens      []ExportToken      `json:"tokens"`
	Audit       []ExportAuditEvent `json:"audit"`
	Feedback    []ExportFeedback   `json:"feedback"`
}

type ExportProfile struct {
	ID            string          `json:"id"`
	Email         string          `json:"email"`
	Name          string          `json:"name"`
	IsOperator    bool            `json:"is_operator"`
	HasPassword   bool            `json:"has_password"`
	Preferences   json.RawMessage `json:"preferences"`
	CreatedAt     time.Time       `json:"created_at"`
	FirstSignInAt *time.Time      `json:"first_sign_in_at"`
	LastSignInAt  *time.Time      `json:"last_sign_in_at"`
}

type ExportMembership struct {
	OrgID     string       `json:"org_id"`
	OrgSlug   string       `json:"org_slug"`
	OrgName   string       `json:"org_name"`
	Role      Role         `json:"role"`
	Kind      MemberKind   `json:"kind"`
	Status    MemberStatus `json:"status"`
	CreatedAt time.Time    `json:"created_at"`
}

type ExportSession struct {
	ID         string       `json:"id"`
	Method     SignInMethod `json:"method"`
	IP         string       `json:"ip"`
	UserAgent  string       `json:"user_agent"`
	CreatedAt  time.Time    `json:"created_at"`
	LastSeenAt time.Time    `json:"last_seen_at"`
	ExpiresAt  time.Time    `json:"expires_at"`
	RevokedAt  *time.Time   `json:"revoked_at"`
}

type ExportPasskey struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

type ExportToken struct {
	ID         string     `json:"id"`
	Kind       string     `json:"kind"`
	OrgID      string     `json:"org_id"`
	Label      string     `json:"label"`
	DeviceName string     `json:"device_name"`
	Scopes     []string   `json:"scopes"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	ExpiresAt  *time.Time `json:"expires_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
}

type ExportAuditEvent struct {
	ID         string          `json:"id"`
	OrgID      string          `json:"org_id"`
	ActorKind  ActorKind       `json:"actor_kind"`
	ActorID    string          `json:"actor_id"`
	Action     string          `json:"action"`
	TargetKind string          `json:"target_kind"`
	TargetID   string          `json:"target_id"`
	Before     json.RawMessage `json:"before,omitempty"`
	After      json.RawMessage `json:"after,omitempty"`
	IP         string          `json:"ip"`
	At         time.Time       `json:"at"`
}

type ExportFeedback struct {
	ID        string         `json:"id"`
	Kind      FeedbackKind   `json:"kind"`
	Message   string         `json:"message"`
	Status    FeedbackStatus `json:"status"`
	CreatedAt time.Time      `json:"created_at"`
}

type LastOwnerOrg struct {
	Org         string `json:"org"`
	Name        string `json:"name"`
	PeopleURL   string `json:"people_url"`
	SettingsURL string `json:"settings_url"`
}

type PersonRequestStatus string

const (
	PersonRequestPending  PersonRequestStatus = "pending"
	PersonRequestApproved PersonRequestStatus = "approved"
	PersonRequestDeclined PersonRequestStatus = "declined"
	PersonRequestFailed   PersonRequestStatus = "failed"
	PersonRequestExpired  PersonRequestStatus = "expired"
)

type PersonRequestAskedOf string

const (
	AskedOfPerson PersonRequestAskedOf = "person"
	AskedOfOwners PersonRequestAskedOf = "owners"
)

type PersonRequest struct {
	ID        string               `json:"id"`
	Org       string               `json:"org"`
	App       string               `json:"app,omitempty"`
	Action    string               `json:"action"`
	Summary   []string             `json:"summary"`
	AskedBy   string               `json:"asked_by"`
	AskedFor  string               `json:"asked_for"`
	AskedOf   PersonRequestAskedOf `json:"asked_of"`
	Status    PersonRequestStatus  `json:"status"`
	DecidedBy string               `json:"decided_by,omitempty"`
	DecidedAt *time.Time           `json:"decided_at,omitempty"`
	Result    json.RawMessage      `json:"result,omitempty"`
	Error     *werrors.Detail      `json:"error,omitempty"`
	ExpiresAt time.Time            `json:"expires_at"`
	CreatedAt time.Time            `json:"created_at"`
	URL       string               `json:"url"`
}

type PersonRequestAnswer struct {
	Request PersonRequest `json:"request"`
}
