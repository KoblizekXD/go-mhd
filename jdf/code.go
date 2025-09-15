package jdf

import "fmt"

// Pevnykod
type Code struct {
	Code    string  // Číslo pevného kódu
	Symbol  string  // Označení pevného kódu
	Reserve *string // Rezerva
}

func ParseCode(input []string) (*Code, error) {
	if len(input) < 3 {
		return nil, fmt.Errorf("expected 3 fields, got %d", len(input))
	}

	return &Code{
		Code:    input[0],
		Symbol:  input[1],
		Reserve: toStringPointer(input[2]),
	}, nil
}

func (v *Code) ToCSV() []string {
	return []string{
		v.Code,
		v.Symbol,
		stringOrEmpty(v.Reserve),
	}
}
