package piscine

func Split(s, sep string) []string {
	if s == "" {
		return nil
	}

	newStrs := []string{}
	word := ""

	for i := 0; i < len(s); {
		x := len(sep)
		if x > 0 && i+x <= len(s) && s[i:i+x] == sep {
			if word != "" {
				newStrs = append(newStrs, word)
				word = ""
			}
			i = i + x
		} else {
			word += string(s[i])
			i++
		}
	}

	if word != "" {
		newStrs = append(newStrs, word)
	}
	return newStrs
}
