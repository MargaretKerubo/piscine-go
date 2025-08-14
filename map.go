package piscine

func Map(f func(int) bool, a []int) []bool {
	n := len(a)
	bools := make([]bool, n)

	for i := 0; i < n; i++ {
		bools = append(bools, f(a[i]))
	}

	return bools
}
