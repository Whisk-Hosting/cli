package apitypes

import "time"

type AppAnalytics struct {
	Opens          bool               `json:"opens"`
	Period         string             `json:"period"`
	From           time.Time          `json:"from"`
	To             time.Time          `json:"to"`
	Filters        AnalyticsFilters   `json:"filters"`
	Views          int                `json:"views"`
	Visitors       int                `json:"visitors"`
	Visits         int                `json:"visits"`
	BounceRate     float64            `json:"bounce_rate"`
	AverageSeconds int                `json:"average_seconds"`
	Pages          []AnalyticsCount   `json:"pages"`
	Sources        []AnalyticsCount   `json:"sources"`
	Events         []AnalyticsCount   `json:"events"`
	Crawlers       []AnalyticsCrawler `json:"crawlers"`
	Shares         *AnalyticsShares   `json:"shares,omitempty"`
	AI             *AnalyticsAI       `json:"ai,omitempty"`
	KeptDays       int                `json:"kept_days"`
	By             string             `json:"by,omitempty"`
	Breakdown      []AnalyticsRow     `json:"breakdown,omitempty"`
	TZ             string             `json:"tz,omitempty"`
	Compare        string             `json:"compare,omitempty"`
	Previous       *AnalyticsPrevious `json:"previous,omitempty"`
}

type AnalyticsPrevious struct {
	From   time.Time       `json:"from"`
	To     time.Time       `json:"to"`
	Totals AnalyticsTotals `json:"totals"`
}

type AnalyticsTotals struct {
	Views          int     `json:"views"`
	Visitors       int     `json:"visitors"`
	Visits         int     `json:"visits"`
	BounceRate     float64 `json:"bounce_rate"`
	AverageSeconds int     `json:"average_seconds"`
}

type AnalyticsFilters struct {
	Source  string `json:"source,omitempty"`
	Page    string `json:"page,omitempty"`
	Event   string `json:"event,omitempty"`
	Country string `json:"country,omitempty"`
	Region  string `json:"region,omitempty"`
	City    string `json:"city,omitempty"`
	Browser string `json:"browser,omitempty"`
	OS      string `json:"os,omitempty"`
	Device  string `json:"device,omitempty"`
}

type AnalyticsRow struct {
	Name     string `json:"name"`
	Views    int    `json:"views,omitempty"`
	Visitors int    `json:"visitors,omitempty"`
	Count    int    `json:"count,omitempty"`
	Previous *int   `json:"previous,omitempty"`
}

type AnalyticsTable struct {
	Period   string              `json:"period"`
	From     time.Time           `json:"from"`
	To       time.Time           `json:"to"`
	Filters  AnalyticsFilters    `json:"filters"`
	By       string              `json:"by"`
	TZ       string              `json:"tz"`
	Total    AnalyticsTotals     `json:"total"`
	Rows     []AnalyticsTableRow `json:"rows"`
	Compare  string              `json:"compare,omitempty"`
	Previous *AnalyticsPrevious  `json:"previous,omitempty"`
}

type AnalyticsTableRow struct {
	Name     string           `json:"name"`
	Totals   AnalyticsTotals  `json:"totals"`
	Previous *AnalyticsTotals `json:"previous,omitempty"`
}

type AnalyticsChanges struct {
	Period   string             `json:"period"`
	From     time.Time          `json:"from"`
	To       time.Time          `json:"to"`
	Filters  AnalyticsFilters   `json:"filters"`
	Compare  string             `json:"compare"`
	Previous *AnalyticsPrevious `json:"previous,omitempty"`
	Changes  []AnalyticsChange  `json:"changes"`
}

type AnalyticsChange struct {
	By       string `json:"by"`
	Name     string `json:"name"`
	Count    int    `json:"count"`
	Previous int    `json:"previous"`
}

type AppVisitors struct {
	Period     string             `json:"period"`
	From       time.Time          `json:"from"`
	To         time.Time          `json:"to"`
	Filters    AnalyticsFilters   `json:"filters"`
	Total      int                `json:"total"`
	Visitors   []AnalyticsVisitor `json:"visitors"`
	NextCursor string             `json:"next_cursor"`
}

