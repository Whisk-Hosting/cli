package endpoints

import (
	"encoding"
	"encoding/json"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"
)

func Wire(specs []Spec) map[string]any {
	defs := map[string]any{}
	g := &schemas{defs: defs, ref: "#/$defs/"}
	routes := map[string]any{}
	for _, s := range specs {
		in, out := s.Wire()
		route := map[string]any{"answer": g.of(out)}
		switch {
		case in == reflect.TypeFor[None]():
		case len(QueryNames(in)) > 0:
			route["query"] = querySchema(in)
		default:
			route["body"] = g.of(in)
		}
		routes[s.Pattern()] = route
	}
	return map[string]any{"routes": routes, "$defs": defs}
}

var (
	marshaler     = reflect.TypeFor[json.Marshaler]()
	textMarshaler = reflect.TypeFor[encoding.TextMarshaler]()
	pkgPath       = regexp.MustCompile(`[\w.-]+(/[\w.-]+)+\.`)
)

func typeName(t reflect.Type) string {
	return pkgPath.ReplaceAllStringFunc(t.PkgPath()+"."+t.Name(), func(s string) string {
		return s[strings.LastIndex(s[:len(s)-1], "/")+1:]
	})
}

func Body(s Spec, components map[string]any) map[string]any {
	in, _ := s.Wire()
	if in == reflect.TypeFor[None]() || len(QueryNames(in)) > 0 {
		return nil
	}
	g := &schemas{defs: components, ref: "#/components/schemas/", closed: true}
	return g.of(in)
}

func QueryTypes(s Spec) map[string]string {
	in, _ := s.Wire()
	out := map[string]string{}
	for name, schema := range querySchema(in) {
		t, _ := schema.(map[string]any)["type"].(string)
		out[name] = t
	}
	return out
}

type schemas struct {
	defs   map[string]any
	ref    string
	closed bool
}

func (g *schemas) of(t reflect.Type) map[string]any {
	switch {
	case t == reflect.TypeFor[None]():
		return map[string]any{"type": "null"}
	case t == reflect.TypeFor[time.Time]():
		return map[string]any{"type": "string", "format": "date-time"}
	case t == reflect.TypeFor[json.RawMessage]():
		return map[string]any{}
	case t.Kind() != reflect.Pointer && t.Kind() != reflect.Interface &&
		(t.Implements(marshaler) || reflect.PointerTo(t).Implements(marshaler) || t.Implements(textMarshaler) || reflect.PointerTo(t).Implements(textMarshaler)):
		return map[string]any{"x-marshals": typeName(t)}
	}
	switch t.Kind() {
	case reflect.Pointer:
		return g.of(t.Elem())
	case reflect.Bool:
		return named(t, map[string]any{"type": "boolean"})
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return named(t, map[string]any{"type": "integer"})
	case reflect.Float32, reflect.Float64:
		return named(t, map[string]any{"type": "number"})
	case reflect.String:
		return named(t, map[string]any{"type": "string"})
	case reflect.Slice, reflect.Array:
		if t.Elem().Kind() == reflect.Uint8 {
			return map[string]any{"type": "string", "format": "byte"}
		}
		return map[string]any{"type": "array", "items": g.of(t.Elem())}
	case reflect.Map:
		return map[string]any{"type": "object", "additionalProperties": g.of(t.Elem())}
	case reflect.Interface:
		return map[string]any{}
	case reflect.Invalid, reflect.Uintptr, reflect.Complex64, reflect.Complex128, reflect.Chan, reflect.Func, reflect.UnsafePointer:
		return map[string]any{"x-unsupported": t.String()}
	case reflect.Struct:
		if t.Name() == "" {
			return g.structSchema(t)
		}
		name := typeName(t)
		if _, ok := g.defs[name]; !ok {
			g.defs[name] = map[string]any{}
			g.defs[name] = g.structSchema(t)
		}
		return map[string]any{"$ref": g.ref + name}
	}
	return map[string]any{"x-unsupported": t.String()}
}

func named(t reflect.Type, s map[string]any) map[string]any {
	if t.Name() != "" && t.PkgPath() != "" {
		s["x-type"] = typeName(t)
	}
	return s
}

func (g *schemas) structSchema(t reflect.Type) map[string]any {
	props := map[string]any{}
	var required []string
	own := map[string]bool{}
	var embeddedRequired []string
	for _, embedded := range []bool{true, false} {
		for i := range t.NumField() {
			f := t.Field(i)
			if isEmbedded(f) != embedded {
				continue
			}
			fieldProps, fieldRequired := g.fieldSchema(f)
			for k, v := range fieldProps {
				props[k] = v
				own[k] = !embedded
			}
			if embedded {
				embeddedRequired = append(embeddedRequired, fieldRequired...)
			} else {
				required = append(required, fieldRequired...)
			}
		}
	}
	for _, n := range embeddedRequired {
		if !own[n] {
			required = append(required, n)
		}
	}
	out := map[string]any{"type": "object", "properties": props}
	if g.closed {
		out["additionalProperties"] = false
		return out
	}
	if len(required) > 0 {
		slices.Sort(required)
		out["required"] = slices.Compact(required)
	}
	return out
}

func (g *schemas) fieldSchema(f reflect.StructField) (map[string]any, []string) {
	tag, hasTag := f.Tag.Lookup("json")
	name, opts, _ := strings.Cut(tag, ",")
	if name == "-" && opts == "" {
		return nil, nil
	}
	if ft := derefType(f.Type); f.Anonymous && !hasTag && ft.Kind() == reflect.Struct {
		embedded := g.structSchema(ft)
		required, _ := embedded["required"].([]string)
		return embedded["properties"].(map[string]any), required
	}
	if !f.IsExported() {
		return nil, nil
	}
	if name == "" {
		name = f.Name
	}
	s := g.of(f.Type)
	if strings.Contains(opts, "string") {
		s = map[string]any{"type": "string", "x-encodes": s}
	}
	if strings.Contains(opts, "omitempty") || strings.Contains(opts, "omitzero") {
		return map[string]any{name: s}, nil
	}
	return map[string]any{name: s}, []string{name}
}

func derefType(t reflect.Type) reflect.Type {
	if t.Kind() == reflect.Pointer {
		return t.Elem()
	}
	return t
}

func querySchema(t reflect.Type) map[string]any {
	props := map[string]any{}
	for i := range t.NumField() {
		f := t.Field(i)
		if name, ok := f.Tag.Lookup("query"); ok && name != "-" {
			props[name] = (&schemas{defs: map[string]any{}}).of(f.Type)
		}
	}
	return props
}

func isEmbedded(f reflect.StructField) bool {
	_, hasTag := f.Tag.Lookup("json")
	return f.Anonymous && !hasTag && derefType(f.Type).Kind() == reflect.Struct
}
