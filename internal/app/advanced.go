package app

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"goup/internal/generator"
	"goup/internal/ui"
	"goup/internal/validator"
)

func RunAdvancedMode(opts BasicOptions) {
	input := ui.AskBulkUsers()
	input.Domain = strings.TrimSpace(input.Domain)

	if err := validateDomain(input.Domain); err != nil {
		fmt.Println(ui.ErrorStyle.Render(err.Error()))
		return
	}

	people := normalizeNames(input.Names)
	if len(people) == 0 {
		fmt.Println(ui.ErrorStyle.Render("No names provided. Please enter at least one first and last name."))
		return
	}

	emails := collectUniqueEmails(people, input.Domain)
	if len(emails) == 0 {
		fmt.Println(ui.ErrorStyle.Render("Could not generate any email permutations."))
		return
	}

	fmt.Println()
	fmt.Println(ui.SuccessStyle.Render("Generated email combinations:"))
	fmt.Println()
	for _, email := range emails {
		fmt.Println("  •", email)
	}

	if !ui.ConfirmCombinations() {
		fmt.Println()
		fmt.Println(ui.MutedStyle.Render(
			"No worries. Rerun the tool to try different inputs.",
		))
		return
	}

	_ = ui.AskExplain()

	fmt.Println()
	fmt.Println(ui.SuccessStyle.Render("Checking email availability:"))

	workers := opts.Workers
	if envWorkers := os.Getenv("GOUP_WORKERS"); envWorkers != "" {
		if parsed, err := strconv.Atoi(envWorkers); err == nil {
			workers = parsed
		}
	}
	if workers < 1 {
		workers = 1
	}

	results := validator.ValidateEmailsStream(emails, workers)

	p := tea.NewProgram(
		ui.NewProgressModel(emails, results),
	)

	progressModel, err := p.Run()
	if err != nil {
		fmt.Println(ui.ErrorStyle.Render("Failed to render progress UI: " + err.Error()))
		return
	}

	progress := progressModel.(ui.ProgressModel)

	fmt.Println()
	ui.PrintSummary(progress.Results())
	fmt.Println()

	exportPath := opts.ExportPath
	if envExport := os.Getenv("GOUP_EXPORT_PATH"); envExport != "" && exportPath == "" {
		exportPath = envExport
	}

	ui.HandleExport(ui.ExportOptions{
		Path:         exportPath,
		OnlyVerified: opts.ExportOnlyVerified,
		Domain:       input.Domain,
		RunAt:        time.Now(),
	}, progress.Results())

	fmt.Println()
	fmt.Println(ui.MutedStyle.Render(
		"Confidence is based on format, MX, and SMTP signals. Some servers intentionally hide results.",
	))
}

func normalizeNames(names []ui.Name) []generator.Person {
	var people []generator.Person
	for _, n := range names {
		first := strings.TrimSpace(n.First)
		last := strings.TrimSpace(n.Last)
		if first == "" || last == "" {
			continue
		}
		people = append(people, generator.Person{
			First: first,
			Last:  last,
		})
	}
	return people
}

func collectUniqueEmails(people []generator.Person, domain string) []string {
	seen := make(map[string]struct{})
	var emails []string
	for _, p := range people {
		for _, email := range generator.GenerateEmails(p, domain) {
			if _, exists := seen[email]; exists {
				continue
			}
			seen[email] = struct{}{}
			emails = append(emails, email)
		}
	}
	return emails
}
