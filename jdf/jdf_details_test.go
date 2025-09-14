package jdf

import "testing"

func TestParsingJDFDetails(t *testing.T) {
	input := []string{"1.11", "", "", "", "03092025", ""}
	output, err := ParseJDFDetails(input)
	if err != nil {
		t.Errorf(`Error parsing JDFDetails, got error %v`, err)
	}
	if output.CreationDate.Day() != 3 || output.CreationDate.Month() != 9 || output.CreationDate.Year() != 2025 {
		t.Errorf("Didn't parse date correctly, expected 3. 9. 2025, but got %d. %d. %d", output.CreationDate.Day(), output.CreationDate.Month(), output.CreationDate.Year())
	}
}
