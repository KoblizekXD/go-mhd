package jdf

import "fmt"

// Navaznosti
type LineConnection struct {
	Type              string  // Typ návaznosti
	LineID            int64   // Číslo linky
	TripID            int64   // Číslo spoje
	TariffID          int64   // Číslo tarifní
	TransferLineID    *int64  // Číslo přestupní linky
	TransferStopID    *int64  // Číslo zastávky přestupní linky
	TransferSignID    *int64  // Kód označníku přestupní linky
	TransferStartStop *int64  // Číslo výchozí/koncové zastávky spoje přestupní linky
	TransferStartSign *int64  // Kód výchozího/koncového označníku spoje přestupní linky
	WaitMinutes       *int64  // Doba čekání
	Note              *string // Poznámka
	LineCode          int64   // Rozlišení linky
}

func ParseLineConnection(input []string) (*LineConnection, error) {
	if len(input) < 12 {
		return nil, fmt.Errorf("expected 12 fields, got %d", len(input))
	}
	v := &LineConnection{
		Type:              input[0],
		LineID:            *toIntPointer(input[1]),
		TripID:            *toIntPointer(input[2]),
		TariffID:          *toIntPointer(input[3]),
		TransferLineID:    toIntPointer(input[4]),
		TransferStopID:    toIntPointer(input[5]),
		TransferSignID:    toIntPointer(input[6]),
		TransferStartStop: toIntPointer(input[7]),
		TransferStartSign: toIntPointer(input[8]),
		WaitMinutes:       toIntPointer(input[9]),
		Note:              toStringPointer(input[10]),
		LineCode:          *toIntPointer(input[11]),
	}
	return v, nil
}

func (v *LineConnection) ToCSV() []string {
	return []string{
		v.Type,
		fmt.Sprint(v.LineID),
		fmt.Sprint(v.TripID),
		fmt.Sprint(v.TariffID),
		intOrEmpty(v.TransferLineID),
		intOrEmpty(v.TransferStopID),
		intOrEmpty(v.TransferSignID),
		intOrEmpty(v.TransferStartStop),
		intOrEmpty(v.TransferStartSign),
		intOrEmpty(v.WaitMinutes),
		stringOrEmpty(v.Note),
		fmt.Sprint(v.LineCode),
	}
}
