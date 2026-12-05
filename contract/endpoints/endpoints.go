package endpoints

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/whisk-run/contract/apitypes"
)

type None struct{}

type Route[In, Out any] struct {
	Method string
	Path   string
}

func New[In, Out any](pattern string) Route[In, Out] {
	method, path, ok := strings.Cut(pattern, " ")
	if !ok || method == "" || !strings.HasPrefix(path, "/v1/") {
		panic("endpoints: a route's pattern is \"METHOD /v1/path\", got " + strconv.Quote(pattern))
	}
	if q := reflect.TypeFor[In](); !hasBody(method) && !hasQuery(q) && q != reflect.TypeFor[None]() {
		panic("endpoints: " + pattern + " takes " + q.String() + ", and a GET or HEAD sends no body: tag its fields query")
	}
	return Route[In, Out]{Method: method, Path: path}
}

func (r Route[In, Out]) Pattern() string { return r.Method + " " + r.Path }

func (r Route[In, Out]) Wire() (in, out reflect.Type) {
	return reflect.TypeFor[In](), reflect.TypeFor[Out]()
}

func (r Route[In, Out]) URL(values ...string) (string, error) {
	return fill(r.Path, values)
}

type Spec interface {
	Pattern() string
	Wire() (in, out reflect.Type)
}

type Doer func(ctx context.Context, method, path string, in, out any) error

func Call[Out any](ctx context.Context, do Doer, r Route[None, Out], values ...string) (Out, error) {
	return Send(ctx, do, r, None{}, values...)
}

func Send[In, Out any](ctx context.Context, do Doer, r Route[In, Out], in In, values ...string) (Out, error) {
	var out Out
	path, err := r.URL(values...)
	if err != nil {
		return out, err
	}
	var body any
	switch t := reflect.TypeFor[In](); {
	case t == reflect.TypeFor[None]():
	case hasQuery(t):
		path += Query(in)
	default:
		body = in
	}
	var into any = &out
	if reflect.TypeFor[Out]() == reflect.TypeFor[None]() {
		into = nil
	}
	return out, do(ctx, r.Method, path, body, into)
}

func Query(in any) string {
	v := reflect.Indirect(reflect.ValueOf(in))
	if v.Kind() != reflect.Struct {
		return ""
	}
	q := url.Values{}
	for i := range v.NumField() {
		name, ok := v.Type().Field(i).Tag.Lookup("query")
		if !ok || name == "-" || v.Field(i).IsZero() {
			continue
		}
		q[name] = queryValues(v.Field(i))
	}
	if len(q) == 0 {
		return ""
	}
	return "?" + q.Encode()
}

func queryValues(f reflect.Value) []string {
	if f.Kind() == reflect.Slice {
		out := make([]string, f.Len())
		for i := range out {
			out[i] = fmt.Sprint(f.Index(i).Interface())
		}
		return out
	}
	return []string{fmt.Sprint(f.Interface())}
}

func QueryNames(t reflect.Type) []string {
	var out []string
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil
	}
	for i := range t.NumField() {
		if name, ok := t.Field(i).Tag.Lookup("query"); ok && name != "-" {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return slices.Compact(out)
}

func hasBody(method string) bool {
	return method != http.MethodGet && method != http.MethodHead
}

func hasQuery(t reflect.Type) bool { return len(QueryNames(t)) > 0 }

func fill(path string, values []string) (string, error) {
	segs := strings.Split(path, "/")
	n := 0
	for i, s := range segs {
		if !strings.HasPrefix(s, "{") || !strings.HasSuffix(s, "}") {
			continue
		}
		if n == len(values) {
			return "", fmt.Errorf("endpoints: %s needs a value for %s, and only %d were given", path, s, len(values))
		}
		segs[i] = Segment(values[n])
		n++
	}
	if n != len(values) {
		return "", fmt.Errorf("endpoints: %s takes %d values, and %d were given", path, n, len(values))
	}
	return strings.Join(segs, "/"), nil
}

func Segment(s string) string {
	switch s {
	case ".":
		return "%2E"
	case "..":
		return "%2E%2E"
	}
	return url.PathEscape(s)
}

type Table struct {
	mu    sync.Mutex
	specs []Spec
}

func (t *Table) Add(specs ...Spec) struct{} {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.specs = append(t.specs, specs...)
	return struct{}{}
}

func (t *Table) Sorted() []Spec {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := slices.Clone(t.specs)
	slices.SortFunc(out, func(a, b Spec) int { return strings.Compare(a.Pattern(), b.Pattern()) })
	return out
}

var public = &Table{}

func Public() []Spec { return public.Sorted() }

func Exec(ctx context.Context, do Doer, r Route[None, None], values ...string) error {
	_, err := Send(ctx, do, r, None{}, values...)
	return err
}

func All[In, T any](ctx context.Context, do Doer, r Route[In, apitypes.Page[T]], in In, values ...string) ([]T, error) {
	all := []T{}
	q := reflect.ValueOf(&in).Elem()
	cursor, limit := queryField(q, "cursor"), queryField(q, "limit")
	if !cursor.IsValid() {
		page, err := Send(ctx, do, r, in, values...)
		switch {
		case err != nil:
			return nil, err
		case page.NextCursor != "":
			return nil, fmt.Errorf("endpoints: %s answered a next page and takes no cursor to ask for it", r.Pattern())
		}
		return append(all, page.Items...), nil
	}
	if limit.IsValid() && limit.CanInt() && limit.Int() == 0 {
		limit.SetInt(100)
	}
	for {
		page, err := Send(ctx, do, r, in, values...)
		if err != nil {
			return nil, err
		}
		all = append(all, page.Items...)
		if page.NextCursor == "" {
			return all, nil
		}
		cursor.SetString(page.NextCursor)
	}
}

func queryField(v reflect.Value, name string) reflect.Value {
	if v.Kind() != reflect.Struct {
		return reflect.Value{}
	}
	for i := range v.NumField() {
		if v.Type().Field(i).Tag.Get("query") == name {
			return v.Field(i)
		}
	}
	return reflect.Value{}
}
