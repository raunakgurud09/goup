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

// ResultRow is a simplified, exported view of a validated email row.
type ResultRow struct {
	Email      string
	Status     string
	Confidence int
	Reason     string
}

func (s emailState) String() string {
	switch s {
	case stateValid:
		return "valid"
	case stateInvalid:
		return "invalid"
	case stateUnknown:
		return "unknown"
	default:
		return "checking"
	}
}
