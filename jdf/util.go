package jdf

import (
	"fmt"
	"strconv"
	"time"
)

func toStringPointer(input string) *string {
	if input == "" {
		return nil
	}

	return &input
}

func toIntPointer(input string) *int64 {
	if input == "" {
		return nil
	}

	converted, err := strconv.ParseInt(input, 10, 64)
	if err != nil {
		return nil
	}

	return &converted
}

func toTimePointer(input string, format string) *time.Time {
	if input == "" || format == "" {
		return nil
	}
	output, err := time.Parse(format, input)
	if err != nil {
		return nil
	}

	return &output
}

func stringOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func intOrEmpty(value *int64) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(*value)
}

func boolToBit(value bool) string {
	if value {
		return "1"
	} else {
		return "0"
	}
}

func timeOrEmpty(input *time.Time) string {
	if input == nil {
		return ""
	}

	return input.Format("02012006")
}
