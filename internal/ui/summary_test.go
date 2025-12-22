package ui

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestPrintSummary(t *testing.T) {
	rows := []ResultRow{
		{Status: "valid"},
		{Status: "invalid"},
		{Status: "unknown"},
	}

	orig := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	PrintSummary(rows)

	w.Close()
	os.Stdout = orig

	var buf bytes.Buffer
	_, _ = buf.ReadFrom(r)

	out := buf.String()
	if !strings.Contains(out, "Valid: 1") || !strings.Contains(out, "Invalid: 1") || !strings.Contains(out, "Unknown: 1") {
		t.Fatalf("summary output missing counts: %q", out)
	}
}
