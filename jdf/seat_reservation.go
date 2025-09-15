package jdf

import "fmt"

// Mistenky
type SeatReservation struct {
	LineId   int64  // Číslo linky
	TripId   int64  // Číslo spoje
	Text     string // Text informace
	LineCode int64  // Rozlišení linky
}

func ParseSeatReservation(input []string) (*SeatReservation, error) {
	if len(input) < 4 {
		return nil, fmt.Errorf("expected 4 fields, got %d", len(input))
	}
	v := &SeatReservation{
		LineId:   *toIntPointer(input[0]),
		TripId:   *toIntPointer(input[1]),
		Text:     input[2],
		LineCode: *toIntPointer(input[3]),
	}
	return v, nil
}

func (v *SeatReservation) ToCSV() []string {
	return []string{
		fmt.Sprint(v.LineId),
		fmt.Sprint(v.TripId),
		v.Text,
		fmt.Sprint(v.LineCode),
	}
}
