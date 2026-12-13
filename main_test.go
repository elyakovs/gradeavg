package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunRequiresWeights(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"grades.csv"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "required") {
		t.Fatalf("stderr = %q", errOut.String())
	}
}

func TestRunHelpExitsZero(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--help"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if !strings.Contains(out.String(), "usage:") {
		t.Fatalf("stdout = %q", out.String())
	}
}
