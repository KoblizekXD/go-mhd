package jdf

import (
	"errors"
	"strconv"
)

type CompanyType int

const (
	LegalEntity   CompanyType = 1
	NaturalPerson CompanyType = 2
)

type TransportProvider struct {
	Id                string
	TaxId             *string
	Name              string
	Type              CompanyType
	NaturalPersonName *string
	Address           string
	Phone             string
	ControllerPhone   *string
	InformationsPhone *string
	Fax               *string
	Email             *string
	Web               *string
	Differentiation   int64
}

func ToTransportProvider(csv []string) (*TransportProvider, error) {
	if len(csv) < 13 {
		return nil, errors.New("input has less columns then there are required")
	}

	company, err := strconv.Atoi(csv[3])
	if err != nil {
		return nil, err
	}

	diff, err := strconv.ParseInt(csv[12], 10, 64)
	if err != nil {
		return nil, err
	}

	return &TransportProvider{Id: csv[0],
		TaxId: toStringPointer(csv[1]),
		Name:  csv[2], Type: CompanyType(company),
		NaturalPersonName: toStringPointer(csv[4]),
		Address:           csv[5],
		Phone:             csv[6],
		ControllerPhone:   toStringPointer(csv[7]),
		InformationsPhone: toStringPointer(csv[8]),
		Fax:               toStringPointer(csv[9]),
		Email:             toStringPointer(csv[10]),
		Web:               toStringPointer(csv[11]),
		Differentiation:   diff,
	}, nil
}
