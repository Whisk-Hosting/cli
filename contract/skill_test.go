package contract

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// manifestKeys answers every key whisk.yaml takes that an agent writes by hand: the top-level
// properties, the properties of the top-level objects, and the fields of a function and a
// webhook. The fields of hmac settings are a preset's, documented in webhook-presets.yaml.
func manifestKeys(t *testing.T) []string {
	t.Helper()
	type node struct {
		Properties map[string]node `json:"properties"`
	}
	var schema struct {
		node
		Defs map[string]node `json:"$defs"`
	}
	if err := json.Unmarshal(ManifestSchema, &schema); err != nil {
		t.Fatalf("whisk.schema.json: %v", err)
	}
	keys := []string{}
	for name, prop := range schema.Properties {
		keys = append(keys, name)
		for sub := range prop.Properties {
			keys = append(keys, name+"."+sub)
		}
	}
	for _, def := range []string{"function", "webhook"} {
		for sub := range schema.Defs[def].Properties {
			keys = append(keys, def+"."+sub)
		}
	}
	sort.Strings(keys)
	return keys
}

// keyWritten reports whether text names a manifest key written as YAML or in backticks: the leaf
// at a line's start or after a space, brace, comma, backtick, dot or dash, and followed by a colon
// or a backtick. It looks with strings.Index, which stays quick under the race detector where a
// regular expression per key does not.
func keyWritten(text, leaf string) bool {
	for at := 0; leaf != ""; {
		i := strings.Index(text[at:], leaf)
		if i < 0 {
			return false
		}
		start, end := at+i, at+i+len(leaf)
		before := start == 0 || strings.ContainsRune(" \t\n\f\r{,`.-", rune(text[start-1]))
		after := end < len(text) && (text[end] == ':' || text[end] == '`')
		if before && after {
			return true
		}
		at = start + 1
	}
	return false
}

// TestSkillNamesEveryManifestKey holds the skill to CONTRACT.md §12: an agent learns every
// feature from the skill, so every key the manifest takes appears in SKILL.md or one of its
// files, written as YAML or in backticks.
func TestSkillNamesEveryManifestKey(t *testing.T) {
	full := FullSkill()
	for _, key := range manifestKeys(t) {
		leaf := regexp.MustCompile(`[^.]+$`).FindString(key)
		if !keyWritten(full, leaf) {
			t.Errorf("the skill never names %s; add it where an agent would look for it", key)
		}
	}
}
