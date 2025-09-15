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

func ParseLineStop(row []string) (*LineStop, error) {
	if len(row) < 9 {
		return nil, fmt.Errorf("expected 9 fields, got %d", len(row))
	}

	return &LineStop{
		LineId:     *toIntPointer(row[0]),
		TariffId:   *toIntPointer(row[1]),
		TariffZone: toStringPointer(row[2]),
		StopID:     *toIntPointer(row[3]),
		AvgTime:    toStringPointer(row[4]),
		Code1:      toStringPointer(row[5]),
		Code2:      toStringPointer(row[6]),
		Code3:      toStringPointer(row[7]),
		LineCode:   *toIntPointer(row[8]),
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
