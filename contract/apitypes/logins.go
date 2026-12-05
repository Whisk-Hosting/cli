package apitypes

import "time"

type DeviceScope string

const (
	DeviceScopeApp  DeviceScope = "app"
	DeviceScopeOrg  DeviceScope = "org"
	DeviceScopePick DeviceScope = "pick"
	DeviceScopeNew  DeviceScope = "new"
)

type DeviceSuggestion struct {
	Scope DeviceScope `json:"scope"`
	OrgID string      `json:"org_id,omitempty"`
	App   *App        `json:"app,omitempty"`
}

type LoginScope string

const (
	LoginScopeAccount  LoginScope = "account"
	LoginScopeBusiness LoginScope = "business"
	LoginScopeApp      LoginScope = "app"
)

type Login struct {
	Token      Token           `json:"token"`
	Scope      LoginScope      `json:"scope"`
	Businesses []LoginBusiness `json:"businesses"`
	Extendable bool            `json:"extendable"`
	Addable    []Org           `json:"addable"`
}

type LoginBusiness struct {
	Org     Org        `json:"org"`
	Own     bool       `json:"own"`
	AddedAt *time.Time `json:"added_at,omitempty"`
}

type LoginBusinessRequest struct {
	Org string `json:"org"`
}
