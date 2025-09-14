package jdf

import (
	"errors"
	"time"
)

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
		return nil, errors.New("input has less columns than there are required")
	}

	dunum := toIntPointer(input[1])
	region := toStringPointer(input[2])
	batch := toStringPointer(input[3])
	creationDate, err := time.Parse("02012006", input[4])
	if err != nil {
		return nil, err
	}
	name := toStringPointer(input[5])

	return &JDFDetails{input[0], dunum, region, batch, creationDate, name}, nil
}
