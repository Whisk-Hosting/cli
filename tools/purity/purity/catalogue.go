package purity

import (
	"go/types"
	"strings"
)

var primitive = map[string]Effect{
	"runtime":              Env,
	"runtime/debug":        Env,
	"runtime/pprof":        IO,
	"runtime/trace":        IO,
	"syscall":              IO,
	"internal/poll":        IO,
	"sync":                 Concurrency,
	"sync/atomic":          Concurrency,
	"internal/sync":        Concurrency,
	"iter":                 Concurrency,
	"unique":               Concurrency,
	"reflect":              Unsafe,
	"math/rand":            Random,
	"math/rand/v2":         Random,
	"crypto/rand":          Random,
	"internal/chacha8rand": Random,
	"hash/maphash":         Random,
	"os/signal":            IO,
}

var primitivePrefix = map[string]Effect{
	"runtime/":          Env,
	"internal/runtime/": Env,
	"internal/syscall/": IO,
	"golang.org/x/sys/": IO,
}

var quiet = map[string]bool{
	"math": true, "math/bits": true, "internal/bytealg": true, "internal/abi": true,
	"internal/byteorder": true, "internal/goarch": true, "internal/cpu": true, "crypto/subtle": true,
	"hash/crc32": true, "strings": true, "bytes": true, "unicode/utf8": true,
	"internal/stringslite": true, "unsafe": true, "internal/reflectlite": true, "math/big": true,
	"internal/godebug": true, "internal/itoa": true,
}

var clearPackages = map[string]bool{
	"regexp": true, "regexp/syntax": true, "strconv": true, "unicode": true,
	"encoding/json": true, "encoding/base64": true, "encoding/hex": true, "net/url": true,
	"net/netip": true, "html": true, "text/template/parse": true, "math/big": true,
	"strings": true, "bytes": true,
}

var clearFuncs = map[string]bool{
	"maps.clone": true, "maps.Clone": true,
	"fmt.Sprint": true, "fmt.Sprintf": true, "fmt.Sprintln": true, "fmt.Errorf": true,
	"fmt.Append": true, "fmt.Appendf": true, "fmt.Appendln": true, "fmt.Fprint": true,
	"fmt.Fprintf": true, "fmt.Fprintln": true,
	"sort.Slice": true, "sort.SliceStable": true, "sort.SliceIsSorted": true,
	"crypto/sha256.Sum256": true, "crypto/sha1.Sum": true, "crypto/sha512.Sum512": true,
	"crypto/md5.Sum": true, "crypto/hmac.New": true, "crypto/hmac.Equal": true,
	"net/http.CanonicalHeaderKey": true, "net/http.StatusText": true,
	"(net/http.Header).Get": true, "(net/http.Header).Values": true, "(net/http.Header).Set": true,
	"(net/http.Header).Add": true, "(net/http.Header).Del": true, "(net/http.Header).Clone": true,
	"net.ParseIP": true, "net.ParseCIDR": true, "net.JoinHostPort": true, "net.SplitHostPort": true,
	"os.IsNotExist": true, "os.IsExist": true, "os.IsPermission": true, "errors.Is": true,
	"errors.As": true, "net/textproto.CanonicalMIMEHeaderKey": true,
	"(net/textproto.MIMEHeader).Get": true, "(net/textproto.MIMEHeader).Set": true,
	"(net/textproto.MIMEHeader).Add": true, "(net/textproto.MIMEHeader).Del": true,
	"(net/textproto.MIMEHeader).Values": true, "mime.ParseMediaType": true, "mime.FormatMediaType": true,
}

var mutates = map[string]uint64{
	"sort.Slice": 1, "sort.SliceStable": 1, "errors.As": 1 << 1, "encoding/json.Unmarshal": 1 << 1,
	"(*encoding/json.Decoder).Decode": 1<<0 | 1<<1,
}

var writesOnly = map[string]uint64{
	"(*text/template.Template).Execute": 1 << 1, "(*text/template.Template).ExecuteTemplate": 1 << 1,
	"(*html/template.Template).Execute": 1 << 1, "(*html/template.Template).ExecuteTemplate": 1 << 1,
	"errors.Is": 0, "fmt.Sprint": 0, "fmt.Sprintf": 0, "fmt.Sprintln": 0, "fmt.Errorf": 0,
	"encoding/json.Marshal": 0, "encoding/json.MarshalIndent": 0, "(*encoding/json.Encoder).Encode": 1,
	"encoding/xml.Marshal": 0, "encoding/xml.MarshalIndent": 0, "(*encoding/xml.Encoder).Encode": 1,
	"encoding/asn1.Marshal": 0, "encoding/asn1.MarshalWithParams": 0,
	"crypto/x509.CreateCertificate": 0, "crypto/x509.CreateCertificateRequest": 0,
	"crypto/x509.CreateRevocationList": 0, "crypto/x509.MarshalPKIXPublicKey": 0,
	"crypto/x509.MarshalPKCS8PrivateKey": 0, "crypto/x509.MarshalECPrivateKey": 0,
}

var callsParams = map[string]uint64{
	"fmt.Fprint": 1 | 1<<1, "fmt.Fprintf": 1 | 1<<2, "fmt.Fprintln": 1 | 1<<1, "fmt.Sprint": 1,
	"fmt.Sprintf": 1 << 1, "fmt.Sprintln": 1, "fmt.Errorf": 1 << 1, "fmt.Append": 1 << 1,
	"fmt.Appendf": 1 << 2, "fmt.Appendln": 1 << 1, "fmt.Print": 1, "fmt.Printf": 1 << 1,
	"fmt.Println": 1, "encoding/json.Marshal": 1, "encoding/json.MarshalIndent": 1,
	"encoding/json.Unmarshal": 1 << 1, "errors.Is": 1 | 1<<1, "errors.As": 1 | 1<<1,
}

