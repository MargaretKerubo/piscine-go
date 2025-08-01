package piscine

func StrRev(s string) string {
	x := len(s)
	rev := ""
	for i := x - 1; i >= 0; i-- {
		rev += string(s[i])
	}
	return rev
}
