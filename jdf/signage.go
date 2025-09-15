package jdf

import "fmt"

// Oznacniky
type Signage struct {
	StopId    int64   // Číslo zastávky
	Code      int64   // Kód označníku
	Name      *string // Název
	Direction *string // Směr/popis
	Stand     *string // Stanoviště
	Reserve1  *string // Rezerva
	Reserve2  *string // Rezerva
}

func OznacnikyFromCSV(input []string) (*Signage, error) {
	if len(input) < 7 {
		return nil, fmt.Errorf("expected at least 7 fields, got %d", len(input))
	}
	return &Signage{
		StopId:    *toIntPointer(input[0]),
		Code:      *toIntPointer(input[1]),
		Name:      toStringPointer(input[2]),
		Direction: toStringPointer(input[3]),
		Stand:     toStringPointer(input[4]),
		Reserve1:  toStringPointer(input[5]),
		Reserve2:  toStringPointer(input[6]),
	}, nil
}

func (v *Signage) ToCSV() []string {
	return []string{
		fmt.Sprint(v.StopId),
		fmt.Sprint(v.Code),
		stringOrEmpty(v.Name),
		stringOrEmpty(v.Direction),
		stringOrEmpty(v.Stand),
		stringOrEmpty(v.Reserve1),
		stringOrEmpty(v.Reserve2),
	}
}
