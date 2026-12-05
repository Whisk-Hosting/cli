package whisk

import (
	"encoding/json"
	"fmt"
	"iter"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/whisk-run/cli/internal/output"
	"github.com/whisk-run/contract/apitypes"
)

// What whisk connections call sends and what it prints are decided here; connections_call_shell.go
// reads the body, asks the API and prints.

// callBodySource is where --data's body comes from.
type callBodySource interface {
	read(s *session) ([]byte, error)
}

// noBody is a call without one.
type noBody struct{}

// literalBody is --data's text itself.
type literalBody struct{ text string }

// inputBody is a file after @, or stdin for -.
type inputBody struct{ from, data string }

// callBodyOf is where --data's body comes from.
func callBodyOf(data string) callBodySource {
	from, file := strings.CutPrefix(data, "@")
	switch {
	case data == "":
		return noBody{}
	case data == "-":
		return inputBody{from: "-", data: data}
	case file:
		return inputBody{from: from, data: data}
	}
	return literalBody{text: data}
}

// callHeaderLine is one -H "Name: value", read.
type callHeaderLine struct {
	name, value string
	ok          bool
	line        string
}

func callHeaderOf(line string) callHeaderLine {
	k, v, ok := strings.Cut(line, ":")
	name := http.CanonicalHeaderKey(strings.TrimSpace(k))
	return callHeaderLine{name: name, value: strings.TrimSpace(v), ok: ok && name != "", line: line}
}

// connectionCallOf is the call whisk connections call NAME [METHOD] PATH asks for: the method is
// GET unless given, a query on the path or in --query goes in Query, a body is JSON unless a
// header says otherwise.
func connectionCallOf(args []string, query string, lines []string, data string, body []byte) (string, apitypes.ConnectionCallRequest, error) {
	headers := callHeadersOf(lines)
	if i := slices.IndexFunc(headers, func(h callHeaderLine) bool { return !h.ok }); i >= 0 {
		return "", apitypes.ConnectionCallRequest{}, output.New("INVALID_REQUEST", fmt.Sprintf("%q is not a header.", headers[i].line), `Pass each header as "Name: value".`, map[string]any{"header": headers[i].line})
	}
	all := maps.Collect(callHeaderPairs(slices.Concat(defaultCallHeaders(body, headers), headers)))
	if len(body) > 0 && isJSONType(all["Content-Type"]) && !json.Valid(body) {
		return "", apitypes.ConnectionCallRequest{}, output.New("INVALID_REQUEST", "The body is not valid JSON.", `Fix the JSON, or set another type with -H "Content-Type: ...".`, map[string]any{"data": data})
	}
	path, onPath, _ := strings.Cut(args[len(args)-1], "?")
	return args[0], apitypes.ConnectionCallRequest{Method: callMethodOf(args), Path: path, Query: joinQueries(onPath, strings.TrimPrefix(query, "?")), Headers: nilIfEmpty(all), Body: string(body)}, nil
}

// callMethodOf is the method NAME METHOD PATH names, or GET for NAME PATH.
func callMethodOf(args []string) string {
	if len(args) == 3 {
		return strings.ToUpper(args[1])
	}
	return "GET"
}

// callHeadersOf is each -H read, in order.
func callHeadersOf(lines []string) []callHeaderLine {
	if len(lines) == 0 {
		return nil
	}
	return append([]callHeaderLine{callHeaderOf(lines[0])}, callHeadersOf(lines[1:])...)
}

// defaultCallHeaders is the JSON type a body has when no header names one.
func defaultCallHeaders(body []byte, headers []callHeaderLine) []callHeaderLine {
	if len(body) == 0 || slices.ContainsFunc(headers, func(h callHeaderLine) bool { return h.name == "Content-Type" }) {
		return nil
	}
	return []callHeaderLine{{name: "Content-Type", value: "application/json", ok: true}}
}

// callHeaderPairs is the headers as names and values; a later one with the same name wins.
func callHeaderPairs(headers []callHeaderLine) iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		for _, h := range headers {
			if !yield(h.name, h.value) {
				return
			}
		}
	}
}

// joinQueries is the query on the path and --query's, joined.
func joinQueries(onPath, flag string) string {
	if onPath == "" || flag == "" {
		return onPath + flag
	}
	return onPath + "&" + flag
}

func nilIfEmpty(m map[string]string) map[string]string {
	if len(m) == 0 {
		return nil
	}
	return m
}

// connectionCallJSON is what --json prints.
func connectionCallJSON(org, app, name string, out apitypes.ConnectionCallResult) map[string]any {
	return map[string]any{"org": org, "app": app, "connection": name, "result": out}
}

// connectionCallText is what a person sees: the status, then the answer.
func connectionCallText(name string, out apitypes.ConnectionCallResult) string {
	return fmt.Sprintf("%s answered %d.\n", name, out.Status) + callAnswerText(out) + callMoreText(out.Truncated)
}

func callAnswerText(out apitypes.ConnectionCallResult) string {
	if out.Encoding == "base64" {
		return fmt.Sprintf("The answer is not text (%d bytes); --json gives it in base64.\n", out.Bytes)
	}
	if out.Body == "" {
		return ""
	}
	return out.Body + "\n"
}

func callMoreText(truncated bool) string {
	if truncated {
		return "The answer was longer than this; narrow the call for the rest.\n"
	}
	return ""
}

// connectionsCallCommand is whisk connections call, before its flags (CONTROL-PLANE.md §6.8 "A
// person's own calls").
func connectionsCallCommand(run func(*cobra.Command, []string) error) *cobra.Command {
	return &cobra.Command{
		Use:   "call NAME [METHOD] PATH",
		Short: "Make one call through the app's connection, as the app would",
		Long: `Makes one call through the app's connection to an outside system, as the app's live version
would: only the calls the connection allows, signed by Whisk, so no key is ever in your hands.
It is in the business's audit log.

  whisk connections call xero /Reports/ProfitAndLoss --query fromDate=2026-11-01 -H "xero-tenant-id: ..."
  whisk connections call crm POST /contacts --data @contact.json

The method is GET unless given. --data is the body, @file for a file or - for stdin.`,
		Args: cobra.RangeArgs(2, 3),
		RunE: run,
	}
}
