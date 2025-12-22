package ui

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type ExportOptions struct {
	Path         string
	OnlyVerified bool
	Domain       string
	RunAt        time.Time
}

func HandleExport(opts ExportOptions, rows []ResultRow) {
	// If auto export path provided, skip prompt entirely.
	path := opts.Path
	if path == "" {
		prompted := promptForPath()
		if prompted == "" {
			return
		}
		path = prompted
	}

	format := detectFormat(path)
	if format == "" {
		fmt.Println(ErrorStyle.Render("Unsupported export format. Use .csv or .json"))
		return
	}

	// Avoid accidental overwrite by appending timestamp when file exists.
	path = ensureUniquePath(path, opts.RunAt)

	filtered := filterRows(rows, opts.OnlyVerified)
	if len(filtered) == 0 {
		fmt.Println(MutedStyle.Render("No rows to export with the current filters."))
		return
	}

	if opts.RunAt.IsZero() {
		opts.RunAt = time.Now()
	}

	var err error
	switch format {
	case "csv":
		err = writeCSV(path, filtered, opts)
	case "json":
		err = writeJSON(path, filtered, opts)
	}

	if err != nil {
		fmt.Println(ErrorStyle.Render(fmt.Sprintf("Failed to export: %v", err)))
		return
	}

	fmt.Println(SuccessStyle.Render(fmt.Sprintf("Saved results to %s", path)))
}

func promptForPath() string {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Export results? [y/N]: ")
	confirm, _ := reader.ReadString('\n')
	confirm = strings.TrimSpace(strings.ToLower(confirm))

	if confirm != "y" && confirm != "yes" {
		return ""
	}

	fmt.Print("Enter filename (default results.csv): ")
	filename, _ := reader.ReadString('\n')
	filename = strings.TrimSpace(filename)
	if filename == "" {
		filename = "results.csv"
	}
	return filename
}

func detectFormat(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".csv", "":
		return "csv"
	case ".json":
		return "json"
	default:
		return ""
	}
}

func ensureUniquePath(path string, t time.Time) string {
	if t.IsZero() {
		t = time.Now()
	}
	if _, err := os.Stat(path); err != nil {
		return path
	}

	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	timestamp := t.Format("20060102-150405")
	return fmt.Sprintf("%s-%s%s", base, timestamp, ext)
}

func filterRows(rows []ResultRow, onlyVerified bool) []ResultRow {
	if !onlyVerified {
		return rows
	}

	var filtered []ResultRow
	for _, row := range rows {
		if row.Status == "unknown" {
			continue
		}
		filtered = append(filtered, row)
	}
	return filtered
}

func writeCSV(path string, rows []ResultRow, opts ExportOptions) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write([]string{"email", "status", "confidence", "reason", "domain", "run_at"}); err != nil {
		return err
	}

	for _, row := range rows {
		record := []string{
			row.Email,
			row.Status,
			strconv.Itoa(row.Confidence),
			row.Reason,
			opts.Domain,
			opts.RunAt.Format(time.RFC3339),
		}

		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return writer.Error()
}

func writeJSON(path string, rows []ResultRow, opts ExportOptions) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	payload := struct {
		Domain   string      `json:"domain"`
		RunAt    time.Time   `json:"run_at"`
		Verified bool        `json:"filtered_verified"`
		Rows     []ResultRow `json:"rows"`
	}{
		Domain:   opts.Domain,
		RunAt:    opts.RunAt,
		Verified: opts.OnlyVerified,
		Rows:     rows,
	}

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(payload)
}
