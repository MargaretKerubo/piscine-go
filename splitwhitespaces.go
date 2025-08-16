package piscine

func SplitWhiteSpaces(s string) []string {
	if s == "" {
		return nil
	}

	newS := []string{}
	word := ""

	for _, r := range s {
		if r != '\n' && r != '\t' && r != ' ' {
			if word == "" {
				word += string(r)
			} else {
				newS = append(newS, word)
				word = ""
			}
		}
	}

	if word != "" {
		newS = append(newS, word)
	}
	return newS
}
