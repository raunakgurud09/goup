package validator

import (
	"net"
	"strings"
)

func CheckEmail(email string) EmailStatus {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return Invalid
	}

	domain := parts[1]

	mxRecords, err := net.LookupMX(domain)
	if err != nil || len(mxRecords) == 0 {
		return Invalid
	}

	return Valid
}
