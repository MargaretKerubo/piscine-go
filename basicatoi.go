package piscine

func BasicAtoi(s string) int {
	r := 0
	for i := 0; i < len(s); i++ {
		r = r*10 + int(s[i]-'0')
	}
	return r
}
