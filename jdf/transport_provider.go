package jdf

import (
	"fmt"
	"strconv"
)

type CompanyType int

const (
	LegalEntity   CompanyType = 1
	NaturalPerson CompanyType = 2
)

// Dopravci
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

func ParseTransportProvider(input []string) (*TransportProvider, error) {
	if len(input) < 13 {
		return nil, fmt.Errorf("expected 13 fields, got %d", len(input))
	}

	company, err := strconv.Atoi(input[3])
	if err != nil {
		return nil, err
	}

	diff, err := strconv.ParseInt(input[12], 10, 64)
	if err != nil {
		return nil, err
	}

	return &TransportProvider{Id: input[0],
		TaxId: toStringPointer(input[1]),
		Name:  input[2], Type: CompanyType(company),
		NaturalPersonName: toStringPointer(input[4]),
		Address:           input[5],
		Phone:             input[6],
		ControllerPhone:   toStringPointer(input[7]),
		InformationsPhone: toStringPointer(input[8]),
		Fax:               toStringPointer(input[9]),
		Email:             toStringPointer(input[10]),
		Web:               toStringPointer(input[11]),
		Differentiation:   diff,
	}, nil
}

func (v *TransportProvider) ToCSV() []string {
	return []string{
		v.Id,
		stringOrEmpty(v.TaxId),
		v.Name,
		fmt.Sprint(int64(v.Type)),
		stringOrEmpty(v.NaturalPersonName),
		v.Address,
		v.Phone,
		stringOrEmpty(v.ControllerPhone),
		stringOrEmpty(v.InformationsPhone),
		stringOrEmpty(v.Fax),
		stringOrEmpty(v.Email),
		stringOrEmpty(v.Web),
		fmt.Sprint(v.Differentiation),
	}
}
