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

type BasicOptions struct {
	Workers            int
	ExportPath         string
	ExportOnlyVerified bool
}

func RunBasicMode(opts BasicOptions) {
	// 1️⃣ Ask user input
	input := normalizeInput(ui.AskUser())
	if err := validateInput(input); err != nil {
		fmt.Println(ui.ErrorStyle.Render(err.Error()))
		return
	}

	// 2️⃣ Generate email combinations
	emails := generator.GenerateEmails(
		generator.Person{
			First: input.First,
			Last:  input.Last,
		},
		input.Domain,
	)

	if len(emails) == 0 {
		fmt.Println(ui.ErrorStyle.Render("Could not generate any email permutations. Please retry with a first and last name."))
		return
	}

	// 3️⃣ Show generated emails
	fmt.Println()
	fmt.Println(ui.SuccessStyle.Render("Generated email combinations:"))
	fmt.Println()

	for _, email := range emails {
		fmt.Println("  •", email)
	}

	// 4️⃣ Confirm combinations
	ok := ui.ConfirmCombinations()
	if !ok {
		fmt.Println()
		fmt.Println(ui.MutedStyle.Render(
			"No worries. Rerun the tool to try different inputs.",
		))
		return
	}

	// 5️⃣ Ask explain preference
	_ = ui.AskExplain() // explain can be wired into the model later

	// 6️⃣ Start Bubble Tea progress UI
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

func validateInput(input ui.UserInput) error {
	if err := validateDomain(input.Domain); err != nil {
		return err
	}

	if input.First == "" || input.Last == "" {
		return fmt.Errorf("First and last name are required to generate permutations")
	}

	return nil
}

func normalizeInput(input ui.UserInput) ui.UserInput {
	trim := func(s string) string {
		return strings.TrimSpace(s)
	}

	input.Domain = trim(input.Domain)
	input.First = trim(input.First)
	input.Last = trim(input.Last)
	return input
}

func validateDomain(domain string) error {
	if domain == "" || !strings.Contains(domain, ".") {
		return fmt.Errorf("Please enter a valid domain (e.g., example.com)")
	}
	return nil
}
