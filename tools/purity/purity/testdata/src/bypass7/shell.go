//purity:shell

package bypass7

import (
	"io"
	"strings"
)

// H1: io.ReadFull writes buf through the reader's Read.
func fill(r io.Reader) { _, _ = io.ReadFull(r, buf[:]) } // want `PURE_MUTATION`

func Fill(s string) { fill(strings.NewReader(s)) }

// H2: a Read called directly writes the package's slice.
func read(r io.Reader) { _, _ = r.Read(log) } // want `PURE_MUTATION`

func Read(s string) { read(strings.NewReader(s)) }
