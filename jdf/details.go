package jdf

import "fmt"

// Udaje
type Details struct {
	LineId   int64  // Číslo linky
	NoteId   int64  // Číslo údaje
	Text     string // Text
	LineCode int64  // Rozlišení linky
}

func ParseDetails(input []string) (*Details, error) {
	if len(input) < 4 {
		return nil, fmt.Errorf("expected 4 fields, got %d", len(input))
	}
	return &Details{
		LineId:   *toIntPointer(input[0]),
		NoteId:   *toIntPointer(input[1]),
		Text:     input[2],
		LineCode: *toIntPointer(input[3]),
	}, nil
}

func (v *Details) ToCSV() []string {
	return []string{
		fmt.Sprint(v.LineId),
		fmt.Sprint(v.NoteId),
		v.Text,
		fmt.Sprint(v.LineCode),
	}
}
