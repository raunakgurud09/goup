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

type Name struct {
	First string
	Last  string
}

type BulkInput struct {
	Domain string
	Names  []Name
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

func AskBulkUsers() BulkInput {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("🌐 Enter company domain (example.com): ")
	domain, _ := reader.ReadString('\n')
	domain = strings.TrimSpace(domain)

	var names []Name
	for {
		fmt.Print("👤 First name (leave blank to finish): ")
		first, _ := reader.ReadString('\n')
		first = strings.TrimSpace(first)
		if first == "" {
			break
		}

		fmt.Print("👤 Last name: ")
		last, _ := reader.ReadString('\n')
		last = strings.TrimSpace(last)
		if last == "" {
			fmt.Println(ErrorStyle.Render("Last name is required."))
			continue
		}

		names = append(names, Name{First: first, Last: last})
	}

	return BulkInput{
		Domain: domain,
		Names:  names,
	}
}
