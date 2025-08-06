package piscine

func NRune(s string, n int) rune {
	for range s {
		r := s[n-1]
		return rune(r)
	}
	return 0
}
