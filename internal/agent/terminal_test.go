package agent

import "testing"

// TestSanitizeTerminalStripsEveryControlRune covers the review case and
// the whole control class the terminal must strip before printing: CSI
// sequences, OSC sequences with their payload, every other C0 control
// except newline and tab, DEL and the C1 block.
func TestSanitizeTerminalStripsEveryControlRune(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			"the review case",
			"a\x1b]0;evil\x07b\x1b[31mc\x08",
			"abc",
		},
		{
			"c0 controls except newline and tab",
			"a\x00b\x07c\x0bd\x0cf\r\x1bg",
			"abcdfg",
		},
		{
			"del and the c1 block",
			"a\x7fb\u0080c\u0085d\u009fe",
			"abcde",
		},
		{
			"carriage return is dropped",
			"a\rb",
			"ab",
		},
		{
			"osc terminated with ST, not BEL",
			"a\x1b]0;evil\x1b\\b",
			"ab",
		},
		{
			"csi without final byte goes to the end",
			"a\x1b[31",
			"a",
		},
		{
			"an invalid utf8 byte is dropped",
			"a\xffb",
			"ab",
		},
		{
			"newline and tab are kept",
			"a\nb\tc",
			"a\nb\tc",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SanitizeTerminal(tc.in); got != tc.want {
				t.Errorf("SanitizeTerminal(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
