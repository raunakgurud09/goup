package validator

import "net"

func hasMX(domain string) bool {
	mx, err := net.LookupMX(domain)
	return err == nil && len(mx) > 0
}
