package jdf

import "fmt"

// Zasspoje
type ConnectionStop struct {
	LineId    int64   // Číslo linky
	TripId    int64   // Číslo spoje
	TariffId  int64   // Číslo tarifní
	StopId    int64   // Číslo zastávky
	SignCode  *int64  // Kód označníku
	StandId   *string // Číslo stanoviště
	Code1     *string // Pev. kód 1
	Code2     *string // Pev. kód 2
	Code3     *string // Pev. kód 3
	Distance  *int64  // Kilometry
	Arrive    *string // Čas příjezdu
	Depart    *string // Čas odjezdu
	ArriveMin *string // Čas příjezdu min.
	DepartMax *string // Čas odjezdu max.
	LineCode  int64   // Rozlišení linky
}

func ParseConnectionStop(input []string) (*ConnectionStop, error) {
	if len(input) < 15 {
		return nil, fmt.Errorf("expected 15 fields, got %d", len(input))
	}

	return &ConnectionStop{
		LineId:    *toIntPointer(input[0]),
		TripId:    *toIntPointer(input[1]),
		TariffId:  *toIntPointer(input[2]),
		StopId:    *toIntPointer(input[3]),
		SignCode:  toIntPointer(input[4]),
		StandId:   toStringPointer(input[5]),
		Code1:     toStringPointer(input[6]),
		Code2:     toStringPointer(input[7]),
		Code3:     toStringPointer(input[8]),
		Distance:  toIntPointer(input[9]),
		Arrive:    toStringPointer(input[10]),
		Depart:    toStringPointer(input[11]),
		ArriveMin: toStringPointer(input[12]),
		DepartMax: toStringPointer(input[13]),
		LineCode:  *toIntPointer(input[14]),
	}, nil
}

func (v *ConnectionStop) ToCSV() []string {
	return []string{
		fmt.Sprint(v.LineId),
		fmt.Sprint(v.TripId),
		fmt.Sprint(v.TariffId),
		fmt.Sprint(v.StopId),
		intOrEmpty(v.SignCode),
		stringOrEmpty(v.StandId),
		stringOrEmpty(v.Code1),
		stringOrEmpty(v.Code2),
		stringOrEmpty(v.Code3),
		intOrEmpty(v.Distance),
		stringOrEmpty(v.Arrive),
		stringOrEmpty(v.Depart),
		stringOrEmpty(v.ArriveMin),
		stringOrEmpty(v.DepartMax),
		fmt.Sprint(v.LineCode),
	}
}
