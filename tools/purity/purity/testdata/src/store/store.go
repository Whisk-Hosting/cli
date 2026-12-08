// Package store keeps a counter that other packages may change.
package store

var Hits int64

// Count answers how many hits there have been.
func Count() int64 { return Hits }
