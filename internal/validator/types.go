package validator

type EmailStatus int

const (
	Unknown EmailStatus = iota
	Valid
	Invalid
)

type Result struct {
	Email      string
	Status     EmailStatus
	Confidence int
	Reason     string
}
