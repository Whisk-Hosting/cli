//purity:shell

package bypass6

import (
	"encoding/xml"
	"ledger"
	"reflect"
)

// G1: reflect writes another package's variable through a pointer that package answers.
func Save() { reflect.ValueOf(ledger.SavesAt()).Elem().SetInt(7) } // want `PURE_MUTATION`

// G2: encoding/xml fills another package's variable through reflection.
func Load() { _ = xml.Unmarshal([]byte("<n>9</n>"), ledger.LoadsAt()) } // want `PURE_MUTATION`

// G3: reflect writes this package's own variable.
func Set() { reflect.ValueOf(&mine).Elem().SetInt(4) } // want `PURE_MUTATION`

// G4: encoding/xml fills this package's own variable.
func Fill() { _ = xml.Unmarshal([]byte("<n>5</n>"), &mine2) } // want `PURE_MUTATION`
