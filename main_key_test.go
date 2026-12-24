// This file covers the missing-key path of A7 (spec 01): without
// GEMINI_API_KEY the program exits with a clear message and a non-zero
// code. It lives in package main so it can drive the real run, the only
// point of the module that reads GEMINI_API_KEY. The test skips when the
// environment already carries the key: the missing-key path needs it
// cleared, and the test never unsets a credential the author set.

package main

import (
	"os"
	"strings"
	"testing"
)

func TestRunMissingKeyExitsNonZero(t *testing.T) {
	if os.Getenv("GEMINI_API_KEY") != "" {
		t.Skip("GEMINI_API_KEY is set in this environment; the missing-key path needs it cleared")
	}

	// os.Stderr is an *os.File, so redirect it at a temp file to capture
	// the fixed missing-key message.
	f, err := os.CreateTemp(t.TempDir(), "stderr")
	if err != nil {
		t.Fatalf("temp stderr: %v", err)
	}
	old := os.Stderr
	os.Stderr = f
	code := run([]string{"Integrate task T-1"})
	os.Stderr = old
	f.Close()

	if code == 0 {
		t.Fatal("run exited 0 without GEMINI_API_KEY, want non-zero")
	}
	got, _ := os.ReadFile(f.Name())
	if !strings.Contains(string(got), "GEMINI_API_KEY") {
		t.Fatalf("the missing-key message does not name the variable (stderr: %q)", string(got))
	}
}
