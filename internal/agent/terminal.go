package agent

import (
	"regexp"
	"strings"
)

// controlChars matches the ANSI/VT terminal control sequences the demo
// strips from any model, task or diff text before printing it.
var controlChars = regexp.MustCompile("\x1b\\[[0-9;?]*[a-zA-Z]")

// SanitizeTerminal returns text safe to print: control sequences removed,
// carriage returns dropped. The terminal loop and its end-to-end tests run
// every piece of model, task or diff text through it before printing.
func SanitizeTerminal(text string) string {
	text = controlChars.ReplaceAllString(text, "")
	return strings.ReplaceAll(text, "\r", "")
}
