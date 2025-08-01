package piscine

func Atoi(s string) int {
	if len(s) == 0 {
		return 0
	}

	r := 0
	sign := 1
	i := 0

	switch s[0] {
	case '-':
		sign = -1
		i++
	case '+':
		i++
	}

	for ; i < len(s); i++ {
		char := s[i]
		if char < '0' || char > '9' {
			return 0
		}
		r = r*10 + int(char-'0')
	}
	return r * sign
}
