package app

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"goup/internal/generator"
	"goup/internal/ui"
	"goup/internal/validator"
)

func RunBasicMode() {
	// 1️⃣ Ask user input
	input := ui.AskUser()

	// 2️⃣ Generate email combinations
	emails := generator.GenerateEmails(
		generator.Person{
			First: input.First,
			Last:  input.Last,
		},
		input.Domain,
	)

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

	results := validator.ValidateEmailsStream(emails, 5)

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
	ui.PromptExportCSV(progress.Results())

	fmt.Println()
	fmt.Println(ui.MutedStyle.Render(
		"Confidence is based on format, MX, and SMTP signals. Some servers intentionally hide results.",
	))
}
