package piscine

func Any(f func(string) bool, a []string) bool {
	result := false

	for i := range a {
		if f(a[i]) {
			result = true
		}
	}

	return result
}
