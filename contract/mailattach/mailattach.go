package mailattach

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/whisk-run/contract/apitypes"
)

const (
	MaxFiles        = 10
	MaxBytes        = 10 << 20
	MaxRequestBytes = 16 << 20
	MaxFilename     = 255
	MaxContentID    = 128
	MaxStorageKey   = 1024
)

const (
	CodeInvalid  = "EMAIL_ATTACHMENT_INVALID"
	CodeTooLarge = "EMAIL_ATTACHMENT_TOO_LARGE"
	CodeBlocked  = "EMAIL_ATTACHMENT_BLOCKED"
	CodeNotFound = "EMAIL_ATTACHMENT_NOT_FOUND"
)

type Request = apitypes.EmailAttachment

type File struct {
	Filename    string
	ContentType string
	ContentID   string
	StorageKey  string
	Content     []byte
}

func (f File) Inline() bool { return f.ContentID != "" }

type Problem struct {
	Code    string
	Message string
	Fix     string
	Details map[string]any
}

func (p *Problem) Error() string { return p.Code + ": " + p.Message }

func invalid(i int, message, fix string, details map[string]any) *Problem {
	d := map[string]any{"attachment": i}
	for k, v := range details {
		d[k] = v
	}
	return &Problem{Code: CodeInvalid, Message: message, Fix: fix, Details: d}
}

var contentIDPattern = regexp.MustCompile(`^[A-Za-z0-9!#$%&'*+/=?^_{|}~.@-]+$`)

var cidReference = regexp.MustCompile(`(?i)cid:([^"'<>\s)]+)`)

var contentTypePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9!#$&^_.+-]{0,63}/[a-z0-9][a-z0-9!#$&^_.+-]{0,126}$`)

func Plan(in []Request, html, prefix string) ([]File, *Problem) {
	if len(in) == 0 {
		return nil, nil
	}
	if len(in) > MaxFiles {
		return nil, &Problem{Code: CodeInvalid,
			Message: fmt.Sprintf("A message may carry %d attachments; this one carries %d.", MaxFiles, len(in)),
			Fix:     "Send fewer files, or put them in one archive, or send a link to them instead.",
			Details: map[string]any{"attachments": len(in), "limit": MaxFiles}}
	}
	out := make([]File, 0, len(in))
	ids := map[string]int{}
	var total int64
	for i, r := range in {
		f, p := plan(i, r, prefix)
		if p != nil {
			return nil, p
		}
		if f.ContentID != "" {
			key := strings.ToLower(f.ContentID)
			if j, ok := ids[key]; ok {
				return nil, invalid(i, fmt.Sprintf("Attachments %d and %d both have content_id %q.", j, i, f.ContentID),
					"Give each inline image a content_id of its own.", map[string]any{"content_id": f.ContentID})
			}
			ids[key] = i
		}
		total += int64(len(f.Content))
		if total > MaxBytes {
			return nil, TooLarge(total)
		}
		out = append(out, f)
	}
	if p := references(out, html); p != nil {
		return nil, p
	}
	return out, nil
}

