package piscine

func FirstRune(s string) rune {
  for range s {
    r := rune(s[0])
    return r
  }
  return 0
}