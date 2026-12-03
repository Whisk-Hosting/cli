// Package apitypes is the JSON the Whisk API answers with and accepts (CONTROL-PLANE.md §5): the
// one definition the control plane serves, the CLI decodes and the dashboard's TypeScript is
// generated from (typescript.go). Times are RFC 3339; a field marked omitempty is absent when
// empty.
package apitypes

import (
	"time"

	werrors "github.com/whisk-run/contract/errors"
	"github.com/whisk-run/contract/status"
)

// Page wraps every list: items and the cursor for the next page ("" at the end).
type Page[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"`
}

// Org is an organization. Role is the caller's role when they are a member.
type Org struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
	Plan string `json:"plan"`
	// PlanName is the plan's name as customers read it, the same one its emails and invoices
	// use. A plan id is never a label: a version no longer sold has an id such as starter-1.
	PlanName    string         `json:"plan_name,omitempty"`
	Status      status.Org     `json:"status"` // pending | active | frozen | shredding | shredded
	Region      string         `json:"region"`
	Role        Role           `json:"role,omitempty"`
	Kind        MemberKind     `json:"kind,omitempty"` // for the caller
	ConfirmedAt *time.Time     `json:"confirmed_at,omitempty"`
	ExpiresAt   *time.Time     `json:"expires_at,omitempty"` // pending orgs
	Settings    map[string]any `json:"settings"`
	Limits      map[string]any `json:"limits"` // the plan's limits
	CreatedAt   time.Time      `json:"created_at"`
	// Timeline is where the org stands on the payment timeline (CONTROL-PLANE.md §6.15).
	Timeline Timeline `json:"timeline"`
	// DataKey says whether the org still holds its data key, on the platform team's list.
	DataKey *bool `json:"data_key,omitempty"`
	// Comp is the org's comp while it is in force (CONTROL-PLANE.md §6.15), on the platform
	// team's list.
	Comp *Comp `json:"comp,omitempty"`
	// Support is the caller's open support access, when that is how they are reading the org.
	Support *Support `json:"support,omitempty"`
	// UnderReview is set while an abuse hold waits for Whisk's review (CONTROL-PLANE.md §6.27).
	UnderReview bool `json:"under_review,omitempty"`
	// WhiskOwn is set on one of Whisk's own businesses, which is never billed
	// (CONTROL-PLANE.md §6.15 "Whisk's own businesses").
	WhiskOwn bool `json:"whisk_own,omitempty"`
}

// User is a person.
type User struct {
	ID         string `json:"id"`
	Email      string `json:"email"`
	Name       string `json:"name"`
	IsOperator bool   `json:"is_operator,omitempty"`
}

// Member is a membership with the person.
type Member struct {
	ID        string       `json:"id"`
	UserID    string       `json:"user_id"`
	Email     string       `json:"email"`
	Name      string       `json:"name"`
	Role      Role         `json:"role"`
	Kind      MemberKind   `json:"kind"`
	Status    MemberStatus `json:"status"`
	Groups    []string     `json:"groups"` // group IDs
	InvitedBy string       `json:"invited_by,omitempty"`
	InviteURL string       `json:"invite_url,omitempty"` // while invited: the link the person redeems
	CreatedAt time.Time    `json:"created_at"`
}

// Group is a named set of members.
type Group struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Members   []string  `json:"members"` // user IDs
	CreatedAt time.Time `json:"created_at"`
}