func plan(i int, r Request, prefix string) (File, *Problem) {
	name, p := filename(i, r.Filename)
	if p != nil {
		return File{}, p
	}
	f := File{Filename: name}
	switch {
	case r.Content != "" && r.StorageKey != "":
		return File{}, invalid(i, fmt.Sprintf("Attachment %s has both content and storage_key.", name),
			"Send the file as content (base64) or name it in storage with storage_key, not both.", map[string]any{"filename": name})
	case r.Content == "" && r.StorageKey == "":
		return File{}, invalid(i, fmt.Sprintf("Attachment %s has no content.", name),
			"Send the file base64 encoded as content, or name an object in the app's storage with storage_key.", map[string]any{"filename": name})
	case r.Content != "":
		raw, ok := decode(r.Content)
		if !ok {
			return File{}, invalid(i, fmt.Sprintf("The content of attachment %s is not base64.", name),
				"Send the file's bytes base64 encoded (standard alphabet, as btoa, base64.b64encode and base64.StdEncoding write it).", map[string]any{"filename": name})
		}
		if len(raw) == 0 {
			return File{}, invalid(i, fmt.Sprintf("Attachment %s is empty.", name), "Leave out a file with nothing in it.", map[string]any{"filename": name})
		}
		f.Content = raw
	default:
		key, p := storageKey(i, name, r.StorageKey, prefix)
		if p != nil {
			return File{}, p
		}
		f.StorageKey = key
	}
	ct, p := contentType(i, name, r.ContentType)
	if p != nil {
		return File{}, p
	}
	f.ContentType = ct
	if r.ContentID != "" {
		id := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(r.ContentID), "<"), ">")
		if len(id) > MaxContentID || !contentIDPattern.MatchString(id) {
			return File{}, invalid(i, fmt.Sprintf("Attachment %s has a content_id that cannot be used: %q.", name, r.ContentID),
				fmt.Sprintf("Use a short id of letters, digits, dots, hyphens and @, up to %d characters, such as logo or logo@acme.", MaxContentID),
				map[string]any{"filename": name})
		}
		if !strings.HasPrefix(ct, "image/") {
			return File{}, invalid(i, fmt.Sprintf("Attachment %s has a content_id but is %s, not an image.", name, ct),
				"Give content_id only to images the HTML shows; attach other files without one.", map[string]any{"filename": name, "content_type": ct})
		}
		f.ContentID = id
	}
	if p := blockedName(i, name, ct); p != nil {
		return File{}, p
	}
	return f, nil
}

