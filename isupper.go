package piscine

func IsUpper(s string) bool {
	upper := false

	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			upper = true
		}
	}
	return upper
}
