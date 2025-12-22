package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func AskExplain() bool {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Show explanation for each result? [y/N]: ")

	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))

	return input == "y" || input == "yes"
}
