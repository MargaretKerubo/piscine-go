package piscine

func LastRune(s string) rune {
  for range s {
    r := rune(s[len(s) - 1])
    return r
  }
  return 0
}