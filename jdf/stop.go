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

func ParseStop(row []string) (*Stop, error) {
	if len(row) < 12 {
		return nil, fmt.Errorf("expected 12 fields, got %d", len(row))
	}
	v := &Stop{
		StopId:     *toIntPointer(row[0]),
		City:       row[1],
		District:   toStringPointer(row[2]),
		Place:      toStringPointer(row[3]),
		NearbyCity: toStringPointer(row[4]),
		Country:    row[5],
		Code1:      toStringPointer(row[6]),
		Code2:      toStringPointer(row[7]),
		Code3:      toStringPointer(row[8]),
		Code4:      toStringPointer(row[9]),
		Code5:      toStringPointer(row[10]),
		Code6:      toStringPointer(row[11]),
	}
	return v, nil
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
