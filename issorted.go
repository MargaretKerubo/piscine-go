package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	n := len(a)
	ascending := true
	descending := true

	for i := 0; i < n-1; i++ {

		if f(a[i], a[i+1]) < 0 {
			descending = false
		}

		if f(a[i], a[i+1]) > 0 {
			ascending = false
		}

	}

	return ascending || descending
}