func filename(i int, raw string) (string, *Problem) {
	name := strings.TrimSpace(raw)
	fix := fmt.Sprintf("Send filename as the file's own name with its extension, such as report.pdf, at most %d bytes.", MaxFilename)
	switch {
	case name == "":
		return "", invalid(i, fmt.Sprintf("Attachment %d has no filename.", i), fix, nil)
	case len(name) > MaxFilename, !utf8.ValidString(name), strings.ContainsAny(name, `/\`),
		name == ".", name == "..", strings.IndexFunc(name, unicode.IsControl) >= 0:
		return "", invalid(i, fmt.Sprintf("Attachment %d has a filename that cannot be used: %q.", i, raw), fix, nil)
	}
	return name, nil
}

func decode(s string) ([]byte, bool) {
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == ' ' || r == '\t' {
			return -1
		}
		return r
	}, s)
	if raw, err := base64.StdEncoding.DecodeString(s); err == nil {
		return raw, true
	}
	raw, err := base64.RawStdEncoding.DecodeString(s)
	return raw, err == nil
}

func storageKey(i int, name, key, prefix string) (string, *Problem) {
	fix := "Send storage_key as the object's full key, the app's WHISK_STORAGE_PREFIX followed by its name, such as " + prefix + "reports/october.pdf."
	bad := len(key) > MaxStorageKey || !utf8.ValidString(key) || strings.IndexFunc(key, unicode.IsControl) >= 0 ||
		strings.HasPrefix(key, "/") || strings.HasSuffix(key, "/")
	for _, seg := range strings.Split(key, "/") {
		if seg == "." || seg == ".." {
			bad = true
		}
	}
	if bad {
		return "", invalid(i, fmt.Sprintf("Attachment %s has a storage_key that cannot be used.", name), fix, map[string]any{"filename": name})
	}
	if prefix == "" || !strings.HasPrefix(key, prefix) || len(key) == len(prefix) {
		return "", &Problem{Code: CodeNotFound,
			Message: fmt.Sprintf("Attachment %s names %s, which is not in this app's storage.", name, key),
			Fix:     fix + " An app attaches only its own files.",
			Details: map[string]any{"attachment": i, "filename": name, "storage_key": key}}
	}
	return key, nil
}

var types = map[string]string{
	".pdf": "application/pdf", ".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg",
	".gif": "image/gif", ".webp": "image/webp", ".svg": "image/svg+xml", ".avif": "image/avif",
	".heic": "image/heic", ".bmp": "image/bmp", ".ico": "image/x-icon", ".tif": "image/tiff", ".tiff": "image/tiff",
	".txt": "text/plain", ".csv": "text/csv", ".ics": "text/calendar", ".vcf": "text/vcard",
	".htm": "text/html", ".html": "text/html", ".md": "text/markdown", ".json": "application/json",
	".xml": "application/xml", ".zip": "application/zip", ".gz": "application/gzip",
	".doc": "application/msword", ".xls": "application/vnd.ms-excel", ".ppt": "application/vnd.ms-powerpoint",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	".odt":  "application/vnd.oasis.opendocument.text", ".ods": "application/vnd.oasis.opendocument.spreadsheet",
	".rtf": "application/rtf", ".mp3": "audio/mpeg", ".m4a": "audio/mp4", ".wav": "audio/wav",
	".mp4": "video/mp4", ".mov": "video/quicktime", ".eml": "message/rfc822",
}

func ContentTypeFor(name string) string {
	if t, ok := types[strings.ToLower(path.Ext(name))]; ok {
		return t
	}
	return "application/octet-stream"
}

func contentType(i int, name, raw string) (string, *Problem) {
	ct := strings.ToLower(strings.TrimSpace(raw))
	if before, _, ok := strings.Cut(ct, ";"); ok {
		ct = strings.TrimSpace(before)
	}
	if ct == "" {
		return ContentTypeFor(name), nil
	}
	if !contentTypePattern.MatchString(ct) {
		return "", invalid(i, fmt.Sprintf("Attachment %s has a content_type that is not a MIME type: %q.", name, raw),
			"Send content_type as type/subtype, such as application/pdf or image/png, or leave it out to have it follow the extension.",
			map[string]any{"filename": name})
	}
	return ct, nil
}

var Blocked = []string{
	".ade", ".adp", ".apk", ".appx", ".appxbundle", ".bat", ".cab", ".chm", ".cmd", ".com", ".cpl",
	".diagcab", ".diagcfg", ".diagpack", ".dll", ".dmg", ".ex", ".ex_", ".exe", ".hta", ".img", ".ins",
	".iso", ".isp", ".jar", ".jnlp", ".js", ".jse", ".lib", ".lnk", ".mde", ".mjs", ".msc", ".msi",
	".msix", ".msixbundle", ".msp", ".mst", ".nsh", ".pif", ".ps1", ".scr", ".sct", ".shb", ".sys",
	".vb", ".vbe", ".vbs", ".vhd", ".vxd", ".wsc", ".wsf", ".wsh", ".xll",
}

var BlockedTypes = []string{
	"application/x-msdownload", "application/x-msdos-program", "application/x-dosexec",
	"application/x-executable", "application/x-ms-installer", "application/x-msi",
	"application/vnd.microsoft.portable-executable", "application/java-archive",
	"application/x-ms-shortcut", "application/hta", "application/x-apple-diskimage",
	"application/vnd.android.package-archive",
}

var blocked = func() map[string]bool {
	m := map[string]bool{}
	for _, e := range Blocked {
		m[e] = true
	}
	for _, t := range BlockedTypes {
		m[t] = true
	}
	return m
}()

func blockedExt(name string) (string, bool) {
	ext := strings.ToLower(path.Ext(strings.TrimRight(name, ". ")))
	return ext, ext != "" && blocked[ext]
}

func blockedName(i int, name, ct string) *Problem {
	if ext, ok := blockedExt(name); ok {
		return refused(i, name, "its type, "+ext+", is a program or script mail servers refuse", map[string]any{"extension": ext})
	}
	if blocked[ct] {
		return refused(i, name, "its content type, "+ct+", is a program mail servers refuse", map[string]any{"content_type": ct})
	}
	return nil
}

func refused(i int, name, why string, details map[string]any) *Problem {
	d := map[string]any{"attachment": i, "filename": name}
	for k, v := range details {
		d[k] = v
	}
	return &Problem{Code: CodeBlocked,
		Message: fmt.Sprintf("Attachment %s cannot be sent: %s.", name, why),
		Fix:     "Send documents, images and data files, not programs. To share a program, put it in storage and send a link to it.",
		Details: d}
}

func references(files []File, html string) *Problem {
	shown := map[string]bool{}
	for _, m := range cidReference.FindAllStringSubmatch(html, -1) {
		shown[strings.ToLower(m[1])] = true
	}
	given := map[string]bool{}
	for i, f := range files {
		if !f.Inline() {
			continue
		}
		given[strings.ToLower(f.ContentID)] = true
		if html == "" {
			return invalid(i, fmt.Sprintf("Attachment %s is an inline image, and the message has no HTML to show it in.", f.Filename),
				`Send html with <img src="cid:`+f.ContentID+`">, or leave content_id out to attach the file.`,
				map[string]any{"filename": f.Filename, "content_id": f.ContentID})
		}
		if !shown[strings.ToLower(f.ContentID)] {
			return invalid(i, fmt.Sprintf("Attachment %s has content_id %s, and the HTML never shows cid:%s.", f.Filename, f.ContentID, f.ContentID),
				`Show it with <img src="cid:`+f.ContentID+`">, or leave content_id out to attach the file.`,
				map[string]any{"filename": f.Filename, "content_id": f.ContentID})
		}
	}
	missing := []string{}
	for id := range shown {
		if !given[id] {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return &Problem{Code: CodeInvalid,
			Message: fmt.Sprintf("The HTML shows cid:%s, and no attachment has that content_id.", missing[0]),
			Fix:     "Attach the image with content_id set to the name after cid:, or change the HTML.",
			Details: map[string]any{"content_ids": missing}}
	}
	return nil
}

func Total(files []File) int64 {
	var n int64
	for _, f := range files {
		n += int64(len(f.Content))
	}
	return n
}

func Budget(files []File) int64 { return MaxBytes - Total(files) }

func TooLarge(total int64) *Problem {
	return &Problem{Code: CodeTooLarge,
		Message: fmt.Sprintf("The attachments hold %s together; a message may carry %s.", size(total), size(MaxBytes)),
		Fix:     "Send smaller files, fewer of them, or a link to the file in storage instead of the file.",
		Details: map[string]any{"bytes": total, "limit_bytes": MaxBytes}}
}

func Check(files []File) *Problem {
	for i, f := range files {
		if f.Content == nil && f.StorageKey != "" {
			return invalid(i, fmt.Sprintf("Attachment %s was not read from storage.", f.Filename), "Send it again.", map[string]any{"filename": f.Filename})
		}
		if len(f.Content) == 0 {
			return invalid(i, fmt.Sprintf("Attachment %s is empty.", f.Filename), "Leave out a file with nothing in it.", map[string]any{"filename": f.Filename})
		}
	}
	if total := Total(files); total > MaxBytes {
		return TooLarge(total)
	}
	for i, f := range files {
		if program(f.Content) {
			return refused(i, f.Filename, "it is a program", map[string]any{"detected": "executable"})
		}
		if inner, ok := archived(f.Content); ok {
			return refused(i, f.Filename, "it is an archive holding "+inner+", a program or script mail servers refuse",
				map[string]any{"archived": inner})
		}
	}
	return nil
}

func program(b []byte) bool {
	switch {
	case len(b) >= 64 && b[0] == 'M' && b[1] == 'Z':
		return true
	case bytes.HasPrefix(b, []byte("\x7fELF")):
		return true
	case len(b) >= 4:
		for _, magic := range [][]byte{{0xfe, 0xed, 0xfa, 0xce}, {0xfe, 0xed, 0xfa, 0xcf}, {0xce, 0xfa, 0xed, 0xfe}, {0xcf, 0xfa, 0xed, 0xfe}} {
			if bytes.HasPrefix(b, magic) {
				return true
			}
		}
	}
	return false
}

func archived(b []byte) (string, bool) {
	if !bytes.HasPrefix(b, []byte("PK\x03\x04")) {
		return "", false
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return "", false
	}
	for _, f := range z.File {
		if _, ok := blockedExt(f.Name); ok {
			return f.Name, true
		}
	}
	return "", false
}

func size(n int64) string {
	if n < 1<<20 {
		return fmt.Sprintf("%d KB", (n+1023)/1024)
	}
	return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
}
