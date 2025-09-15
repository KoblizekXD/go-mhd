package jdf

import (
	"fmt"
)

// LinExt
type LinExt struct {
	LineID      int64   // Číslo linky
	Order       int64   // Pořadí
	TransportID int64   // Kód dopravy
	Label       string  // Označení linky
	Preferred   bool    // Preference označení
	Reserve     *string // Rezerva
	LineCode    int64   // Rozlišení linky
}

func ParseLinExt(input []string) (*LinExt, error) {
	if len(input) < 7 {
		return nil, fmt.Errorf("expected 7 fields, got %d", len(input))
	}
	return &LinExt{
		LineID:      *toIntPointer(input[0]),
		Order:       *toIntPointer(input[1]),
		TransportID: *toIntPointer(input[2]),
		Label:       input[3],
		Preferred:   input[4] == "1",
		Reserve:     toStringPointer(input[5]),
		LineCode:    *toIntPointer(input[6]),
	}, nil
}

func (v *LinExt) ToCSV() []string {
	return []string{
		fmt.Sprint(v.LineID),
		fmt.Sprint(v.Order),
		fmt.Sprint(v.TransportID),
		v.Label,
		boolToBit(v.Preferred),
		stringOrEmpty(v.Reserve),
		fmt.Sprint(v.LineCode),
	}
}
