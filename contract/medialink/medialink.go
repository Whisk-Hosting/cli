package medialink

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	ParamExpires   = "exp"
	ParamKey       = "kid"
	ParamSignature = "sig"
)

const (
	DefaultLifetime = time.Hour
	MinLifetime     = time.Minute
	MaxLifetime     = 12 * time.Hour
	MaxLinks        = 100
)

const version = "whisk-media-link-v1"

var (
	ErrMalformed = errors.New("the link's exp, kid or sig is missing or malformed")
	ErrBad       = errors.New("the link's signature does not match")
	ErrExpired   = errors.New("the link has expired")
)

type Claim struct {
	Expires int64
	Key     int
	Sig     []byte
}

func Present(q url.Values) bool {
	_, ok := q[ParamSignature]
	return ok
}

func Parse(q url.Values) (Claim, error) {
	if len(q[ParamExpires]) != 1 || len(q[ParamKey]) != 1 || len(q[ParamSignature]) != 1 {
		return Claim{}, ErrMalformed
	}
	exp, err := strconv.ParseInt(q.Get(ParamExpires), 10, 64)
	if err != nil || exp <= 0 {
		return Claim{}, ErrMalformed
	}
	kid, err := strconv.Atoi(q.Get(ParamKey))
	if err != nil || kid < 1 {
		return Claim{}, ErrMalformed
	}
	raw := q.Get(ParamSignature)
	sig, err := base64.RawURLEncoding.Strict().DecodeString(raw)
	if err != nil || len(sig) != sha256.Size || len(raw) != base64.RawURLEncoding.EncodedLen(sha256.Size) {
		return Claim{}, ErrMalformed
	}
	return Claim{Expires: exp, Key: kid, Sig: sig}, nil
}

func Message(appID, resource string, exp int64, kid int) []byte {
	return []byte(strings.Join([]string{version, appID, resource, strconv.FormatInt(exp, 10), strconv.Itoa(kid)}, "\n"))
}

func Sign(key []byte, appID, resource string, exp int64, kid int) string {
	return base64.RawURLEncoding.EncodeToString(mac(key, appID, resource, exp, kid))
}

func Query(exp int64, kid int, sig string) string {
	return ParamExpires + "=" + strconv.FormatInt(exp, 10) + "&" + ParamKey + "=" + strconv.Itoa(kid) + "&" + ParamSignature + "=" + sig
}

func Carry(q url.Values) string {
	return Query(parseInt64(q.Get(ParamExpires)), parseInt(q.Get(ParamKey)), q.Get(ParamSignature))
}

func Verify(key []byte, appID, resource string, c Claim, now time.Time) error {
	if !hmac.Equal(c.Sig, mac(key, appID, resource, c.Expires, c.Key)) {
		return ErrBad
	}
	if now.Unix() >= c.Expires {
		return ErrExpired
	}
	return nil
}

func mac(key []byte, appID, resource string, exp int64, kid int) []byte {
	m := hmac.New(sha256.New, key)
	m.Write(Message(appID, resource, exp, kid))
	return m.Sum(nil)
}

func ImageResource(id string, q url.Values) string {
	side := func(name string) string {
		v := strings.TrimSpace(q.Get(name))
		if v == "" {
			return "0"
		}
		if n, err := strconv.Atoi(v); err == nil {
			return strconv.Itoa(n)
		}
		return url.QueryEscape(v)
	}
	fit := strings.ToLower(strings.TrimSpace(q.Get("fit")))
	if fit == "" {
		fit = "contain"
	}
	format := strings.ToLower(strings.TrimSpace(q.Get("format")))
	switch format {
	case "":
		format = "auto"
	case "jpg":
		format = "jpeg"
	}
	return "img/" + id + "?w=" + side("w") + "&h=" + side("h") + "&fit=" + url.QueryEscape(fit) + "&format=" + url.QueryEscape(format)
}

func MediaResource(id string) string { return "media/" + id }

func FileResource(id string) string { return "file/" + id }

func Resource(path string, q url.Values) (resource string, ok bool) {
	if id, found := strings.CutPrefix(path, "/.whisk/file/"); found && id != "" && !strings.Contains(id, "/") {
		return FileResource(id), true
	}
	if id, found := strings.CutPrefix(path, "/.whisk/img/"); found && id != "" && !strings.Contains(id, "/") {
		return ImageResource(id, q), true
	}
	if rest, found := strings.CutPrefix(path, "/.whisk/media/"); found {
		id, _, _ := strings.Cut(rest, "/")
		if id != "" {
			return MediaResource(id), true
		}
	}
	return "", false
}

const (
	KindImage = "img"
	KindMedia = "media"
	KindFile  = "file"
)

func Address(raw string) (kind, id string, q url.Values, err error) {
	u, perr := url.Parse(raw)
	switch {
	case perr != nil || u.Scheme != "" || u.Host != "" || u.User != nil || u.Fragment != "" || !strings.HasPrefix(raw, "/"):
		return "", "", nil, fmt.Errorf("%q is not a path such as /.whisk/img/<id>?w=800 or /.whisk/media/<id>", raw)
	}
	q, perr = url.ParseQuery(u.RawQuery)
	if perr != nil {
		return "", "", nil, fmt.Errorf("%q has a query that does not parse", raw)
	}
	if q.Has(ParamExpires) || q.Has(ParamKey) || q.Has(ParamSignature) {
		return "", "", nil, fmt.Errorf("%q already carries exp, kid or sig; send the address without them", raw)
	}
	if rest, ok := strings.CutPrefix(u.Path, "/.whisk/img/"); ok && rest != "" && !strings.Contains(rest, "/") {
		return KindImage, rest, q, nil
	}
	if rest, ok := strings.CutPrefix(u.Path, "/.whisk/file/"); ok && rest != "" && !strings.Contains(rest, "/") {
		if u.RawQuery != "" {
			return "", "", nil, fmt.Errorf("%q has a query; a file takes none", raw)
		}
		return KindFile, rest, q, nil
	}
	if rest, ok := strings.CutPrefix(u.Path, "/.whisk/media/"); ok {
		id, file, nested := strings.Cut(rest, "/")
		switch {
		case id == "" || (nested && (file == "" || strings.Contains(file, "/"))):
		case u.RawQuery != "":
			return "", "", nil, fmt.Errorf("%q has a query; video and audio take none", raw)
		default:
			return KindMedia, id, q, nil
		}
	}
	return "", "", nil, fmt.Errorf("%q is not an upload's address; sign /.whisk/img/<id>?w=…, /.whisk/media/<id> or /.whisk/file/<id>", raw)
}

func SignedPath(raw string, exp int64, kid int, sig string) string {
	sep := "?"
	if strings.Contains(raw, "?") {
		sep = "&"
	}
	return raw + sep + Query(exp, kid, sig)
}

func Expiry(now time.Time, ttl time.Duration) time.Time {
	step := max(ttl/4, 15*time.Second).Truncate(time.Second)
	end := now.Add(ttl).Unix()
	s := int64(step / time.Second)
	return time.Unix(end-end%s, 0).UTC()
}

func Lifetime(seconds int64) (time.Duration, bool) {
	if seconds == 0 {
		return DefaultLifetime, true
	}
	d := time.Duration(seconds) * time.Second
	if seconds < 0 || seconds > int64(MaxLifetime/time.Second) || d < MinLifetime {
		return 0, false
	}
	return d, true
}

func parseInt64(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}

func parseInt(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
