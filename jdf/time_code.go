package jdf

import (
	"fmt"
	"time"
)

// Caskody
type TimeCode struct {
	LineId   int64      // Číslo linky
	TripId   int64      // Číslo spoje
	CodeId   int64      // Číslo časového kódu
	Code     string     // Označení časového kódu
	CodeType *string    // Typ časového kódu
	DateFrom *time.Time // Datum od
	DateTo   *time.Time // Datum do
	Note     *string    // Poznámka
	LineCode int64      // Rozlišení linky
}

func ParseTimeCode(input []string) (*TimeCode, error) {
	if len(input) < 9 {
		return nil, fmt.Errorf("expected at least 9 fields, got %d", len(input))
	}
	return &TimeCode{
		LineId:   *toIntPointer(input[0]),
		TripId:   *toIntPointer(input[1]),
		CodeId:   *toIntPointer(input[2]),
		Code:     input[3],
		CodeType: toStringPointer(input[4]),
		DateFrom: toTimePointer(input[5], "02012006"),
		DateTo:   toTimePointer(input[6], "02012006"),
		Note:     toStringPointer(input[7]),
		LineCode: *toIntPointer(input[8]),
	}, nil
}

func (v *TimeCode) ToCSV() []string {
	return []string{
		fmt.Sprint(v.LineId),
		fmt.Sprint(v.TripId),
		fmt.Sprint(v.CodeId),
		v.Code,
		stringOrEmpty(v.CodeType),
		timeOrEmpty(v.DateFrom),
		timeOrEmpty(v.DateTo),
		stringOrEmpty(v.Note),
		fmt.Sprint(v.LineCode),
	}
}
