package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type UserInput struct {
	Domain string
	First  string
	Last   string
}

func AskUser() UserInput {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("🌐 Enter company domain (example.com): ")
	domain, _ := reader.ReadString('\n')

	fmt.Print("👤 First name: ")
	first, _ := reader.ReadString('\n')

	fmt.Print("👤 Last name: ")
	last, _ := reader.ReadString('\n')

	return UserInput{
		Domain: strings.TrimSpace(domain),
		First:  strings.TrimSpace(first),
		Last:   strings.TrimSpace(last),
	}
}
