package jdf

import "fmt"

// Altlinky
type AltLine struct {
	LineID    int64  // Číslo linky
	AltLineID string // Alt. číslo linky
	Country   string // Stát
	LineCode  int64  // Rozlišení linky
}

func ParseAltLine(input []string) (*AltLine, error) {
	if len(input) < 4 {
		return nil, fmt.Errorf("expected 4 fields, got %d", len(input))
	}
	v := &AltLine{
		LineID:    *toIntPointer(input[0]),
		AltLineID: input[1],
		Country:   input[2],
		LineCode:  *toIntPointer(input[3]),
	}
	return v, nil
}

func (v *AltLine) ToCSV() []string {
	return []string{
		fmt.Sprint(v.LineID),
		v.AltLineID,
		v.Country,
		fmt.Sprint(v.LineCode),
	}
}
