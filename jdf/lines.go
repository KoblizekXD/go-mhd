package jdf

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

// Line
type Line struct {
	LineID        int64      // Číslo linky
	LineName      string     // Název linky
	CarrierId     string     // IČ dopravce
	LineType      string     // Typ linky
	VehicleType   string     // Dopravní prostředek
	ExceptionalTT bool       // Výlukový JŘ
	GroupTrips    bool       // Seskupení spojů
	UseSigns      bool       // Použití označníků
	OneWayTT      bool       // Jednosměrný JŘ
	Reserve       *string    // Rezerva
	LicenseNumber *string    // Číslo licence
	LicenseFrom   *time.Time // Platnost lic. od
	LicenseTo     *time.Time // Platnost lic. do
	TTFrom        time.Time  // Platnost JŘ od
	TTTo          time.Time  // Platnost JŘ do
	CarrierCode   int64      // Rozlišení dopravce
	LineCode      int64      // Rozlišení linky
}

func ParseLine(input []string) (*Line, error) {
	if len(input) < 16 {
		return nil, fmt.Errorf("expected at least 16 fields, got %d", len(input))
	}

	id, err := strconv.ParseInt(input[0], 10, 64)
	if err != nil {
		return nil, err
	}

	ttFrom := toTimePointer(input[13], "02012006")
	if ttFrom == nil {
		return nil, errors.New("missing timetablefrom field in input data")
	}
	ttTo := toTimePointer(input[14], "02012006")
	if ttTo == nil {
		return nil, errors.New("missing timetableto field in input data")
	}

	carrierCode := toIntPointer(input[15])
	if carrierCode == nil {
		return nil, errors.New("missing carriercode field in input data")
	}

	lineCode := toIntPointer(input[16])
	if lineCode == nil {
		return nil, errors.New("missing linecode field in input data")
	}

	v := &Line{
		LineID:        id,
		LineName:      input[1],
		CarrierId:     input[2],
		LineType:      input[3],
		VehicleType:   input[4],
		ExceptionalTT: input[5] == "1",
		GroupTrips:    input[6] == "1",
		UseSigns:      input[7] == "1",
		OneWayTT:      input[8] == "1",
		Reserve:       toStringPointer(input[9]),
		LicenseNumber: toStringPointer(input[10]),
		LicenseFrom:   toTimePointer(input[11], "02012006"),
		LicenseTo:     toTimePointer(input[12], "02012006"),
		TTFrom:        *ttFrom,
		TTTo:          *ttTo,
		CarrierCode:   *carrierCode,
		LineCode:      *lineCode,
	}
	return v, nil
}

func (v *Line) ToCSV() []string {
	return []string{
		fmt.Sprint(v.LineID),
		v.LineName,
		v.CarrierId,
		v.LineType,
		v.VehicleType,
		boolToBit(v.ExceptionalTT),
		boolToBit(v.GroupTrips),
		boolToBit(v.UseSigns),
		boolToBit(v.OneWayTT),
		stringOrEmpty(v.Reserve),
		stringOrEmpty(v.LicenseNumber),
		timeOrEmpty(v.LicenseFrom),
		timeOrEmpty(v.LicenseTo),
		v.TTFrom.Format("02012006"),
		v.TTTo.Format("02012006"),
		fmt.Sprint(v.CarrierCode),
		fmt.Sprint(v.LineCode),
	}
}
