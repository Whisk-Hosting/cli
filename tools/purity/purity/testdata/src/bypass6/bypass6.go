// Package bypass6 changes package variables through reflection, with no finding at the write or
// at the reads.
package bypass6

import "ledger"

var mine, mine2 int64

func Mine() int64 { return mine } // want `PURE_GLOBAL_READ`

func Mine2() int64 { return mine2 } // want `PURE_GLOBAL_READ`

func Saves() int64 { return ledger.Saves() }

func Loads() int64 { return ledger.Loads() }
