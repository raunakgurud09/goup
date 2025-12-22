package validator

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrBadFormat = errors.New("invalid email format")

	emailRegex = regexp.MustCompile(
		`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`,
	)
)

func validateFormat(email string) error {
	if !emailRegex.MatchString(strings.ToLower(email)) {
		return ErrBadFormat
	}
	return nil
}
