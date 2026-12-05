package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

// The routes of the DNS Whisk runs for a business (CONTROL-PLANE.md §6.11, "DNS Whisk runs").
var (
	GetDNS          = New[None, apitypes.DNSZone]("GET /v1/orgs/{org}/dns")
	StartDNS        = New[None, apitypes.DNSZone]("POST /v1/orgs/{org}/dns")
	CheckDNS        = New[None, apitypes.DNSZone]("POST /v1/orgs/{org}/dns/check")
	StopDNS         = New[None, None]("DELETE /v1/orgs/{org}/dns")
	ExportDNS       = New[None, apitypes.DNSZoneFile]("GET /v1/orgs/{org}/dns/export")
	AddDNSRecord    = New[apitypes.ZoneRecordRequest, apitypes.ZoneRecord]("POST /v1/orgs/{org}/dns/records")
	SetDNSRecord    = New[apitypes.ZoneRecordRequest, apitypes.ZoneRecord]("PUT /v1/orgs/{org}/dns/records/{id}")
	DeleteDNSRecord = New[None, None]("DELETE /v1/orgs/{org}/dns/records/{id}")

	_ = public.Add(GetDNS, StartDNS, CheckDNS, StopDNS, ExportDNS, AddDNSRecord, SetDNSRecord, DeleteDNSRecord)
)
