package ui

type emailState int

const (
	stateChecking emailState = iota
	stateValid
	stateInvalid
	stateUnknown
)

type emailRow struct {
	Email      string
	State      emailState
	Confidence int
	Reason     string
}
