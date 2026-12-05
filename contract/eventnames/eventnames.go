package eventnames

import (
	"bytes"
	"encoding/json"
	"strings"
)

func Namespace(appID, name string) string {
	if appID == "" || strings.HasPrefix(name, appID+"/") {
		return name
	}
	return appID + "/" + name
}

func Bare(appID, name string) string { return strings.TrimPrefix(name, appID+"/") }

const (
	CronRunPrefix  = "whisk/cron.run."
	ScheduledTimer = "inngest/scheduled.timer"
)

func Scheduled(appID string, body []byte) ([]byte, bool) {
	v, _, ok := decode(body)
	if !ok || appID == "" {
		return body, false
	}
	out, changed := walkEvents(v, func(name string) (string, bool) {
		if strings.HasPrefix(Bare(appID, name), CronRunPrefix) {
			return ScheduledTimer, true
		}
		return name, false
	})
	if !changed {
		return body, false
	}
	return encode(out, body)
}

func Strip(appID string, body []byte) ([]byte, bool) {
	v, _, ok := decode(body)
	if !ok || appID == "" {
		return body, false
	}
	prefix := appID + "/"
	out, changed := walkEvents(v, func(name string) (string, bool) {
		if !strings.HasPrefix(name, prefix) {
			return name, false
		}
		if bare := strings.TrimPrefix(name, prefix); !strings.HasPrefix(bare, CronRunPrefix) {
			return bare, true
		}
		return ScheduledTimer, true
	})
	if !changed {
		return body, false
	}
	return encode(out, body)
}

func walkEvents(v any, rename func(string) (string, bool)) (any, bool) {
	switch x := v.(type) {
	case map[string]any:
		changed := false
		if name, ok := x["name"].(string); ok {
			if _, event := x["data"]; event {
				if next, c := rename(name); c {
					x["name"], changed = next, true
				}
			}
		}
		for k, child := range x {
			if next, c := walkEvents(child, rename); c {
				x[k], changed = next, true
			}
		}
		return x, changed
	case []any:
		changed := false
		for i, child := range x {
			if next, c := walkEvents(child, rename); c {
				x[i], changed = next, true
			}
		}
		return x, changed
	}
	return v, false
}

const waitOp = "WaitForEvent"

func PrefixWaits(appID string, body []byte) ([]byte, bool) {
	v, dropped, ok := decode(body)
	ops, list := v.([]any)
	if !ok || !list || appID == "" {
		return body, false
	}
	if !prefixOps(appID, ops) && !dropped {
		return body, false
	}
	return encode(ops, body)
}

func PrefixCheckpointWaits(appID string, body []byte) ([]byte, bool) {
	v, dropped, ok := decode(body)
	call, obj := v.(map[string]any)
	if !ok || !obj || appID == "" {
		return body, false
	}
	renamed := canonicalKeys(call, "steps") || dropped
	ops, list := call["steps"].([]any)
	if !list || !prefixOps(appID, ops) && !renamed {
		return body, false
	}
	return encode(call, body)
}

func prefixOps(appID string, ops []any) bool {
	changed := false
	for _, raw := range ops {
		op, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if canonicalKeys(op, "op", "name", "opts") {
			changed = true
		}
		if opts, ok := op["opts"].(map[string]any); ok && canonicalKeys(opts, "event") {
			changed = true
		}
		if code, _ := op["op"].(string); !strings.EqualFold(code, waitOp) {
			continue
		}
		target, key := op, "name"
		if opts, ok := op["opts"].(map[string]any); ok {
			if event, ok := opts["event"].(string); ok && event != "" {
				target, key = opts, "event"
			}
		}
		if name, ok := target[key].(string); ok && name != "" && name != Namespace(appID, name) {
			target[key], changed = Namespace(appID, name), true
		}
	}
	return changed
}

func canonicalKeys(m map[string]any, fields ...string) bool {
	changed := false
	for _, f := range fields {
		var found []string
		for k := range m {
			if strings.EqualFold(k, f) {
				found = append(found, k)
			}
		}
		switch {
		case len(found) > 1:
			for _, k := range found {
				delete(m, k)
			}
			changed = true
		case len(found) == 1 && found[0] != f:
			m[f] = m[found[0]]
			delete(m, found[0])
			changed = true
		}
	}
	return changed
}

func decode(body []byte) (v any, dropped, ok bool) {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	v, dropped, err := decodeValue(dec)
	if err != nil {
		return nil, false, false
	}
	return v, dropped, true
}

func decodeValue(dec *json.Decoder) (any, bool, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, false, err
	}
	switch tok {
	case json.Delim('['):
		return decodeList(dec)
	case json.Delim('{'):
		return decodeObject(dec)
	}
	return tok, false, nil
}

func decodeList(dec *json.Decoder) (any, bool, error) {
	list, dropped := []any{}, false
	for dec.More() {
		child, d, err := decodeValue(dec)
		if err != nil {
			return nil, false, err
		}
		list, dropped = append(list, child), dropped || d
	}
	_, err := dec.Token()
	return list, dropped, err
}

func decodeObject(dec *json.Decoder) (any, bool, error) {
	obj, repeated, dropped := map[string]any{}, map[string]bool{}, false
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return nil, false, err
		}
		k, _ := key.(string)
		child, d, err := decodeValue(dec)
		if err != nil {
			return nil, false, err
		}
		if _, seen := obj[k]; seen {
			repeated[k] = true
		}
		obj[k], dropped = child, dropped || d
	}
	if _, err := dec.Token(); err != nil {
		return nil, false, err
	}
	for k := range repeated {
		delete(obj, k)
	}
	return obj, dropped || len(repeated) > 0, nil
}

func encode(v any, original []byte) ([]byte, bool) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return original, false
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), true
}
