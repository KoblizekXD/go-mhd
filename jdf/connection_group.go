package jdf

import "fmt"

// SpojSkup
type ConnectionGroup struct {
	GroupId int64   // Kód skupiny spojů
	Order   int64   // Pořadí
	Name    string  // Název
	Note    *string // Popis
	Reserve *string // Rezerva
}

func ParseConnectionGroup(input []string) (*ConnectionGroup, error) {
	if len(input) < 5 {
		return nil, fmt.Errorf("expected 5 fields, got %d", len(input))
	}

	return &ConnectionGroup{
		GroupId: *toIntPointer(input[0]),
		Order:   *toIntPointer(input[1]),
		Name:    input[2],
		Note:    toStringPointer(input[3]),
		Reserve: toStringPointer(input[4]),
	}, nil
}

func (v *ConnectionGroup) ToCSV() []string {
	return []string{
		fmt.Sprint(v.GroupId),
		fmt.Sprint(v.Order),
		v.Name,
		stringOrEmpty(v.Note),
		stringOrEmpty(v.Reserve),
	}
}
