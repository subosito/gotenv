package gotenv_test

import (
	"strings"
	"testing"

	"github.com/subosito/gotenv"
)

func TestStrictParseLongLine(t *testing.T) {
	// A value longer than bufio.Scanner's default 64KiB token limit,
	// e.g. a long token or an inline certificate.
	long := strings.Repeat("a", 128*1024)
	env, err := gotenv.StrictParse(strings.NewReader("FOO=" + long + "\nBAR=baz\n"))
	if err != nil {
		t.Fatalf("StrictParse long line: %v", err)
	}
	if env["FOO"] != long {
		t.Errorf("FOO length = %d, want %d", len(env["FOO"]), len(long))
	}
	if env["BAR"] != "baz" {
		t.Errorf("BAR = %q, want %q", env["BAR"], "baz")
	}
}
