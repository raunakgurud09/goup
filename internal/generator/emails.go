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

	patterns := []func() (string, bool){
		func() (string, bool) {
			if first == "" || last == "" {
				return "", false
			}
			return fmt.Sprintf("%s.%s@%s", first, last, domain), true
		},
		func() (string, bool) {
			if first == "" || last == "" {
				return "", false
			}
			return fmt.Sprintf("%s%s@%s", first, last, domain), true
		},
		func() (string, bool) {
			if first == "" || last == "" {
				return "", false
			}
			return fmt.Sprintf("%s_%s@%s", first, last, domain), true
		},
		func() (string, bool) {
			if first == "" || last == "" {
				return "", false
			}
			return fmt.Sprintf("%c.%s@%s", first[0], last, domain), true
		},
		func() (string, bool) {
			if first == "" {
				return "", false
			}
			return fmt.Sprintf("%s@%s", first, domain), true
		},
		func() (string, bool) {
			if first == "" || last == "" {
				return "", false
			}
			return fmt.Sprintf("%s%c@%s", first, last[0], domain), true
		},
	}

	unique := make(map[string]struct{})
	var results []string

	for _, pattern := range patterns {
		email, ok := pattern()
		if !ok {
			continue
		}
		if _, exists := unique[email]; !exists {
			unique[email] = struct{}{}
			results = append(results, email)
		}
	}

	return results
}
