package jdf

func toStringPointer(input string) *string {
	if input == "" {
		return nil
	}

	return &input
}
