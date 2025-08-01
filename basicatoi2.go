package piscine

func BasicAtoi2(s string) int {
	r := 0

	for i := 0; i < len(s); i++ {
		char := s[i]
		if char < '0' || char > '9' {
			return 0
		}
		r = r*10 + int(char-'0')
	}
	return r
}
