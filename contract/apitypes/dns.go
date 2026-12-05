package apitypes

import "time"

// DNSZoneStatus is where the DNS Whisk runs for a business is at (CONTROL-PLANE.md §6.11, "DNS
// Whisk runs"): a preview of the records Whisk would start with, before any zone is made; pending
// while the nameservers are not switched; active once they are; moved when they went elsewhere.
type DNSZoneStatus string

// The statuses.
const (
	DNSPreview DNSZoneStatus = "preview"
	DNSPending DNSZoneStatus = "pending"
	DNSActive  DNSZoneStatus = "active"
	DNSMoved   DNSZoneStatus = "moved"
)

// DNSZone is the business's domain as a zone Whisk runs, or the preview of one. Domain is the
// zone (acme.com for a business domain of apps.acme.com). NameServers are the ones to switch to;
// SeenNameServers what DNS answers for the domain now. Unread names could not be looked up for
// the preview. RemovesAt is when a zone whose nameservers were never switched, or went
// elsewhere, is deleted.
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

// ZoneRecord is one record in the zone. Locked records answer for the business's apps: Whisk
// keeps them, and they cannot be changed or deleted. ID is empty in a preview. TTL 1 is automatic.
type ZoneRecord struct {
	ID       string `json:"id,omitempty"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Content  string `json:"content"`
	Priority int    `json:"priority,omitempty"`
	TTL      int    `json:"ttl"`
	Locked   bool   `json:"locked"`
}

// ZoneRecordRequest is a record to add or the record one becomes. Name is "@" for the zone itself,
// a name relative to it (www) or a full name in it.
type ZoneRecordRequest struct {
	Type     string `json:"type"`
	Name     string `json:"name"`
	Content  string `json:"content"`
	Priority int    `json:"priority,omitempty"`
	TTL      int    `json:"ttl,omitempty"`
}

// DNSZoneFile is the zone as a BIND zone file, to take its records to another DNS host.
type DNSZoneFile struct {
	Domain   string `json:"domain"`
	ZoneFile string `json:"zone_file"`
}

var (
	_ = more.addWire(DNSZone{}, ZoneRecord{}, ZoneRecordRequest{}, DNSZoneFile{})
	_ = more.addEnum(enumOf("DNSZoneStatus", "DNS_ZONE_STATUSES", DNSPreview, DNSPending, DNSActive, DNSMoved))
)
