package jdf

import (
	"fmt"
	"time"
)

// Altdopravci
type AltTransportProvider struct {
	LineId       int64      // Číslo linky
	TripId       int64      // Číslo spoje
	ProviderId   string     // IČ dopravce
	Code1        *string    // Pev. kód 1
	Code2        *string    // Pev. kód 2
	Code3        *string    // Pev. kód 3
	Code4        *string    // Pev. kód 4
	Code5        *string    // Pev. kód 5
	Code6        *string    // Pev. kód 6
	CodeType     *string    // Typ časového kódu
	Reserve      *string    // Rezerva
	DateFrom     *time.Time // Datum od
	DateTo       *time.Time // Datum do
	ProviderCode int64      // Rozlišení dopravce
	LineCode     int64      // Rozlišení linky
}

func ParseAltTransportProvider(input []string) (*AltTransportProvider, error) {
	if len(input) < 14 {
		return nil, fmt.Errorf("expected 14 fields, got %d", len(input))
	}
	v := &AltTransportProvider{
		LineId:       *toIntPointer(input[0]),
		TripId:       *toIntPointer(input[1]),
		ProviderId:   input[2],
		Code1:        toStringPointer(input[3]),
		Code2:        toStringPointer(input[4]),
		Code3:        toStringPointer(input[5]),
		Code4:        toStringPointer(input[6]),
		Code5:        toStringPointer(input[7]),
		Code6:        toStringPointer(input[8]),
		CodeType:     toStringPointer(input[9]),
		Reserve:      toStringPointer(input[10]),
		DateFrom:     toTimePointer(input[11], "02012006"),
		DateTo:       toTimePointer(input[12], "02012006"),
		ProviderCode: *toIntPointer(input[13]),
		LineCode:     *toIntPointer(input[14]),
	}
	return v, nil
}

func (v *AltTransportProvider) ToCSV() []string {
	return []string{
		fmt.Sprint(v.LineId),
		fmt.Sprint(v.TripId),
		v.ProviderId,
		stringOrEmpty(v.Code1),
		stringOrEmpty(v.Code2),
		stringOrEmpty(v.Code3),
		stringOrEmpty(v.Code4),
		stringOrEmpty(v.Code5),
		stringOrEmpty(v.Code6),
		stringOrEmpty(v.CodeType),
		stringOrEmpty(v.Reserve),
		timeOrEmpty(v.DateFrom),
		timeOrEmpty(v.DateTo),
		fmt.Sprint(v.ProviderCode),
		fmt.Sprint(v.LineCode),
	}
}
