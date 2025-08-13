package piscine

func StringToIntSlice(str string) []int {
	ints := []int{}

	if str == "" {
		return nil
	}

	for _, ch := range str {
		ints = append(ints, int(ch))
	}

	return ints
}
