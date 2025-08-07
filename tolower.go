package piscine

func ToLower(s string) string {
	runes := []rune(s)

	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			runes[i] = r + 32
		}
	}
	return string(runes)
}
