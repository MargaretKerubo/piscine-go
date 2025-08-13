package piscine

func AppendRange(min, max int) []int {
	if min >= max {
		return nil
	}

	result := []int{}

	for n := min; n < max; n++ {
		result = append(result, n)
	}

	return result
}
