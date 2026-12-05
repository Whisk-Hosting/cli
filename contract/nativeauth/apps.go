package nativeauth

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

const (
	AppleAssociationPath = "/.well-known/apple-app-site-association"
	AssetLinksPath       = "/.well-known/assetlinks.json"
	MaxListed            = 10
)

type AndroidApp struct {
	Package      string   `json:"package"`
	Fingerprints []string `json:"sha256"`
}

type Apps struct {
	Origins     []string     `json:"origins"`
	AppleApps   []string     `json:"apple_apps"`
	AndroidApps []AndroidApp `json:"android_apps"`
}

var (
	originScheme   = regexp.MustCompile(`^[a-z][a-z0-9+.-]*$`)
	appleAppID     = regexp.MustCompile(`^[A-Z0-9]{10}\.[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)*$`)
	androidPackage = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*(\.[a-zA-Z][a-zA-Z0-9_]*)+$`)
	fingerprint    = regexp.MustCompile(`^([0-9A-Fa-f]{2}:){31}[0-9A-Fa-f]{2}$`)
)

func ValidOrigin(raw string) bool {
	u, ok := split(raw)
	if !ok || !u.hasAuthority || u.host == "" || u.path != "" || u.query != "" || u.hasFragment || u.hasUser ||
		strings.ContainsAny(raw, "?# \t\r\n\\") || !digits(u.port) {
		return false
	}
	switch u.scheme {
	case "http", "https":
		return isLoopback(u.host) || strings.HasSuffix(strings.ToLower(u.host), ".localhost")
	case "file", "data", "javascript", "blob", "about", "ws", "wss":
		return false
	}
	return originScheme.MatchString(u.scheme)
}

func ValidAppleApp(id string) bool { return appleAppID.MatchString(id) }

func ValidAndroidPackage(name string) bool { return androidPackage.MatchString(name) }

func ValidFingerprint(f string) bool { return fingerprint.MatchString(f) }

func OriginListed(listed []string, origin string) bool {
	return origin != "" && slices.ContainsFunc(listed, func(o string) bool { return strings.EqualFold(o, origin) })
}

func (a Apps) Empty() bool {
	return len(a.Origins) == 0 && len(a.AppleApps) == 0 && len(a.AndroidApps) == 0
}

type appleAssociation struct {
	AppLinks appleAppLinks `json:"applinks"`
}

type appleAppLinks struct {
	Details []appleDetail `json:"details"`
}

type appleDetail struct {
	AppIDs     []string         `json:"appIDs"`
	Components []appleComponent `json:"components"`
}

type appleComponent struct {
	Path string `json:"/"`
}

func AppleAssociation(ids []string) []byte {
	body, _ := json.Marshal(appleAssociation{AppLinks: appleAppLinks{Details: []appleDetail{{AppIDs: ids, Components: []appleComponent{{Path: "*"}}}}}})
	return body
}

type assetLink struct {
	Relation []string    `json:"relation"`
	Target   assetTarget `json:"target"`
}

type assetTarget struct {
	Namespace    string   `json:"namespace"`
	Package      string   `json:"package_name"`
	Fingerprints []string `json:"sha256_cert_fingerprints"`
}

func AssetLinks(apps []AndroidApp) []byte {
	links := slices.Collect(func(yield func(assetLink) bool) {
		for _, a := range apps {
			upper := slices.Collect(func(yield func(string) bool) {
				for _, f := range a.Fingerprints {
					if !yield(strings.ToUpper(f)) {
						return
					}
				}
			})
			if !yield(assetLink{Relation: []string{"delegate_permission/common.handle_all_urls"}, Target: assetTarget{Namespace: "android_app", Package: a.Package, Fingerprints: upper}}) {
				return
			}
		}
	})
	body, _ := json.Marshal(links)
	return body
}
