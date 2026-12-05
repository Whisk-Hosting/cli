package attest

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	SBOMName       = "sbom.cdx.json"
	ProvenanceName = "provenance.intoto.jsonl"
)

const SourceRepo = "https://github.com/Whisk-Hosting/cli"

type component struct {
	Type       string     `json:"type"`
	BOMRef     string     `json:"bom-ref,omitempty"`
	Name       string     `json:"name"`
	Version    string     `json:"version,omitempty"`
	PURL       string     `json:"purl,omitempty"`
	Properties []property `json:"properties,omitempty"`
}

type property struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func SBOM(version string, released int64, infos []*debug.BuildInfo) ([]byte, error) {
	if len(infos) == 0 {
		return nil, errors.New("no program's build information to list")
	}
	mods := map[string]component{}
	goVersions := map[string]bool{}
	for _, bi := range infos {
		goVersions[bi.GoVersion] = true
		for _, d := range bi.Deps {
			if d.Replace != nil {
				d = d.Replace
			}
			c := component{Type: "library", Name: d.Path, Version: d.Version, PURL: "pkg:golang/" + d.Path + "@" + d.Version}
			c.BOMRef = c.PURL
			if d.Sum != "" {
				c.Properties = []property{{Name: "golang:h1", Value: d.Sum}}
			}
			mods[c.PURL] = c
		}
	}
	comps := make([]component, 0, len(mods)+len(goVersions))
	for _, c := range mods {
		comps = append(comps, c)
	}
	for v := range goVersions {
		gv := strings.TrimPrefix(v, "go")
		comps = append(comps, component{Type: "platform", BOMRef: "pkg:golang/std@" + gv, Name: "go", Version: gv, PURL: "pkg:golang/std@" + gv})
	}
	slices.SortFunc(comps, func(a, b component) int { return strings.Compare(a.BOMRef, b.BOMRef) })
	sum := sha256.Sum256([]byte("whisk-cli-sbom " + version))
	doc := map[string]any{
		"bomFormat":    "CycloneDX",
		"specVersion":  "1.6",
		"serialNumber": "urn:uuid:" + uuidOf(sum[:16]),
		"version":      1,
		"metadata": map[string]any{
			"timestamp": time.Unix(released, 0).UTC().Format(time.RFC3339),
			"component": component{Type: "application", BOMRef: "whisk", Name: "whisk", Version: version,
				PURL: "pkg:github/Whisk-Hosting/cli@" + version},
			"supplier": map[string]any{"name": "Whisk", "url": []string{"https://whisk.run"}},
		},
		"components": comps,
	}
	return json.MarshalIndent(doc, "", "  ")
}

func uuidOf(b []byte) string {
	u := slices.Clone(b)
	u[6] = u[6]&0x0f | 0x50
	u[8] = u[8]&0x3f | 0x80
	h := hex.EncodeToString(u)
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

func Statement(version string, released int64, goVersion string, files map[string]string) ([]byte, error) {
	if len(files) == 0 {
		return nil, errors.New("no file to attest")
	}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	slices.Sort(names)
	subjects := make([]map[string]any, 0, len(names))
	for _, n := range names {
		if len(files[n]) != 64 {
			return nil, fmt.Errorf("%s has no SHA-256", n)
		}
		subjects = append(subjects, map[string]any{"name": n, "digest": map[string]string{"sha256": files[n]}})
	}
	st := map[string]any{
		"_type":         "https://in-toto.io/Statement/v1",
		"subject":       subjects,
		"predicateType": "https://slsa.dev/provenance/v1",
		"predicate": map[string]any{
			"buildDefinition": map[string]any{
				"buildType": "https://whisk.run/attestations/cli-dist/v1",
				"externalParameters": map[string]any{
					"source":  "git+" + SourceRepo + "@refs/tags/" + version,
					"targets": "linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64",
				},
				"internalParameters": map[string]any{"go": goVersion, "cgo": false, "trimpath": true},
				"resolvedDependencies": []map[string]any{
					{"uri": "git+" + SourceRepo + "@refs/tags/" + version},
					{"uri": "pkg:golang/std@" + strings.TrimPrefix(goVersion, "go")},
				},
			},
			"runDetails": map[string]any{
				"builder":  map[string]any{"id": "https://whisk.run/attestations/builder/v1"},
				"metadata": map[string]any{"invocationId": version, "finishedOn": time.Unix(released, 0).UTC().Format(time.RFC3339)},
			},
		},
	}
	return json.Marshal(st)
}

const PayloadType = "application/vnd.in-toto+json"

func pae(payloadType string, payload []byte) []byte {
	return []byte("DSSEv1 " + strconv.Itoa(len(payloadType)) + " " + payloadType + " " + strconv.Itoa(len(payload)) + " " + string(payload))
}

type envelope struct {
	PayloadType string      `json:"payloadType"`
	Payload     string      `json:"payload"`
	Signatures  []signature `json:"signatures"`
}

type signature struct {
	KeyID string `json:"keyid"`
	Sig   string `json:"sig"`
}

func KeyID(publicB64 string) string {
	raw, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(publicB64))
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func Envelope(statement []byte, privateB64 string) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(privateB64))
	if err != nil || len(raw) != ed25519.PrivateKeySize {
		return nil, errors.New("the release key is not a base64 Ed25519 private key; run make release-key")
	}
	key := ed25519.PrivateKey(raw)
	pub := base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey))
	env := envelope{PayloadType: PayloadType, Payload: base64.StdEncoding.EncodeToString(statement), Signatures: []signature{{
		KeyID: KeyID(pub), Sig: base64.StdEncoding.EncodeToString(ed25519.Sign(key, pae(PayloadType, statement))),
	}}}
	out, err := json.Marshal(env)
	return append(out, '\n'), err
}

func Open(env []byte, publicB64 string) ([]byte, error) {
	var e envelope
	if err := json.Unmarshal(env, &e); err != nil {
		return nil, errors.New("the provenance is not a DSSE envelope")
	}
	pub, err := base64.StdEncoding.DecodeString(strings.TrimSpace(publicB64))
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return nil, errors.New("the public key is not a base64 Ed25519 key")
	}
	payload, err := base64.StdEncoding.DecodeString(e.Payload)
	if err != nil || e.PayloadType != PayloadType {
		return nil, errors.New("the envelope holds no in-toto statement")
	}
	for _, s := range e.Signatures {
		sig, err := base64.StdEncoding.DecodeString(s.Sig)
		if err == nil && ed25519.Verify(ed25519.PublicKey(pub), pae(e.PayloadType, payload), sig) {
			return payload, nil
		}
	}
	return nil, errors.New("the provenance is not signed by this key")
}
