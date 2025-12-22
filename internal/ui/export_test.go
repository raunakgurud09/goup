package ui

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDetectFormat(t *testing.T) {
	tests := map[string]string{
		"results.csv":  "csv",
		"results":      "csv",
		"results.json": "json",
		"results.txt":  "",
	}

	for input, expected := range tests {
		if got := detectFormat(input); got != expected {
			t.Fatalf("detectFormat(%q) = %q, want %q", input, got, expected)
		}
	}
}

func TestEnsureUniquePathAppendsTimestamp(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "out.csv")
	if err := os.WriteFile(path, []byte("exists"), 0o644); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	ts := time.Date(2023, 12, 22, 10, 9, 8, 0, time.UTC)
	got := ensureUniquePath(path, ts)

	expectedSuffix := "-20231222-100908.csv"
	if !strings.HasSuffix(got, expectedSuffix) {
		t.Fatalf("expected path to end with %s, got %s", expectedSuffix, got)
	}
}

func TestFilterRows(t *testing.T) {
	rows := []ResultRow{
		{Email: "a", Status: "valid"},
		{Email: "b", Status: "unknown"},
		{Email: "c", Status: "invalid"},
	}

	filtered := filterRows(rows, true)
	if len(filtered) != 2 {
		t.Fatalf("expected 2 rows after filtering unknown, got %d", len(filtered))
	}
	for _, r := range filtered {
		if r.Status == "unknown" {
			t.Fatalf("unknown row should be filtered out: %+v", r)
		}
	}
}

func TestHandleExportCSV(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "results.csv")
	now := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)

	rows := []ResultRow{
		{Email: "jane.doe@example.com", Status: "valid", Confidence: 95, Reason: "ok"},
		{Email: "john.doe@example.com", Status: "invalid", Confidence: 40, Reason: "bounce"},
	}

	HandleExport(ExportOptions{
		Path:   path,
		Domain: "example.com",
		RunAt:  now,
	}, rows)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read csv: %v", err)
	}

	reader := csv.NewReader(strings.NewReader(string(data)))
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("failed to parse csv: %v", err)
	}

	if len(records) != 3 { // header + 2 rows
		t.Fatalf("expected 3 records, got %d", len(records))
	}

	if records[0][0] != "email" || records[1][4] != "example.com" {
		t.Fatalf("unexpected csv content: %+v", records)
	}
}

func TestHandleExportJSON(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "results.json")
	now := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)

	rows := []ResultRow{
		{Email: "jane.doe@example.com", Status: "valid", Confidence: 95, Reason: "ok"},
	}

	HandleExport(ExportOptions{
		Path:         path,
		Domain:       "example.com",
		RunAt:        now,
		OnlyVerified: true,
	}, rows)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read json: %v", err)
	}

	var payload struct {
		Domain string      `json:"domain"`
		Rows   []ResultRow `json:"rows"`
	}

	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatalf("failed to unmarshal json: %v", err)
	}

	if payload.Domain != "example.com" || len(payload.Rows) != 1 {
		t.Fatalf("unexpected json payload: %+v", payload)
	}
}
