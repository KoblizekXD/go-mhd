package jdf

import "fmt"

// Zaslinky
type LineStop struct {
	LineId     int64   // Číslo linky
	TariffId   int64   // Číslo tarifní
	TariffZone *string // Tarifní pásmo
	StopID     int64   // Číslo zastávky
	AvgTime    *string // Průměrná doba
	Code1      *string // Pev. kód 1
	Code2      *string // Pev. kód 2
	Code3      *string // Pev. kód 3
	LineCode   int64   // Rozlišení linky
}

func ParseLineStop(input []string) (*LineStop, error) {
	if len(input) < 9 {
		return nil, fmt.Errorf("expected 9 fields, got %d", len(input))
	}

	return &LineStop{
		LineId:     *toIntPointer(input[0]),
		TariffId:   *toIntPointer(input[1]),
		TariffZone: toStringPointer(input[2]),
		StopID:     *toIntPointer(input[3]),
		AvgTime:    toStringPointer(input[4]),
		Code1:      toStringPointer(input[5]),
		Code2:      toStringPointer(input[6]),
		Code3:      toStringPointer(input[7]),
		LineCode:   *toIntPointer(input[8]),
	}, nil
}

func (v *LineStop) ToCSV() []string {
	return []string{
		fmt.Sprint(v.LineId),
		fmt.Sprint(v.TariffId),
		stringOrEmpty(v.TariffZone),
		fmt.Sprint(v.StopID),
		stringOrEmpty(v.AvgTime),
		stringOrEmpty(v.Code1),
		stringOrEmpty(v.Code2),
		stringOrEmpty(v.Code3),
		fmt.Sprint(v.LineCode),
	}
}
