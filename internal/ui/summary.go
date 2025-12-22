package ui

import "fmt"

func PrintSummary(rows []ResultRow) {
	if len(rows) == 0 {
		return
	}

	var valid, invalid, unknown int
	for _, row := range rows {
		switch row.Status {
		case "valid":
			valid++
		case "invalid":
			invalid++
		default:
			unknown++
		}
	}

	fmt.Println(SuccessStyle.Render("Summary:"))
	fmt.Printf("  • Valid: %d\n", valid)
	fmt.Printf("  • Invalid: %d\n", invalid)
	fmt.Printf("  • Unknown: %d\n", unknown)
}
