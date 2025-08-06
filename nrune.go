package piscine

func NRune(s string, n int) rune {
	count := 0

	for _, r := range s {
		count++
		if count == n {
			return r
		}
	}
	return 0
}
