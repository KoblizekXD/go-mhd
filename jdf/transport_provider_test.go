package jdf

import "testing"

func TestParsingTransportProvider(t *testing.T) {
	input := []string{"25503316", "", "TRADO-BUS, s.r.o.", "1", "", "Průmyslová 159, 674 01 Třebíč – Jejkov", "", "", "568 606 602", "", "", "www.icomtransport.cz/trado-bus/", "1"}
	output, err := ParseTransportProvider(input)
	if err != nil {
		t.Errorf(`Error parsing TransportProvider, got error %v`, err)
	}

	if output.Address == "" {
		t.Errorf("Missing required details.")
	}
}
