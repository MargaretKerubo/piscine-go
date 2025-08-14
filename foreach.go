package piscine

func ForEach(f func(int), a []int) {
	n := len(a)

	for i := 0; i < n; i++ {
		f(a[i])
	}
}
