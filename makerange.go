package piscine

func MakeRange(min, max int) []int {	
	if min > max || (min == 0 && max == 0) {
		return nil
	}

	size := max - min
	numbers := make([]int, size)
	for i := 0; i < size; i++ {
		numbers[i] = min + i
	}
	return numbers
}
