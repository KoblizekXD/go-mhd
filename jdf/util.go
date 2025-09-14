package jdf

import "strconv"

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
