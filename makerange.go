package piscine

func MakeRange(min, max int) []int {
	if min > max {
		return nil
	}

	size := max - min
	numbers := make([]int, size)
	
	for n := min; n < max; n++ {
		for i := range size {
			numbers[i] = n
		}
	}
	return numbers
}
