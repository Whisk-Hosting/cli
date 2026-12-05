package output

import (
	"io"
	"unicode/utf8"
)

func Terminal(w io.Writer) io.Writer { return terminal{w} }

type terminal struct{ w io.Writer }

func (t terminal) Write(p []byte) (int, error) {
	if _, err := t.w.Write(Clean(p)); err != nil {
		return 0, err
	}
	return len(p), nil
}

func Clean(p []byte) []byte {
	out := make([]byte, 0, len(p))
	for i := 0; i < len(p); {
		c := p[i]
		switch {
		case c == '\n' || c == '\t':
			out = append(out, c)
			i++
		case c == 0x1b:
			if n := sgrLength(p[i:]); n > 0 {
				out = append(out, p[i:i+n]...)
				i += n
				continue
			}
			i++
		case c < 0x20 || c == 0x7f:
			i++
		case c < utf8.RuneSelf:
			out = append(out, c)
			i++
		default:
			r, size := utf8.DecodeRune(p[i:])
			if r != utf8.RuneError && (r < 0x80 || r > 0x9f) {
				out = append(out, p[i:i+size]...)
			}
			i += size
		}
	}
	return out
}

func sgrLength(p []byte) int {
	if len(p) < 3 || p[1] != '[' {
		return 0
	}
	for j := 2; j < len(p) && j < 32; j++ {
		switch c := p[j]; {
		case c == 'm':
			return j + 1
		case c == ';' || (c >= '0' && c <= '9'):
		default:
			return 0
		}
	}
	return 0
}
