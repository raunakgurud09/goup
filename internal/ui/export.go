package ui

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// PromptExportCSV asks the user whether to save results as CSV and writes the file if confirmed.
func PromptExportCSV(rows []ResultRow) {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Export results to CSV? [y/N]: ")
	confirm, _ := reader.ReadString('\n')
	confirm = strings.TrimSpace(strings.ToLower(confirm))

	if confirm != "y" && confirm != "yes" {
		return
	}

	fmt.Print("Enter filename (default results.csv): ")
	filename, _ := reader.ReadString('\n')
	filename = strings.TrimSpace(filename)
	if filename == "" {
		filename = "results.csv"
	}

	if err := writeCSV(filename, rows); err != nil {
		fmt.Println(ErrorStyle.Render(fmt.Sprintf("Failed to export CSV: %v", err)))
		return
	}

	fmt.Println(SuccessStyle.Render(fmt.Sprintf("Saved results to %s", filename)))
}

func writeCSV(path string, rows []ResultRow) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write([]string{"email", "status", "confidence", "reason"}); err != nil {
		return err
	}

	for _, row := range rows {
		record := []string{
			row.Email,
			row.Status,
			strconv.Itoa(row.Confidence),
			row.Reason,
		}

		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return writer.Error()
}
