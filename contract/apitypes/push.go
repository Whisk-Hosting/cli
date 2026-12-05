package apitypes

import "time"

type PushSubscription struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256DH string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

type AddPushDeviceRequest struct {
	User string `json:"user"`
	// Subscription is a browser's; APNs an iPhone, iPad or Mac app's; FCM an Android app's. A
	// request names exactly one.
	Subscription PushSubscription `json:"subscription"`
	APNs         *APNsDevice      `json:"apns,omitempty"`
	FCM          *FCMDevice       `json:"fcm,omitempty"`
	Label        string           `json:"label,omitempty"`
}

type APNsDevice struct {
	Token       string `json:"token"`
	Topic       string `json:"topic"`
	Environment string `json:"environment,omitempty"`
}

type FCMDevice struct {
	Token string `json:"token"`
}

type PushDevice struct {
	ID        string     `json:"id"`
	User      string     `json:"user"`
	Label     string     `json:"label,omitempty"`
	Service   string     `json:"service"`
	CreatedAt time.Time  `json:"created_at"`
	LastOKAt  *time.Time `json:"last_ok_at,omitempty"`
}

type PushDeviceQuery struct {
	User string `query:"user"`
}

type PushDevicesRemoved struct {
	Removed int `json:"removed"`
}

type PushDeviceRemoveQuery struct {
	User     string `query:"user"`
	Endpoint string `query:"endpoint"`
}

type SendPushRequest struct {
	To            any            `json:"to"`
	Title         string         `json:"title"`
	Body          string         `json:"body,omitempty"`
	URL           string         `json:"url,omitempty"`
	Tag           string         `json:"tag,omitempty"`
	Icon          string         `json:"icon,omitempty"`
	TTL           int            `json:"ttl,omitempty"`
	Urgency       string         `json:"urgency,omitempty"`
	Data          map[string]any `json:"data,omitempty"`
	FallbackEmail string         `json:"fallback_email,omitempty"`
}

type PushSent struct {
	ID      string `json:"id"`
	Devices int    `json:"devices"`
	Status  string `json:"status"`
}

type PushDelivery struct {
	Device   string     `json:"device"`
	User     string     `json:"user"`
	Status   string     `json:"status"`
	Attempts int        `json:"attempts"`
	Detail   string     `json:"detail,omitempty"`
	At       *time.Time `json:"at,omitempty"`
}

type PushSend struct {
	ID         string         `json:"id"`
	Status     string         `json:"status"`
	CreatedAt  time.Time      `json:"created_at"`
	Emailed    bool           `json:"emailed"`
	Deliveries []PushDelivery `json:"deliveries"`
}

var _ = more.addWire(PushSubscription{}, APNsDevice{}, FCMDevice{}, AddPushDeviceRequest{}, PushDevice{}, PushDeviceQuery{}, PushDevicesRemoved{},
	PushDeviceRemoveQuery{}, SendPushRequest{}, PushSent{}, PushDelivery{}, PushSend{})
