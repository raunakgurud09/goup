package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func ConfirmCombinations() bool {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println()
	fmt.Print("Are these email combinations okay? [Y/n]: ")

	for {
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(strings.ToLower(input))

		switch input {
		case "y", "yes", "":
			return true
		case "n", "no":
			return false
		default:
			fmt.Print(ErrorStyle.Render("Please enter Y or N: "))
		}
	}
}
