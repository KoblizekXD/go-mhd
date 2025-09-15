package jdf

import (
	"fmt"
	"time"
)

// VerzeJDF
type JDFDetails struct {
	Version      string
	DUnumber     *int64
	Region       *string
	BatchId      *string
	CreationDate time.Time
	Name         *string
}

func ParseJDFDetails(input []string) (*JDFDetails, error) {
	if len(input) < 6 {
		return nil, fmt.Errorf("expected 6 fields, got %d", len(input))
	}
	creationDate, err := time.Parse("02012006", input[4])
	if err != nil {
		return nil, err
	}
	return &JDFDetails{Version: input[0],
		DUnumber:     toIntPointer(input[1]),
		Region:       toStringPointer(input[2]),
		BatchId:      toStringPointer(input[3]),
		CreationDate: creationDate,
		Name:         toStringPointer(input[5])}, nil
}

func (v *JDFDetails) ToCSV() []string {
	return []string{
		v.Version,
		intOrEmpty(v.DUnumber),
		stringOrEmpty(v.Region),
		stringOrEmpty(v.BatchId),
		v.CreationDate.Format("02012006"),
		stringOrEmpty(v.Name),
	}
}
