package apitypes

import "time"

type BackupPoint struct {
	At       time.Time `json:"at"`
	LSN      string    `json:"lsn"`
	Archived bool      `json:"archived"`
}

type BackupPoints struct {
	Hourly     bool          `json:"hourly"`
	WindowDays int64         `json:"window_days"`
	Points     []BackupPoint `json:"points"`
}
