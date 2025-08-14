package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	result := false
	n := len(a)

	for i := 0; i < n; i++ {
		for j := 0; j < n-i-1; j++ {
			if f(a[j], a[j+1]) == 0 || f(a[j], a[j+1]) > 0 {
				result = true
			}
		}
	}

	return result
}
