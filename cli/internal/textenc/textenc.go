package textenc

import (
	"bytes"
	"encoding/binary"
	"slices"
	"unicode/utf16"
)

func Decode(b []byte) []byte {
	switch {
	case bytes.HasPrefix(b, []byte{0xEF, 0xBB, 0xBF}):
		return b[3:]
	case len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE:
		return []byte(string(utf16.Decode(units(b[2:], binary.LittleEndian.Uint16))))
	case len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF:
		return []byte(string(utf16.Decode(units(b[2:], binary.BigEndian.Uint16))))
	}
	return b
}

func units(b []byte, unit func([]byte) uint16) []uint16 {
	return slices.Collect(func(yield func(uint16) bool) {
		for pair := range slices.Chunk(b[:len(b)/2*2], 2) {
			if !yield(unit(pair)) {
				return
			}
		}
	})
}
