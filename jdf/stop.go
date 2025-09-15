package jdf

import "fmt"

// Zastavky
type Stop struct {
	StopId     int64   // Číslo zastávky
	City       string  // Název obce
	District   *string // Část obce
	Place      *string // Bližší místo
	NearbyCity *string // Blízká obec
	Country    string  // Stát
	Code1      *string // Pev. kód 1
	Code2      *string // Pev. kód 2
	Code3      *string // Pev. kód 3
	Code4      *string // Pev. kód 4
	Code5      *string // Pev. kód 5
	Code6      *string // Pev. kód 6
}

func ParseStop(input []string) (*Stop, error) {
	if len(input) < 12 {
		return nil, fmt.Errorf("expected 12 fields, got %d", len(input))
	}
	return &Stop{
		StopId:     *toIntPointer(input[0]),
		City:       input[1],
		District:   toStringPointer(input[2]),
		Place:      toStringPointer(input[3]),
		NearbyCity: toStringPointer(input[4]),
		Country:    input[5],
		Code1:      toStringPointer(input[6]),
		Code2:      toStringPointer(input[7]),
		Code3:      toStringPointer(input[8]),
		Code4:      toStringPointer(input[9]),
		Code5:      toStringPointer(input[10]),
		Code6:      toStringPointer(input[11]),
	}, nil
}

func (v *Stop) ToCSV() []string {
	return []string{
		fmt.Sprint(v.StopId),
		v.City,
		stringOrEmpty(v.District),
		stringOrEmpty(v.Place),
		stringOrEmpty(v.NearbyCity),
		v.Country,
		stringOrEmpty(v.Code1),
		stringOrEmpty(v.Code2),
		stringOrEmpty(v.Code3),
		stringOrEmpty(v.Code4),
		stringOrEmpty(v.Code5),
		stringOrEmpty(v.Code6),
	}
}