type AnalyticsVisitor struct {
	ID       string    `json:"id"`
	FirstAt  time.Time `json:"first_at"`
	LastAt   time.Time `json:"last_at"`
	Visits   int       `json:"visits"`
	Views    int       `json:"views"`
	Events   int       `json:"events"`
	Country  string    `json:"country,omitempty"`
	Region   string    `json:"region,omitempty"`
	City     string    `json:"city,omitempty"`
	Browser  string    `json:"browser,omitempty"`
	OS       string    `json:"os,omitempty"`
	Device   string    `json:"device,omitempty"`
	Language string    `json:"language,omitempty"`
	Hostname string    `json:"hostname,omitempty"`
}

type AnalyticsVisitorSteps struct {
	ID    string          `json:"id"`
	From  time.Time       `json:"from"`
	To    time.Time       `json:"to"`
	Steps []AnalyticsStep `json:"steps"`
}

type AnalyticsStep struct {
	At       time.Time `json:"at"`
	Kind     string    `json:"kind"`
	Path     string    `json:"path"`
	Query    string    `json:"query,omitempty"`
	Event    string    `json:"event,omitempty"`
	Source   string    `json:"source,omitempty"`
	Visit    string    `json:"visit"`
	Hostname string    `json:"hostname,omitempty"`
}

type AppTraffic struct {
	Period    string            `json:"period"`
	From      time.Time         `json:"from"`
	To        time.Time         `json:"to"`
	By        []string          `json:"by"`
	Filters   map[string]string `json:"filters"`
	Requests  int               `json:"requests"`
	Addresses int               `json:"addresses"`
	Rows      []TrafficRow      `json:"rows"`
	KeptDays  int               `json:"kept_days"`
}

type TrafficRow struct {
	Group     map[string]string `json:"group"`
	Requests  int               `json:"requests"`
	Addresses int               `json:"addresses"`
	P50Ms     int               `json:"p50_ms"`
	P95Ms     int               `json:"p95_ms"`
	AppP50Ms  int               `json:"app_p50_ms"`
}

type AppTrafficRequests struct {
	From     time.Time         `json:"from"`
	To       time.Time         `json:"to"`
	Filters  map[string]string `json:"filters"`
	Requests []TrafficRequest  `json:"requests"`
}

type TrafficRequest struct {
	At         time.Time `json:"at"`
	Method     string    `json:"method"`
	Host       string    `json:"host"`
	Path       string    `json:"path"`
	Query      string    `json:"query,omitempty"`
	Status     int       `json:"status"`
	Bytes      int64     `json:"bytes"`
	Received   int64     `json:"received"`
	Millis     int       `json:"millis"`
	AppMillis  *int      `json:"app_millis,omitempty"`
	WakeMillis *int      `json:"wake_millis,omitempty"`
	Source     string    `json:"source"`
	Cached     bool      `json:"cached"`
	EdgeCache  string    `json:"edge_cache,omitempty"`
	UserAgent  string    `json:"user_agent"`
	Agent      string    `json:"agent"`
	Kind       string    `json:"kind"`
	Referer    string    `json:"referer,omitempty"`
	UserID     string    `json:"user_id,omitempty"`
	Address    string    `json:"address"`
	Country    string    `json:"country,omitempty"`
	ASN        int       `json:"asn,omitempty"`
	Network    string    `json:"network,omitempty"`
}

type AnalyticsCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type AnalyticsCrawler struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Requests int    `json:"requests"`
}

type AnalyticsShares struct {
	SharedIn []AnalyticsShare `json:"shared_in"`
	OpenedIn []AnalyticsShare `json:"opened_in"`
}

type AnalyticsAI struct {
	Fetches  []AnalyticsShare `json:"fetches"`
	Referred []AnalyticsShare `json:"referred"`
}

type AnalyticsShare struct {
	Name     string `json:"name"`
	Count    int    `json:"count"`
	Previous *int   `json:"previous,omitempty"`
}

