package generator

import (
	"fmt"
	"strings"
)

type Person struct {
	First string
	Last  string
}

func GenerateEmails(p Person, domain string) []string {
	first := strings.ToLower(p.First)
	last := strings.ToLower(p.Last)
	domain = strings.ToLower(domain)

	patterns := []func() string{
		func() string { return fmt.Sprintf("%s.%s@%s", first, last, domain) },
		func() string { return fmt.Sprintf("%s%s@%s", first, last, domain) },
		func() string { return fmt.Sprintf("%s_%s@%s", first, last, domain) },
		func() string { return fmt.Sprintf("%c.%s@%s", first[0], last, domain) },
		func() string { return fmt.Sprintf("%s@%s", first, domain) },
		func() string { return fmt.Sprintf("%s%c@%s", first, last[0], domain) },
	}

	unique := make(map[string]struct{})
	var results []string

	for _, pattern := range patterns {
		email := pattern()
		if _, exists := unique[email]; !exists {
			unique[email] = struct{}{}
			results = append(results, email)
		}
	}

	return results
}
