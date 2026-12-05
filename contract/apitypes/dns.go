package apitypes

import "time"

type DNSZoneStatus string

const (
	DNSPreview DNSZoneStatus = "preview"
	DNSPending DNSZoneStatus = "pending"
	DNSActive  DNSZoneStatus = "active"
	DNSMoved   DNSZoneStatus = "moved"
)

type DNSZone struct {
	Domain            string        `json:"domain"`
	Status            DNSZoneStatus `json:"status"`
	NameServers       []string      `json:"name_servers"`
	FormerNameServers []string      `json:"former_name_servers"`
	SeenNameServers   []string      `json:"seen_name_servers"`
	Records           []ZoneRecord  `json:"records"`
	Unread            []string      `json:"unread"`
	Since             *time.Time    `json:"since,omitempty"`
	RemovesAt         *time.Time    `json:"removes_at,omitempty"`
}

type ZoneRecord struct {
	ID       string `json:"id,omitempty"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Content  string `json:"content"`
	Priority int    `json:"priority,omitempty"`
	TTL      int    `json:"ttl"`
	Locked   bool   `json:"locked"`
}

type ZoneRecordRequest struct {
	Type     string `json:"type"`
	Name     string `json:"name"`
	Content  string `json:"content"`
	Priority int    `json:"priority,omitempty"`
	TTL      int    `json:"ttl,omitempty"`
}

type DNSZoneFile struct {
	Domain   string `json:"domain"`
	ZoneFile string `json:"zone_file"`
}

var (
	_ = more.addWire(DNSZone{}, ZoneRecord{}, ZoneRecordRequest{}, DNSZoneFile{})
	_ = more.addEnum(enumOf("DNSZoneStatus", "DNS_ZONE_STATUSES", DNSPreview, DNSPending, DNSActive, DNSMoved))
)
