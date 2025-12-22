package generator

import "testing"

func TestGenerateEmails_UniqueAndNonEmpty(t *testing.T) {
	emails := GenerateEmails(Person{First: "Jane", Last: "Doe"}, "example.com")

	if len(emails) == 0 {
		t.Fatalf("expected some emails, got zero")
	}

	seen := make(map[string]struct{})
	for _, e := range emails {
		if _, ok := seen[e]; ok {
			t.Fatalf("duplicate email generated: %s", e)
		}
		seen[e] = struct{}{}
	}
}

func TestGenerateEmails_EmptyNamesHandled(t *testing.T) {
	emails := GenerateEmails(Person{First: "", Last: "Doe"}, "example.com")
	if len(emails) != 0 {
		t.Fatalf("expected zero emails for missing first name, got %d", len(emails))
	}
}
