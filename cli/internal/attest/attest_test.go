package attest

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"runtime/debug"
	"strings"
	"testing"
)

func TestSBOM(t *testing.T) {
	infos := []*debug.BuildInfo{
		{GoVersion: "go1.27.4", Deps: []*debug.Module{{Path: "github.com/spf13/cobra", Version: "v1.10.2", Sum: "h1:abc="}}},
		{GoVersion: "go1.27.4", Deps: []*debug.Module{
			{Path: "github.com/spf13/cobra", Version: "v1.10.2", Sum: "h1:abc="},
			{Path: "golang.org/x/sys", Version: "v0.1.0", Replace: &debug.Module{Path: "golang.org/x/sys", Version: "v0.2.0"}},
		}},
	}
	a, err := SBOM("2026.12.03-abc1234", 1796000000, infos)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := SBOM("2026.12.03-abc1234", 1796000000, infos)
	if string(a) != string(b) {
		t.Error("the same release gives other bytes")
	}
	var doc struct {
		BOMFormat  string                        `json:"bomFormat"`
		Metadata   struct{ Component component } `json:"metadata"`
		Components []component                   `json:"components"`
	}
	if err := json.Unmarshal(a, &doc); err != nil || doc.BOMFormat != "CycloneDX" || doc.Metadata.Component.Version != "2026.12.03-abc1234" {
		t.Fatalf("doc = %+v %v", doc, err)
	}
	var purls []string
	for _, c := range doc.Components {
		purls = append(purls, c.PURL)
	}
	if got := strings.Join(purls, " "); got != "pkg:golang/github.com/spf13/cobra@v1.10.2 pkg:golang/golang.org/x/sys@v0.2.0 pkg:golang/std@1.27.4" {
		t.Errorf("components = %s", got)
	}
	if _, err := SBOM("v", 0, nil); err == nil {
		t.Error("no programs makes no SBOM")
	}
}

func TestProvenanceSignsEveryFile(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	pubB64, privB64 := base64.StdEncoding.EncodeToString(pub), base64.StdEncoding.EncodeToString(priv)
	files := map[string]string{"whisk_linux_amd64": strings.Repeat("a", 64), SBOMName: strings.Repeat("b", 64)}
	st, err := Statement("2026.12.03-abc1234", 1796000000, "go1.27.4", files)
	if err != nil {
		t.Fatal(err)
	}
	env, err := Envelope(st, privB64)
	if err != nil || !strings.HasSuffix(string(env), "}\n") || strings.Count(string(env), "\n") != 1 {
		t.Fatalf("envelope = %q %v", env, err)
	}
	got, err := Open(env, pubB64)
	if err != nil || string(got) != string(st) {
		t.Fatalf("open = %v", err)
	}
	var s struct {
		Type          string `json:"_type"`
		PredicateType string `json:"predicateType"`
		Subject       []struct {
			Name   string            `json:"name"`
			Digest map[string]string `json:"digest"`
		} `json:"subject"`
	}
	if err := json.Unmarshal(got, &s); err != nil || s.PredicateType != "https://slsa.dev/provenance/v1" || len(s.Subject) != 2 ||
		s.Subject[0].Name != SBOMName || s.Subject[1].Digest["sha256"] != files["whisk_linux_amd64"] {
		t.Errorf("statement = %+v %v", s, err)
	}

	other, _, _ := ed25519.GenerateKey(rand.Reader)
	if _, err := Open(env, base64.StdEncoding.EncodeToString(other)); err == nil {
		t.Error("another key opens the envelope")
	}
	var e envelope
	_ = json.Unmarshal(env, &e)
	e.Payload = base64.StdEncoding.EncodeToString([]byte(`{"_type":"forged"}`))
	forged, _ := json.Marshal(e)
	if _, err := Open(forged, pubB64); err == nil {
		t.Error("a changed statement opens")
	}
	if _, err := Statement("v", 0, "go1", map[string]string{"x": "short"}); err == nil {
		t.Error("a file without a SHA-256 is attested")
	}
}
