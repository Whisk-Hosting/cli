package edgespan

import "time"

const Path = "/edge-spans"

const MaxBatch = 500

const MaxPath = 1024

type Span struct {
	OrgID         string `json:"org_id"`
	AppID         string `json:"app_id"`
	EnvironmentID string `json:"environment_id,omitempty"`
	TraceID       string `json:"trace_id"`
	SpanID        string `json:"span_id"`
	Start         int64  `json:"start_unix_nano"`
	DurationNS    int64  `json:"duration_ns"`
	Method        string `json:"method"`
	Host          string `json:"host"`
	Path          string `json:"path"`
	Status        int    `json:"status"`
	Bytes         int64  `json:"bytes,omitempty"`
	Audience      string `json:"audience,omitempty"`
}

type Batch struct {
	Spans []Span `json:"spans"`
}

func (s Span) StartTime() time.Time { return time.Unix(0, s.Start).UTC() }

func Cut(path string) string {
	if len(path) <= MaxPath {
		return path
	}
	return path[:runeStart(path, MaxPath)]
}

func runeStart(path string, n int) int {
	if n > 0 && path[n]&0xC0 == 0x80 {
		return runeStart(path, n-1)
	}
	return n
}
