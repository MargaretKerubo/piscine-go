package piscine

func SplitWhiteSpaces(s string) []string {
	if s == "" {
		return nil
	}

	newS := []string{}
	word := ""

	for _, r := range s {
		if r != '\n' && r != '\t' && r != ' ' {
			if word != "" {
				newS = append(newS, word)
				word = ""
			} else {
				word += string(r)
			}
		}
	}

	if word != "" {
		newS = append(newS, word)
	}
	return newS
}
