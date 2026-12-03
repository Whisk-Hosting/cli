package apitypes

// The closed sets of words the API answers with beside the statuses in contract/status. Each is
// a named string so the TypeScript the dashboard builds against narrows to exactly these values
// (enums in typescript.go lists them for the generator).

// Role is a person's role in a business. Support is what the platform team's support access
// confers for an hour; no membership holds it.
type Role string

const (
	RoleOwner     Role = "owner"
	RoleAdmin     Role = "admin"
	RoleDeveloper Role = "developer"
	RoleBilling   Role = "billing"
	RoleMember    Role = "member"
	RoleSupport   Role = "support"
)

// MemberKind is whether a person is a member of a business or a guest in it.
type MemberKind string

const (
	KindMember MemberKind = "member"
	KindGuest  MemberKind = "guest"
)

// MemberStatus is whether a membership waits on its invitation.
type MemberStatus string

const (
	MemberInvited MemberStatus = "invited"
	MemberActive  MemberStatus = "active"
)

// AppState is the human word for how an app is doing (DASHBOARD.md §7).
type AppState string

const (
	AppNew      AppState = "new"
	AppRunning  AppState = "running"
	AppSleeping AppState = "sleeping"
	AppStarting AppState = "starting"
	AppBroken   AppState = "broken"
	AppBlocked  AppState = "blocked"
)

// EnvironmentStatus is whether an environment is up or asleep.
type EnvironmentStatus string

const (
	EnvironmentActive   EnvironmentStatus = "active"
	EnvironmentSleeping EnvironmentStatus = "sleeping"
)

// FrozenReason is why a business is frozen (CONTROL-PLANE.md §6.15).
type FrozenReason string

const (
	FrozenPayment  FrozenReason = "payment"
	FrozenOperator FrozenReason = "operator"
	FrozenInactive FrozenReason = "inactive"
	FrozenAbuse    FrozenReason = "abuse"
)

// ShreddingFor is why a business is being deleted.
type ShreddingFor string

const (
	ShreddingDeleted  ShreddingFor = "deleted"
	ShreddingPayment  ShreddingFor = "payment"
	ShreddingInactive ShreddingFor = "inactive"
	ShreddingOperator ShreddingFor = "operator"
	ShreddingAbuse    ShreddingFor = "abuse"
)

// SecretScope is whether a secret belongs to the business or to one app.
type SecretScope string

const (
	ScopeOrg SecretScope = "org"
	ScopeApp SecretScope = "app"
)

// SecretReader is what read a secret's value: a container (an app, a build or a migration), the
// platform itself (checking a webhook's signature or a build's image), or a break-glass read.
type SecretReader string

const (
	ReaderContainer  SecretReader = "container"
	ReaderPlatform   SecretReader = "platform"
	ReaderBreakglass SecretReader = "breakglass"
)

// SubjectKind is who a grant names: a person, a group, everyone of its audience, or one of the
// business's own customers.
//
//whisk:enum
type SubjectKind string

const (
	SubjectUser     SubjectKind = "user"
	SubjectGroup    SubjectKind = "group"
	SubjectEveryone SubjectKind = "everyone"
	SubjectCustomer SubjectKind = "customer"
)

// OpeningKind is what serves one way into an app: a route the app answers, a static folder, its
// MCP server, a route only the business's other apps may call, a webhook's handler, inbound
// email's handler, or the rest of the app.
//
//whisk:enum
type OpeningKind string

const (
	OpeningRoute   OpeningKind = "route"
	OpeningFiles   OpeningKind = "files"
	OpeningMCP     OpeningKind = "mcp"
	OpeningApps    OpeningKind = "apps"
	OpeningWebhook OpeningKind = "webhook"
	OpeningEmail   OpeningKind = "email"
	OpeningRest    OpeningKind = "rest"
)

// OpeningWho is who may use a way into an app: anyone on the internet, the people its access
// lets in, the chat assistants a person signed in, the business's other apps, or only what
// Whisk delivers after checking the sender (a webhook's signature or addresses, an email's
// allowed senders).
//
//whisk:enum
type OpeningWho string

const (
	OpenAnyone     OpeningWho = "anyone"
	OpenSignedIn   OpeningWho = "signed_in"
	OpenAssistants OpeningWho = "assistants"
	OpenApps       OpeningWho = "apps"
	OpenChecked    OpeningWho = "checked"
)

// Audience is whether a grant is for the team or for the business's own customers.
//
//whisk:enum
type Audience string

const (
	AudienceTeam     Audience = "team"
	AudienceCustomer Audience = "customer"
)

// DomainKind is where an app's hostname comes from: the platform's, a custom one, the business's
// own domain, or a former address that redirects (CONTROL-PLANE.md §6.5).
//
//whisk:enum
type DomainKind string

const (
	DomainPlatform DomainKind = "platform"
	DomainCustom   DomainKind = "custom"
	DomainBusiness DomainKind = "business"
	DomainFormer   DomainKind = "former"
)

// CertStatus is where a hostname's certificate stands (CONTROL-PLANE.md §3.5): none for an
// unverified custom domain, pending until the edge presents one, issued once it does, and
// managed for a platform address, whose certificate the edge holds for every app.
//
//whisk:enum
type CertStatus string

const (
	CertNone    CertStatus = "none"
	CertPending CertStatus = "pending"
	CertIssued  CertStatus = "issued"
	CertManaged CertStatus = "managed"
)

// DomainStatus is where a custom domain is (CONTROL-PLANE.md §6.11): its records are not in
// place yet, it is verified and the edge has not presented its certificate yet, or it answers.
type DomainStatus string

const (
	DomainPendingDNS         DomainStatus = "pending_dns"
	DomainPendingCertificate DomainStatus = "pending_certificate"
	DomainActive             DomainStatus = "active"
)

// DomainAddedBy is who added a custom domain: the business's people and their agents, or the
// app itself with its service token.
type DomainAddedBy string

const (
	DomainAddedByTeam DomainAddedBy = "team"
	DomainAddedByApp  DomainAddedBy = "app"
)

// SignInMethod is how a session was signed in (CONTROL-PLANE.md §4.1).
type SignInMethod string

const (
	MethodPasskey  SignInMethod = "passkey"
	MethodPassword SignInMethod = "password"
	MethodCode     SignInMethod = "code"
	MethodApp      SignInMethod = "app"
	MethodSSO      SignInMethod = "sso"
	MethodTest     SignInMethod = "test"
	// MethodShowcase is a visitor looking around the showcase business, nobody signed in
	// (CONTROL-PLANE.md §6.20 "The showcase").
	MethodShowcase SignInMethod = "showcase"
)

// ActorKind is who did what an audit entry records.
type ActorKind string

const (
	ActorUser     ActorKind = "user"
	ActorAgent    ActorKind = "agent"
	ActorSystem   ActorKind = "system"
	ActorOperator ActorKind = "operator"
	ActorService  ActorKind = "service"
)

// DeviceStatus is where a device code stands (CONTROL-PLANE.md §4.5).
type DeviceStatus string

const (
	DevicePending  DeviceStatus = "pending"
	DeviceApproved DeviceStatus = "approved"
	DeviceDenied   DeviceStatus = "denied"
	DeviceExpired  DeviceStatus = "expired"
)
