package whisk

import (
	"errors"
	"reflect"
	"testing"

	"github.com/whisk-run/cli/internal/output"
	"github.com/whisk-run/contract/apitypes"
)

func TestConnectionCallOf(t *testing.T) {
	for _, c := range []struct {
		name    string
		args    []string
		query   string
		headers []string
		body    string
		want    apitypes.ConnectionCallRequest
		code    string
	}{
		{name: "a read", args: []string{"xero", "/Reports/ProfitAndLoss"}, query: "?fromDate=2026-11-01", headers: []string{"xero-tenant-id: t1"},
			want: apitypes.ConnectionCallRequest{Method: "GET", Path: "/Reports/ProfitAndLoss", Query: "fromDate=2026-11-01", Headers: map[string]string{"Xero-Tenant-Id": "t1"}}},
		{name: "a query on the path joins --query", args: []string{"xero", "get", "/Invoices?page=2"}, query: "where=x",
			want: apitypes.ConnectionCallRequest{Method: "GET", Path: "/Invoices", Query: "page=2&where=x"}},
		{name: "a body is JSON unless a header says", args: []string{"crm", "POST", "/contacts"}, body: `{"name":"Ann"}`,
			want: apitypes.ConnectionCallRequest{Method: "POST", Path: "/contacts", Headers: map[string]string{"Content-Type": "application/json"}, Body: `{"name":"Ann"}`}},
		{name: "a typed body is sent as it is", args: []string{"crm", "PUT", "/notes/1"}, headers: []string{"Content-Type: text/plain"}, body: "hello",
			want: apitypes.ConnectionCallRequest{Method: "PUT", Path: "/notes/1", Headers: map[string]string{"Content-Type": "text/plain"}, Body: "hello"}},
		{name: "a JSON body that is not JSON", args: []string{"crm", "POST", "/contacts"}, body: "{", code: "INVALID_REQUEST"},
		{name: "a header without a colon", args: []string{"crm", "/contacts"}, headers: []string{"Accept"}, code: "INVALID_REQUEST"},
		{name: "a header without a name", args: []string{"crm", "/contacts"}, headers: []string{": x"}, code: "INVALID_REQUEST"},
	} {
		t.Run(c.name, func(t *testing.T) {
			name, got, err := connectionCallOf(c.args, c.query, c.headers, c.body, []byte(c.body))
			if c.code != "" {
				var e *output.Error
				if !errors.As(err, &e) || e.Code != c.code {
					t.Fatalf("err = %v, want %s", err, c.code)
				}
				return
			}
			if err != nil || name != c.args[0] || !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %q %+v %v, want %+v", name, got, err, c.want)
			}
		})
	}
}

func TestCallBodyOf(t *testing.T) {
	for data, want := range map[string]callBodySource{
		"":            noBody{},
		"-":           inputBody{from: "-", data: "-"},
		"@order.json": inputBody{from: "order.json", data: "@order.json"},
		`{"a":1}`:     literalBody{text: `{"a":1}`},
	} {
		if got := callBodyOf(data); got != want {
			t.Errorf("callBodyOf(%q) = %#v, want %#v", data, got, want)
		}
	}
}

func TestConnectionCallText(t *testing.T) {
	for _, c := range []struct {
		out  apitypes.ConnectionCallResult
		want string
	}{
		{apitypes.ConnectionCallResult{Status: 200, Body: `{"ok":true}`}, "xero answered 200.\n{\"ok\":true}\n"},
		{apitypes.ConnectionCallResult{Status: 204}, "xero answered 204.\n"},
		{apitypes.ConnectionCallResult{Status: 200, Encoding: "base64", Bytes: 12}, "xero answered 200.\nThe answer is not text (12 bytes); --json gives it in base64.\n"},
		{apitypes.ConnectionCallResult{Status: 200, Body: "a", Truncated: true}, "xero answered 200.\na\nThe answer was longer than this; narrow the call for the rest.\n"},
	} {
		if got := connectionCallText("xero", c.out); got != c.want {
			t.Errorf("connectionCallText(%+v) = %q, want %q", c.out, got, c.want)
		}
	}
}
