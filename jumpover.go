package piscine

func JumpOver(str string) string {
	if str == "" || len(str) == 2 {
		return "\n"
	}

	chars := ""
	for i := 2; i < len(str); i += 3 {
		chars += string(str[i])
	}

	return chars + "\n"
}
