package apitypes

import "time"

type Interval string

const (
	Monthly Interval = "month"
	Yearly  Interval = "year"
)

type Plan struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	MonthlyUSD int            `json:"monthly_usd"`
	AnnualUSD  int            `json:"annual_usd"`
	Limits     map[string]any `json:"limits"`
	Overage    map[string]any `json:"overage"`
	Intervals  []Interval     `json:"intervals"`
	Public     bool           `json:"public"`
}

type PricingRow struct {
	Label  string   `json:"label"`
	Values []string `json:"values"`
}

type Pricing struct {
	Items      []Plan       `json:"items"`
	Rows       []PricingRow `json:"rows"`
	NextCursor string       `json:"next_cursor"`
}

type InvoiceStatus string

const (
	InvoiceDraft         InvoiceStatus = "draft"
	InvoiceOpen          InvoiceStatus = "open"
	InvoicePaid          InvoiceStatus = "paid"
	InvoiceUncollectible InvoiceStatus = "uncollectible"
	InvoiceVoid          InvoiceStatus = "void"
)

type Invoice struct {
	ID          string        `json:"id"`
	Number      string        `json:"number"`
	Period      string        `json:"period"`
	AmountCents int64         `json:"amount_cents"`
	Currency    string        `json:"currency"`
	Status      InvoiceStatus `json:"status"`
	URL         string        `json:"url,omitempty"`
	PDFURL      string        `json:"pdf_url,omitempty"`
	PaidAt      *time.Time    `json:"paid_at,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
}

type NextInvoice struct {
	AmountCents int64      `json:"amount_cents"`
	Currency    string     `json:"currency"`
	At          *time.Time `json:"at,omitempty"`
}

type Card struct {
	Brand    string `json:"brand"`
	Last4    string `json:"last4"`
	ExpMonth int    `json:"exp_month"`
	ExpYear  int    `json:"exp_year"`
}

type Trial struct {
	Active bool       `json:"active"`
	EndsAt *time.Time `json:"ends_at,omitempty"`
}

type BillingPrivate struct {
	EndsAt *time.Time `json:"ends_at,omitempty"`
	Days   int64      `json:"days,omitempty"`
	Ended  bool       `json:"ended"`
}

type FreeApp struct {
	Included bool   `json:"included"`
	HeldBy   string `json:"held_by,omitempty"`
}

type Billing struct {
	Plan           Plan              `json:"plan"`
	Interval       Interval          `json:"interval"`
	Period         string            `json:"period"`
	Usage          map[string]int64  `json:"usage"`
	Limits         map[string]int64  `json:"limits"`
	OverageCents   int64             `json:"overage_cents"`
	NextInvoice    *NextInvoice      `json:"next_invoice,omitempty"`
	Card           *Card             `json:"card,omitempty"`
	Invoices       []Invoice         `json:"invoices"`
	Payments       bool              `json:"payments"`
	Canary         bool              `json:"canary,omitempty"`
	Own            bool              `json:"own,omitempty"`
	Timeline       Timeline          `json:"timeline"`
	Trial          Trial             `json:"trial"`
	PlanEndsAt     *time.Time        `json:"plan_ends_at"`
	PlanNext       *PlanNext         `json:"plan_next,omitempty"`
	FreeApp        FreeApp           `json:"free_app"`
	Private        *BillingPrivate   `json:"private,omitempty"`
	ReturnsPrivate bool              `json:"returns_private,omitempty"`
	StartedPrivate bool              `json:"started_private,omitempty"`
	Comp           *BillingComp      `json:"comp,omitempty"`
	Promoted       BillingPromoted   `json:"promoted"`
	Boosted        BillingPromoted   `json:"boosted"`
	Licences       []BillingLicence  `json:"licences"`
	Referrals      *BillingReferrals `json:"referrals,omitempty"`
}

type BillingReferrals struct {
	Link      string `json:"link"`
	BonusApps int64  `json:"bonus_apps"`
	Counted   int    `json:"counted"`
	Waiting   int    `json:"waiting"`
	AppsEach  int    `json:"apps_each"`
	CapApps   int    `json:"cap_apps"`
}

type BillingLicence struct {
	ID           string      `json:"id"`
	App          string      `json:"app,omitempty"`
	AppName      string      `json:"app_name"`
	From         string      `json:"from"`
	Company      string      `json:"company"`
	MonthlyCents int64       `json:"monthly_cents"`
	Status       DemoLicence `json:"status"`
	Until        *time.Time  `json:"until,omitempty"`
}

type BillingPromoted struct {
	Apps      int        `json:"apps"`
	UnitCents int64      `json:"unit_cents"`
	NowCents  int64      `json:"now_cents,omitempty"`
	NowUntil  *time.Time `json:"now_until,omitempty"`
}

type BillingHosting struct {
	Plan     Plan            `json:"plan"`
	Comp     *BillingComp    `json:"comp,omitempty"`
	Promoted BillingPromoted `json:"promoted"`
	Boosted  BillingPromoted `json:"boosted"`
}

type BillingComp struct {
	EndsAt *time.Time `json:"ends_at"`
}

type PlanCheckout struct {
	CheckoutURL string `json:"checkout_url"`
	Plan        string `json:"plan"`
}

type PlanNext struct {
	Plan     string   `json:"plan"`
	Name     string   `json:"name"`
	Interval Interval `json:"interval"`
}

type PlanQuote struct {
	Plan        string     `json:"plan"`
	Interval    string     `json:"interval"`
	Currency    string     `json:"currency"`
	DueCents    int64      `json:"due_cents"`
	NextCents   int64      `json:"next_cents"`
	NextAt      *time.Time `json:"next_at"`
	ThenCents   int64      `json:"then_cents"`
	CreditCents int64      `json:"credit_cents"`
	QuotedAt    time.Time  `json:"quoted_at"`
}

type PayKind string

const (
	PaySubscribe PayKind = "subscribe"
	PayCard      PayKind = "card"
	PayInvoice   PayKind = "invoice"
)

type PayInterval string

const (
	PayMonthly    PayInterval = "month"
	PayYearly     PayInterval = "year"
	PayNoInterval PayInterval = ""
)

type PayPage struct {
	ID             string            `json:"id"`
	Kind           PayKind           `json:"kind"`
	Plan           string            `json:"plan"`
	PlanName       string            `json:"plan_name"`
	Interval       PayInterval       `json:"interval"`
	AmountCents    int64             `json:"amount_cents"`
	Currency       string            `json:"currency"`
	Invoice        string            `json:"invoice"`
	PublishableKey string            `json:"publishable_key"`
	Details        CustomerDetails   `json:"details"`
	TaxTypes       map[string]string `json:"tax_types"`
	CancelURL      string            `json:"cancel_url"`
	Done           bool              `json:"done"`
}

type PostalAddress struct {
	Line1      string `json:"line1"`
	Line2      string `json:"line2"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
}

type CustomerDetails struct {
	Name    string          `json:"name"`
	Email   string          `json:"email"`
	Address PostalAddress   `json:"address"`
	TaxIDs  []CustomerTaxID `json:"tax_ids"`
}

type CustomerTaxID struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

type PayDetails struct {
	Name    string        `json:"name"`
	Address PostalAddress `json:"address"`
	TaxID   string        `json:"tax_id"`
}

type PayStepKind string

const (
	StepSetup   PayStepKind = "setup"
	StepPayment PayStepKind = "payment"
	StepDone    PayStepKind = "done"
)

type PayStep struct {
	Step          PayStepKind `json:"step"`
	ClientSecret  string      `json:"client_secret,omitempty"`
	PaymentMethod string      `json:"payment_method,omitempty"`
	ReturnURL     string      `json:"return_url,omitempty"`
}
