package piscine

func NRune(s string, n int) rune {
	for range s {
		r := rune(s[n-1])
		return r
	}
	return 0
}
