package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	result := false

	for i := range a {
		if f(a[i], a[i+1]) == 0 || f(a[i], a[i+1]) < 0 {
			result = true
		}
	}

	return result
}
