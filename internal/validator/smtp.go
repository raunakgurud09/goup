package validator

import (
	"net"
	"net/smtp"
	"strings"
	"time"
)

const smtpTimeout = 5 * time.Second

func smtpRCPTCheck(email string) EmailStatus {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return Invalid
	}

	domain := parts[1]

	mx, err := net.LookupMX(domain)
	if err != nil || len(mx) == 0 {
		return Invalid
	}

	host := strings.TrimSuffix(mx[0].Host, ".")

	conn, err := net.DialTimeout("tcp", host+":25", smtpTimeout)
	if err != nil {
		return Unknown
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return Unknown
	}
	defer client.Quit()

	_ = client.Hello("emailgen.local")
	_ = client.Mail("check@emailgen.local")

	if err := client.Rcpt(email); err != nil {
		return Invalid
	}

	return Valid
}