type AppCrawlers struct {
	Period            string           `json:"period"`
	From              time.Time        `json:"from"`
	To                time.Time        `json:"to"`
	Crawler           string           `json:"crawler"`
	Status            string           `json:"status,omitempty"`
	Crawlers          []CrawlerSummary `json:"crawlers"`
	Pages             []CrawlerPage    `json:"pages"`
	Statuses          []CrawlerStatus  `json:"statuses"`
	Journeys          []CrawlerJourney `json:"journeys"`
	JourneyGapMinutes int              `json:"journey_gap_minutes"`
	KeptDays          int              `json:"kept_days"`
}

type CrawlerSummary struct {
	Name     string    `json:"name"`
	Kind     string    `json:"kind"`
	Requests int       `json:"requests"`
	Pages    int       `json:"pages"`
	Journeys int       `json:"journeys"`
	Errors   int       `json:"errors"`
	Cached   int       `json:"cached"`
	First    time.Time `json:"first"`
	Last     time.Time `json:"last"`
}

type CrawlerPage struct {
	Path       string    `json:"path"`
	Requests   int       `json:"requests"`
	Crawlers   int       `json:"crawlers"`
	LastAt     time.Time `json:"last_at"`
	LastStatus int       `json:"last_status"`
}

type CrawlerStatus struct {
	Status   int `json:"status"`
	Requests int `json:"requests"`
}

type CrawlerJourney struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	Network   string    `json:"network"`
	Start     time.Time `json:"start"`
	End       time.Time `json:"end"`
	Requests  int       `json:"requests"`
	Pages     int       `json:"pages"`
	Errors    int       `json:"errors"`
	FirstPath string    `json:"first_path"`
	LastPath  string    `json:"last_path"`
	UserAgent string    `json:"user_agent"`
	Address   string    `json:"address"`
	Country   string    `json:"country"`
	ASN       string    `json:"asn"`
}

type CrawlerJourneyDetail struct {
	Journey  CrawlerJourney   `json:"journey"`
	Requests []CrawlerRequest `json:"requests"`
	More     bool             `json:"more"`
}

type CrawlerRequest struct {
	At        time.Time `json:"at"`
	Method    string    `json:"method"`
	Path      string    `json:"path"`
	Status    int       `json:"status"`
	Bytes     int64     `json:"bytes"`
	Millis    int       `json:"millis"`
	Source    string    `json:"source"`
	Cached    bool      `json:"cached"`
	UserAgent string    `json:"user_agent"`
	Address   string    `json:"address"`
	Host      string    `json:"host"`
	Referer   string    `json:"referer"`
	Country   string    `json:"country"`
	ASN       string    `json:"asn"`
}

type AnalyticsOpen struct {
	URL string `json:"url"`
}

type AnalyticsChart struct {
	Period  string                `json:"period"`
	From    time.Time             `json:"from"`
	To      time.Time             `json:"to"`
	Filters AnalyticsFilters      `json:"filters"`
	By      string                `json:"by"`
	TZ      string                `json:"tz"`
	Measure string                `json:"measure"`
	Points  []AnalyticsChartPoint `json:"points"`
	Limits  *AnalyticsChartLimits `json:"limits,omitempty"`
	Verdict string                `json:"verdict"`
	Summary string                `json:"summary"`
	Compare string                `json:"compare,omitempty"`
}

type AnalyticsChartPoint struct {
	Name     string   `json:"name"`
	Value    float64  `json:"value"`
	Complete bool     `json:"complete"`
	Signals  []string `json:"signals"`
	Previous *float64 `json:"previous,omitempty"`
}

type AnalyticsChartLimits struct {
	Centre   float64 `json:"centre"`
	Upper    float64 `json:"upper"`
	Lower    float64 `json:"lower"`
	MRCentre float64 `json:"mr_centre"`
	MRUpper  float64 `json:"mr_upper"`
	Baseline int     `json:"baseline"`
	Since    string  `json:"since"`
	NoLower  bool    `json:"no_lower"`
}

type AnalyticsFunnel struct {
	Period string                `json:"period"`
	From   time.Time             `json:"from"`
	To     time.Time             `json:"to"`
	Steps  []AnalyticsFunnelStep `json:"steps"`
}

type AnalyticsFunnelStep struct {
	Step     string `json:"step"`
	Visitors int    `json:"visitors"`
}