var printers = map[string]bool{
	"fmt.Sprint": true, "fmt.Sprintf": true, "fmt.Sprintln": true, "fmt.Errorf": true,
	"fmt.Append": true, "fmt.Appendf": true, "fmt.Appendln": true, "fmt.Fprint": true,
	"fmt.Fprintf": true, "fmt.Fprintln": true, "fmt.Print": true, "fmt.Printf": true,
	"fmt.Println": true,
}

var effectGlobals = map[string]Effect{
	"time.Local": Env, "os.Args": Env, "os.Stdin": IO, "os.Stdout": IO, "os.Stderr": IO,
}

var timeEffects = map[string]Effect{
	"time.Now": Clock, "time.Since": Clock, "time.Until": Clock, "time.Sleep": Clock,
	"time.After": Clock, "time.AfterFunc": Clock, "time.NewTimer": Clock, "time.NewTicker": Clock,
	"time.Tick": Clock, "time.LoadLocation": IO, "time.Unix": Env, "time.UnixMilli": Env,
	"time.UnixMicro": Env, "(time.Time).Local": Env, "time.Parse": Env,
	"(*time.Timer).Stop": Clock, "(*time.Timer).Reset": Clock, "(*time.Ticker).Stop": Clock,
	"(*time.Ticker).Reset": Clock, "(*time.Time).UnmarshalJSON": Env, "(*time.Time).UnmarshalText": Env,
}

var effectFuncs = map[string]Effect{
	"fmt.Print": IO, "fmt.Printf": IO, "fmt.Println": IO, "os.Getenv": Env, "os.LookupEnv": Env, "os.Environ": Env,
	"mime.TypeByExtension": IO, "mime.ExtensionsByType": IO, "mime.AddExtensionType": IO,
	"os.Hostname": Env, "os.Getwd": Env, "os.Getpid": Env, "os.Exit": IO,
	"net/url.Parse": Env, "net/url.ParseRequestURI": Env, "(*net/url.URL).Parse": Env,
	"net/url.ParseQuery": Env, "(*net/url.URL).Query": Env, "net/url.JoinPath": Env,
}

var trusted = map[string]bool{"Error": true, "String": true}

func primitiveOf(path string) (Effect, bool) {
	if e, ok := primitive[path]; ok {
		return e, true
	}
	for p, e := range primitivePrefix {
		if strings.HasPrefix(path, p) {
			return e, true
		}
	}
	return 0, false
}

func adjust(fn *types.Func, s Summary) Summary {
	name := fn.FullName()
	path := ""
	if fn.Pkg() != nil {
		path = fn.Pkg().Path()
	}
	if e, ok := timeEffects[name]; ok {
		return Summary{Effects: e, Witness: name}
	}
	if path == "time" {
		s = cleared(s)
	}
	if clearPackages[path] || clearFuncs[name] {
		s = cleared(s)
		s.CallParams |= callable(fn)
	}
	if m, ok := mutates[name]; ok {
		s.MutParams |= m
	}
	if m, ok := writesOnly[name]; ok {
		s.MutParams = m
	}
	if e, ok := effectFuncs[name]; ok {
		s.Effects = e
		s.Witness = name
	}
	if c, ok := callsParams[name]; ok {
		s.CallParams = c
	}
	if printers[name] {
		s.MutParams = 0
	}
	return s
}

func cleared(s Summary) Summary {
	s.Effects, s.Witness = 0, ""
	if s.Result != nil {
		r := cleared(*s.Result)
		s.Result = &r
	}
	return s
}

func bodiless(fn *types.Func) Summary {
	path := ""
	if fn.Pkg() != nil {
		path = fn.Pkg().Path()
	}
	if quiet[path] {
		return Summary{}
	}
	if e, ok := primitiveOf(path); ok {
		return Summary{Effects: e, Witness: fn.FullName()}
	}
	if path == "time" || path == "os" || path == "net" {
		return Summary{Effects: IO, Witness: fn.FullName()}
	}
	return Summary{Effects: Dynamic, Witness: fn.FullName()}
}

func contractWrites(m *types.Func) uint64 {
	sig := m.Signature()
	if writerContract(m.Name(), sig) {
		return 0
	}
	var bits uint64
	for i := range min(sig.Params().Len(), 32) {
		if writable(sig.Params().At(i).Type()) {
			bits |= 1 << i
		}
	}
	return bits
}

func writerContract(name string, sig *types.Signature) bool {
	if name != "Write" || sig.Params().Len() != 1 {
		return false
	}
	s, ok := sig.Params().At(0).Type().Underlying().(*types.Slice)
	if !ok {
		return false
	}
	b, ok := s.Elem().Underlying().(*types.Basic)
	return ok && b.Kind() == types.Byte
}

func abstract(fn *types.Func) bool {
	recv := fn.Signature().Recv()
	return recv != nil && types.IsInterface(recv.Type())
}

func writable(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Interface, *types.Signature:
		return false
	case *types.Basic:
		return u.Kind() == types.UnsafePointer
	case *types.Array:
		return writable(u.Elem())
	case *types.Struct:
		std := standard(t)
		for f := range u.Fields() {
			if (f.Exported() || !std) && writable(f.Type()) {
				return true
			}
		}
		return false
	}
	return true
}

func standard(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	first, _, _ := strings.Cut(named.Obj().Pkg().Path(), "/")
	return !strings.Contains(first, ".")
}
