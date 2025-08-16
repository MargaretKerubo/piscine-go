package piscine

func Split(s, sep string) []string {
	if s == "" {
		return nil
	}

	newStrs := []string{}
	word := ""

	for i := 0; i < len(s)-1; i++ {
		for j := 0; j < len(sep)-1; j++ {
			if s[i] == sep[j] && s[i+1] == sep[j+1] {
				if word != "" {
					newStrs = append(newStrs, word)
					word = ""
					i++
				}
			} else {
				word += string(s[i])
			}
		}
	}

	if word != "" {
		newStrs = append(newStrs, word)
	}

	return newStrs
}
