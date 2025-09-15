package jdf

import "fmt"

// Spoje
type Connection struct {
	LineId    int64   // Číslo linky
	TripId    int64   // Číslo spoje
	Code1     *string // Pev. kód 1
	Code2     *string // Pev. kód 2
	Code3     *string // Pev. kód 3
	Code4     *string // Pev. kód 4
	Code5     *string // Pev. kód 5
	Code6     *string // Pev. kód 6
	Code7     *string // Pev. kód 7
	Code8     *string // Pev. kód 8
	Code9     *string // Pev. kód 9
	Code10    *string // Pev. kód 10
	GroupCode *int64  // Kód skupiny spojů
	LineCode  int64   // Rozlišení linky
}

func ParseConnection(input []string) (*Connection, error) {
	if len(input) < 13 {
		return nil, fmt.Errorf("expected 13 fields, got %d", len(input))
	}
	return &Connection{
		LineId:    *toIntPointer(input[0]),
		TripId:    *toIntPointer(input[1]),
		Code1:     toStringPointer(input[2]),
		Code2:     toStringPointer(input[3]),
		Code3:     toStringPointer(input[4]),
		Code4:     toStringPointer(input[5]),
		Code5:     toStringPointer(input[6]),
		Code6:     toStringPointer(input[7]),
		Code7:     toStringPointer(input[8]),
		Code8:     toStringPointer(input[9]),
		Code9:     toStringPointer(input[10]),
		Code10:    toStringPointer(input[11]),
		GroupCode: toIntPointer(input[12]),
		LineCode:  *toIntPointer(input[13]),
	}, nil
}

func (v *Connection) ToCSV() []string {
	return []string{
		fmt.Sprint(v.LineId),
		fmt.Sprint(v.TripId),
		stringOrEmpty(v.Code1),
		stringOrEmpty(v.Code2),
		stringOrEmpty(v.Code3),
		stringOrEmpty(v.Code4),
		stringOrEmpty(v.Code5),
		stringOrEmpty(v.Code6),
		stringOrEmpty(v.Code7),
		stringOrEmpty(v.Code8),
		stringOrEmpty(v.Code9),
		stringOrEmpty(v.Code10),
		intOrEmpty(v.GroupCode),
		fmt.Sprint(v.LineCode),
	}
}
