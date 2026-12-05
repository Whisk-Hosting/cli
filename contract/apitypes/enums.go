package apitypes

type Role string

const (
	RoleOwner     Role = "owner"
	RoleAdmin     Role = "admin"
	RoleDeveloper Role = "developer"
	RoleBilling   Role = "billing"
	RoleMember    Role = "member"
	RoleSupport   Role = "support"
)

type MemberKind string

const (
	KindMember MemberKind = "member"
	KindGuest  MemberKind = "guest"
)

type MemberStatus string

const (
	MemberInvited MemberStatus = "invited"
	MemberActive  MemberStatus = "active"
)

type AppState string

const (
	AppNew      AppState = "new"
	AppRunning  AppState = "running"
	AppSleeping AppState = "sleeping"
	AppStarting AppState = "starting"
	AppBroken   AppState = "broken"
	AppBlocked  AppState = "blocked"
)

type EnvironmentStatus string

const (
	EnvironmentActive   EnvironmentStatus = "active"
	EnvironmentSleeping EnvironmentStatus = "sleeping"
)

type FrozenReason string

const (
	FrozenPayment  FrozenReason = "payment"
	FrozenOperator FrozenReason = "operator"
	FrozenInactive FrozenReason = "inactive"
	FrozenAbuse    FrozenReason = "abuse"
)

type ShreddingFor string

const (
	ShreddingDeleted  ShreddingFor = "deleted"
	ShreddingPayment  ShreddingFor = "payment"
	ShreddingInactive ShreddingFor = "inactive"
	ShreddingOperator ShreddingFor = "operator"
	ShreddingAbuse    ShreddingFor = "abuse"
)

type SecretScope string

const (
	ScopeOrg SecretScope = "org"
	ScopeApp SecretScope = "app"
)

type SecretReader string

const (
	ReaderContainer  SecretReader = "container"
	ReaderPlatform   SecretReader = "platform"
	ReaderBreakglass SecretReader = "breakglass"
)

//whisk:enum
type SubjectKind string

const (
	SubjectUser     SubjectKind = "user"
	SubjectGroup    SubjectKind = "group"
	SubjectEveryone SubjectKind = "everyone"
	SubjectCustomer SubjectKind = "customer"
)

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

//whisk:enum
type OpeningWho string

const (
	OpenAnyone     OpeningWho = "anyone"
	OpenSignedIn   OpeningWho = "signed_in"
	OpenAssistants OpeningWho = "assistants"
	OpenApps       OpeningWho = "apps"
	OpenChecked    OpeningWho = "checked"
)

//whisk:enum
type Audience string

const (
	AudienceTeam     Audience = "team"
	AudienceCustomer Audience = "customer"
)

//whisk:enum
type DomainKind string

const (
	DomainPlatform DomainKind = "platform"
	DomainCustom   DomainKind = "custom"
	DomainBusiness DomainKind = "business"
	DomainFormer   DomainKind = "former"
)

//whisk:enum
type CertStatus string

const (
	CertNone    CertStatus = "none"
	CertPending CertStatus = "pending"
	CertIssued  CertStatus = "issued"
	CertManaged CertStatus = "managed"
)

type DomainStatus string

const (
	DomainPendingDNS         DomainStatus = "pending_dns"
	DomainPendingCertificate DomainStatus = "pending_certificate"
	DomainActive             DomainStatus = "active"
)

type DomainAddedBy string

const (
	DomainAddedByTeam DomainAddedBy = "team"
	DomainAddedByApp  DomainAddedBy = "app"
)

type SignInMethod string

const (
	MethodPasskey  SignInMethod = "passkey"
	MethodPassword SignInMethod = "password"
	MethodCode     SignInMethod = "code"
	MethodApp      SignInMethod = "app"
	MethodSSO      SignInMethod = "sso"
	MethodTest     SignInMethod = "test"
	MethodShowcase SignInMethod = "showcase"
)

type ActorKind string

const (
	ActorUser     ActorKind = "user"
	ActorAgent    ActorKind = "agent"
	ActorSystem   ActorKind = "system"
	ActorOperator ActorKind = "operator"
	ActorService  ActorKind = "service"
)

type DeviceStatus string

const (
	DevicePending  DeviceStatus = "pending"
	DeviceApproved DeviceStatus = "approved"
	DeviceDenied   DeviceStatus = "denied"
	DeviceExpired  DeviceStatus = "expired"
)