// App is an application. Status is the stored status; State is the human word the
// dashboard shows (DASHBOARD.md §7): new | running | sleeping | starting | broken | blocked.
type App struct {
	ID                 string     `json:"id"`
	OrgID              string     `json:"org_id"`
	Slug               string     `json:"slug"`
	Name               string     `json:"name"`
	Hostname           string     `json:"hostname"`
	URL                string     `json:"url"`
	Region             string     `json:"region"`
	Status             status.App `json:"status"`
	State              AppState   `json:"state"`
	AlwaysOn           bool       `json:"always_on"`
	ConventionsVersion int        `json:"conventions_version"`
	CurrentDeployID    string     `json:"current_deploy_id,omitempty"`
	GitURL             string     `json:"git_url"`
	NodeID             string     `json:"node_id,omitempty"`
	UnsetSecrets       []string   `json:"unset_secrets"` // declared by the manifest, no value yet
	Memory             *AppMemory `json:"memory,omitempty"`
	Start              *AppStart  `json:"start,omitempty"`
	LastDeployAt       *time.Time `json:"last_deploy_at,omitempty"`
	// Problem is why the app is broken (its container exited after going live) or why its
	// last wake in the past day failed; absent when neither (CONTROL-PLANE.md §6.5).
	Problem *AppProblem `json:"problem,omitempty"`
	// Promoted is set while the app is a Promoted app, absent when it is not one
	// (CONTROL-PLANE.md §6.15).
	Promoted *AppPromoted `json:"promoted,omitempty"`
	// Boosted is set while the app has Boost, absent when it has none (CONTROL-PLANE.md §6.15).
	Boosted *AppBoosted `json:"boosted,omitempty"`
	// Managed is set when the app is a copy of a product Whisk runs, absent otherwise
	// (MANAGED-APPS.md §10).
	Managed *AppManaged `json:"managed,omitempty"`
	// Fork is set when the app is a fork of a product, whose code is the business's own and
	// follows Whisk's releases, absent otherwise (FORKS.md §4).
	Fork *AppFork `json:"fork,omitempty"`
	// PausedAt is when a person paused the app, absent while it is not paused (MANAGED-APPS.md §4).
	PausedAt *time.Time `json:"paused_at,omitempty"`
	// NeedsUpgrade is set while the app is paused because its business runs more live apps than
	// its plan includes: it serves nobody, a push to it is stored and builds nothing, and room on
	// the plan or an owner making it the active app brings it back with what was pushed.
	NeedsUpgrade *AppNeedsUpgrade `json:"needs_upgrade,omitempty"`
	// Listing and Access are how the business's home lists the app and who can open it
	// (CONTRACT.md §3.4), sent on the home's apps only.
	Listing *AppListing `json:"listing,omitempty"`
	Access  *AppAccess  `json:"access,omitempty"`
	// ShotAt is when the picture of the app's page the home shows was taken, sent on the home's
	// apps that have one; GET /orgs/{org}/apps/{app}/shot answers it.
	ShotAt *time.Time `json:"shot_at,omitempty"`
	// Warnings, on the answer to creating an app, say what its first production deploy would be
	// refused for (FREE_APP_TAKEN, PLAN_LIMIT_APPS), so an agent learns it before building
	// anything; previews still deploy. Absent when it can publish.
	Warnings  []Warning `json:"warnings,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AppNeedsUpgrade is since when an app has been paused for want of room, and how many live apps
// its business's plan includes (0 on Free when another business holds its free app). While that
// is more than 0, an owner may make it the active app (POST /orgs/{org}/apps/{app}/active), which
// pauses the newest app that has room in its place.
type AppNeedsUpgrade struct {
	Since time.Time `json:"since"`
	Apps  int64     `json:"apps"`
}

// AppPromoted is when an app was made a Promoted app and by whom (a user id), and whether it is
// in force: false while the business's plan has no price for Promoted apps, when the app runs
// like any other and nothing is charged (CONTROL-PLANE.md §6.15).
type AppPromoted struct {
	Since   time.Time `json:"since"`
	By      string    `json:"by"`
	InForce bool      `json:"in_force"`
	// PaidUntil is the billing day the promotion is paid to, absent while nothing was charged;
	// EndsAt is when it stops, absent unless it was switched off with a billing month paid.
	PaidUntil *time.Time `json:"paid_until,omitempty"`
	EndsAt    *time.Time `json:"ends_at,omitempty"`
}

// AppBoosted is when an app was given Boost and by whom (a user id), whether it is in force
// (false while the business's plan has no price for Boost, or while the app is a Promoted app in
// force, which has more; Boost then adds and costs nothing), and how much memory it adds.
type AppBoosted struct {
	Since       time.Time `json:"since"`
	By          string    `json:"by"`
	InForce     bool      `json:"in_force"`
	MemoryBytes int64     `json:"memory_bytes"`
	// PaidUntil is the billing day Boost is paid to, absent while nothing was charged; EndsAt is
	// when it comes off, absent unless it was taken off with a billing month paid.
	PaidUntil *time.Time `json:"paid_until,omitempty"`
	EndsAt    *time.Time `json:"ends_at,omitempty"`
}

// AppProblem is the latest thing that stopped the app answering: CONTAINER_CRASHED with the
// exit code and last lines, or WAKE_TIMEOUT / WAKE_FAILED with the node's words.
type AppProblem struct {
	Code     string    `json:"code"`
	Message  string    `json:"message"`
	At       time.Time `json:"at"`
	ExitCode *int      `json:"exit_code,omitempty"`
	Log      []string  `json:"log,omitempty"`
}

// AppStart is the app's typical start: the median time its production container took to answer
// its health check over its last 10 starts (wakes and deploys), and how many starts that was.
// Absent until one is recorded (CONTROL-PLANE.md §6.5).
type AppStart struct {
	TypicalMS int64 `json:"typical_ms"`
	Count     int   `json:"count"`
}

// AppMemory is the app's memory as its node last reported it: the plan's limit, what the
// running container uses now, the most it used since it last started (files in /tmp count),
// and when it was last killed for going over the limit.
type AppMemory struct {
	LimitBytes        int64      `json:"limit_bytes"`
	UsedBytes         int64      `json:"used_bytes"`
	PeakBytes         int64      `json:"peak_bytes"`
	LastOutOfMemoryAt *time.Time `json:"last_out_of_memory_at,omitempty"`
}

// AppMemoryHistory is an app's memory over a window (CONTROL-PLANE.md §6.5 Memory): the most it
// used in each step and its limit then, oldest first, with no point for a step no node reported
// it in; its limit now; and when it was killed for going over in the window.
type AppMemoryHistory struct {
	From        time.Time        `json:"from"`
	To          time.Time        `json:"to"`
	StepSeconds int              `json:"step_seconds"`
	LimitBytes  int64            `json:"limit_bytes"`
	Points      []AppMemoryPoint `json:"points"`
	Kills       []time.Time      `json:"kills"`
}

// AppMemoryPoint is the most an app used in one step from At, and its limit then.
type AppMemoryPoint struct {
	At         time.Time `json:"at"`
	UsedBytes  int64     `json:"used_bytes"`
	LimitBytes int64     `json:"limit_bytes"`
}

// Environment is production or a preview.
type Environment struct {
	ID              string     `json:"id"`
	AppID           string     `json:"app_id"`
	Name            string     `json:"name"` // production | preview:<branch>
	Hostname        string     `json:"hostname"`
	URL             string     `json:"url"`
	HasDatabase     bool       `json:"has_database"`
	CurrentDeployID string     `json:"current_deploy_id,omitempty"`
	ExpiresAt       *time.Time `json:"expires_at,omitempty"`
	// Status is active or sleeping; a preview sleeps on its own (§6.5), production's follows
	// the app's state.
	Status    EnvironmentStatus `json:"status"`
	CreatedAt time.Time         `json:"created_at"`
}

// Build is one image build.
type Build struct {
	ID            string       `json:"id"`
	AppID         string       `json:"app_id"`
	EnvironmentID string       `json:"environment_id"`
	CommitSHA     string       `json:"commit_sha"`
	Branch        string       `json:"branch"`
	Message       string       `json:"message"` // the commit's subject line; "" when it had none
	Status        status.Build `json:"status"`
	Builder       string       `json:"builder"` // dockerfile | railpack
	ImageDigest   string       `json:"image_digest,omitempty"`
	// ImageFrom is the build whose image this one runs when its commit changed only whisk.yaml's
	// run-time settings, so nothing was built (CONTRACT.md §3.1 "Settings that apply without a
	// build"); absent for a build that ran.
	ImageFrom   string          `json:"image_from,omitempty"`
	StartedAt   *time.Time      `json:"started_at,omitempty"`
	FinishedAt  *time.Time      `json:"finished_at,omitempty"`
	Error       *werrors.Detail `json:"error,omitempty"`
	TriggeredBy string          `json:"triggered_by"`
	CreatedAt   time.Time       `json:"created_at"`
}

// Phase is one recorded deploy transition.
type Phase struct {
	Phase  string    `json:"phase"`
	At     time.Time `json:"at"`
	Detail string    `json:"detail,omitempty"`
}

// Deploy is one attempt to make a build live.
type Deploy struct {
	ID               string          `json:"id"`
	AppID            string          `json:"app_id"`
	EnvironmentID    string          `json:"environment_id"`
	Environment      string          `json:"environment"`
	BuildID          string          `json:"build_id"`
	CommitSHA        string          `json:"commit_sha"`
	Branch           string          `json:"branch"`
	Message          string          `json:"message"` // what changed: the build's commit subject line
	Status           status.Deploy   `json:"status"`
	Phases           []Phase         `json:"phases"`
	Error            *werrors.Detail `json:"error,omitempty"`
	NodeID           string          `json:"node_id,omitempty"`
	PreviousDeployID string          `json:"previous_deploy_id,omitempty"`
	TriggeredBy      string          `json:"triggered_by"`       // user:<id> | agent:<token id> | system
	TriggeredByLabel string          `json:"triggered_by_label"` // "Jane", "Claude Code for Jane", "Whisk"
	// AppName, AppSlug, OrgSlug and OrgName name where the deploy happened on lists that span
	// accounts; an org's own deploy lists leave them out.
	AppName string `json:"app_name,omitempty"`
	AppSlug string `json:"app_slug,omitempty"`
	OrgSlug string `json:"org_slug,omitempty"`
	OrgName string `json:"org_name,omitempty"`
	// StartMS is how long the deploy's container took to answer its health check, for a
	// production deploy that reached it.
	StartMS *int64 `json:"start_ms,omitempty"`
	// Warnings are what went wrong once the deploy was live without failing it, such as
	// FUNCTIONS_NOT_REGISTERED (CONTROL-PLANE.md §6.5); [] when nothing did.
	Warnings []Warning `json:"warnings"`
	// GrantsNeeded lists what a blocked deploy waits on a person to grant (GRANT_NEEDED,
	// CONTROL-PLANE.md §6.8); [] when nothing.
	GrantsNeeded []GrantNeeded `json:"grants_needed"`
	// Rehearsal is what the deploy's rehearsal of its migration did, for a deploy that brings a
	// fork a newer release (FORKS.md §4); absent for every other deploy.
	Rehearsal *Rehearsal `json:"rehearsal,omitempty"`
	// Data is what a rollback with its data did to the database (`whisk rollback --data`);
	// absent for every other deploy.
	Data *DataRollback `json:"data,omitempty"`
	// Hold is how an update of a fork switched with the app's requests held (CONTROL-PLANE.md
	// §6.5); absent for every other deploy.
	Hold       *UpdateHold `json:"hold,omitempty"`
	StartedAt  *time.Time  `json:"started_at,omitempty"`
	FinishedAt *time.Time  `json:"finished_at,omitempty"`
	CreatedAt  time.Time   `json:"created_at"`
}

// DeployEvent is one SSE event on GET /deploys/:id/events. The last one of a live deploy
// carries the URL, the secrets still unset and, for production, the deploy's start time.
type DeployEvent struct {
	DeployID string        `json:"deploy_id"`
	Status   status.Deploy `json:"status"`
	// Seq is the step's place among the deploy's steps, from 0. It is the event's id on the
	// stream: a client that connects again with Last-Event-ID is sent only the steps after it,
	// and one that is sent a step again knows it by its place.
	Seq      int             `json:"seq"`
	Phase    Phase           `json:"phase"`
	Error    *werrors.Detail `json:"error,omitempty"`
	Done     bool            `json:"done"`
	URL      string          `json:"url,omitempty"`
	Unset    []string        `json:"unset_secrets,omitempty"`
	StartMS  *int64          `json:"start_ms,omitempty"`
	Warnings []Warning       `json:"warnings,omitempty"`
}

// Secret is a declared secret: never its value.
type Secret struct {
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	Scope   SecretScope `json:"scope"`
	AppID   string      `json:"app_id,omitempty"`
	Set     bool        `json:"set"`
	Version int         `json:"version"`
	Managed bool        `json:"managed"`
	// Previews is always true: previews receive what production does. Kept for old clients.
	Previews bool `json:"previews"`
	// SetBy is the ID of the person who set the current value, and SetByName how a person
	// reads them: their name, else their email.
	SetBy      string     `json:"set_by,omitempty"`
	SetByName  string     `json:"set_by_name,omitempty"`
	SetAt      *time.Time `json:"set_at,omitempty"`
	LastReadAt *time.Time `json:"last_read_at,omitempty"`
	Consumers  []string   `json:"consumers"` // app IDs
	// Apps are the apps a business secret is granted to, by ID: the only apps that receive it
	// (CONTROL-PLANE.md §6.7 Grants). [] for an app's own secret.
	Apps []string `json:"apps"`
	// HeldAt is when Whisk put the secret on hold because its value is a key for an AI model,
	// and HeldProvider whose (CONTROL-PLANE.md §6.7 Keys for AI models): the app does not
	// receive it; an AI connection that reads it does.
	HeldAt       *time.Time `json:"held_at,omitempty"`
	HeldProvider string     `json:"held_provider,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// SecretVersion is one stored value's metadata.
type SecretVersion struct {
	Version int `json:"version"`
	Length  int `json:"length"`
	// CreatedBy is the ID of the person who stored the value, and CreatedByName how a person
	// reads them: their name, else their email.
	CreatedBy     string    `json:"created_by"`
	CreatedByName string    `json:"created_by_name,omitempty"`
	Note          string    `json:"note,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

// SecretRead is one delivery.
type SecretRead struct {
	Version    int          `json:"version"`
	ReadByKind SecretReader `json:"read_by_kind"`
	ReadByID   string       `json:"read_by_id"`
	ReadAt     time.Time    `json:"read_at"`
}

// Grant lets a subject open an app.
type Grant struct {
	SubjectKind SubjectKind `json:"subject_kind"`
	SubjectID   string      `json:"subject_id,omitempty"`
	Audience    Audience    `json:"audience"`
	Label       string      `json:"label,omitempty"` // the person's email or the group's name
}

// Access is an app's grants, and the ways into it with who may use each (Openings).
type Access struct {
	AppID  string  `json:"app_id"`
	Grants []Grant `json:"grants"`
	// Openings are the ways into the app as the edge classes them under its live whisk.yaml,
	// anyone's first and the rest of the app last (CADDY.md §5.1). With no live deploy the
	// whole app is the rest, behind sign-in.
	Openings []Opening `json:"openings"`
}

// Opening is one way into an app: a path or a pattern of paths, what serves it, and who may use
// it. Name is a webhook's name; Challenge is a public route whose form posts must carry a solved
// bot check.
type Opening struct {
	Kind      OpeningKind `json:"kind"`
	Path      string      `json:"path,omitempty"`
	Name      string      `json:"name,omitempty"`
	Who       OpeningWho  `json:"who"`
	Challenge bool        `json:"challenge,omitempty"`
}

// Domain is a hostname of an app.
type Domain struct {
	ID         string     `json:"id"`
	Hostname   string     `json:"hostname"`
	Kind       DomainKind `json:"kind"`
	Verified   bool       `json:"verified"`
	CertStatus CertStatus `json:"cert_status"`
	// CDN is set on a custom domain the platform's team marked as fronted by a CDN (CADDY.md §3).
	CDN bool `json:"cdn"`
	// RedirectTo is another hostname of the app that this custom domain sends every request to
	// with a permanent redirect (CONTROL-PLANE.md §6.11); absent while it serves the app.
	RedirectTo string `json:"redirect_to,omitempty"`
	// Main is set on the custom domain chosen as the app's main address (CONTROL-PLANE.md
	// §6.11): once it answers, every other address of the app sends browsers to it. No domain
	// with main leaves the app's Whisk address the main one.
	Main bool `json:"main,omitempty"`
	// For custom domains awaiting verification.
	TXTRecord   string `json:"txt_record,omitempty"`
	TXTValue    string `json:"txt_value,omitempty"`
	CNAMETarget string `json:"cname_target,omitempty"`
	// Addresses are the origin's addresses, for a bare domain (example.com), which cannot have a
	// CNAME: A and AAAA records to them point it at the app, never through the CDN.
	Addresses []string `json:"addresses,omitempty"`
	// ApexTarget is the app's address, the same as CNAMETarget. A bare domain whose DNS host
	// offers an ALIAS or ANAME record, or CNAME flattening, at the domain itself is pointed at it
	// that way rather than with A and AAAA records to Addresses: it follows the address, through
	// the app's CDN while it is on (CONTROL-PLANE.md §6.11). Set with Addresses.
	ApexTarget string `json:"apex_target,omitempty"`
	// Records are the DNS records to create, ready to show whoever runs the name's DNS: the
	// TXT that proves it, then a CNAME to the app, or A and AAAA records for a bare domain.
	// Empty once the domain is verified, and for every other kind.
	Records []DNSRecord `json:"records,omitempty"`
	// Status is where a custom domain is: waiting for its records, for its certificate, or
	// answering. Every other kind is active.
	Status DomainStatus `json:"status"`
	// AddedBy says who added a custom domain: the business's people and their agents (team)
	// or the app itself with its service token (app), which removes only its own.
	AddedBy DomainAddedBy `json:"added_by,omitempty"`
	// CertError is why the app's CDN could not get the name's certificate the last time it tried,
	// which it tries again; absent once it has one or while nothing failed.
	CertError string    `json:"cert_error,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Token is an agent or deploy token without its value.
type Token struct {
	ID         string     `json:"id"`
	Kind       string     `json:"kind"`
	Label      string     `json:"label"`
	Scopes     []string   `json:"scopes"`
	AppID      string     `json:"app_id,omitempty"`
	OnBehalfOf string     `json:"on_behalf_of,omitempty"`
	Bound      bool       `json:"bound"`
	DeviceName string     `json:"device_name,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	// Names is the name of each business and app its org: and app: scopes name, by scope.
	Names map[string]string `json:"names,omitempty"`
}

// Session is a whisk.run sign-in.
type Session struct {
	ID         string       `json:"id"`
	Current    bool         `json:"current"`
	Method     SignInMethod `json:"method"`
	IP         string       `json:"ip"`
	UserAgent  string       `json:"user_agent"`
	LastSeenAt time.Time    `json:"last_seen_at"`
	CreatedAt  time.Time    `json:"created_at"`
	ExpiresAt  time.Time    `json:"expires_at"`
	// ConfirmedUntil is when the calling session stops being confirmed for the decisions that
	// need it (CONTROL-PLANE.md §4.2, "Confirmed sessions"); absent when it is not confirmed.
	// Only whoami's own session carries it.
	ConfirmedUntil *time.Time `json:"confirmed_until,omitempty"`
}

// Whoami describes the caller.
type Whoami struct {
	User    User         `json:"user"`
	Orgs    []Org        `json:"orgs"`
	Token   *WhoamiToken `json:"token,omitempty"`
	Session *Session     `json:"session,omitempty"`
	// Identity is the agent identity calling, when the token is one's credential: what it may
	// change, read fresh on this request (CONTROL-PLANE.md §4.4).
	Identity *WhoamiIdentity `json:"identity,omitempty"`
	// NotInLogin is, for a whisk login, each business its person belongs to that the login does
	// not cover, so an agent can see the business and hand the person the way in
	// (CONTROL-PLANE.md §4.4).
	NotInLogin []NotInLogin `json:"not_in_login,omitempty"`
	// Flags are the platform's feature flags that are on for this caller, by key
	// (CONTROL-PLANE.md §6.37): the dashboard shows what a flag switches on only to those it is on
	// for. Absent when none is.
	Flags []string `json:"flags,omitempty"`
	// LastOrg is the ID of the business the person last opened in the dashboard, one of Orgs, so
	// a sign-in lands there. Absent when they have opened none they still belong to.
	LastOrg string `json:"last_org,omitempty"`
	// Showcase is, for a visitor looking around the showcase business from the homepage with
	// nobody signed in, that business and the way out (CONTROL-PLANE.md §6.20 "The showcase"):
	// everything they reach is a read. Absent for everyone else.
	Showcase *WhoamiShowcase `json:"showcase,omitempty"`
}

// WhoamiShowcase is the business a showcase visitor looks around, and where they leave it and
// where they start a workspace of their own.
// Alongside is true when the browser is signed in as a person who is not on the business's team:
// the pass shows the business on its own pages, and the person is themselves everywhere else.
// Business is then the business as the visitor sees it, for the dashboard's sidebar on its pages.
type WhoamiShowcase struct {
	Org       string `json:"org"`
	Name      string `json:"name"`
	LeaveURL  string `json:"leave_url"`
	StartURL  string `json:"start_url"`
	Alongside bool   `json:"alongside,omitempty"`
	Business  *Org   `json:"business,omitempty"`
}

// NotInLogin is a business the person belongs to that the login in use does not cover: its
// slug and name, and either the link where the person adds it to this login (url) or, for a
// login a business cannot be added to, what to do instead (fix).
type NotInLogin struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
	Fix  string `json:"fix"`
}

// WhoamiIdentity is the calling agent identity as whoami shows it.
type WhoamiIdentity struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Categories []string `json:"categories"`
}

// AuditEvent is one audit entry.
type AuditEvent struct {
	ID         string    `json:"id"`
	ActorKind  ActorKind `json:"actor_kind"`
	ActorID    string    `json:"actor_id"`
	ActorLabel string    `json:"actor_label"`
	OnBehalfOf string    `json:"on_behalf_of,omitempty"`
	Action     string    `json:"action"`
	TargetKind string    `json:"target_kind"`
	TargetID   string    `json:"target_id"`
	Before     any       `json:"before,omitempty"`
	After      any       `json:"after,omitempty"`
	IP         string    `json:"ip,omitempty"`
	At         time.Time `json:"at"`
}

// Manifest is the recorded manifest at a commit.
type Manifest struct {
	CommitSHA string           `json:"commit_sha"`
	Valid     bool             `json:"valid"`
	Content   map[string]any   `json:"content"`
	Errors    []map[string]any `json:"errors"`
	CreatedAt time.Time        `json:"created_at"`
}

// NewValidation is a validation with what older CLIs read already set: a repository size more
// than any plan ever allowed, so a CLI that still checks a limit never refuses a repository the
// platform takes (no plan limits a repository's size; CONTROL-PLANE.md §6.3).
func NewValidation() Validation {
	var v Validation
	v.Limits.RepoBytes = 1 << 50
	return v
}

// Validation is the platform's view of a manifest (POST /validate).
type Validation struct {
	Valid    bool `json:"valid"`
	Problems []struct {
		Path    string `json:"path"`
		Message string `json:"message"`
		Code    string `json:"code"`
	} `json:"problems"`
	Plan string `json:"plan"`
	// Limits is for CLIs from before repositories had no size limit, whose doctor reads
	// limits.repo_bytes and assumes 100 MB without it (NewValidation).
	Limits struct {
		RepoBytes int64 `json:"repo_bytes"`
	} `json:"limits"`
	Unavailable []string `json:"unavailable"`
	// Start is the app's typical start, for doctor's W100; absent until one is recorded.
	Start *AppStart `json:"start,omitempty"`
	// Promoted is true when the app is a Promoted app in force (CONTROL-PLANE.md §6.15), which
	// may keep its own sign-in, so doctor skips W090.
	Promoted bool `json:"promoted"`
	// Calls is what the platform knows of the manifest's calls both ways (CONTROL-PLANE.md
	// §4.4 "Call consent"), for doctor's W120 and W121.
	Calls CallConsent `json:"calls"`
	// Listing is the business's categories and what an owner set for this app, for doctor's
	// W160 and W161; absent from a platform that predates it.
	Listing *ValidationListing `json:"listing,omitempty"`
	// Names are the names the app's whisk.yaml may carry, for doctor's W003: its slug, the slugs
	// it had before, and for a fork the names its product's releases carry (FORKS.md §3). Absent
	// from a platform that predates it, and when no app was named.
	Names []string `json:"names,omitempty"`
}

// CallConsent is the validate answer's view of call consent for the manifest checked.
type CallConsent struct {
	// NotAccepted is the apps in the manifest's calls that do not accept this app now.
	NotAccepted []string `json:"not_accepted"`
	// Unlisted is the apps that call this app only through the call bridge, when the manifest
	// declares no accepted_callers.
	Unlisted []string `json:"unlisted"`
}

// DeviceCode is the answer to POST /device/code.
type DeviceCode struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURL string `json:"verification_url"`
	Interval        int    `json:"interval"`
	ExpiresIn       int    `json:"expires_in"`
}

// DeviceToken is the answer to POST /device/token, and to POST /device/approve without the token
// itself.
type DeviceToken struct {
	Status    DeviceStatus `json:"status"`
	Token     string       `json:"token,omitempty"`
	ExpiresAt *time.Time   `json:"expires_at,omitempty"`
	Scopes    []string     `json:"scopes,omitempty"`
	Org       *Org         `json:"org,omitempty"`
	User      *User        `json:"user,omitempty"`
	// Orgs is, for a login covering more than one business, the businesses it covers
	// (CONTROL-PLANE.md §4.4).
	Orgs []Org `json:"orgs,omitempty"`
}

// DeviceInfo describes a pending code to the person approving it (GET /device/:code).
type DeviceInfo struct {
	UserCode      string        `json:"user_code"`
	Status        DeviceStatus  `json:"status"`
	ExpiresAt     time.Time     `json:"expires_at"`
	Orgs          []Org         `json:"orgs"` // the caller's orgs to choose from
	RequestedFrom RequestedFrom `json:"requested_from"`
	// Suggested is the choice the page starts on: the narrowest login that fits what whisk
	// login said it is working on (CONTROL-PLANE.md §4.5).
	Suggested DeviceSuggestion `json:"suggested"`
}

// RequestedFrom is the computer that asked for a device code and where the request came from
// (CONTROL-PLANE.md §4.5): the coding agent's name, the computer's name and system as whisk login
// reported them, the address, and that address's country (two letters, "" unknown) and network.
type RequestedFrom struct {
	Agent      string `json:"agent"`
	DeviceName string `json:"device_name"`
	OS         string `json:"os"`
	IP         string `json:"ip"`
	Country    string `json:"country"`
	Network    string `json:"network"`
}

// DeviceCodeRequest is POST /device/code: the public key whisk login made for this computer
// (Ed25519, standard base64), the coding agent's own name for itself (Claude Code, Codex), the
// computer's name and its system (os/arch), and the business and app it is working on when it
// knows them (slugs, from the directory's binding or --org and --app), so the approval page
// starts on the narrowest login that fits.
type DeviceCodeRequest struct {
	PublicKey  string `json:"public_key"`
	Agent      string `json:"agent,omitempty"`
	DeviceName string `json:"device_name,omitempty"`
	OS         string `json:"os,omitempty"`
	Org        string `json:"org,omitempty"`
	App        string `json:"app,omitempty"`
}

// WhoamiToken is the token in use as GET /whoami describes it. Bound says the token is bound to
// the computer that signed in (every request with it is signed); DeviceName names that computer.
type WhoamiToken struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"`
	Label      string    `json:"label"`
	Scopes     []string  `json:"scopes"`
	ExpiresAt  time.Time `json:"expires_at"`
	Bound      bool      `json:"bound"`
	DeviceName string    `json:"device_name,omitempty"`
}

// GitPassword is the answer to POST /tokens/git: a short git password for the signed request's
// bound token, its username and when it stops working (CONTROL-PLANE.md §6.3).
type GitPassword struct {
	Username  string    `json:"username"`
	Password  string    `json:"password"`
	ExpiresAt time.Time `json:"expires_at"`
}

// TokenRenewal is the answer to POST /tokens/self/renew: when the signed request's login now
// lapses (CONTROL-PLANE.md §4.4).
type TokenRenewal struct {
	ExpiresAt time.Time `json:"expires_at"`
}

// Request bodies.

// CreateOrgRequest is POST /orgs.
type CreateOrgRequest struct {
	Name   string `json:"name"`
	Slug   string `json:"slug,omitempty"`
	Region string `json:"region,omitempty"`
}

// PatchOrgRequest is PATCH /orgs/:org. Settings change through PUT /orgs/:org/settings only.
type PatchOrgRequest struct {
	Name *string `json:"name,omitempty"`
}

// ConfirmOrgRequest is POST /orgs/:org/confirm.
type ConfirmOrgRequest struct {
	Name   string `json:"name"`
	Email  string `json:"email"`
	Region string `json:"region,omitempty"`
}

// InviteRequest is POST /orgs/:org/members.
type InviteRequest struct {
	Email string     `json:"email"`
	Name  string     `json:"name,omitempty"`
	Role  Role       `json:"role"`
	Kind  MemberKind `json:"kind,omitempty"`
	// Apps are given to the person in the same change, by app ID or slug; a guest needs one.
	Apps []string `json:"apps,omitempty"`
}

// PersonAppsRequest is PUT /orgs/:org/members/:id/apps: the apps whose grants name the person.
// The answer has the same shape, with the apps by ID.
type PersonAppsRequest struct {
	Apps []string `json:"apps"`
}

// PatchMemberRequest is PATCH /orgs/:org/members/:id.
type PatchMemberRequest struct {
	Role Role       `json:"role,omitempty"`
	Kind MemberKind `json:"kind,omitempty"`
}

// GroupRequest is POST/PATCH groups.
type GroupRequest struct {
	Name string `json:"name"`
}

// GroupMembersRequest is PUT /orgs/:org/groups/:id/members.
type GroupMembersRequest struct {
	Members []string `json:"members"`
}

// CreateAppRequest is POST /orgs/:org/apps.
type CreateAppRequest struct {
	Slug   string `json:"slug"`
	Name   string `json:"name,omitempty"`
	Region string `json:"region,omitempty"`
}

// RenameAppRequest is POST /orgs/:org/apps/:app/rename: the app's new slug, which makes its new
// address (CONTROL-PLANE.md §6.11).
type RenameAppRequest struct {
	Slug string `json:"slug"`
}

// AlwaysOnRequest is PUT /orgs/:org/apps/:app/always-on: the dashboard's switch, which commits
// always_on to the app's whisk.yaml and deploys it (CONTROL-PLANE.md §6.5).
type AlwaysOnRequest struct {
	AlwaysOn bool `json:"always_on"`
}

// AlwaysOnResult is what the switch did: the commit on the default branch, whether whisk.yaml
// changed, and the production deploy the push started, absent when nothing changed.
type AlwaysOnResult struct {
	Commit   string `json:"commit"`
	Changed  bool   `json:"changed"`
	DeployID string `json:"deploy_id,omitempty"`
}

// PatchAppRequest is PATCH /orgs/:org/apps/:app.
type PatchAppRequest struct {
	Name *string `json:"name,omitempty"`
	// AlwaysOn is refused: whisk.yaml decides, and PUT …/always-on commits a change to it
	// (CONTROL-PLANE.md §6.5).
	AlwaysOn *bool          `json:"always_on,omitempty"`
	Settings map[string]any `json:"settings,omitempty"`
}

// ValidateRequest is POST /orgs/:org/apps/:app/validate.
type ValidateRequest struct {
	Manifest string `json:"manifest"`
}

// AccessRequest is PUT /orgs/:org/apps/:app/access.
type AccessRequest struct {
	Grants []Grant `json:"grants"`
}

// CreateDeployRequest is POST /orgs/:org/apps/:app/deploys: a redeploy or rollback.
type CreateDeployRequest struct {
	BuildID     string `json:"build_id,omitempty"`
	DeployID    string `json:"deploy_id,omitempty"` // roll back to this deploy's build
	CommitSHA   string `json:"commit_sha,omitempty"`
	Environment string `json:"environment,omitempty"` // default production
	// Rebuild builds the named commit again instead of deploying its build, so the deploy
	// carries what the platform puts in a build now (its engines, a base image's fixes).
	Rebuild bool `json:"rebuild,omitempty"`
}

// DeclareSecretRequest is POST /orgs/:org/secrets.
type DeclareSecretRequest struct {
	Name  string      `json:"name"`
	Scope SecretScope `json:"scope,omitempty"`
	AppID string      `json:"app_id,omitempty"`
	Value string      `json:"value,omitempty"` // human sessions only
}

// SecretValueRequest is PUT /orgs/:org/secrets/:name/value.
type SecretValueRequest struct {
	Value string `json:"value"`
	AppID string `json:"app_id,omitempty"` // app-scoped secret
	Note  string `json:"note,omitempty"`
}

// RollbackSecretRequest is POST /orgs/:org/secrets/:name/rollback.
type RollbackSecretRequest struct {
	Version int    `json:"version"`
	AppID   string `json:"app_id,omitempty"`
}

// SecretPreviewsRequest is PUT /orgs/:org/secrets/:name/previews, kept for old clients: it
// answers the secret and changes nothing, since previews receive what production does.
type SecretPreviewsRequest struct {
	Previews bool   `json:"previews"`
	AppID    string `json:"app_id,omitempty"` // app-scoped secret
}

// ShareSecretRequest is POST /orgs/:org/secrets/:name/share: the app whose value every app of
// the org that names the secret reads from now on.
type ShareSecretRequest struct {
	AppID string `json:"app_id"`
}

// SharedSecret answers a share: the secret, now org-scoped, and the apps whose empty slot of it
// was removed so they read it, by slug.
type SharedSecret struct {
	Secret Secret   `json:"secret"`
	Apps   []string `json:"apps"`
}

// DomainRequest is POST /orgs/:org/apps/:app/domains.
type DomainRequest struct {
	Hostname string `json:"hostname"`
}

// DeployKeyResponse is POST /orgs/:org/apps/:app/deploy-keys: the token, shown once.
type DeployKeyResponse struct {
	Token  Token  `json:"token"`
	Value  string `json:"value"`
	GitURL string `json:"git_url"`
}

// DeviceApproveRequest is POST /device/approve (session): the person's decision on a code.
// Access is which businesses the login acts in, chosen on the same screen as every other flow
// that asks (CONTROL-PLANE.md §4.4, "Choosing businesses"). Agent is the name the login goes by,
// as the person kept or changed it; empty keeps the name the agent gave.
type DeviceApproveRequest struct {
	UserCode string       `json:"user_code"`
	Agent    string       `json:"agent,omitempty"`
	Access   AccessChoice `json:"access"`
	Deny     bool         `json:"deny,omitempty"`
	// AllOrgs, OrgID, AppID and NewOrg are the choice as the device page released before Access
	// sent it, read only when Access is empty. They leave once no released page sends them.
	AllOrgs bool          `json:"all_orgs,omitempty"`
	OrgID   string        `json:"org_id,omitempty"`
	AppID   string        `json:"app_id,omitempty"`
	NewOrg  *NewAccessOrg `json:"new_org,omitempty"`
}

// OrgHome is GET /orgs/:org/home: the one screen answering "is everything okay?".
type OrgHome struct {
	Org       Org      `json:"org"`
	Apps      []App    `json:"apps"`
	Running   int      `json:"running"`
	Sleeping  int      `json:"sleeping"`
	Problems  int      `json:"problems"`
	NeedsYou  NeedsYou `json:"needs_you"`
	TrustLine string   `json:"trust_line"`
	// Owners names the org's owners for a member, who asks one of them for an app; empty for
	// everyone else (CONTROL-PLANE.md §5.2, "Inspect").
	Owners []string `json:"owners"`
	// Categories is the home's categories in the order an owner put them, each once, those with
	// no app included (CONTRACT.md §3.4).
	Categories []string `json:"categories"`
}

// HomeCounts is GET /orgs/:org/home/counts: the counts every page's navigation shows, which are
// the home's own (len(apps) and needs_you.approvals) without the rest of it.
type HomeCounts struct {
	Apps      int `json:"apps"`
	Approvals int `json:"approvals"`
}

// NeedsYou lists what waits on a human.
type NeedsYou struct {
	UnsetSecrets   []string `json:"unset_secrets"` // "app/NAME"
	PendingInvites int      `json:"pending_invites"`
	FailedDeploys  int      `json:"failed_deploys"` // today
	Approvals      int      `json:"approvals"`
	Confirm        bool     `json:"confirm"` // org still pending
	// FailingLogs names the log destinations whose last batch was refused or not answered
	// (CONTROL-PLANE.md §6.17), as each destination's where.
	FailingLogs []string `json:"failing_logs"`
	// Grants names the connections a blocked production deploy waits on, as "app/name"
	// (CONTROL-PLANE.md §6.8).
	Grants []string `json:"grants"`
}

// Comp is a business on a paid plan free of charge, as the platform's team reads it.
type Comp struct {
	Plan     string     `json:"plan"`
	EndsAt   *time.Time `json:"ends_at"`
	Reason   string     `json:"reason"`
	By       string     `json:"by"` // the email of who comped it, empty once they are gone
	CompedAt time.Time  `json:"comped_at"`
}

// Timeline is where an org stands on the payment timeline (CONTROL-PLANE.md §6.15), with the
// dates that matter next.
type Timeline struct {
	Status       status.Org   `json:"status"`
	PastDueAt    *time.Time   `json:"past_due_at,omitempty"`
	StopsAt      *time.Time   `json:"stops_at,omitempty"`
	FrozenAt     *time.Time   `json:"frozen_at,omitempty"`
	FrozenReason FrozenReason `json:"frozen_reason,omitempty"`
	ShreddingAt  *time.Time   `json:"shredding_at,omitempty"`
	ShreddedAt   *time.Time   `json:"shredded_at,omitempty"`
	// ShreddingFor is why a shredding org is being deleted, and Restorable whether its owner
	// may undo that now.
	ShreddingFor ShreddingFor `json:"shredding_for,omitempty"`
	Restorable   bool         `json:"restorable,omitempty"`
}

// Support is the platform team's open support access to an org (CONTROL-PLANE.md §6.20).
type Support struct {
	ID        string     `json:"id"`
	Org       string     `json:"org"`
	Reason    string     `json:"reason"`
	StartedAt time.Time  `json:"started_at"`
	ExpiresAt time.Time  `json:"expires_at"`
	EndedAt   *time.Time `json:"ended_at,omitempty"`
}

// Warning is something that went wrong after a deploy went live without failing it
// (CONTROL-PLANE.md §6.5), such as FUNCTIONS_NOT_REGISTERED: a catalogued code, the sentence and
// the fix.
type Warning struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Fix     string         `json:"fix"`
	Details map[string]any `json:"details,omitempty"`
}
