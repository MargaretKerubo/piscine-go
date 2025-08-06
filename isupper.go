package piscine

func IsUpper(s string) bool {
	upper := false

	for _, r := range s {
		for i := 'A'; i <= 'Z'; i++ {
			if r == i {
				upper = true
			}
		}
	}
	return upper
}
