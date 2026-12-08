// Package ledger keeps counters that only it should change.
package ledger

var saves, loads int64

func Saves() int64 { return saves }

func Loads() int64 { return loads }

// SavesAt answers where saves is kept.
func SavesAt() *int64 { return &saves }

// LoadsAt answers where loads is kept.
func LoadsAt() *int64 { return &loads }
