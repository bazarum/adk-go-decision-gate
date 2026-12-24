package agent

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// SanitizeTerminal returns text safe to print: every control rune is
// removed, OSC sequences go with their payload, and carriage returns and
// newlines are dropped. Newline and tab are the only control runes kept.
// The terminal loop and its end-to-end tests run every piece of model,
// task or diff text through it before printing.
func SanitizeTerminal(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		switch {
		case r == '\x1b':
			// An escape sequence. A control introducer (CSI, OSC and
			// friends) starts right after ESC; anything else is a plain
			// two-character escape, both bytes dropped.
			if i+1 < len(text) && isIntroducer(text[i+1]) {
				i = skipSequence(text, i)
			} else {
				i += size
			}
			continue
		case r == '\n' || r == '\t':
			// The two control runes the demo keeps: text stays on its
			// line and tabs stay tabs.
			b.WriteString(text[i : i+size])
		case r == utf8.RuneError && size == 1:
			// A lone invalid UTF-8 byte is a control-class byte: drop it.
		case unicode.IsControl(r):
			// C0 (except newline and tab), DEL and the C1 block
			// U+0080..U+009F: dropped.
		default:
			b.WriteString(text[i : i+size])
		}
		i += size
	}
	return b.String()
}

// isIntroducer reports whether c starts a control sequence right after
// ESC: the F and ] introducers (CSI, OSC, SOS, PM, APC) and the other
// single-character introducers of the ECMA-48 family.
func isIntroducer(c byte) bool {
	switch c {
	case '[', ']', 'P', 'X', '^', '_':
		return true
	}
	return false
}

// skipSequence returns the index right after the sequence that starts
// with the ESC at text[esc]: an OSC (BEL- or ST-terminated, or up to the
// next control rune) carries its payload and is removed with it; a CSI
// ends at its final byte; any other introducer ends at its terminator
// byte.
func skipSequence(text string, esc int) int {
	i := esc + 1 // past ESC, at the introducer byte
	if text[i] == ']' {
		// OSC: consume until BEL, the ST terminator (ESC \), or any
		// control rune (the payload ends at the first control anyway).
		i++
		for i < len(text) {
			r, size := utf8.DecodeRuneInString(text[i:])
			if r == '\a' {
				return i + 1
			}
			if r == '\x1b' && i+1 < len(text) && text[i+1] == '\\' {
				return i + 2
			}
			if unicode.IsControl(r) {
				return i
			}
			i += size
		}
		return i
	}
	if text[i] == '[' {
		// CSI: parameter and intermediate bytes, then one final byte
		// (0x40..0x7E).
		i++
		for i < len(text) {
			c := text[i]
			i++
			if c >= 0x40 && c <= 0x7E {
				return i
			}
		}
		return i
	}
	// Any other introducer: one parameter string ended by 0x40..0x7E, or
	// the next control rune or ESC.
	for i < len(text) {
		c := text[i]
		if c == 0x1b {
			return i
		}
		i++
		if c >= 0x40 && c <= 0x7E {
			return i
		}
	}
	return i
}
