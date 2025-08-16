package piscine

func MakeRange(min, max int) []int {
	if min > max {
		return nil
	}

	size := max - min
	numbers := make([]int, size)
	for i := 0; i < size; i++ {
		for n := min; n < max; n++ {
			numbers[i] = n
		}
	}
	return numbers
}
