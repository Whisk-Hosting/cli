package apitypes

import "time"

type DatabaseURL struct {
	URL         string    `json:"url"`
	Environment string    `json:"environment"`
	ExpiresAt   time.Time `json:"expires_at"`
	Reachable   string    `json:"reachable"`
}

type DatabaseSnapshot struct {
	ID          string    `json:"id"`
	Environment string    `json:"environment"`
	LSN         string    `json:"lsn"`
	CreatedAt   time.Time `json:"created_at"`
	Restorable  bool      `json:"restorable"`
	RestoreDays int64     `json:"restore_days"`
}

type DatabaseImportAuthorisation struct {
	ID        string            `json:"id"`
	URL       string            `json:"url"`
	Method    string            `json:"method"`
	Fields    map[string]string `json:"fields"`
	MaxBytes  int64             `json:"max_bytes"`
	ExpiresAt time.Time         `json:"expires_at"`
}

type DatabaseStatementResult struct {
	Command string `json:"command"`
	Rows    int64  `json:"rows"`
}

type DatabaseTableEffect struct {
	Table    string `json:"table"`
	Inserted int64  `json:"inserted"`
	Updated  int64  `json:"updated"`
	Deleted  int64  `json:"deleted"`
}

type DatabaseEffect struct {
	Statements  []DatabaseStatementResult  `json:"statements"`
	Tables      []DatabaseTableEffect      `json:"tables"`
	Replaces    []string                   `json:"replaces,omitempty"`
	Definitions []DatabaseDefinitionChange `json:"definitions,omitempty"`
}

type DatabaseDefinitionChange struct {
	Object string `json:"object"`
	Change string `json:"change"`
}

type DatabaseQueryResult struct {
	Environment  string            `json:"environment"`
	Database     string            `json:"database"`
	Columns      []string          `json:"columns"`
	Rows         [][]*string       `json:"rows"`
	RowCount     int64             `json:"row_count"`
	Truncated    bool              `json:"truncated"`
	Command      string            `json:"command"`
	Effect       DatabaseEffect    `json:"effect"`
	RestorePoint *DatabaseSnapshot `json:"restore_point,omitempty"`
	DurationMS   int64             `json:"duration_ms"`
}

type DatabaseColumn struct {
	Name     string  `json:"name"`
	Type     string  `json:"type"`
	Nullable bool    `json:"nullable"`
	Default  *string `json:"default"`
}

type DatabaseConstraint struct {
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Definition string `json:"definition"`
}

type DatabaseTable struct {
	Schema      string               `json:"schema"`
	Name        string               `json:"name"`
	Kind        string               `json:"kind"`
	RowEstimate *int64               `json:"rows_estimate"`
	Columns     []DatabaseColumn     `json:"columns"`
	Constraints []DatabaseConstraint `json:"constraints"`
}

type DatabaseSchema struct {
	Environment string          `json:"environment"`
	Database    string          `json:"database"`
	Postgres    string          `json:"postgres"`
	Tables      []DatabaseTable `json:"tables"`
	Truncated   bool            `json:"truncated"`
}

var _ = more.addWire(DatabaseColumn{}, DatabaseConstraint{}, DatabaseDefinitionChange{}, DatabaseEffect{}, DatabaseImportAuthorisation{}, DatabaseQueryResult{}, DatabaseSchema{}, DatabaseSnapshot{}, DatabaseStatementResult{}, DatabaseTable{}, DatabaseTableEffect{}, DatabaseURL{})
