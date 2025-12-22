package validator

import "strings"

func CheckEmailDeep(email string) Result {
	score := 0

	// 1. Format
	if err := validateFormat(email); err != nil {
		return Result{
			Email:      email,
			Status:     Invalid,
			Confidence: 0,
			Reason:     "Invalid email format",
		}
	}
	score += 15

	parts := strings.Split(email, "@")
	domain := parts[1]

	// 2. MX
	if !hasMX(domain) {
		return Result{
			Email:      email,
			Status:     Invalid,
			Confidence: score,
			Reason:     "Domain has no MX records",
		}
	}
	score += 25

	// 3 & 4. SMTP
	status := smtpRCPTCheck(email)

	switch status {
	case Valid:
		score += 60
		return Result{
			Email:      email,
			Status:     Valid,
			Confidence: score,
			Reason:     "Mailbox explicitly accepted by server",
		}

	case Invalid:
		return Result{
			Email:      email,
			Status:     Invalid,
			Confidence: score,
			Reason:     "Mailbox rejected by server",
		}

	default:
		score += 20
		return Result{
			Email:      email,
			Status:     Unknown,
			Confidence: score,
			Reason:     "Server does not reveal mailbox existence",
		}
	}
}
