package apitypes

import "time"

type RehearsalStatus string

const (
	RehearsalRunning RehearsalStatus = "running"
	RehearsalClean   RehearsalStatus = "clean"
	RehearsalChanged RehearsalStatus = "changed"
	RehearsalFailed  RehearsalStatus = "failed"
	RehearsalStopped RehearsalStatus = "stopped"
)

type Rehearsal struct {
	Status      RehearsalStatus  `json:"status"`
	Release     int              `json:"release"`
	FromRelease int              `json:"from_release"`
	Tables      int              `json:"tables"`
	Rows        int64            `json:"rows"`
	Bytes       int64            `json:"bytes"`
	Truncated   bool             `json:"truncated"`
	MigrateMS   int64            `json:"migrate_ms,omitempty"`
	Changes     []string         `json:"changes"`
	Report      []RehearsedTable `json:"report"`
	Copy        string           `json:"copy,omitempty"`
	KeptUntil   *time.Time       `json:"kept_until,omitempty"`
	StartedAt   time.Time        `json:"started_at"`
	EndedAt     *time.Time       `json:"ended_at,omitempty"`
}

type RehearsedTable struct {
	Schema      string            `json:"schema"`
	Name        string            `json:"name"`
	NowSchema   string            `json:"now_schema"`
	NowName     string            `json:"now_name"`
	Removed     bool              `json:"removed"`
	Keyed       bool              `json:"keyed"`
	RowsBefore  int64             `json:"rows_before"`
	RowsAfter   int64             `json:"rows_after"`
	RowsRemoved int64             `json:"rows_removed"`
	RowsAdded   int64             `json:"rows_added"`
	Columns     []RehearsedColumn `json:"columns"`
	Truncated   bool              `json:"truncated"`
	Error       string            `json:"error,omitempty"`
}

type RehearsedColumn struct {
	Name    string `json:"name"`
	NowName string `json:"now_name"`
	Type    string `json:"type"`
	NowType string `json:"now_type"`
	Removed bool   `json:"removed"`
	Values  int64  `json:"values"`
	Changed int64  `json:"changed"`
	Emptied int64  `json:"emptied"`
	Filled  int64  `json:"filled"`
}
