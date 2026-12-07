package attest

import (
	"cmp"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"maps"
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
	mods := maps.Collect(depComponents(infos))
	goVersions := slices.Sorted(maps.Keys(maps.Collect(goVersionSet(infos))))
	comps := slices.SortedFunc(slices.Values(slices.Concat(
		slices.Collect(valuesOf(slices.Sorted(maps.Keys(mods)), mods)),
		slices.Collect(platformComponents(goVersions)),
	)), func(a, b component) int { return strings.Compare(a.BOMRef, b.BOMRef) })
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

func depComponents(infos []*debug.BuildInfo) iter.Seq2[string, component] {
	return func(yield func(string, component) bool) {
		for _, bi := range infos {
			for _, d := range bi.Deps {
				c := depComponent(cmp.Or(d.Replace, d))
				if !yield(c.PURL, c) {
					return
				}
			}
		}
	}
}

func goVersionSet(infos []*debug.BuildInfo) iter.Seq2[string, bool] {
	return func(yield func(string, bool) bool) {
		for _, bi := range infos {
			if !yield(bi.GoVersion, true) {
				return
			}
		}
	}
}

func valuesOf(keys []string, m map[string]component) iter.Seq[component] {
	return func(yield func(component) bool) {
		for _, k := range keys {
			if !yield(m[k]) {
				return
			}
		}
	}
}

func platformComponents(versions []string) iter.Seq[component] {
	return func(yield func(component) bool) {
		for _, v := range versions {
			if !yield(platformComponent(v)) {
				return
			}
		}
	}
}

func subjectsOf(names []string, files map[string]string) iter.Seq[map[string]any] {
	return func(yield func(map[string]any) bool) {
		for _, n := range names {
			if !yield(map[string]any{"name": n, "digest": map[string]string{"sha256": files[n]}}) {
				return
			}
		}
	}
}

func signaturesOf(sigs []signature) iter.Seq[[]byte] {
	return func(yield func([]byte) bool) {
		for _, s := range sigs {
			sig, _ := base64.StdEncoding.DecodeString(s.Sig)
			if !yield(sig) {
				return
			}
		}
	}
}

func depComponent(d *debug.Module) component {
	purl := "pkg:golang/" + d.Path + "@" + d.Version
	return component{Type: "library", BOMRef: purl, Name: d.Path, Version: d.Version, PURL: purl, Properties: sumProperties(d.Sum)}
}

func sumProperties(sum string) []property {
	if sum == "" {
		return nil
	}
	return []property{{Name: "golang:h1", Value: sum}}
}

func platformComponent(v string) component {
	gv := strings.TrimPrefix(v, "go")
	return component{Type: "platform", BOMRef: "pkg:golang/std@" + gv, Name: "go", Version: gv, PURL: "pkg:golang/std@" + gv}
}

func uuidOf(b []byte) string {
	u := slices.Concat(b[:6], []byte{b[6]&0x0f | 0x50}, b[7:8], []byte{b[8]&0x3f | 0x80}, b[9:])
	h := hex.EncodeToString(u)
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

func Statement(version string, released int64, goVersion string, files map[string]string) ([]byte, error) {
	if len(files) == 0 {
		return nil, errors.New("no file to attest")
	}
	names := slices.Sorted(maps.Keys(files))
	if bad := slices.IndexFunc(names, func(n string) bool { return len(files[n]) != 64 }); bad >= 0 {
		return nil, fmt.Errorf("%s has no SHA-256", names[bad])
	}
	subjects := slices.Collect(subjectsOf(names, files))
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

func privateKey(privateB64 string) (ed25519.PrivateKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(privateB64))
	if err != nil || len(raw) != ed25519.PrivateKeySize {
		return nil, errors.New("the release key is not a base64 Ed25519 private key; run make release-key")
	}
	return ed25519.PrivateKey(raw), nil
}

func envelopeJSON(statement []byte, pub ed25519.PublicKey, sig []byte) ([]byte, error) {
	env := envelope{PayloadType: PayloadType, Payload: base64.StdEncoding.EncodeToString(statement), Signatures: []signature{{
		KeyID: KeyID(base64.StdEncoding.EncodeToString(pub)), Sig: base64.StdEncoding.EncodeToString(sig),
	}}}
	out, err := json.Marshal(env)
	return slices.Concat(out, []byte{'\n'}), err
}

type sealed struct {
	payload []byte
	pub     ed25519.PublicKey
	sigs    [][]byte
}

func unseal(env []byte, publicB64 string) (sealed, error) {
	var e envelope
	if err := json.Unmarshal(env, &e); err != nil {
		return sealed{}, errors.New("the provenance is not a DSSE envelope")
	}
	pub, err := base64.StdEncoding.DecodeString(strings.TrimSpace(publicB64))
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return sealed{}, errors.New("the public key is not a base64 Ed25519 key")
	}
	payload, err := base64.StdEncoding.DecodeString(e.Payload)
	if err != nil || e.PayloadType != PayloadType {
		return sealed{}, errors.New("the envelope holds no in-toto statement")
	}
	sigs := slices.Collect(signaturesOf(e.Signatures))
	return sealed{payload: payload, pub: ed25519.PublicKey(pub), sigs: sigs}, nil
}

func opened(s sealed, verified bool) ([]byte, error) {
	if !verified {
		return nil, errors.New("the provenance is not signed by this key")
	}
	return s.payload, nil
}
